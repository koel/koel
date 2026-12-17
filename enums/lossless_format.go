package enums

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
