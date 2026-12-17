package scanning

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services/library"
	"app/support"
)

const (
	recorderFlushSize  = 500
	abandonedScanAfter = 24 * time.Hour
)

// ScanRecorder writes down every file a scan sees, so the scan can tell afterward which songs it no longer found.
type ScanRecorder struct {
	ScanID  string
	pending []ScanResult
	summary ScanSummary
}

// StartScan clears scans a crash left behind and starts recording a new one.
func StartScan(ctx context.Context) (*ScanRecorder, error) {
	abandoned, err := repositories.GetIDsOfScansInactiveSince(ctx, date.Now(ctx).Add(-abandonedScanAfter))
	if err != nil {
		return nil, err
	}

	if len(abandoned) > 0 {
		if _, err := model.Query[models.ScannedFile]().WhereIn("scan_id", abandoned).Delete(ctx); err != nil {
			return nil, err
		}
	}

	scanID := str.UUID()

	return &ScanRecorder{ScanID: scanID, summary: ScanSummary{ScanID: scanID}}, nil
}

func (recorder *ScanRecorder) Record(ctx context.Context, result ScanResult) error {
	switch result.Type {
	case enums.ScanSuccess:
		recorder.summary.SuccessCount++
	case enums.ScanSkipped:
		recorder.summary.SkippedCount++
	default:
		recorder.summary.ErrorCount++
	}

	recorder.pending = append(recorder.pending, result)
	if len(recorder.pending) < recorderFlushSize {
		return nil
	}

	return recorder.flush(ctx)
}

func (recorder *ScanRecorder) Finish(ctx context.Context) (ScanSummary, error) {
	return recorder.summary, recorder.flush(ctx)
}

func (recorder *ScanRecorder) flush(ctx context.Context) error {
	if len(recorder.pending) == 0 {
		return nil
	}

	rows := make([]models.ScannedFile, len(recorder.pending))
	for i, result := range recorder.pending {
		rows[i] = models.ScannedFile{
			ScanID:   recorder.ScanID,
			Path:     result.Path,
			PathHash: support.SimpleHash(result.Path),
			Type:     string(result.Type),
		}

		if result.Error != "" {
			rows[i].Error = &result.Error
		}
	}

	recorder.pending = recorder.pending[:0]

	return model.InsertMany(ctx, rows)
}

func deleteScannedFiles(ctx context.Context, scanID string) error {
	_, err := model.Query[models.ScannedFile]().WhereEq("scan_id", scanID).Delete(ctx)

	return err
}

// DeleteLocalSongsMissingFromScan removes the local songs whose files the scan didn't find, and says how many.
func DeleteLocalSongsMissingFromScan(ctx context.Context, scanID string, listedAt time.Time) (int64, error) {
	missingIDs, err := repositories.GetIDsOfLocalSongsMissingFromScan(ctx, scanID, listedAt)
	if err != nil {
		return 0, err
	}

	return library.DeleteSongRecords(ctx, missingIDs)
}
