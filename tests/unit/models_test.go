package unit_test

import (
	"encoding/json/jsontext"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/support"
	"app/tests"
	"app/values"
)

func TestOnlyAlbumsOtherThanTheUnknownAlbumAreStandard(t *testing.T) {
	if !(models.Album{StoredName: "Master of Puppets"}).IsStandard() {
		t.Error("a named album is not standard")
	}

	if (models.Album{StoredName: models.UnknownAlbumName}).IsStandard() {
		t.Error("the unknown album is standard")
	}
}

func TestOnlyAlbumsWithAKnownNameAndArtistAreIdentifiable(t *testing.T) {
	cases := []struct {
		album, artist string
		identifiable  bool
	}{
		{"Master of Puppets", "Metallica", true},
		{"Now 100", models.VariousArtistName, true},
		{models.UnknownAlbumName, "Metallica", false},
		{"Master of Puppets", models.UnknownArtistName, false},
	}

	for _, c := range cases {
		album := models.Album{StoredName: c.album, Artist: &models.Artist{StoredName: c.artist}}

		if album.IsIdentifiable() != c.identifiable {
			t.Errorf("%s by %s: identifiable is %v", c.album, c.artist, !c.identifiable)
		}
	}
}

func TestBlankArtistNamesAreTheUnknownArtist(t *testing.T) {
	for _, name := range []string{"", "  ", "\uFEFF"} {
		if got := models.NormalizeArtistName(name); got != models.UnknownArtistName {
			t.Errorf("%q became %q", name, got)
		}
	}
}

func TestSpellingsOfVariousArtistsResolveToTheVariousArtist(t *testing.T) {
	for _, name := range []string{"various artists", "VARIOUS ARTISTS", "  Various Artists ", "VA", "va"} {
		if got := models.NormalizeArtistName(name); got != models.VariousArtistName {
			t.Errorf("%q became %q", name, got)
		}
	}
}

func TestOnlyArtistsOtherThanUnknownAndVariousAreStandard(t *testing.T) {
	for name, standard := range map[string]bool{
		"Metallica":              true,
		models.VariousArtistName: false,
		models.UnknownArtistName: false,
	} {
		if (models.Artist{StoredName: name}).IsStandard() != standard {
			t.Errorf("the artist %s: standard is %v", name, !standard)
		}
	}
}

func TestRetrievedLyricsKeepTheirTimeTags(t *testing.T) {
	client := tests.New(t)
	lyrics := "[00:00.00]Line 1\n[00:01.00]Line 2\n[00:02.00]Line 3"
	created := client.Create(factories.Song, func(song *models.Song) { song.StoredLyrics = lyrics })

	song, err := model.Find[models.Song](client.Context(), created.ID)
	if err != nil {
		t.Fatal(err)
	}

	if song.Lyrics() != lyrics {
		t.Errorf("the lyrics are %q", song.Lyrics())
	}
}

func TestGenresEqualCommaSeparatedNamesInAnyOrder(t *testing.T) {
	song := models.Song{Genres: []models.Genre{{Name: "Pop"}, {Name: "Rock"}}}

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

func TestTheKeyOfASongInABucketKeepsItsFolders(t *testing.T) {
	for _, storage := range []enums.SongStorageType{enums.S3Storage, enums.S3LambdaStorage} {
		if got := storage.PathOf("s3://my-bucket/path/to/nested/file.mp3"); got != "path/to/nested/file.mp3" {
			t.Errorf("%s: the key is %q", storage, got)
		}
	}
}

func TestASongByAKnownArtistIsScrobbleable(t *testing.T) {
	if !(models.Song{Artist: &models.Artist{StoredName: "Metallica"}}).IsScrobbleable() {
		t.Error("the song is not scrobbleable")
	}
}

func TestAnEpisodeIsNotScrobbleable(t *testing.T) {
	if (models.Song{PodcastID: new("podcast")}).IsScrobbleable() {
		t.Error("the episode is scrobbleable")
	}
}

func TestASongByTheUnknownArtistIsNotScrobbleable(t *testing.T) {
	if (models.Song{Artist: &models.Artist{StoredName: models.UnknownArtistName}}).IsScrobbleable() {
		t.Error("the song is scrobbleable")
	}
}

func TestAManagerCannotAssignRolesAboveTheirLevel(t *testing.T) {
	if got := enums.RoleManager.Assignable(false); !slices.Equal(got, []enums.Role{enums.RoleUser}) {
		t.Errorf("a manager may assign %v", got)
	}
}

func TestASongGetsItsPathHashOnCreateAndWhenThePathChanges(t *testing.T) {
	client := tests.New(t)
	song := client.Create(factories.Song, func(song *models.Song) { song.Path = "/music/foo.mp3" })

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "path_hash": support.SimpleHash("/music/foo.mp3")})

	if err := model.Update(client.Context(), &song, db.Values{"path": "/music/bar.mp3"}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "path_hash": support.SimpleHash("/music/bar.mp3")})
}

func TestASongGetsItsSortTitleOnCreateAndWhenTheTitleChanges(t *testing.T) {
	client := tests.New(t)
	song := client.Create(factories.Song, func(song *models.Song) { song.StoredTitle = "The Song" })

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "title_sort": "Song, The"})

	if err := model.Update(client.Context(), &song, db.Values{"title": "A Better Song"}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "title_sort": "Better Song, A"})
}

func TestATaggedSortTitleStaysWhenTheTitleChanges(t *testing.T) {
	client := tests.New(t)
	song := client.Create(factories.Song, func(song *models.Song) {
		song.StoredTitle = "The Song"
		song.TitleSort = "Tagged Sort Title"
	})

	if err := model.Update(client.Context(), &song, db.Values{"title": "A Better Song"}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "title_sort": "Tagged Sort Title"})
}

func TestASettingIsReadBackAsItsJSON(t *testing.T) {
	client := tests.New(t)
	created := client.Create(factories.Setting, func(setting *models.Setting) {
		setting.Value.V = jsontext.Value(`{"enabled":true}`)
	})

	setting, err := model.Find[models.Setting](client.Context(), created.ID)
	if err != nil {
		t.Fatal(err)
	}

	if string(setting.Value.V) != `{"enabled":true}` {
		t.Errorf("the value is %s", setting.Value.V)
	}
}

func TestTheTranscodeQualityIsAnOfferedPickOrTheDefault(t *testing.T) {
	for stored, want := range map[string]int{
		"":      192,
		"null":  192,
		"256":   256,
		`"320"`: 320,
		"100":   128,
	} {
		user := models.User{}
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
