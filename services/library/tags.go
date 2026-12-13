package library

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"go.senan.xyz/taglib"

	"app/models"
)

var ErrNoAudio = errors.New("file has no playable audio")

var mimeTypesByExtension = map[string]string{
	".mp3":  "audio/mpeg",
	".flac": "audio/flac",
	".ogg":  "audio/ogg",
	".oga":  "audio/ogg",
	".opus": "audio/ogg",
	".m4a":  "audio/mp4",
	".mp4":  "audio/mp4",
	".wav":  "audio/wav",
	".aif":  "audio/aiff",
	".aiff": "audio/aiff",
}

type SongInfo struct {
	Path            string
	Mtime           int64
	FileSize        int64
	Title           string
	ArtistName      string
	AlbumArtistName string
	AlbumName       string
	Track           *int64
	Disc            int64
	Year            *int64
	Length          float64
	Lyrics          string
	MimeType        *string
	HasCover        bool
}

func ReadSongInfo(path string, file os.FileInfo) (SongInfo, error) {
	tags, err := taglib.ReadTags(path)
	if err != nil {
		return SongInfo{}, err
	}

	properties, err := taglib.ReadProperties(path)
	if err != nil {
		return SongInfo{}, err
	}

	if properties.Length == 0 {
		return SongInfo{}, ErrNoAudio
	}

	artistName := firstTag(tags, taglib.Artist, models.UnknownArtistName)
	info := SongInfo{
		Path:            path,
		Mtime:           file.ModTime().Unix(),
		FileSize:        file.Size(),
		Title:           firstTag(tags, taglib.Title, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))),
		ArtistName:      artistName,
		AlbumArtistName: firstTag(tags, taglib.AlbumArtist, artistName),
		AlbumName:       firstTag(tags, taglib.Album, models.UnknownAlbumName),
		Track:           leadingNumber(firstTag(tags, taglib.TrackNumber, "")),
		Disc:            1,
		Year:            leadingNumber(firstTag(tags, taglib.Date, "")),
		Length:          properties.Length.Seconds(),
		Lyrics:          firstTag(tags, taglib.Lyrics, ""),
		HasCover:        len(properties.Images) > 0,
	}

	if disc := leadingNumber(firstTag(tags, taglib.DiscNumber, "")); disc != nil {
		info.Disc = *disc
	}

	if mimeType, known := mimeTypesByExtension[strings.ToLower(filepath.Ext(path))]; known {
		info.MimeType = &mimeType
	}

	return info, nil
}

func firstTag(tags map[string][]string, key, fallback string) string {
	values := tags[key]
	if len(values) == 0 || strings.TrimSpace(values[0]) == "" {
		return fallback
	}

	return strings.TrimSpace(values[0])
}

// leadingNumber reads "3/12" as 3 and "1999-05-01" as 1999.
func leadingNumber(value string) *int64 {
	digits := value[:len(value)-len(strings.TrimLeft(value, "0123456789"))]

	number, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return nil
	}

	return &number
}
