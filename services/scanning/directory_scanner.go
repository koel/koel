// Package scanning reads the media folder into the library, all at once or as it changes.
package scanning

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/search"
	"go.laravel.com/task"

	"app/enums"
	"app/events"
	"app/repositories"
	"app/services"
	"app/services/library"
)

var acceptedAudioExtensions = []string{
	"mp3", "mp4", "m4a", "aac", "ogg", "opus", "flac", "fla", "amr", "ac3", "dts", "ra", "rm", "wma", "au", "wav",
	"aif", "aiff", "aifc", "mka", "webm", "ape", "tta", "wv", "wvc", "ofr", "ofs", "shn", "lpac", "dsf", "dff", "spx",
	"dss", "aa", "vqf", "mpc", "mp+", "voc",
}

// Scan scans the files jobs at a time, telling onProgress of each, then removes the songs whose files it didn't find.
func Scan(
	ctx context.Context,
	files MediaFiles,
	config library.ScanConfiguration,
	jobs int,
	onProgress func(ScanResult),
) (ScanSummary, error) {
	recorder, err := StartScan(ctx)
	if err != nil {
		return ScanSummary{}, err
	}
	defer deleteScannedFiles(context.WithoutCancel(ctx), recorder.ScanID)

	indexer := &scannedSongIndexer{}
	defer indexer.flush(ctx)

	results := make(chan ScanResult)
	scanned := make(chan error, 1)

	go func() {
		err := task.Each(search.Muted(ctx), files.Paths, max(jobs, 1), func(ctx context.Context, path string) error {
			results <- HandleFile(ctx, path, config)

			return nil
		})
		close(results)
		scanned <- err
	}()

	var recordErr error
	for result := range results {
		onProgress(result)
		indexer.add(ctx, result)
		if recordErr == nil {
			recordErr = recorder.Record(ctx, result)
		}
	}

	if err := <-scanned; err != nil {
		return ScanSummary{}, err
	}

	if recordErr != nil {
		return ScanSummary{}, recordErr
	}

	indexer.flush(ctx)

	summary, err := recorder.Finish(ctx)
	if err != nil {
		return ScanSummary{}, err
	}

	return summary, event.Dispatch(ctx, events.MediaScanCompleted{
		ScanID:         summary.ScanID,
		ListedAt:       files.ListedAt,
		SuccessCount:   summary.SuccessCount,
		SkippedCount:   summary.SkippedCount,
		ErrorCount:     summary.ErrorCount,
		OrganizationID: config.Owner.OrganizationID,
	})
}

// ScanMediaFolder scans the whole media folder, as Settings starts it: the songs belong to the owner and are public.
// onProgress hears how many of how many files are scanned.
func ScanMediaFolder(ctx context.Context, mediaPath string, config library.ScanConfiguration, onProgress func(scanned, total int)) (ScanSummary, error) {
	files, err := GatherFiles(ctx, mediaPath)
	if err != nil {
		return ScanSummary{}, err
	}

	scanned := 0

	return Scan(ctx, files, config, services.From(ctx).Koel.ScanJobs, func(ScanResult) {
		scanned++
		onProgress(scanned, len(files.Paths))
	})
}

// MediaFiles is what was in a folder at the time it was listed, or added while it was.
type MediaFiles struct {
	Paths    []string
	ListedAt time.Time
}

// GatherFiles finds the audio files under the directory by extension, following links and skipping unreadable
// folders.
func GatherFiles(ctx context.Context, directory string) (MediaFiles, error) {
	files := MediaFiles{ListedAt: date.Now(ctx)}
	var found sync.Mutex

	err := walkMediaTree(directory, services.From(ctx).Koel.IgnoresDotFiles, func(path string, mode fs.FileMode) {
		if !mode.IsRegular() || !HasAcceptedExtension(path) {
			return
		}

		found.Lock()
		files.Paths = append(files.Paths, path)
		found.Unlock()
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return MediaFiles{}, err
	}

	slices.Sort(files.Paths)

	return files, nil
}

func HasAcceptedExtension(path string) bool {
	extension := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))

	return slices.Contains(acceptedAudioExtensions, extension)
}

func isDotFile(name string) bool {
	return strings.HasPrefix(name, ".")
}

// HandleFile scans one file. An upload still being handled, or waiting for its owner to keep or discard it, is left
// alone, and so is a file that hasn't changed, unless the scan is forced.
func HandleFile(ctx context.Context, path string, config library.ScanConfiguration) ScanResult {
	result, err := handleFile(ctx, path, config)
	if err != nil {
		return ScanResult{Path: path, Type: enums.ScanError, Error: err.Error()}
	}

	return result
}

func handleFile(ctx context.Context, path string, config library.ScanConfiguration) (ScanResult, error) {
	skipped := ScanResult{Path: path, Type: enums.ScanSkipped}

	if strings.Contains(path, "__KOEL_UPLOADS_") {
		uploading, err := library.IsBeingUploaded(ctx, path)
		if uploading || err != nil {
			return skipped, err
		}

		waiting, err := repositories.HasDuplicateUploadAt(ctx, path)
		if waiting || err != nil {
			return skipped, err
		}
	}

	if !config.Force {
		storedMtime, err := repositories.FindSongMtimeByPath(ctx, path)
		if err != nil {
			return ScanResult{}, err
		}

		if mtime, err := library.LastModified(path); err == nil && storedMtime != nil && *storedMtime == mtime {
			return skipped, nil
		}
	}

	info, err := library.ReadFile(path)
	if err != nil {
		return ScanResult{}, err
	}

	song, err := library.CreateOrUpdateSongFromScan(ctx, info, config)
	if err != nil {
		return ScanResult{}, err
	}

	if err := event.Dispatch(ctx, events.SongScanned{Song: song}); err != nil {
		laravel.Report(ctx, err)
	}

	return ScanResult{Path: info.Path, Type: enums.ScanSuccess}, nil
}
