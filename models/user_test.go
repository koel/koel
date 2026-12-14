package models

import (
	"encoding/json/jsontext"
	"testing"

	"app/values"
)

func TestTheTranscodeQualityIsAnOfferedPickOrTheDefault(t *testing.T) {
	for stored, want := range map[string]int{
		"":      192,
		"null":  192,
		"256":   256,
		`"320"`: 320,
		"100":   128,
	} {
		user := User{}
		if stored != "" {
			user.StoredPreferences = &values.Lenient[map[string]jsontext.Value]{V: map[string]jsontext.Value{
				"transcode_quality": jsontext.Value(stored),
			}}
		}

		if got := user.TranscodeQuality(192); got != want {
			t.Errorf("a stored %q gives %d, not %d", stored, got, want)
		}
	}
}
