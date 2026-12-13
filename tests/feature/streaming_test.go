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
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/jobs"
	"app/models"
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
		AssertHeader("Content-Type", "audio/mpeg")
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

	client.Get(link).AssertOK().AssertHeader("Content-Type", "audio/mp4")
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
	client.Get(playURL(t, client, user, song, "")).AssertOK().AssertHeader("Content-Type", "audio/mp4")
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
