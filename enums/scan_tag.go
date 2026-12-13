package enums

import (
	"errors"
	"slices"
)

// ScanTag is a tag or file property a scan can leave as the song has it.
type ScanTag string

const (
	TagTitle       ScanTag = "title"
	TagTitleSort   ScanTag = "title_sort"
	TagAlbum       ScanTag = "album"
	TagArtist      ScanTag = "artist"
	TagAlbumArtist ScanTag = "albumartist"
	TagTrack       ScanTag = "track"
	TagTrackLabel  ScanTag = "track_label"
	TagDisc        ScanTag = "disc"
	TagYear        ScanTag = "year"
	TagGenre       ScanTag = "genre"
	TagLyrics      ScanTag = "lyrics"
	TagCover       ScanTag = "cover"
	TagMBID        ScanTag = "mbid"
	TagLength      ScanTag = "length"
	TagPath        ScanTag = "path"
	TagHash        ScanTag = "hash"
	TagMtime       ScanTag = "mtime"
	TagMimeType    ScanTag = "mime_type"
	TagFileSize    ScanTag = "file_size"
)

// UserScanTags are the tags a user can pick with --only.
var UserScanTags = []ScanTag{
	TagTitle, TagTitleSort, TagAlbum, TagArtist, TagAlbumArtist, TagTrack, TagDisc, TagYear, TagGenre, TagLyrics, TagCover,
}

var AllScanTags = []ScanTag{
	TagTitle, TagTitleSort, TagAlbum, TagArtist, TagAlbumArtist, TagTrack, TagTrackLabel, TagDisc, TagYear, TagGenre,
	TagLyrics, TagCover, TagMBID, TagLength, TagPath, TagHash, TagMtime, TagMimeType, TagFileSize,
}

func ParseScanTag(name string) (ScanTag, error) {
	if tag := ScanTag(name); slices.Contains(AllScanTags, tag) {
		return tag, nil
	}

	return "", errors.New("isn't a tag a scan knows")
}
