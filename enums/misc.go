package enums

import "time"

type LicenseStatus string

const (
	LicenseValid   LicenseStatus = "valid"
	LicenseInvalid LicenseStatus = "invalid"
	LicenseUnknown LicenseStatus = "unknown"
	NoLicense      LicenseStatus = "none"
)

// ListeningPeriod is how far back the listening statistics look.
type ListeningPeriod string

const (
	PeriodWeek    ListeningPeriod = "week"
	PeriodMonth   ListeningPeriod = "month"
	PeriodYear    ListeningPeriod = "year"
	PeriodAllTime ListeningPeriod = "all"
)

// StartsAt is where the period starts, or the zero time for all time.
func (period ListeningPeriod) StartsAt(now time.Time) time.Time {
	switch period {
	case PeriodWeek:
		return now.AddDate(0, 0, -7)
	case PeriodMonth:
		return now.AddDate(0, 0, -30)
	case PeriodYear:
		return now.AddDate(-1, 0, 0)
	default:
		return time.Time{}
	}
}

// PreviousStartsAt is where the period before this one starts, so the two can be compared.
func (period ListeningPeriod) PreviousStartsAt(now time.Time) time.Time {
	switch period {
	case PeriodWeek:
		return now.AddDate(0, 0, -14)
	case PeriodMonth:
		return now.AddDate(0, 0, -60)
	case PeriodYear:
		return now.AddDate(-2, 0, 0)
	default:
		return time.Time{}
	}
}

// LosslessFormat is a lossless format a client says it plays without transcoding.
type LosslessFormat string

const (
	FLAC LosslessFormat = "flac"
	ALAC LosslessFormat = "alac"
	WAV  LosslessFormat = "wav"
	AIFF LosslessFormat = "aiff"
)

// MimeTypes are the types a file in the format may be stored with.
func (format LosslessFormat) MimeTypes() []string {
	switch format {
	case FLAC:
		return []string{"audio/flac", "audio/x-flac"}
	case ALAC:
		return []string{"audio/x-m4a"}
	case WAV:
		return []string{"audio/wav", "audio/vnd.wave", "audio/x-wav"}
	case AIFF:
		return []string{"audio/aiff", "audio/x-aiff"}
	default:
		return nil
	}
}

// Placement is where moved items go, relative to the target.
type Placement string

const (
	PlaceBefore Placement = "before"
	PlaceAfter  Placement = "after"
)

// SSOProvider is a provider users log in with through /auth/{provider}/….
type SSOProvider string

const (
	SSOGoogle        SSOProvider = "google"
	SSOOpenIDConnect SSOProvider = "oidc"
)

// Label is the name Koel stores as the user's sso_provider.
func (provider SSOProvider) Label() string {
	if provider == SSOGoogle {
		return "Google"
	}

	return "OpenID Connect"
}
