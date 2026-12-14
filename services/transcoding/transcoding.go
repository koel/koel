// Package transcoding converts songs to AAC at a bit rate, once, and keeps the result for every later play.
package transcoding

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"
	"go.laravel.com/process"
	"go.laravel.com/str"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/songstorage"
	"app/support"
	"app/values"
)

const (
	sampleRatesUpTo48kHz = "7350|8000|11025|12000|16000|22050|24000|32000|44100|48000"
	lockTime             = 10 * time.Minute
	lockWaitTime         = time.Minute
	PreviewBitRate       = 64
)

var ErrFFmpegMissing = errors.New("ffmpeg not found or not executable")

type FailedError struct {
	Output string
}

func (err *FailedError) Error() string {
	return "Transcoding failed: " + err.Output
}

// IsNeeded reports whether browsers need the song transcoded to play it.
func IsNeeded(ctx context.Context, song models.Song) bool {
	streaming := services.From(ctx).Streaming

	if song.IsEpisode() || song.MimeType == nil || streaming.FFmpegPath() == "" {
		return false
	}

	return streaming.MimeTypeNeedsTranscoding(*song.MimeType)
}

// Location is where the song's transcode at the bit rate is, made first if needed. One caller makes it while others
// for the same song wait. A copy of the song already on this machine, at localSource, is used instead of fetching one.
func Location(ctx context.Context, song models.Song, bitRate int, localSource string) (values.StreamSource, error) {
	lockName := support.CacheKey("transcode", song.ID, strconv.Itoa(bitRate))

	return findOrCreateWithLock(ctx, lockName, song, bitRate, nil, localSource)
}

// PreviewLocation is where the song's preview is, made first if needed.
func PreviewLocation(ctx context.Context, song models.Song, localSource string) (values.StreamSource, error) {
	preview := values.PreviewSectionOf(song.Length)

	return findOrCreateWithLock(ctx, support.CacheKey("preview", song.ID), song, PreviewBitRate, &preview, localSource)
}

func findOrCreateWithLock(
	ctx context.Context,
	lockName string,
	song models.Song,
	bitRate int,
	preview *values.PreviewSection,
	localSource string,
) (values.StreamSource, error) {
	var source values.StreamSource

	err := cache.Lock(lockName, lockTime).BlockRun(ctx, lockWaitTime, func(ctx context.Context) error {
		var err error
		source, err = findOrCreate(ctx, song, bitRate, preview, localSource)

		return err
	})

	return source, err
}

func findOrCreate(
	ctx context.Context,
	song models.Song,
	bitRate int,
	preview *values.PreviewSection,
	localSource string,
) (values.StreamSource, error) {
	existing, err := repositories.FindTranscode(ctx, song.ID, bitRate, preview != nil)
	if err != nil {
		return values.StreamSource{}, err
	}

	storage := songstorage.For(ctx, song.StorageType())
	if existing != nil {
		if IsKeptInCloud(song.StorageType(), existing.Location) {
			return storage.PlayableSource(ctx, existing.Location)
		}

		if isValid(*existing, song) {
			return values.TranscodeSource(existing.Location), nil
		}

		_ = os.Remove(existing.Location)
	}

	if localSource == "" {
		var cleanUp func()
		if localSource, cleanUp, err = storage.LocalFile(ctx, song.StorageType().PathOf(song.Path)); err != nil {
			return values.StreamSource{}, err
		}
		defer cleanUp()
	}

	name := fmt.Sprintf("transcodes/%d/%s.m4a", bitRate, str.ULID())
	if cloud, isCloud := storage.(songstorage.Cloud); isCloud {
		return createInCloud(ctx, cloud, name, song, bitRate, preview, localSource)
	}

	destination := services.From(ctx).Koel.ArtifactPath(name)
	if err := Transcode(ctx, localSource, destination, bitRate, preview); err != nil {
		_ = os.Remove(destination)

		return values.StreamSource{}, err
	}

	return values.TranscodeSource(destination), save(ctx, song, destination, destination, bitRate, preview != nil)
}

// IsKeptInCloud reports whether the transcode is next to its cloud song. Koel's Rust port keeps the transcodes of
// Dropbox songs on the server, in records this one may find.
func IsKeptInCloud(storage enums.SongStorageType, location string) bool {
	return storage.IsCloud() && !filepath.IsAbs(location)
}

func createInCloud(
	ctx context.Context,
	cloud songstorage.Cloud,
	name string,
	song models.Song,
	bitRate int,
	preview *values.PreviewSection,
	localSource string,
) (values.StreamSource, error) {
	temporary := services.From(ctx).Koel.ArtifactPath("tmp/" + str.ULID() + ".m4a")
	defer os.Remove(temporary)

	if err := Transcode(ctx, localSource, temporary, bitRate, preview); err != nil {
		return values.StreamSource{}, err
	}

	if err := cloud.StoreTranscode(ctx, temporary, name); err != nil {
		return values.StreamSource{}, err
	}

	if err := save(ctx, song, temporary, name, bitRate, preview != nil); err != nil {
		return values.StreamSource{}, errors.Join(err, cloud.Delete(context.WithoutCancel(ctx), name, false))
	}

	return cloud.PlayableSource(ctx, name)
}

// isValid reports whether the transcode's file is still there, whole, and no older than the song's file.
func isValid(transcode models.Transcode, song models.Song) bool {
	info, err := os.Stat(transcode.Location)
	if err != nil {
		return false
	}

	isWhole := transcode.FileSize != nil && *transcode.FileSize == info.Size()
	isOlderThanSource := transcode.UpdatedAt != nil && transcode.UpdatedAt.Unix() < song.Mtime

	return isWhole && !isOlderThanSource
}

func save(ctx context.Context, song models.Song, path, location string, bitRate int, isPreview bool) error {
	hash, size, err := digest(path)
	if err != nil {
		return err
	}

	transcode := models.Transcode{
		SongID:    song.ID,
		BitRate:   int64(bitRate),
		Location:  location,
		Hash:      hash,
		FileSize:  &size,
		IsPreview: isPreview,
	}

	_, err = model.Upsert(ctx, []models.Transcode{transcode}, []string{"song_id", "bit_rate", "is_preview"},
		"location", "hash", "file_size")

	return err
}

func digest(path string) (string, int64, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer file.Close()

	hasher := md5.New()
	size, err := io.Copy(hasher, file)
	if err != nil {
		return "", 0, err
	}

	return hex.EncodeToString(hasher.Sum(nil)), size, nil
}

// Transcode converts the source to AAC at the bit rate, only the preview's section of it when there is one.
func Transcode(ctx context.Context, source, destination string, bitRate int, preview *values.PreviewSection) error {
	streaming := services.From(ctx).Streaming

	ffmpeg := streaming.FFmpegPath()
	if ffmpeg == "" {
		return ErrFFmpegMissing
	}

	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}

	encoder, err := aacEncoderArguments(ctx, ffmpeg, bitRate, streaming.AACFast)
	if err != nil {
		return err
	}

	arguments := []string{"-nostdin"}
	if preview != nil {
		arguments = append(arguments, "-ss", formatSeconds(preview.Start), "-t", formatSeconds(preview.Duration))
	}

	arguments = append(arguments, "-i", source, "-vn", "-af", "aformat=sample_rates="+sampleRatesUpTo48kHz)
	arguments = append(arguments, encoder...)
	arguments = append(arguments, "-threads", "0", "-movflags", "+faststart", "-y", destination)

	result, err := process.Timeout(streaming.TranscodeTimeout).Run(ctx, ffmpeg, arguments...)
	if err != nil {
		return err
	}

	if !result.Successful() {
		return &FailedError{Output: result.ErrorOutput}
	}

	return nil
}

func formatSeconds(seconds float64) string {
	return strconv.FormatFloat(seconds, 'f', -1, 64)
}

// aacEncoderArguments picks Fraunhofer's encoder when ffmpeg has it.
func aacEncoderArguments(ctx context.Context, ffmpeg string, bitRate int, aacFast bool) ([]string, error) {
	rate := strconv.Itoa(bitRate) + "k"

	hasFDK, err := hasFDKAACEncoder(ctx, ffmpeg)
	if err != nil {
		return nil, err
	}

	if hasFDK {
		return []string{"-c:a", "libfdk_aac", "-b:a", rate}, nil
	}

	arguments := []string{"-c:a", "aac", "-b:a", rate}
	if aacFast {
		arguments = append(arguments, "-aac_coder", "fast")
	}

	return arguments, nil
}

// hasFDKAACEncoder is remembered until ffmpeg changes.
func hasFDKAACEncoder(ctx context.Context, ffmpeg string) (bool, error) {
	var modified int64
	if info, err := os.Stat(ffmpeg); err == nil {
		modified = info.ModTime().Unix()
	}

	key := support.CacheKey("ffmpeg has libfdk_aac", ffmpeg, strconv.FormatInt(modified, 10))

	return cache.Remember(ctx, key, support.Forever, func(ctx context.Context) (bool, error) {
		result, err := process.Run(ctx, ffmpeg, "-hide_banner", "-encoders")
		if err != nil {
			return false, err
		}

		return strings.Contains(result.Output, " libfdk_aac "), nil
	})
}
