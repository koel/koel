package scanning

import (
	"context"
	"log/slog"
	"path/filepath"
	"strings"

	"go.laravel.com/event"
	"go.laravel.com/search"

	"app/enums"
	"app/events"
	"app/models"
	"app/repositories"
	"app/services/library"
)

// ScanWatchRecord applies one change to the media folder to the library.
func ScanWatchRecord(ctx context.Context, record WatchRecord, config library.ScanConfiguration) error {
	path := record.Path
	slog.InfoContext(ctx, "Scanning watch record", "path", path)

	var err error
	switch {
	case !record.IsDirectory() && record.IsDeleted():
		err = deleteFileRecord(ctx, path)
	case !record.IsDirectory() && record.IsNewOrModified():
		scanFileRecord(ctx, path, config)
	case record.IsDirectory() && record.IsDeleted():
		err = deleteDirectoryRecord(ctx, path)
	case record.IsDirectory() && record.IsNewOrModified():
		err = scanDirectoryRecord(ctx, path, config)
	}

	if err != nil {
		return err
	}

	return event.Dispatch(ctx, events.LibraryChanged{OrganizationIDs: []string{config.Owner.OrganizationID}})
}

func deleteFileRecord(ctx context.Context, path string) error {
	song, err := repositories.FindSongByPath(ctx, path)
	if song == nil || err != nil {
		return err
	}

	_, err = library.DeleteSongRecords(ctx, []string{song.ID})

	return err
}

func scanFileRecord(ctx context.Context, path string, config library.ScanConfiguration) {
	if result := HandleFile(ctx, path, config); result.Type == enums.ScanError {
		slog.WarnContext(ctx, "Failed to scan a watched file", "path", path, "error", result.Error)
	}
}

func deleteDirectoryRecord(ctx context.Context, path string) error {
	directory := strings.TrimRight(strings.TrimSpace(path), string(filepath.Separator))

	songs, err := repositories.GetSongsUnderDirectory(ctx, directory)
	if err != nil {
		return err
	}

	_, err = library.DeleteSongRecords(ctx, idsOf(songs))

	return err
}

func scanDirectoryRecord(ctx context.Context, path string, config library.ScanConfiguration) error {
	files, err := GatherFiles(ctx, path)
	if err != nil {
		return err
	}

	indexer := &scannedSongIndexer{}
	defer indexer.flush(ctx)

	for _, file := range files.Paths {
		indexer.add(ctx, HandleFile(search.Muted(ctx), file, config))
	}

	return nil
}

func idsOf(songs []models.Song) []string {
	ids := make([]string, len(songs))
	for i, song := range songs {
		ids[i] = song.ID
	}

	return ids
}
