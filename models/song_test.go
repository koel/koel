package models

import (
	"testing"
)

func TestGenresEqualCommaSeparatedNamesInAnyOrder(t *testing.T) {
	song := Song{Genres: []Genre{{Name: "Pop"}, {Name: "Rock"}}}

	for genres, equal := range map[string]bool{
		"Rock, Pop":    true,
		"Pop, Rock":    true,
		"Rock,   Pop ": true,
		"Rock":         false,
		"Jazz, Pop":    false,
	} {
		if song.GenreEqualsTo(genres) != equal {
			t.Errorf("the genres %q: equal is %v", genres, !equal)
		}
	}
}

func TestOnlySongsByAKnownArtistAreScrobbleable(t *testing.T) {
	for name, c := range map[string]struct {
		song         Song
		scrobbleable bool
	}{
		"a song by a known artist":    {Song{Artist: &Artist{StoredName: "Metallica"}}, true},
		"a song by an unknown artist": {Song{Artist: &Artist{StoredName: UnknownArtistName}}, false},
		"an episode":                  {Song{PodcastID: new("podcast")}, false},
	} {
		if c.song.IsScrobbleable() != c.scrobbleable {
			t.Errorf("%s: scrobbleable is %v", name, !c.scrobbleable)
		}
	}
}
