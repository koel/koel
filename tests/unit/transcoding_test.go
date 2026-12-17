package unit_test

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/process"
	"go.laravel.com/processtest"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/services/license"
	"app/services/streamsources"
	"app/services/transcoding"
	"app/tests"
	"app/values"
)

const flacFixture = "../feature/testdata/songs/full-vorbis-comments.flac"

func requireFFmpeg(t *testing.T) {
	t.Helper()

	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg isn't installed")
	}
}

func transcodingClient(t *testing.T, env map[string]string) (*laraveltest.Client, string) {
	artifacts := t.TempDir()
	settings := map[string]string{"ARTIFACTS_PATH": artifacts}
	for name, value := range env {
		settings[name] = value
	}

	return tests.New(t, laraveltest.Env(settings)), artifacts
}

func localFLACSong(t *testing.T, client *laraveltest.Client) models.Song {
	t.Helper()

	contents, err := os.ReadFile(flacFixture)
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "song.flac")
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		t.Fatal(err)
	}

	return client.Create(factories.Song, func(song *models.Song) {
		song.Path = path
		song.MimeType = new("audio/flac")
		song.Length = 10
		song.Mtime = 0
	})
}

func recordTranscode(t *testing.T, client *laraveltest.Client, song models.Song, contents string, isPreview bool) models.Transcode {
	t.Helper()

	location := filepath.Join(t.TempDir(), "transcode.m4a")
	if err := os.WriteFile(location, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}

	return client.Create(factories.Transcode.For(song, "song"), func(transcode *models.Transcode) {
		transcode.Location = location
		transcode.BitRate = 128
		transcode.IsPreview = isPreview
		transcode.FileSize = new(int64(len(contents)))
	})
}

func TestATranscodeIsMadeAndRecorded(t *testing.T) {
	requireFFmpeg(t)

	client, artifacts := transcodingClient(t, nil)
	song := localFLACSong(t, client)

	source, err := transcoding.Location(client.Context(), song, 128, "")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(source.Path, filepath.Join(artifacts, "transcodes", "128")) || filepath.Ext(source.Path) != ".m4a" {
		t.Fatalf("the transcode is at %s", source.Path)
	}

	contents, err := os.ReadFile(source.Path)
	if err != nil {
		t.Fatal(err)
	}

	sum := md5.Sum(contents)
	client.AssertDatabaseHas("transcodes", db.Values{
		"song_id":    song.ID,
		"location":   source.Path,
		"hash":       hex.EncodeToString(sum[:]),
		"file_size":  len(contents),
		"is_preview": false,
	})
}

func TestAValidRecordedTranscodeIsReused(t *testing.T) {
	client, _ := transcodingClient(t, nil)
	song := localFLACSong(t, client)
	transcode := recordTranscode(t, client, song, "transcoded", false)

	source, err := transcoding.Location(client.Context(), song, 128, "")
	if err != nil {
		t.Fatal(err)
	}

	if source.Path != transcode.Location {
		t.Fatalf("the recorded transcode should be reused, got %s", source.Path)
	}
}

func TestAStaleTranscodeIsMadeAgain(t *testing.T) {
	requireFFmpeg(t)

	for name, makeStale := range map[string]func(*models.Song, models.Transcode){
		"gone": func(_ *models.Song, transcode models.Transcode) {
			_ = os.Remove(transcode.Location)
		},
		"resized": func(_ *models.Song, transcode models.Transcode) {
			_ = os.WriteFile(transcode.Location, []byte("cut"), 0o644)
		},
		"older than the song": func(song *models.Song, _ models.Transcode) {
			song.Mtime = time.Now().Add(time.Hour).Unix()
		},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := transcodingClient(t, nil)
			song := localFLACSong(t, client)
			transcode := recordTranscode(t, client, song, "transcoded", false)
			makeStale(&song, transcode)

			source, err := transcoding.Location(client.Context(), song, 128, "")
			if err != nil {
				t.Fatal(err)
			}

			if source.Path == transcode.Location {
				t.Fatal("the stale transcode should be made again")
			}

			client.AssertDatabaseHas("transcodes", db.Values{"id": transcode.ID, "location": source.Path})
		})
	}
}

func TestAPreviewIsNeverServedAsAFullTranscode(t *testing.T) {
	requireFFmpeg(t)

	client, _ := transcodingClient(t, nil)
	song := localFLACSong(t, client)
	preview := recordTranscode(t, client, song, "preview", true)

	source, err := transcoding.Location(client.Context(), song, 128, "")
	if err != nil {
		t.Fatal(err)
	}

	if source.Path == preview.Location {
		t.Fatal("the preview should not be served as the full transcode")
	}

	client.AssertDatabaseHas("transcodes", db.Values{"id": preview.ID, "location": preview.Location})
	client.AssertDatabaseCount("transcodes", 2)
}

func transcodeRuns(processes *processtest.Fake) []*process.Command {
	return slices.DeleteFunc(processes.Ran(), func(command *process.Command) bool {
		return slices.Contains(command.Args, "-encoders")
	})
}

func transcodeArguments(source string, encoder []string, destination string) []string {
	arguments := []string{"-nostdin", "-i", source, "-vn", "-af", "aformat=sample_rates=7350|8000|11025|12000|16000|22050|24000|32000|44100|48000"}
	arguments = append(arguments, encoder...)

	return append(arguments, "-threads", "0", "-movflags", "+faststart", "-y", destination)
}

func TestFFmpegTranscodesToAACWithTheFastCoderWithinTheTimeout(t *testing.T) {
	requireFFmpeg(t)

	client, artifacts := transcodingClient(t, map[string]string{"TRANSCODE_TIMEOUT": "600"})
	processes := processtest.New(client)
	destination := filepath.Join(artifacts, "output.m4a")

	if err := transcoding.Transcode(client.Context(), "/path/to/song.flac", destination, 128, nil); err != nil {
		t.Fatal(err)
	}

	runs := transcodeRuns(processes)
	want := transcodeArguments("/path/to/song.flac", []string{"-c:a", "aac", "-b:a", "128k", "-aac_coder", "fast"}, destination)
	if len(runs) != 1 || !slices.Equal(runs[0].Args, want) || runs[0].Timeout != 10*time.Minute {
		t.Fatalf("ffmpeg ran %v", runs)
	}
}

func TestFFmpegSkipsTheFastCoderWhenItIsOff(t *testing.T) {
	requireFFmpeg(t)

	client, artifacts := transcodingClient(t, map[string]string{"TRANSCODE_AAC_FAST": "false"})
	processes := processtest.New(client)
	destination := filepath.Join(artifacts, "output.m4a")

	if err := transcoding.Transcode(client.Context(), "/path/to/song.aiff", destination, 320, nil); err != nil {
		t.Fatal(err)
	}

	want := transcodeArguments("/path/to/song.aiff", []string{"-c:a", "aac", "-b:a", "320k"}, destination)
	if runs := transcodeRuns(processes); !slices.Equal(runs[0].Args, want) {
		t.Fatalf("ffmpeg ran %v", runs[0].Args)
	}
}

func TestFFmpegUsesFDKAACWhenItHasItAskingOnce(t *testing.T) {
	requireFFmpeg(t)

	client, artifacts := transcodingClient(t, nil)
	processes := processtest.New(client).
		Respond("* -hide_banner -encoders", processtest.Result{Output: " A....D libfdk_aac           Fraunhofer FDK AAC (codec aac)\n"})

	for _, name := range []string{"one", "two"} {
		destination := filepath.Join(artifacts, name+".m4a")
		if err := transcoding.Transcode(client.Context(), "/path/to/"+name+".flac", destination, 256, nil); err != nil {
			t.Fatal(err)
		}
	}

	runs := transcodeRuns(processes)
	want := transcodeArguments("/path/to/one.flac", []string{"-c:a", "libfdk_aac", "-b:a", "256k"}, filepath.Join(artifacts, "one.m4a"))
	if !slices.Equal(runs[0].Args, want) {
		t.Fatalf("ffmpeg ran %v", runs[0].Args)
	}

	if asked := len(processes.Ran()) - len(runs); asked != 1 {
		t.Fatalf("ffmpeg was asked for its encoders %d times", asked)
	}
}

func TestAPreviewTranscodesOnlyItsSection(t *testing.T) {
	requireFFmpeg(t)

	client, artifacts := transcodingClient(t, nil)
	processes := processtest.New(client)
	preview := values.PreviewSectionOf(300)

	if err := transcoding.Transcode(client.Context(), "/path/to/song.flac", filepath.Join(artifacts, "preview.m4a"), 64, &preview); err != nil {
		t.Fatal(err)
	}

	want := []string{"-nostdin", "-ss", "100", "-t", "30", "-i", "/path/to/song.flac"}
	if runs := transcodeRuns(processes); !slices.Equal(runs[0].Args[:7], want) {
		t.Fatalf("ffmpeg ran %v", runs[0].Args)
	}
}

func TestAFailedTranscodeIsAnError(t *testing.T) {
	requireFFmpeg(t)

	client, artifacts := transcodingClient(t, nil)
	processtest.New(client).Respond("* -i *", processtest.Result{ExitCode: 1, ErrorOutput: "something went wrong"})

	err := transcoding.Transcode(client.Context(), "/path/to/song.flac", filepath.Join(artifacts, "output.m4a"), 128, nil)

	failed, ok := errors.AsType[*transcoding.FailedError](err)
	if !ok || failed.Output != "something went wrong" {
		t.Fatalf("got %v", err)
	}
}

func TestCloudSongsNeedKoelPlusToStream(t *testing.T) {
	client := tests.New(t)

	for _, storage := range []enums.SongStorageType{enums.S3Storage, enums.DropboxStorage, enums.SFTPStorage, enums.WebDAVStorage} {
		song := client.Create(factories.Song, func(song *models.Song) { song.Storage = &storage })

		if _, err := streamsources.Of(client.Context(), song, streamsources.Request{}); !errors.Is(err, license.ErrPlusRequired) {
			t.Errorf("a %s song should need Koel Plus, got %v", storage.DriverName(), err)
		}
	}
}
