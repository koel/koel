package unit_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/processtest"

	"app/database/factories"
	"app/models"
	"app/repositories"
	"app/services/audioanalysis"
	"app/tests"
)

const loudnessSummary = `[Parsed_ebur128_1 @ 0x600] Summary:

  Integrated loudness:
    I:         -10.2 LUFS
    Threshold: -20.4 LUFS

  True peak:
    Peak:        1.5 dBFS
`

func analysisClient(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{"FFMPEG_PATH": "/bin/sh"}))
}

func squaredSamples(t *testing.T, samples ...float32) string {
	t.Helper()

	var encoded bytes.Buffer
	if err := binary.Write(&encoded, binary.LittleEndian, samples); err != nil {
		t.Fatal(err)
	}

	return encoded.String()
}

func waveformOf(t *testing.T, client *laraveltest.Client, song models.Song) string {
	t.Helper()

	waveform, err := repositories.FindWaveform(client.Context(), song)
	if err != nil {
		t.Fatal(err)
	}

	return strings.ReplaceAll(string(waveform), " ", "")
}

func TestAnAnalysisKeepsTheLoudnessTruePeakAndWaveform(t *testing.T) {
	client := analysisClient(t)
	song := client.Create(factories.Song)
	processes := processtest.New(client).Respond("*", processtest.Result{
		Output:      squaredSamples(t, 0.0625, 0.5625, -0.0001),
		ErrorOutput: loudnessSummary,
	})

	if err := audioanalysis.AnalyzeSong(client.Context(), song, "/music/song.mp3"); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("song_analyses", db.Values{"song_id": song.ID, "loudness": -10.2, "true_peak": 1.5})
	if waveform := waveformOf(t, client, song); waveform != "[0.25,0.75,0]" {
		t.Fatalf("the waveform is %s", waveform)
	}

	if runs := processes.Ran(); len(runs) != 1 || !slices.Contains(runs[0].Args, "/music/song.mp3") {
		t.Fatalf("ffmpeg ran %v", runs)
	}
}

func TestANewAnalysisReplacesTheOldWithAtMost800Points(t *testing.T) {
	client := analysisClient(t)
	song := client.Create(factories.Song)
	samples := slices.Concat(slices.Repeat([]float32{0, 0.5}, 400), slices.Repeat([]float32{0.5625}, 801))
	processtest.New(client).
		Respond("*old.mp3*", processtest.Result{Output: squaredSamples(t, 1), ErrorOutput: loudnessSummary}).
		Respond("*new.mp3*", processtest.Result{Output: squaredSamples(t, samples...), ErrorOutput: loudnessSummary})

	for _, path := range []string{"/music/old.mp3", "/music/new.mp3"} {
		if err := audioanalysis.AnalyzeSong(client.Context(), song, path); err != nil {
			t.Fatal(err)
		}
	}

	points := strings.Split(strings.Trim(waveformOf(t, client, song), "[]"), ",")
	if len(points) != 534 || points[0] != "0.408" || points[533] != "0.75" {
		t.Fatalf("got %d points, %v", len(points), points)
	}
}

func TestASongThatCannotBeMeasuredGetsNoAnalysis(t *testing.T) {
	client := analysisClient(t)
	song := client.Create(factories.Song)
	silence := "Integrated loudness:\n    I:         -70.0 LUFS\n  True peak:\n    Peak:       -inf dBFS\n"

	processtest.New(client).Respond("*", processtest.Result{Output: squaredSamples(t, 0), ErrorOutput: silence})

	if err := audioanalysis.AnalyzeSong(client.Context(), song, "/music/silence.mp3"); !errors.Is(err, audioanalysis.ErrNotMeasurable) {
		t.Fatalf("got %v", err)
	}

	if count, err := model.Query[models.SongAnalysis]().Count(client.Context()); count != 0 || err != nil {
		t.Fatalf("%d analyses were kept, %v", count, err)
	}
}

func TestAFailedAnalysisSaysWhyWithoutTheAudio(t *testing.T) {
	client := analysisClient(t)
	song := client.Create(factories.Song)
	samples := squaredSamples(t, 0, 0.1)
	cutOff := processtest.Result{ExitCode: 1, Output: samples, ErrorOutput: "Invalid data"}
	processtest.New(client).
		Respond("*broken.mp3*", cutOff).
		Respond("*endless.mp3*", processtest.TimedOut(cutOff))

	for _, path := range []string{"/music/broken.mp3", "/music/endless.mp3"} {
		err := audioanalysis.AnalyzeSong(client.Context(), song, path)
		if err == nil || !strings.Contains(err.Error(), "Invalid data") || strings.Contains(err.Error(), samples) {
			t.Errorf("%s failed with %q", path, err)
		}
	}
}
