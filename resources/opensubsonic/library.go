package opensubsonic

import (
	"maps"
	"slices"
	"strings"
	"time"

	"app/models"
	"app/repositories"
	"app/values"
)

const ignoredArticles = "The El La Los Las Le Les"

type IDAndName struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Song is a Child that is a file.
type Song struct {
	ID                 string      `json:"id"`
	Parent             *string     `json:"parent,omitzero"`
	IsDir              bool        `json:"isDir"`
	Title              string      `json:"title"`
	Album              *string     `json:"album,omitzero"`
	Artist             *string     `json:"artist,omitzero"`
	Track              *int64      `json:"track,omitzero"`
	Year               *int64      `json:"year,omitzero"`
	Genre              string      `json:"genre,omitzero"`
	CoverArt           string      `json:"coverArt,omitzero"`
	Size               *int64      `json:"size,omitzero"`
	ContentType        *string     `json:"contentType,omitzero"`
	Suffix             string      `json:"suffix,omitzero"`
	Duration           int64       `json:"duration"`
	Created            *string     `json:"created,omitzero"`
	AlbumID            *string     `json:"albumId,omitzero"`
	ArtistID           *string     `json:"artistId,omitzero"`
	Type               string      `json:"type"`
	DiscNumber         int64       `json:"discNumber,omitzero"`
	IsVideo            bool        `json:"isVideo"`
	UserRating         int64       `json:"userRating,omitzero"`
	Starred            *string     `json:"starred,omitzero"`
	Played             *string     `json:"played,omitzero"`
	MusicBrainzID      *string     `json:"musicBrainzId,omitzero"`
	DisplayAlbumArtist string      `json:"displayAlbumArtist,omitzero"`
	AlbumArtists       []IDAndName `json:"albumArtists,omitzero"`
}

// SongOf needs a song that a repository loaded for the viewer.
func SongOf(song models.Song) Song {
	child := Song{
		ID:            song.ID,
		Parent:        song.AlbumID,
		Title:         song.Title(),
		Album:         song.AlbumName,
		Artist:        song.ArtistName,
		Year:          song.Year,
		Genre:         song.Genre(),
		Size:          song.FileSize,
		ContentType:   song.MimeType,
		Suffix:        suffixOf(song.Path),
		Duration:      roundSeconds(song.Length),
		Created:       formatDate(song.CreatedAt),
		AlbumID:       song.AlbumID,
		ArtistID:      song.ArtistID,
		Type:          "music",
		DiscNumber:    song.Disc,
		UserRating:    song.Rating(),
		Starred:       starredAt(song.Favorites),
		MusicBrainzID: song.MBID,
	}

	if song.Track != nil && *song.Track != 0 {
		child.Track = song.Track
	}

	if len(song.Interactions) > 0 {
		child.Played = formatDate(song.Interactions[0].LastPlayedAt)
	}

	if album := song.Album; album != nil {
		child.CoverArt = idWithCover(album.ID, album.Cover)
		child.DisplayAlbumArtist = album.Artist.Name()
		child.AlbumArtists = []IDAndName{{ID: album.Artist.ID, Name: album.Artist.Name()}}
	}

	return child
}

// AlbumID3 is an album found by its tags.
type AlbumID3 struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Artist        *string `json:"artist,omitzero"`
	ArtistID      string  `json:"artistId"`
	CoverArt      string  `json:"coverArt,omitzero"`
	SongCount     int64   `json:"songCount"`
	Duration      int64   `json:"duration"`
	Created       *string `json:"created,omitzero"`
	Year          *int64  `json:"year,omitzero"`
	UserRating    int64   `json:"userRating,omitzero"`
	Starred       *string `json:"starred,omitzero"`
	Played        *string `json:"played,omitzero"`
	MusicBrainzID *string `json:"musicBrainzId,omitzero"`
	IsCompilation bool    `json:"isCompilation"`
}

func AlbumID3Of(album models.Album, listening repositories.AlbumListening) AlbumID3 {
	return AlbumID3{
		ID:            album.ID,
		Name:          album.Name(),
		Artist:        album.ArtistName,
		ArtistID:      album.ArtistID,
		CoverArt:      idWithCover(album.ID, album.Cover),
		SongCount:     listening.SongCount,
		Duration:      roundSeconds(listening.Length),
		Created:       formatDate(album.CreatedAt),
		Year:          album.Year,
		UserRating:    album.Rating(),
		Starred:       starredAt(album.Favorites),
		Played:        formatDate(listening.LastPlayedAt),
		MusicBrainzID: album.MBID,
		IsCompilation: album.Artist.Name() == models.VariousArtistName,
	}
}

func AlbumsID3Of(albums []models.Album, listening map[string]repositories.AlbumListening) []AlbumID3 {
	return MapTo(albums, func(album models.Album) AlbumID3 { return AlbumID3Of(album, listening[album.ID]) })
}

// AlbumDirectory is a Child that is an album, for clients that browse by folder.
type AlbumDirectory struct {
	ID       string  `json:"id"`
	Parent   string  `json:"parent"`
	IsDir    bool    `json:"isDir"`
	Title    string  `json:"title"`
	Artist   *string `json:"artist,omitzero"`
	ArtistID string  `json:"artistId"`
	CoverArt string  `json:"coverArt,omitzero"`
	Year     *int64  `json:"year,omitzero"`
	Created  *string `json:"created,omitzero"`
}

func AlbumDirectoryOf(album models.Album) AlbumDirectory {
	return AlbumDirectory{
		ID:       album.ID,
		Parent:   album.ArtistID,
		IsDir:    true,
		Title:    album.Name(),
		Artist:   album.ArtistName,
		ArtistID: album.ArtistID,
		CoverArt: idWithCover(album.ID, album.Cover),
		Year:     album.Year,
		Created:  formatDate(album.CreatedAt),
	}
}

type ArtistID3 struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	CoverArt      string  `json:"coverArt,omitzero"`
	AlbumCount    int64   `json:"albumCount"`
	UserRating    int64   `json:"userRating,omitzero"`
	Starred       *string `json:"starred,omitzero"`
	MusicBrainzID *string `json:"musicBrainzId,omitzero"`
}

func ArtistID3Of(artist repositories.ArtistWithAlbumCount) ArtistID3 {
	resource := ArtistID3{
		ID:            artist.ID,
		Name:          artist.Name(),
		AlbumCount:    artist.AlbumCount,
		UserRating:    artist.Rating(),
		Starred:       starredAt(artist.Favorites),
		MusicBrainzID: artist.MBID,
	}
	if artist.HasCover {
		resource.CoverArt = artist.ID
	}

	return resource
}

type AlbumWithSongs struct {
	AlbumID3
	Songs []Song `json:"song"`
}

type ArtistWithAlbums struct {
	ArtistID3
	Albums []AlbumID3 `json:"album"`
}

// Directory is an artist with albums, or an album with songs, by the type of its children.
type Directory[Child any] struct {
	ID       string  `json:"id"`
	Parent   string  `json:"parent,omitzero"`
	Name     string  `json:"name"`
	Children []Child `json:"child"`
}

// Matches is what a search found, or what a user starred.
type Matches[Album any] struct {
	Artists []ArtistID3 `json:"artist"`
	Albums  []Album     `json:"album"`
	Songs   []Song      `json:"song"`
}

// ArtistIndexes groups artists by the first letter of their names, leaving out the article.
type ArtistIndexes struct {
	IgnoredArticles string        `json:"ignoredArticles"`
	Indexes         []ArtistIndex `json:"index"`
	LastModified    int64         `json:"lastModified,omitzero"`
}

type ArtistIndex struct {
	Name    string      `json:"name"`
	Artists []ArtistID3 `json:"artist"`
}

func ArtistIndexesOf(artists []repositories.ArtistWithAlbumCount) ArtistIndexes {
	groups := map[string][]ArtistID3{}
	for _, artist := range artists {
		letter := indexLetterOf(artist.Name())
		groups[letter] = append(groups[letter], ArtistID3Of(artist))
	}

	indexes := make([]ArtistIndex, 0, len(groups))
	for _, letter := range slices.Sorted(maps.Keys(groups)) {
		indexes = append(indexes, ArtistIndex{Name: letter, Artists: groups[letter]})
	}

	return ArtistIndexes{IgnoredArticles: ignoredArticles, Indexes: indexes}
}

// LastChangeOf is the latest change to one of the artists in milliseconds, or the fallback when none has a date.
func LastChangeOf(artists []repositories.ArtistWithAlbumCount, fallback time.Time) int64 {
	var latest time.Time
	for _, artist := range artists {
		if artist.UpdatedAt != nil && artist.UpdatedAt.After(latest) {
			latest = *artist.UpdatedAt
		}
	}

	if latest.IsZero() {
		latest = fallback
	}

	return latest.UnixMilli()
}

func indexLetterOf(name string) string {
	name = strings.TrimSpace(name)
	for article := range strings.FieldsSeq(ignoredArticles) {
		if first, rest, _ := strings.Cut(name, " "); strings.EqualFold(first, article) && rest != "" {
			name = strings.TrimSpace(rest)
			break
		}
	}

	if name == "" {
		return "#"
	}

	letter := strings.ToUpper(name[:1])
	if letter < "A" || letter > "Z" {
		return "#"
	}

	return letter
}

type Genre struct {
	SongCount  int    `json:"songCount"`
	AlbumCount int64  `json:"albumCount"`
	Name       string `json:"value"`
}

func GenreOf(genre values.GenreSummary, albumCount int64) Genre {
	return Genre{SongCount: genre.SongCount, AlbumCount: albumCount, Name: genre.Name}
}

type Lyrics struct {
	Artist *string `json:"artist,omitzero"`
	Title  string  `json:"title"`
	Text   string  `json:"value"`
}

type StructuredLyrics struct {
	DisplayArtist *string             `json:"displayArtist,omitzero"`
	DisplayTitle  string              `json:"displayTitle"`
	Language      string              `json:"lang"`
	Offset        int64               `json:"offset"`
	IsSynced      bool                `json:"synced"`
	Lines         []values.LyricsLine `json:"line"`
}

// StructuredLyricsOf is empty for a song without lyrics. Koel doesn't know the language.
func StructuredLyricsOf(song models.Song) []StructuredLyrics {
	lyrics := values.ParseLyrics(song.Lyrics())
	if len(lyrics.Lines) == 0 {
		return nil
	}

	return []StructuredLyrics{{
		DisplayArtist: song.ArtistName,
		DisplayTitle:  song.Title(),
		Language:      "und",
		Offset:        lyrics.Offset,
		IsSynced:      lyrics.IsSynced,
		Lines:         lyrics.Lines,
	}}
}
