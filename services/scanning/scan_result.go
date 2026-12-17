package scanning

import "app/enums"

// ScanResult is what became of one file.
type ScanResult struct {
	Path  string
	Type  enums.ScanResultType
	Error string
}

func (result ScanResult) String() string {
	line := string(result.Type) + ": " + result.Path
	if result.Type == enums.ScanError && result.Error != "" {
		line += " - " + result.Error
	}

	return line
}

type ScanSummary struct {
	ScanID       string
	SuccessCount int
	SkippedCount int
	ErrorCount   int
}

func (summary ScanSummary) HasValidFiles() bool {
	return summary.SuccessCount+summary.SkippedCount > 0
}
