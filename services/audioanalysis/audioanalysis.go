// Package audioanalysis measures how loud songs are and draws their waveforms, for Koel Plus.
package audioanalysis

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/process"

	"app/models"
	"app/services"
	"app/services/transcoding"
)

const (
	// Timeout is when ffmpeg is stopped.
	Timeout = 5 * time.Minute

	waveformPointCount = 800
	squaredSampleRate  = 100
	errorOutputLimit   = 2000
)

// ErrNotMeasurable is what comes of a silent song, whose true peak ffmpeg gives as minus infinity.
var ErrNotMeasurable = errors.New("audio analysis failed: ffmpeg measured no loudness")

var (
	integratedLoudness = regexp.MustCompile(`Integrated loudness:\s+I:\s+(-?\d+(?:\.\d+)?) LUFS`)
	truePeak           = regexp.MustCompile(`True peak:\s+Peak:\s+(-?\d+(?:\.\d+)?) dBFS`)
)

var filters = fmt.Sprintf(
	"[0:a]asplit=2[loudness][waveform];"+
		"[loudness]ebur128=peak=true:framelog=quiet[loudness_out];"+
		"[waveform]aformat=sample_fmts=flt:channel_layouts=mono,aeval=val(0)*val(0),aresample=%d[waveform_out]",
	squaredSampleRate,
)

// AnalyzeSong reads the song's file once, and keeps its loudness, true peak and waveform in place of earlier ones.
func AnalyzeSong(ctx context.Context, song models.Song, path string) error {
	ffmpeg := services.From(ctx).Streaming.FFmpegPath()
	if ffmpeg == "" {
		return transcoding.ErrFFmpegMissing
	}

	var squaredSamples, summary bytes.Buffer
	ffmpegRun := process.Timeout(Timeout).Quietly().Stdout(&squaredSamples).Stderr(&summary).EnsureSuccessful()
	_, err := ffmpegRun.Run(ctx, ffmpeg,
		"-hide_banner", "-nostdin", "-i", path, "-filter_complex", filters,
		"-map", "[loudness_out]", "-f", "null", "-",
		"-map", "[waveform_out]", "-f", "f32le", "-",
	)
	if err != nil {
		return fmt.Errorf("audio analysis failed: %w\n\n%s", err, endOf(summary.Bytes()))
	}

	loudness, hasLoudness := measurement(integratedLoudness, summary.Bytes())
	peak, hasPeak := measurement(truePeak, summary.Bytes())
	if !hasLoudness || !hasPeak {
		return ErrNotMeasurable
	}

	waveform, err := drawWaveform(&squaredSamples)
	if err != nil {
		return err
	}

	return save(ctx, song, db.Values{"loudness": loudness, "true_peak": peak, "waveform": waveform})
}

func endOf(summary []byte) string {
	return strings.ToValidUTF8(string(summary[max(0, len(summary)-errorOutputLimit):]), "")
}

func measurement(pattern *regexp.Regexp, summary []byte) (float64, bool) {
	match := pattern.FindSubmatch(summary)
	if match == nil {
		return 0, false
	}

	value, err := strconv.ParseFloat(string(match[1]), 64)

	return value, err == nil
}

// drawWaveform gives the root mean square of each slice of the squared samples, as JSON.
func drawWaveform(squaredSamples *bytes.Buffer) (string, error) {
	samples := make([]float32, squaredSamples.Len()/4)
	if err := binary.Read(squaredSamples, binary.LittleEndian, samples); err != nil {
		return "", err
	}

	points := make([]float64, 0, waveformPointCount)
	samplesPerPoint := max(1, (len(samples)+waveformPointCount-1)/waveformPointCount)
	for slice := range slices.Chunk(samples, samplesPerPoint) {
		points = append(points, rootMean(slice))
	}

	waveform, err := json.Marshal(points)

	return string(waveform), err
}

func rootMean(squaredSamples []float32) float64 {
	var sum float64
	for _, sample := range squaredSamples {
		sum += float64(sample)
	}

	mean := sum / float64(len(squaredSamples))
	if !(mean > 0) {
		return 0
	}

	return math.Round(math.Sqrt(mean)*1000) / 1000
}

func save(ctx context.Context, song models.Song, analysis db.Values) error {
	now := date.Now(ctx)
	analysis["song_id"] = song.ID
	analysis["created_at"] = now
	analysis["updated_at"] = now

	_, err := db.Table("song_analyses").Upsert(ctx, []db.Values{analysis}, []string{"song_id"},
		[]string{"loudness", "true_peak", "waveform", "updated_at"})

	return err
}
