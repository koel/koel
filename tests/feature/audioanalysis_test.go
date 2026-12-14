package feature_test

import (
	"maps"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/processtest"
	"go.laravel.com/queuetest"

	"app/enums"
	"app/jobs"
	"app/tests"
)

func TestAScanQueuesTheAnalysisOfASongOnKoelPlusWhenSetTo(t *testing.T) {
	enabled := map[string]string{"ANALYZE_AUDIO_ON_SCAN": "true", "AUDIO_ANALYSIS_QUEUE": "analysis", "FFMPEG_PATH": "/bin/sh"}

	for name, scenario := range map[string]struct {
		env    map[string]string
		isPlus bool
		pushes int
	}{
		"on":             {nil, true, 1},
		"off":            {map[string]string{"ANALYZE_AUDIO_ON_SCAN": "false"}, true, 0},
		"without ffmpeg": {map[string]string{"FFMPEG_PATH": "/nonexistent/ffmpeg"}, true, 0},
		"without Plus":   {nil, false, 0},
	} {
		t.Run(name, func(t *testing.T) {
			env := maps.Clone(enabled)
			maps.Copy(env, scenario.env)
			client := tests.New(t, laraveltest.Env(env), laraveltest.FakeDisk("images"))
			if scenario.isPlus {
				tests.Plus(client)
			}

			queue := queuetest.New(client, queuetest.Only(jobs.AnalyzeSongAudio{}))
			folder := tempFolder(t)
			copyFile(t, mediaFile(t, "full-vorbis-comments.flac"), filepath.Join(folder, "song.flac"))
			configureMediaPath(t, client, folder)
			admin(client)

			client.Command("koel:scan").AssertSuccessful()

			pushed := queue.Pushed[jobs.AnalyzeSongAudio]()
			if len(pushed) != scenario.pushes {
				t.Fatalf("%d analyses were queued", len(pushed))
			}

			if scenario.pushes == 1 && pushed[0].Queue != "analysis" {
				t.Fatalf("the analysis is on %s", pushed[0].Queue)
			}
		})
	}
}

func TestTheAnalysisJobReadsTheFileOfTheSong(t *testing.T) {
	requireFFmpeg(t)

	client := streamingClient(t)
	song := flacSong(t, client)

	queuetest.Attempt(t, client.Context(), jobs.AnalyzeSongAudio{Song: song}).AssertSucceeded()

	client.AssertDatabaseCount("song_analyses", 1)
}

func TestAFailedAnalysisLeavesThePreviewOfTheSong(t *testing.T) {
	client := tests.Plus(streamingClient(t, map[string]string{
		"ANALYZE_AUDIO_ON_SCAN": "true", "PREVIEWS_ON_SCAN": "true", "FFMPEG_PATH": "/bin/sh",
	}))
	processes := processtest.New(client).Respond("*", processtest.Result{ExitCode: 1})
	queue := queuetest.New(client, queuetest.Only(jobs.CreateSongPreview{}))
	folder := tempFolder(t)
	copyFile(t, mediaFile(t, "full-vorbis-comments.flac"), filepath.Join(folder, "song.flac"))
	configureMediaPath(t, client, folder)
	admin(client)

	client.Command("koel:scan").AssertSuccessful()

	if len(processes.Ran()) != 1 {
		t.Fatalf("ffmpeg ran %v", processes.Ran())
	}
	queue.AssertPushedTimes[jobs.CreateSongPreview](1)
}

func TestTheAnalysisOfACloudSongLeavesNoCopyBehind(t *testing.T) {
	requireFFmpeg(t)

	test := newRemoteStorageTest(t, "s3")
	song := test.remoteSong(t, enums.S3Storage, "song.flac", "full-vorbis-comments.flac", "audio/flac")
	broken := test.remoteSong(t, enums.S3Storage, "broken.mp3", "fake.mp3", "audio/mpeg")

	queuetest.Attempt(t, test.Context(), jobs.AnalyzeSongAudio{Song: song}).AssertSucceeded()
	queuetest.Attempt(t, test.Context(), jobs.AnalyzeSongAudio{Song: broken}).AssertFailed()

	test.AssertDatabaseCount("song_analyses", 1)
	if copies := filesUnder(t, test.storagePath); len(copies) != 0 {
		t.Fatalf("%v were left", copies)
	}
}
