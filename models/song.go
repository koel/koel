package models

import (
	"context"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"golang.org/x/net/html"

	"app/enums"
	"app/support"
	"app/values"
)

var (
	lineBreak  = regexp.MustCompile(`(?i)<br\s*/?>`)
	wordTime   = regexp.MustCompile(`<\d{1,2}:\d{2}(?:[.:]\d{1,3})?>`)
	tagOpening = regexp.MustCompile(`<+([A-Za-z/!?])`)
)

type Song struct {
	ID              string                                  `json:"id" db:",uuid"`
	StoredTitle     string                                  `json:"title" db:"title"`
	TitleSort       string                                  `json:"title_sort" db:",default"`
	StoredLyrics    string                                  `json:"lyrics" db:"lyrics"`
	Length          float64                                 `json:"length"`
	Path            string                                  `json:"-"`
	PathHash        *string                                 `json:"-"`
	Mtime           int64                                   `json:"-"`
	MimeType        *string                                 `json:"mime_type"`
	Storage         *enums.SongStorageType                  `json:"storage"`
	FolderID        *string                                 `json:"folder_id"`
	OwnerID         *int64                                  `json:"owner_id"`
	IsPublic        bool                                    `json:"is_public" db:",default"`
	Track           *int64                                  `json:"track"`
	TrackLabel      *string                                 `json:"track_label"`
	Disc            int64                                   `json:"disc" db:",default"`
	Year            *int64                                  `json:"year"`
	MBID            *string                                 `json:"mbid" db:"mbid"`
	FileSize        *int64                                  `json:"file_size"`
	Hash            *string                                 `json:"-"`
	PodcastID       *string                                 `json:"podcast_id"`
	EpisodeGUID     *string                                 `json:"-" db:"episode_guid"`
	EpisodeMetadata *values.Lenient[values.EpisodeMetadata] `json:"-" db:"episode_metadata"`
	ArtistID        *string                                 `json:"artist_id"`
	ArtistName      *string                                 `json:"artist_name"`
	AlbumID         *string                                 `json:"album_id"`
	AlbumName       *string                                 `json:"album_name"`
	CreatedAt       *time.Time                              `json:"created_at"`
	UpdatedAt       *time.Time                              `json:"updated_at"`

	Album        *Album        `json:"album,omitzero" model:"belongs_to"`
	Artist       *Artist       `json:"artist,omitzero" model:"belongs_to"`
	Podcast      *Podcast      `json:"podcast,omitzero" model:"belongs_to"`
	Owner        *User         `json:"owner,omitzero" model:"belongs_to,foreign_key=owner_id"`
	Genres       []Genre       `json:"genres,omitzero" model:"belongs_to_many"`
	Interactions []Interaction `json:"interactions,omitzero" model:"has_many"`
	Favorites    []Favorite    `json:"favorites,omitzero" model:"morph_many,name=favoriteable"`
	Ratings      []Rating      `json:"ratings,omitzero" model:"morph_many,name=rateable"`
	Analysis     *SongAnalysis `json:"analysis,omitzero" model:"has_one"`
	HiddenSongs  []HiddenSong  `json:"hidden_songs,omitzero" model:"has_many"`
	Tags         []Tag         `json:"tags,omitzero" model:"belongs_to_many"`

	FirstGenreName *string `json:"-" model:"min=genres.name"`
}

func (Song) MorphName() string { return "playable" }

func (*Song) favoriteable() {}

func (*Song) rateable() {}

func (song *Song) Creating(context.Context) error {
	song.PathHash = new(support.SimpleHash(song.Path))
	if song.TitleSort == "" {
		song.TitleSort = support.SortTitle(song.StoredTitle)
	}

	return nil
}

func (song *Song) Updating(_ context.Context, changes db.Values) error {
	if path, ok := changes["path"].(string); ok && path != song.Path {
		changes["path_hash"] = support.SimpleHash(path)
	}

	title, changesTitle := changes["title"].(string)
	_, changesSortTitle := changes["title_sort"]
	if changesTitle && title != song.StoredTitle && !changesSortTitle && !song.hasTaggedSortTitle() {
		changes["title_sort"] = support.SortTitle(title)
	}

	return nil
}

func (song *Song) hasTaggedSortTitle() bool {
	return song.TitleSort != "" && song.TitleSort != support.SortTitle(song.StoredTitle)
}

// Title is the song's title, or its file name when it has none.
func (song Song) Title() string {
	if song.StoredTitle != "" && song.StoredTitle != "0" {
		return song.StoredTitle
	}

	return strings.TrimSuffix(filepath.Base(song.Path), filepath.Ext(song.Path))
}

// Lyrics turns line breaks into newlines and strips tags.
func (song Song) Lyrics() string {
	if song.StoredLyrics == "" || song.StoredLyrics == "0" {
		return ""
	}

	return StripTags(lineBreak.ReplaceAllString(song.StoredLyrics, "\n"))
}

// LyricsText leaves out the times of synced lyrics.
func (song Song) LyricsText() string {
	text := wordTime.ReplaceAllString(strings.ReplaceAll(song.Lyrics(), "\r", "\n"), "")

	var lines []string
	for _, line := range values.ParseLyrics(text).Lines {
		lines = append(lines, line.Value)
	}

	return strings.Join(lines, "\n")
}

// StripTags leaves the text of HTML, with entities as they were and no "<" that could open a tag.
func StripTags(text string) string {
	var stripped strings.Builder
	tokenizer := html.NewTokenizer(strings.NewReader(text))
	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			return tagOpening.ReplaceAllString(stripped.String(), "$1")
		case html.TextToken:
			stripped.Write(tokenizer.Raw())
		}
	}
}

func (song Song) Basename() string {
	return filepath.Base(song.Path)
}

func (song Song) StorageType() enums.SongStorageType {
	if song.Storage == nil {
		return enums.LocalStorage
	}

	return enums.StoredSongStorageType(string(*song.Storage))
}

func (song Song) IsEpisode() bool {
	return song.PodcastID != nil
}

// IsScrobbleable reports whether the song has a known artist. It needs the artist loaded.
func (song Song) IsScrobbleable() bool {
	return !song.IsEpisode() && (song.Artist == nil || !song.Artist.IsUnknown())
}

func (song Song) Metadata() values.EpisodeMetadata {
	if song.EpisodeMetadata == nil {
		return values.EpisodeMetadata{}
	}

	return song.EpisodeMetadata.V
}

// Genre is the genres' names, sorted and joined. It needs the genres loaded.
func (song Song) Genre() string {
	names := make([]string, len(song.Genres))
	for i, genre := range song.Genres {
		names[i] = genre.Name
	}
	slices.Sort(names)

	return strings.Join(names, ", ")
}

// GenreEqualsTo reports whether the comma-separated names are the song's genres. It needs the genres loaded.
func (song Song) GenreEqualsTo(genres string) bool {
	return song.Genre() == strings.Join(GenreNames(genres), ", ")
}

// GenreNames splits comma-separated genres into sorted, distinct names.
func GenreNames(genres string) []string {
	var names []string
	for name := range strings.SplitSeq(genres, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	slices.Sort(names)

	return slices.Compact(names)
}

// IsFavorite reports whether the user whose favorites were loaded marked the song.
func (song Song) IsFavorite() bool {
	return len(song.Favorites) > 0
}

func (song Song) Rating() int64 {
	return highestRating(song.Ratings)
}

func (song Song) BelongsToUser(user User) bool {
	return song.OwnerID != nil && *song.OwnerID == user.ID
}

// IsHidden reports whether the user whose hidden songs were loaded hid the song.
func (song Song) IsHidden() bool {
	return len(song.HiddenSongs) > 0
}

func (song Song) PlayCount() int64 {
	if len(song.Interactions) == 0 {
		return 0
	}

	return song.Interactions[0].PlayCount
}
