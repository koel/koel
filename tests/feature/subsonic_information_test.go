package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/queuetest"
	ratelimit "go.laravel.com/rate"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
)

func TestSubsonicTellsWhatTheEncyclopediaKnows(t *testing.T) {
	app := lastFMClient(t)
	httpclienttest.New(app).PreventStrayRequests().
		Respond("ws.audioscrobbler.com/*", httpclienttest.JSON(object{
			"album":  object{"url": "https://www.last.fm/album", "wiki": object{"summary": "About the album"}},
			"artist": object{"url": "https://www.last.fm/artist", "bio": object{"summary": "Short bio"}},
		}))
	client := subsonicClientOf(app, app.Create(factories.User))
	album := okComputer(app)

	for _, endpoint := range []string{"getAlbumInfo", "getAlbumInfo2"} {
		client.call(endpoint, "id", album.ID).
			AssertJSONPath("subsonic-response.albumInfo.notes", "About the album").
			AssertJSONPath("subsonic-response.albumInfo.lastFmUrl", "https://www.last.fm/album")
	}
	for endpoint, element := range map[string]string{"getArtistInfo": "artistInfo", "getArtistInfo2": "artistInfo2"} {
		client.call(endpoint, "id", album.ArtistID).
			AssertJSONPath("subsonic-response."+element+".biography", "Short bio").
			AssertJSONPath("subsonic-response."+element+".lastFmUrl", "https://www.last.fm/artist")
	}
	app.Get("/rest/getAlbumInfo2?apiKey=" + client.user.SubsonicAPIKey.Value + "&id=" + album.ID).
		AssertSee("<albumInfo><notes>About the album</notes>")
}

func TestSubsonicShowsTheStoredImagesAndAnEmptyAnswerForTheUnknown(t *testing.T) {
	app := newEncyclopediaClient(t, map[string]string{"USE_MUSICBRAINZ": "false", "APP_URL": "http://localhost"})
	httpclienttest.New(app).PreventStrayRequests()
	client := subsonicClientOf(app, app.Create(factories.User))
	artist := app.Create(factories.Artist, func(artist *models.Artist) { artist.Image = new("band.webp") })
	album := app.Create(factories.Album.For(artist, "artist"), func(album *models.Album) { album.Cover = new("cover.webp") })
	unknown := app.Create(factories.Artist, named(models.UnknownArtistName))

	client.call("getAlbumInfo2", "id", album.ID).AssertJSONPathWhere("subsonic-response.albumInfo.largeImageUrl", isAbsoluteLinkTo("cover.webp"))
	client.call("getArtistInfo2", "id", artist.ID).AssertJSONPathWhere("subsonic-response.artistInfo2.smallImageUrl", isAbsoluteLinkTo("band.webp"))
	client.call("getArtistInfo2", "id", unknown.ID).AssertJSONPath("subsonic-response.artistInfo2", map[string]any{})
}

func isAbsoluteLinkTo(fileName string) func(string) bool {
	return func(link string) bool {
		return strings.HasPrefix(link, "http://") && strings.HasSuffix(link, "/"+fileName)
	}
}

func TestSubsonicLeavesALookupToTheQueueWhenMusicBrainzIsBusy(t *testing.T) {
	app := newEncyclopediaClient(t, map[string]string{"QUEUE_CONNECTION": "database"})
	pushed := queuetest.New(app)
	httpclienttest.New(app).PreventStrayRequests()
	settings := services.From(app.Context())
	settings.MusicBrainzLimit = ratelimit.Per(1, 10*time.Minute)
	if _, err := ratelimit.Attempt(app.Context(), "musicbrainz requests", settings.MusicBrainzLimit); err != nil {
		t.Fatal(err)
	}
	client := subsonicClientOf(app, app.Create(factories.User))
	album := okComputer(app)

	assertSubsonicStatus(t, client.call("getAlbumInfo2", "id", album.ID), "ok")
	assertSubsonicStatus(t, client.call("getArtistInfo2", "id", album.ArtistID), "ok")

	pushed.AssertPushed(func(job queuetest.Job[jobs.FetchAlbumInformation]) bool { return job.Job.Album.ID == album.ID })
	pushed.AssertPushed(func(job queuetest.Job[jobs.FetchArtistInformation]) bool { return job.Job.Artist.ID == album.ArtistID })
}
