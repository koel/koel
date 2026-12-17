package scanning

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/date"

	"app/enums"
	"app/repositories"
	"app/services"
)

// WriteScanLog writes the scan's errors, or every file with SYNC_LOG_LEVEL=all, to storage/logs/sync-<time>.log, and
// keeps only the newest SCAN_LOG_MAX_FILES logs.
func WriteScanLog(ctx context.Context, scanID string) error {
	koel := services.From(ctx).Koel

	var resultType *enums.ScanResultType
	if koel.SyncLogLevel != "all" {
		resultType = new(enums.ScanError)
	}

	files, err := repositories.GetScannedFiles(ctx, scanID, resultType)
	if len(files) == 0 || err != nil {
		return err
	}

	lines := make([]string, len(files))
	for i, file := range files {
		result := ScanResult{Path: file.Path, Type: file.ResultType()}
		if file.Error != nil {
			result.Error = *file.Error
		}

		lines[i] = result.String()
	}

	directory := config.From(ctx).App.StoragePath("logs")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return err
	}

	fileName := "sync-" + date.Now(ctx).Format("20060102-150405") + ".log"
	if err := os.WriteFile(filepath.Join(directory, fileName), []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		return err
	}

	return pruneOldScanLogs(directory, koel.ScanLogMaxFiles)
}

func pruneOldScanLogs(directory string, maxFiles int) error {
	if maxFiles <= 0 {
		return nil
	}

	entries, err := os.ReadDir(directory)
	if err != nil {
		return err
	}

	var logs []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "sync-") && strings.HasSuffix(entry.Name(), ".log") {
			logs = append(logs, entry.Name())
		}
	}

	slices.Sort(logs)
	slices.Reverse(logs)

	for _, excess := range logs[min(maxFiles, len(logs)):] {
		_ = os.Remove(filepath.Join(directory, excess))
	}

	return nil
}
