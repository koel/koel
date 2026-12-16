package feature_test

import (
	"encoding/json/jsontext"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/enums"
	"app/jobs"
	"app/models"
	"app/services/audiourls"
	"app/tests"
	"app/values"
)

func requireFFmpeg(t *testing.T) {
	t.Helper()

	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg isn't installed")
	}
}

func streamingClient(t *testing.T, env ...map[string]string) *laraveltest.Client {
	settings := map[string]string{"ARTIFACTS_PATH": tempFolder(t)}
	for _, extra := range env {
		for name, value := range extra {
			settings[name] = value
		}
	}

	return tests.New(t, laraveltest.Env(settings), laraveltest.FakeDisk("images"))
}

func playableSongAt(client *laraveltest.Client, path, mimeType string, length float64) models.Song {
	return client.Create(factories.Song, func(song *models.Song) {
		song.Path = path
		song.MimeType = &mimeType
		song.Length = length
		song.Mtime = 0
	})
}

func audioFileOf(t *testing.T, size int) string {
	t.Helper()

	path := filepath.Join(tempFolder(t), "song.mp3")
	contents := make([]byte, size)
	for i := range contents {
		contents[i] = byte(i % 251)
	}

	if err := os.WriteFile(path, contents, 0o644); err != nil {
		t.Fatal(err)
	}

	return path
}

func flacSong(t *testing.T, client *laraveltest.Client) models.Song {
	path := filepath.Join(tempFolder(t), "song.flac")
	copyFile(t, mediaFile(t, "full-vorbis-comments.flac"), path)

	return playableSongAt(client, path, "audio/flac", 10)
}

func assertBody(t *testing.T, response *webtest.Response, want string) {
	t.Helper()

	if response.Body != want {
		t.Fatalf("got the body %q instead of %q", response.Body, want)
	}
}

func signedPathOf(t *testing.T, response *webtest.Response) string {
	t.Helper()

	body := response.AssertOK().JSON[map[string]string]()

	link, err := url.Parse(body["url"])
	if err != nil {
		t.Fatal(err)
	}

	return link.RequestURI()
}

func playURL(t *testing.T, client *laraveltest.Client, user models.User, song models.Song, query string) string {
	return signedPathOf(t, client.ActingAs(&user).GetJSON("/api/songs/"+song.ID+"/play-url"+query))
}

func TestASignedPlayURLPlaysTheRangeAsked(t *testing.T) {
	client := streamingClient(t)
	user := client.Create(factories.User)
	song := playableSongAt(client, audioFileOf(t, 1000), "audio/mpeg", 120)

	link := playURL(t, client, user, song, "")

	client.WithHeader("Range", "bytes=500-599").Get(link).
		AssertStatus(http.StatusPartialContent).
		AssertHeader("Content-Range", "bytes 500-599/1000").
		AssertHeader("Content-Type", "audio/mpeg").
		AssertHeader("Content-Disposition", `inline; filename="song.mp3"`)
	client.Get(link+"&time=12").AssertOK().AssertHeader("Content-Length", "1000")
}

func TestAPlayURLLastsTheSongAndHalfAnHour(t *testing.T) {
	client := streamingClient(t)
	user := client.Create(factories.User)
	song := playableSongAt(client, audioFileOf(t, 10), "audio/mpeg", 60)
	link := playURL(t, client, user, song, "")

	client.Travel(30 * time.Minute)
	client.Get(link).AssertOK()

	client.Travel(2 * time.Minute)
	client.Get(link).AssertUnauthorized()
}

func TestARequestedTranscodeIsMadeOnceAtTheUsersQuality(t *testing.T) {
	requireFFmpeg(t)

	client := streamingClient(t)
	user := client.Create(factories.User, func(user *models.User) {
		user.StoredPreferences = &values.Lenient[map[string]jsontext.Value]{V: map[string]jsontext.Value{
			"transcode_quality": jsontext.Value(`"192"`),
		}}
	})
	song := flacSong(t, client)

	link := playURL(t, client, user, song, "?transcode=1")
	if !strings.HasPrefix(link, "/play/"+song.ID+"/1?") {
		t.Fatalf("the link should name the transcode: %s", link)
	}

	client.Get(link).AssertOK().AssertHeader("Content-Type", "audio/m4a")
	client.Get(link).AssertOK()

	client.AssertDatabaseCount("transcodes", 1)
	client.AssertDatabaseHas("transcodes", db.Values{"song_id": song.ID, "bit_rate": 192, "is_preview": false})
}

func TestFLACIsTranscodedUnlessThePlayerPlaysIt(t *testing.T) {
	requireFFmpeg(t)

	client := streamingClient(t)
	user := client.Create(factories.User)
	song := flacSong(t, client)

	client.Get(playURL(t, client, user, song, "?lossless[]=flac")).AssertOK().AssertHeader("Content-Type", "audio/flac")
	client.Get(playURL(t, client, user, song, "")).AssertOK().AssertHeader("Content-Type", "audio/m4a")
	client.AssertDatabaseHas("transcodes", db.Values{"song_id": song.ID, "bit_rate": 128})
}

func TestASignedDownloadURLDownloadsTheFile(t *testing.T) {
	client := streamingClient(t)
	user := client.Create(factories.User)
	song := playableSongAt(client, audioFileOf(t, 10), "audio/mpeg", 60)

	link := signedPathOf(t, client.ActingAs(&user).GetJSON("/api/songs/"+song.ID+"/download-url"))

	client.Get(link).AssertOK().AssertHeader("Content-Disposition", `attachment; filename="song.mp3"`)
}

func TestOnlyOneSongDownloadsAtATime(t *testing.T) {
	client := streamingClient(t)
	songs := client.CreateMany(2, factories.Song)

	tests.LogIn(client).GetJSON("/download/songs?songs[]=" + songs[0].ID + "&songs[]=" + songs[1].ID).
		AssertStatus(http.StatusBadRequest).
		AssertJSONStructure(map[string]any{"errors": []any{"songs"}})
}

func TestAnUnknownLosslessFormatIsLeftOutOfThePlayURL(t *testing.T) {
	client := streamingClient(t)
	user := client.Create(factories.User)
	song := client.Create(factories.Song)

	if link := playURL(t, client, user, song, "?lossless[]=bogus"); strings.Contains(link, "lossless") {
		t.Fatalf("the link names an unknown format: %s", link)
	}
}

func TestEveryAudioRouteChecksWhatTheUserMayDoWithTheSong(t *testing.T) {
	client := tests.Plus(streamingClient(t))
	song := client.Create(factories.Song.State(factories.OwnedBy(client.Create(factories.User))), func(song *models.Song) {
		song.Path = audioFileOf(t, 10)
		song.MimeType = new("audio/mpeg")
	})
	stranger := client.Create(factories.User)
	member := client.Create(factories.User)
	session := client.Create(factories.ListeningSession)
	client.Create(factories.ListeningSessionSong.For(&session, "listening_session"), func(queued *models.ListeningSessionSong) {
		queued.SongID = song.ID
	})

	if err := model.AttachTo(client.Context(), &session, "members", member.ID); err != nil {
		t.Fatal(err)
	}

	signed := func(user models.User, path string, parameters url.Values) string {
		parameters.Set("user", *user.PublicID)
		link, err := audiourls.SignRelative(client.Context(), path, parameters, 0)
		if err != nil {
			t.Fatal(err)
		}

		return link
	}

	for _, scenario := range []struct {
		user     models.User
		play     int
		download int
	}{
		{stranger, http.StatusForbidden, http.StatusForbidden},
		{member, http.StatusOK, http.StatusForbidden},
	} {
		acting := client.ActingAs(&scenario.user)
		acting.GetJSON("/api/songs/" + song.ID + "/play-url").AssertStatus(scenario.play)
		acting.GetJSON("/api/songs/" + song.ID + "/download-url").AssertStatus(scenario.download)
		client.Get(signed(scenario.user, "/play/"+song.ID, url.Values{})).AssertStatus(scenario.play)
		client.Get(signed(scenario.user, "/download/songs", url.Values{"songs[0]": {song.ID}})).AssertStatus(scenario.download)
	}
}

func TestPreviewsAreQueuedForReachableSongsWithoutOne(t *testing.T) {
	client := streamingClient(t)
	queue := queuetest.New(client, queuetest.Only(jobs.CreateSongPreview{}))
	client.CreateMany(2, factories.Song)
	transcoded := client.Create(factories.Song)
	client.Create(factories.Transcode.For(&transcoded, "song"))
	previewed := client.Create(factories.Song)
	client.Create(factories.Transcode.For(&previewed, "song"), func(transcode *models.Transcode) { transcode.IsPreview = true })
	podcast := client.Create(factories.Podcast)
	client.Create(factories.Song, func(song *models.Song) { song.PodcastID = &podcast.ID })
	client.Create(factories.Song, func(song *models.Song) { song.Storage = new(enums.S3Storage) })

	client.Command("koel:create-song-previews").AssertSuccessful()

	queue.AssertPushedTimes[jobs.CreateSongPreview](3)
}

func TestQueuedTranscodesAndPreviewsAreMade(t *testing.T) {
	requireFFmpeg(t)

	client := streamingClient(t)
	song := playableSongAt(client, mediaFile(t, "full-vorbis-comments.flac"), "audio/flac", 10)

	client.Attempt(jobs.TranscodeSong{Song: song, BitRate: 96}).AssertSucceeded()
	client.Attempt(jobs.CreateSongPreview{Song: song}).AssertSucceeded()

	client.AssertDatabaseCount("transcodes", 2).
		AssertDatabaseHas("transcodes", db.Values{"song_id": song.ID, "bit_rate": 96, "is_preview": false}).
		AssertDatabaseHas("transcodes", db.Values{"song_id": song.ID, "is_preview": true})
}

func TestDownloadsAreMissingWhenTurnedOff(t *testing.T) {
	client := streamingClient(t, map[string]string{"ALLOW_DOWNLOAD": "false"})
	song := client.Create(factories.Song)

	tests.LogIn(client).GetJSON("/api/songs/" + song.ID + "/download-url").AssertNotFound()
}

func TestAScanQueuesTheTranscodeAndPreviewOfASongThatNeedsThem(t *testing.T) {
	requireFFmpeg(t)

	client := streamingClient(t, map[string]string{"TRANSCODE_ON_SCAN": "true", "PREVIEWS_ON_SCAN": "true"})
	queue := queuetest.New(client, queuetest.Only(jobs.TranscodeSong{}, jobs.CreateSongPreview{}))
	folder := tempFolder(t)
	copyFile(t, mediaFile(t, "full-vorbis-comments.flac"), filepath.Join(folder, "lossless.flac"))
	copyFile(t, mediaFile(t, "lorem.mp3"), filepath.Join(folder, "lossy.mp3"))
	configureMediaPath(t, client, folder)
	admin(client)

	client.Command("koel:scan").AssertSuccessful()

	queue.AssertPushedTimes[jobs.TranscodeSong](1)
	queue.AssertPushed(func(job queuetest.Job[jobs.TranscodeSong]) bool { return job.Job.BitRate == 128 })
	queue.AssertPushedTimes[jobs.CreateSongPreview](2)
}
