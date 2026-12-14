package models

import (
	"testing"
)

func TestArtistNamesAreNormalized(t *testing.T) {
	for name, want := range map[string]string{
		"":                   UnknownArtistName,
		"  ":                 UnknownArtistName,
		"\uFEFF":             UnknownArtistName,
		"various artists":    VariousArtistName,
		"VARIOUS ARTISTS":    VariousArtistName,
		"  Various Artists ": VariousArtistName,
		"VA":                 VariousArtistName,
		"va":                 VariousArtistName,
	} {
		if got := NormalizeArtistName(name); got != want {
			t.Errorf("%q became %q, not %q", name, got, want)
		}
	}
}

func TestOnlyArtistsOtherThanUnknownAndVariousAreStandard(t *testing.T) {
	for name, standard := range map[string]bool{
		"Metallica":       true,
		VariousArtistName: false,
		UnknownArtistName: false,
	} {
		if (Artist{StoredName: name}).IsStandard() != standard {
			t.Errorf("the artist %s: standard is %v", name, !standard)
		}
	}
}
