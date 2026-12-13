package enums

type ScanResultType string

const (
	ScanSuccess ScanResultType = "Success"
	ScanSkipped ScanResultType = "Skipped"
	ScanError   ScanResultType = "Error"
)

// StoredScanResultType reads the scanned_files.type column, where a value Koel doesn't know is an error.
func StoredScanResultType(value string) ScanResultType {
	switch result := ScanResultType(value); result {
	case ScanSuccess, ScanSkipped:
		return result
	default:
		return ScanError
	}
}
