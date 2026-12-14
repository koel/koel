package models

import (
	"testing"
)

func TestOnlyAlbumsOtherThanTheUnknownAlbumAreStandard(t *testing.T) {
	if !(Album{StoredName: "Master of Puppets"}).IsStandard() {
		t.Error("a named album is not standard")
	}

	if (Album{StoredName: UnknownAlbumName}).IsStandard() {
		t.Error("the unknown album is standard")
	}
}

func TestOnlyAlbumsWithAKnownNameAndArtistAreIdentifiable(t *testing.T) {
	cases := []struct {
		album, artist string
		identifiable  bool
	}{
		{"Master of Puppets", "Metallica", true},
		{"Now 100", VariousArtistName, true},
		{UnknownAlbumName, "Metallica", false},
		{"Master of Puppets", UnknownArtistName, false},
	}

	for _, c := range cases {
		album := Album{StoredName: c.album, Artist: &Artist{StoredName: c.artist}}

		if album.IsIdentifiable() != c.identifiable {
			t.Errorf("%s by %s: identifiable is %v", c.album, c.artist, !c.identifiable)
		}
	}
}
