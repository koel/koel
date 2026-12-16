package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/services/library"
	"app/tests"
)

func logPlay(client *laraveltest.Client, user models.User, song models.Song, daysAgo int) {
	client.Create(factories.Play.For(user, "user").For(song, "song"), func(play *models.Play) {
		play.PlayedAt = client.Now().AddDate(0, 0, -daysAgo)
	})
}

func lasting(seconds float64) func(*models.Song) {
	return func(song *models.Song) { song.Length = seconds }
}

func TestTheWeeksListeningIsSummedUpAndComparedWithTheWeekBefore(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 3, 20, 12, 30, 0, 0, time.UTC))
	user := client.Create(factories.User)
	withCover := func(album *models.Album) { album.Cover = new("cover.webp") }
	mostPlayed := client.Create(factories.Song, lasting(100))
	longest := client.Create(factories.Song.For(client.Create(factories.Album, withCover), "album"), lasting(500))
	genre := client.Create(factories.Genre)
	attachGenre(client, longest, genre)

	for _, daysAgo := range []int{0, 0, 1} {
		logPlay(client, user, mostPlayed, daysAgo)
	}
	logPlay(client, user, longest, 2)
	logPlay(client, user, longest, 10)
	logPlay(client, client.Create(factories.User), mostPlayed, 0)

	client.ActingAs(&user).GetJSON("/api/me/listening-statistics?period=week&timezone=UTC").AssertOK().
		AssertJSONPath("summary", map[string]any{"plays": 4, "listening_time": 800, "song_count": 2, "artist_count": 2}).
		AssertJSONPath("previous_summary", map[string]any{"plays": 1, "listening_time": 500, "song_count": 1, "artist_count": 1}).
		AssertJSONPath("discoveries", map[string]any{"song_count": 1, "artist_count": 1}).
		AssertJSONPath("top_songs.0.song.id", mostPlayed.ID).
		AssertJSONPath("top_songs.0.plays", 3).
		AssertJSONPath("top_artists.0.artist.id", *longest.ArtistID).
		AssertJSONPath("top_artists.0.listening_time", 500).
		AssertJSONPathWhere("top_artists.0.album_cover", func(url string) bool { return url != "" }).
		AssertJSONPath("top_albums.0.album.id", *longest.AlbumID).
		AssertJSONPath("top_genres", []any{map[string]any{"id": genre.PublicID, "name": genre.Name, "listening_time": 500}}).
		AssertJSONCount("hourly_listening", 3).
		AssertJSONPath("hourly_listening.2", map[string]any{"hour": "2026-03-20T12:00:00Z", "plays": 2, "listening_time": 200}).
		AssertJSONPath("streak", map[string]any{"current_days": 3, "longest_days": 3})
}

func TestAllTimeHasNothingToCompareWith(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	logPlay(client, user, client.Create(factories.Song), 1000)

	client.ActingAs(&user).GetJSON("/api/me/listening-statistics?period=all").AssertOK().
		AssertJSONPath("summary.plays", 1).
		AssertJSONPath("previous_summary", nil).
		AssertJSONPath("discoveries", nil)
}

func TestListeningStatisticsNeedAKnownPeriod(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for _, query := range []string{"", "?period=decade"} {
		client.ActingAs(&user).GetJSON("/api/me/listening-statistics" + query).AssertBadRequest()
	}
}

func TestListeningStatisticsStayCachedUntilAPlayOrTheLibraryChanges(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	song := client.Create(factories.Song)
	assertPlays := func(want int) {
		client.ActingAs(&user).GetJSON("/api/me/listening-statistics?period=all").AssertJSONPath("summary.plays", want)
	}

	logPlay(client, user, song, 0)
	assertPlays(1)

	logPlay(client, user, song, 0)
	assertPlays(1)

	client.ActingAs(&user).PostJSON("/api/interaction/play", map[string]any{"song": song.ID}).AssertCreated()
	assertPlays(3)

	logPlay(client, user, song, 0)
	if err := library.MarkChanged(client.Context()); err != nil {
		t.Fatal(err)
	}
	assertPlays(4)
}

func TestTheOrganizationsOwnerSeesTheLibraryFiguresWithTheStorageUsed(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User.State(factories.InOrganizationOf(owner)))
	organization := *owner.Organization
	if err := model.Update(client.Context(), &organization, map[string]any{"owner_id": owner.ID}); err != nil {
		t.Fatal(err)
	}
	client.Create(factories.Song.State(factories.OwnedBy(member)), func(song *models.Song) { song.FileSize = new(int64(1000)) })
	client.Create(factories.PodcastSubscription.For(owner, "user"))

	client.ActingAs(&owner).GetJSON("/api/me/library-statistics").AssertOK().AssertExactJSON([]map[string]any{
		{"key": "songs", "label": "Songs", "value": 1, "unit": "count", "used": nil, "limit": nil},
		{"key": "albums", "label": "Albums", "value": 1, "unit": "count", "used": nil, "limit": nil},
		{"key": "artists", "label": "Artists", "value": 1, "unit": "count", "used": nil, "limit": nil},
		{"key": "podcasts", "label": "Podcasts", "value": 1, "unit": "count", "used": nil, "limit": nil},
		{"key": "episodes", "label": "Episodes", "value": 0, "unit": "count", "used": nil, "limit": nil},
		{"key": "radio_stations", "label": "Radio stations", "value": 0, "unit": "count", "used": nil, "limit": nil},
		{"key": "storage", "label": "Storage used", "value": 1000, "unit": "bytes", "used": nil, "limit": nil},
	})
	client.ActingAs(&member).GetJSON("/api/me/library-statistics").AssertJSONCount("", 6)
}

func TestLibraryFiguresLeaveOutFeaturesThatAreOff(t *testing.T) {
	client := tests.LogIn(tests.New(t, laraveltest.Env(map[string]string{"PODCASTS_ENABLED": "false", "RADIO_ENABLED": "false"})))

	client.GetJSON("/api/me/library-statistics").AssertOK().AssertJSONCount("", 3)
}

func TestGuestsSeeNoLibraryFigures(t *testing.T) {
	client := tests.New(t)
	guest := client.Create(factories.UserWithRole(enums.RoleGuest))

	client.ActingAs(&guest).GetJSON("/api/me/library-statistics").AssertOK().AssertExactJSON([]any{})
}
