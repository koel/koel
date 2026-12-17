package enums

type LicenseStatus string

const (
	LicenseValid   LicenseStatus = "valid"
	LicenseInvalid LicenseStatus = "invalid"
	LicenseUnknown LicenseStatus = "unknown"
	NoLicense      LicenseStatus = "none"
)
