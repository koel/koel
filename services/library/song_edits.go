package library

import (
	"context"
	"html"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/search"

	"app/enums"
	"app/events"
	"app/models"
	"app/repositories"
	"app/services/images"
	"app/services/searchindex"
)

// SongEdit is what to change about songs. A nil or blank value keeps each song's own, except where a single song
// is edited.
type SongEdit struct {
	Title           *string
	ArtistName      *string
	AlbumName       *string
	AlbumArtistName *string
	Track           *int64
	Disc            *int64
	Year            *int64
	Genre           *string
	Lyrics          *string
}

// forOneSong clears what the form of a single song leaves empty.
func (edit SongEdit) forOneSong() SongEdit {
	if edit.Disc == nil || *edit.Disc == 0 {
		edit.Disc = new(int64(1))
	}

	if edit.Track == nil {
		edit.Track = new(int64(0))
	}

	if edit.Lyrics == nil {
		edit.Lyrics = new("")
	}

	if edit.Genre == nil {
		edit.Genre = new("")
	}

	if edit.Year == nil {
		edit.Year = new(int64(0))
	}

	return edit
}

// forSeveralSongs keeps each song's own track, disc and year when the form leaves them empty.
func (edit SongEdit) forSeveralSongs() SongEdit {
	edit.Track = filledNumber(edit.Track)
	edit.Disc = filledNumber(edit.Disc)
	edit.Year = filledNumber(edit.Year)

	return edit
}

func filledNumber(number *int64) *int64 {
	if number == nil || *number == 0 {
		return nil
	}

	return number
}

// SongEditResult is the edited songs, and what the edit left without songs and removed.
type SongEditResult struct {
	Songs          []models.Song
	RemovedAlbums  []models.Album
	RemovedArtists []models.Artist
	RemovedGenres  []models.Genre
}

func EditSongs(ctx context.Context, viewer repositories.Viewer, ids []string, edit SongEdit) (SongEditResult, error) {
	if len(ids) == 1 {
		edit = edit.forOneSong()
	} else {
		edit = edit.forSeveralSongs()
	}

	var result SongEditResult

	err := db.Transaction(search.Muted(ctx), func(ctx context.Context) error {
		songs, err := repositories.GetSongsWithEntities(ctx, ids)
		if err != nil {
			return err
		}

		var albumIDs, artistIDs []string
		for i := range songs {
			song := &songs[i]
			albumIDs = append(albumIDs, song.Album.ID)
			artistIDs = append(artistIDs, song.Artist.ID, song.Album.ArtistID)

			if err := editSong(ctx, song, edit); err != nil {
				return err
			}
		}

		if err := removeEmptied(ctx, albumIDs, artistIDs, &result); err != nil {
			return err
		}

		if result.Songs, err = repositories.GetSongsInOrder(ctx, viewer, ids); err != nil {
			return err
		}

		if err := searchindex.SyncAfterCommit(ctx, result.RemovedAlbums, result.RemovedArtists); err != nil {
			return err
		}

		return searchindex.SyncSongsAfterCommit(ctx, songs)
	})
	if err != nil {
		return SongEditResult{}, err
	}

	return result, event.Dispatch(ctx, events.LibraryChanged{OrganizationIDs: []string{viewer.OrganizationID}})
}

func editSong(ctx context.Context, song *models.Song, edit SongEdit) error {
	previousAlbum, albumArtist, artist := *song.Album, *song.Album.Artist, *song.Artist
	artistName := filledOr(edit.ArtistName, artist.Name())

	albumArtistName := artistName
	switch {
	case edit.AlbumArtistName != nil && *edit.AlbumArtistName != "":
		albumArtistName = *edit.AlbumArtistName
	case edit.AlbumArtistName == nil && albumArtist.ID != artist.ID:
		albumArtistName = albumArtist.Name()
	}

	newAlbumArtist, err := GetOrCreateArtist(ctx, albumArtist.UserID, albumArtistName)
	if err != nil {
		return err
	}

	newArtist, err := GetOrCreateArtist(ctx, artist.UserID, artistName)
	if err != nil {
		return err
	}

	album, err := GetOrCreateAlbum(ctx, newAlbumArtist, filledOr(edit.AlbumName, previousAlbum.Name()))
	if err != nil {
		return err
	}

	changes := db.Values{
		"album_id":    album.ID,
		"album_name":  album.Name(),
		"artist_id":   newArtist.ID,
		"artist_name": newArtist.Name(),
		"title":       html.UnescapeString(filledOr(edit.Title, song.Title())),
	}
	if edit.Lyrics != nil {
		changes["lyrics"] = *edit.Lyrics
	} else {
		changes["lyrics"] = song.Lyrics()
	}
	if edit.Track != nil && (song.Track == nil || *song.Track != *edit.Track) {
		changes["track"] = *edit.Track
		changes["track_label"] = nil
	}
	if edit.Disc != nil {
		changes["disc"] = *edit.Disc
	}
	if edit.Year != nil {
		changes["year"] = filledNumber(edit.Year)
	}

	if err := model.Update(ctx, song, changes); err != nil {
		return err
	}

	if album.ID != previousAlbum.ID {
		if err := fillMissingCoverFromEditedSong(ctx, &album, *song, previousAlbum); err != nil {
			return err
		}
	}

	if edit.Genre == nil || song.GenreEqualsTo(*edit.Genre) {
		return nil
	}

	return syncGenres(ctx, song, *edit.Genre)
}

func filledOr(value *string, fallback string) string {
	if value == nil || *value == "" {
		return fallback
	}

	return *value
}

// fillMissingCoverFromEditedSong gives the album an edit moved the song to the cover a scan would find for the song,
// or else a copy of the previous album's.
func fillMissingCoverFromEditedSong(ctx context.Context, album *models.Album, song models.Song, previousAlbum models.Album) error {
	hasCover, err := images.Exists(ctx, album.Cover)
	if hasCover || err != nil {
		return err
	}

	if song.StorageType() == enums.LocalStorage && isFile(song.Path) {
		information, err := ReadFile(song.Path)
		if err != nil {
			information = ScanInformation{}
		}

		if err := TrySetAlbumCoverFromSongFile(ctx, album, information.Cover, song.Path); err != nil {
			return err
		}
	}

	hasCover, err = images.Exists(ctx, album.Cover)
	if hasCover || previousAlbum.Cover == nil || err != nil {
		return err
	}

	previousCover, err := images.Get(ctx, *previousAlbum.Cover)
	if previousCover == nil || err != nil {
		return err
	}

	_, err = StoreAlbumCover(ctx, album, previousCover)

	return err
}

// removeEmptied deletes the albums first, since an artist with an album stays.
func removeEmptied(ctx context.Context, albumIDs, artistIDs []string, result *SongEditResult) error {
	var err error
	if result.RemovedAlbums, err = repositories.GetEmptyAlbumsAmong(ctx, distinct(albumIDs)); err != nil {
		return err
	}

	if _, err := model.Destroy[models.Album](ctx, model.Keys(result.RemovedAlbums)...); err != nil {
		return err
	}

	if result.RemovedArtists, err = repositories.GetEmptyArtistsAmong(ctx, distinct(artistIDs)); err != nil {
		return err
	}

	if _, err := model.Destroy[models.Artist](ctx, model.Keys(result.RemovedArtists)...); err != nil {
		return err
	}

	result.RemovedGenres, err = pruneGenres(ctx)

	return err
}

func distinct(ids []string) []string {
	slices.Sort(ids)

	return slices.Compact(ids)
}
