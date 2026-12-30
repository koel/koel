package library

import (
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/zeebo/xxh3"
	"go.senan.xyz/taglib"

	"app/enums"
	"app/models"
	"app/support"
)

var ErrEmptyMediaFile = errors.New("the file has no playable audio")

var (
	vinylTrackLabel = regexp.MustCompile(`(?i)^([a-z]{1,2}\d{0,3})(/\d+)?$`)
	lrcLine         = regexp.MustCompile(`^(\[\d{2}:\d{2}\.\d{2}\])(.*)$`)
)

// mimeTypes are the MIME types getID3 reports, which is what PHP Koel stores.
var mimeTypes = map[taglib.FileFormat]string{
	taglib.FormatFLAC:      "audio/flac",
	taglib.FormatMP4:       "audio/mp4",
	taglib.FormatAIFF:      "audio/x-aiff",
	taglib.FormatAPE:       "audio/x-monkeys-audio",
	taglib.FormatDSF:       "audio/dsd",
	taglib.FormatDSDIFF:    "audio/dsd",
	taglib.FormatMPC:       "audio/x-musepack",
	taglib.FormatOggOpus:   "audio/ogg; codecs=opus",
	taglib.FormatOggVorbis: "application/ogg",
	taglib.FormatOggSpeex:  "audio/speex",
	taglib.FormatWAV:       "audio/wav",
	taglib.FormatWavPack:   "application/octet-stream",
}

// ScanInformation is what a media file's tags and properties say about the song.
type ScanInformation struct {
	Title           string
	TitleSort       *string
	AlbumName       string
	ArtistName      string
	AlbumArtistName string
	MBID            *string
	AlbumMBID       *string
	ArtistMBID      *string
	AlbumArtistMBID *string
	Track           int64
	TrackLabel      *string
	Disc            int64
	Year            *int64
	Genre           string
	Lyrics          string
	Length          float64
	Cover           []byte
	Path            string
	Storage         enums.SongStorageType
	Hash            *string
	Mtime           int64
	MimeType        string
	FileSize        int64
}

// ReadFile reads a media file's tags and properties with TagLib. It doesn't hash the file.
func ReadFile(path string) (ScanInformation, error) {
	return readTaggedFile(path, filepath.Base(path))
}

// ReadUploadedFile titles an untagged file by the name its uploader gave it, and hashes it.
func ReadUploadedFile(path, name string) (ScanInformation, error) {
	info, err := readTaggedFile(path, name)
	if err != nil {
		return ScanInformation{}, err
	}

	hash, err := hashFile(path)
	if err != nil {
		return ScanInformation{}, err
	}
	info.Hash = &hash

	return info, nil
}

func readTaggedFile(path, name string) (ScanInformation, error) {
	file, err := taglib.OpenReadOnly(path)
	if err != nil {
		return ScanInformation{}, fmt.Errorf("unreadable media file: %w", err)
	}
	defer file.Close()

	properties := file.Properties()
	if properties.Length <= 0 {
		return ScanInformation{}, ErrEmptyMediaFile
	}

	stat, err := os.Stat(path)
	if err != nil {
		return ScanInformation{}, err
	}

	tags := fileTags(file.Tags())
	trackTag := tags.text("TRACKNUMBER")
	track, trackLabel := readTrack(trackTag)

	info := ScanInformation{
		Title:           decodedTag(tags.textOr("TITLE", strings.TrimSuffix(name, filepath.Ext(name)))),
		AlbumName:       decodedTag(tags.textOr("ALBUM", models.UnknownAlbumName)),
		ArtistName:      decodedTag(tags.textOr("ARTIST", models.UnknownArtistName)),
		AlbumArtistName: html.UnescapeString(albumArtistName(tags)),
		MBID:            tags.optional("MUSICBRAINZ_TRACKID"),
		AlbumMBID:       tags.optional("MUSICBRAINZ_ALBUMID"),
		ArtistMBID:      tags.optional("MUSICBRAINZ_ARTISTID"),
		AlbumArtistMBID: tags.optional("MUSICBRAINZ_ALBUMARTISTID"),
		Track:           track,
		TrackLabel:      trackLabel,
		Disc:            1,
		Genre:           support.FixTag(tags.text("GENRE")),
		Length:          properties.Length.Seconds(),
		Path:            path,
		Mtime:           stat.ModTime().Unix(),
		MimeType:        mimeTypeOf(file.Format()),
		FileSize:        stat.Size(),
	}

	if sortTitle := support.CleanSortTitle(decodedTag(tags.text("TITLESORT"))); sortTitle != "" {
		info.TitleSort = &sortTitle
	}

	if disc := tags.text("DISCNUMBER"); disc != "" {
		info.Disc = leadingInteger(disc)
	}

	if year := leadingInteger(tags.textOr("DATE", tags.text("YEAR"))); year != 0 {
		info.Year = &year
	}

	if len(properties.Images) > 0 {
		if cover, err := file.Image(0); err == nil && len(cover) > 0 {
			info.Cover = cover
		}
	}

	info.Lyrics = readLyrics(file, tags, path)

	return info, nil
}

// IsAudio reports whether the contents are audio Koel can read.
func IsAudio(content io.ReadSeeker) (bool, error) {
	file, err := taglib.OpenStream(content)
	if errors.Is(err, taglib.ErrInvalidFile) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return true, file.Close()
}

type fileTags map[string][]string

func (tags fileTags) text(keys ...string) string {
	for _, key := range keys {
		for _, value := range tags[key] {
			if value = strings.TrimSpace(value); value != "" {
				return value
			}
		}
	}

	return ""
}

func (tags fileTags) textOr(key, fallback string) string {
	if value := tags.text(key); value != "" {
		return value
	}

	return fallback
}

func (tags fileTags) optional(key string) *string {
	if value := tags.text(key); value != "" {
		return &value
	}

	return nil
}

func decodedTag(value string) string {
	return html.UnescapeString(support.FixTag(value))
}

// albumArtistName is the tagged album artist, or Various Artists for a compilation without one.
func albumArtistName(tags fileTags) string {
	if name := tags.text("ALBUMARTIST", "ALBUM ARTIST"); name != "" {
		return support.FixTag(name)
	}

	if isTruthy(tags.text("COMPILATION", "TCMP")) {
		return models.VariousArtistName
	}

	return ""
}

func readLyrics(file *taglib.File, tags fileTags, path string) string {
	if file.Format() == taglib.FormatMPEG {
		if synced := syncedLyricsOf(file.RawTags()); synced != "" {
			return synced
		}
	}

	if lyrics := decodedTag(tags.text("UNSYNCEDLYRICS", "LYRICS")); lyrics != "" {
		return lyrics
	}

	return readLRCBeside(path)
}

// syncedLyricsOf reads TagLib's LRC rendering of the SYLT frames, which already leaves out frame-timed lines.
func syncedLyricsOf(frames map[string][]string) string {
	for key, values := range frames {
		if !strings.HasPrefix(key, "SYLT") {
			continue
		}

		for _, value := range values {
			var lines []string
			for line := range strings.SplitSeq(value, "\n") {
				match := lrcLine.FindStringSubmatch(line)
				if match == nil {
					continue
				}

				if text := strings.TrimSpace(decodedTag(match[2])); text != "" {
					lines = append(lines, match[1]+text)
				}
			}

			if len(lines) > 0 {
				return strings.Join(lines, "\n")
			}
		}
	}

	return ""
}

func readLRCBeside(path string) string {
	stem := strings.TrimSuffix(path, filepath.Ext(path))
	for _, extension := range []string{".lrc", ".LRC"} {
		if lyrics, err := os.ReadFile(stem + extension); err == nil {
			return strings.TrimSpace(support.DecodeText(lyrics))
		}
	}

	return ""
}

// readTrack reads "5/12" as track 5, and a vinyl label like "B2" as track 2 labeled B2.
func readTrack(tag string) (int64, *string) {
	match := vinylTrackLabel.FindStringSubmatch(tag)
	if match == nil {
		return leadingInteger(tag), nil
	}

	label := match[1]
	digits := strings.Map(func(character rune) rune {
		if character >= '0' && character <= '9' {
			return character
		}

		return -1
	}, label)
	track, _ := strconv.ParseInt(digits, 10, 64)

	return track, &label
}

// leadingInteger is PHP's (int) cast: the number at the start of the text, or zero.
func leadingInteger(text string) int64 {
	text = strings.TrimLeft(text, " \t\n\r\v\f")
	end := 0
	if strings.HasPrefix(text, "-") || strings.HasPrefix(text, "+") {
		end = 1
	}

	for end < len(text) && text[end] >= '0' && text[end] <= '9' {
		end++
	}

	number, _ := strconv.ParseInt(text[:end], 10, 64)

	return number
}

// isTruthy is PHP's filter_var(FILTER_VALIDATE_BOOLEAN).
func isTruthy(flag string) bool {
	switch strings.ToLower(strings.TrimSpace(flag)) {
	case "1", "true", "on", "yes":
		return true
	default:
		return false
	}
}

func mimeTypeOf(format taglib.FileFormat) string {
	if mimeType, ok := mimeTypes[format]; ok {
		return mimeType
	}

	return "audio/mpeg"
}

func hashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hasher := xxh3.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}

	sum := hasher.Sum128().Bytes()

	return fmt.Sprintf("%x", sum[:]), nil
}

// LastModified is the file's modification time in seconds, as PHP's File::lastModified gives it.
func LastModified(path string) (int64, error) {
	stat, err := os.Stat(path)
	if err != nil {
		return 0, err
	}

	return stat.ModTime().Unix(), nil
}
