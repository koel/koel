package library

import (
	"context"
	"html"
	"slices"

	laravel "go.laravel.com"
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
	"app/services/tags"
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

	var genres string
	if edit.Genre != nil {
		genres = *edit.Genre
	}

	var result SongEditResult
	var missingCovers []*missingCover

	muted := search.Muted(ctx)
	err := retryConflicts(ctx, func() error {
		return transactionCreatingGenres(muted, genres, func(ctx context.Context) error {
			var err error
			result, missingCovers, err = editSongsTogether(ctx, ids, edit)

			return err
		})
	})
	if err != nil {
		return SongEditResult{}, err
	}

	for _, missing := range missingCovers {
		if err := missing.fill(muted); err != nil {
			laravel.Report(ctx, err)
		}
	}

	if result.Songs, err = repositories.GetSongsInOrder(ctx, viewer, ids); err != nil {
		return SongEditResult{}, err
	}

	return result, event.Dispatch(ctx, events.LibraryChanged{OrganizationIDs: []string{viewer.OrganizationID}})
}

// UpdateLyrics changes nothing else about the song, which EditSongs would.
func UpdateLyrics(ctx context.Context, song *models.Song, lyrics string) error {
	if err := model.Update(ctx, song, db.Values{"lyrics": lyrics}); err != nil {
		return err
	}

	if song.OwnerID == nil {
		return nil
	}

	return announceLibraryChangeOfOwner(ctx, *song.OwnerID)
}

func editSongsTogether(ctx context.Context, ids []string, edit SongEdit) (SongEditResult, []*missingCover, error) {
	songs, err := repositories.GetSongsWithEntities(ctx, ids)
	if err != nil {
		return SongEditResult{}, nil, err
	}

	var result SongEditResult
	var missingCovers []*missingCover
	var albumIDs, artistIDs []string
	for i := range songs {
		song := &songs[i]
		albumIDs = append(albumIDs, song.Album.ID)
		artistIDs = append(artistIDs, song.Artist.ID, song.Album.ArtistID)

		previousAlbum := *song.Album
		album, err := editSong(ctx, song, edit)
		if err != nil {
			return SongEditResult{}, nil, err
		}

		if album.ID != previousAlbum.ID {
			if missingCovers, err = withMissingCover(ctx, missingCovers, album, *song, previousAlbum); err != nil {
				return SongEditResult{}, nil, err
			}
		}
	}

	if err := removeEmptied(ctx, albumIDs, artistIDs, &result); err != nil {
		return SongEditResult{}, nil, err
	}

	if err := searchindex.SyncAfterCommit(ctx, result.RemovedAlbums, result.RemovedArtists); err != nil {
		return SongEditResult{}, nil, err
	}

	return result, missingCovers, searchindex.SyncSongsAfterCommit(ctx, songs)
}

func editSong(ctx context.Context, song *models.Song, edit SongEdit) (models.Album, error) {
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
		return models.Album{}, err
	}

	newArtist, err := GetOrCreateArtist(ctx, artist.UserID, artistName)
	if err != nil {
		return models.Album{}, err
	}

	album, err := GetOrCreateAlbum(ctx, newAlbumArtist, filledOr(edit.AlbumName, previousAlbum.Name()))
	if err != nil {
		return models.Album{}, err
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
		return models.Album{}, err
	}

	if edit.Genre == nil || song.GenreEqualsTo(*edit.Genre) {
		return album, nil
	}

	return album, syncGenres(ctx, song, *edit.Genre)
}

func filledOr(value *string, fallback string) string {
	if value == nil || *value == "" {
		return fallback
	}

	return *value
}

// missingCover is an album without a cover that an edit moved songs to, from albums that may be gone by now.
type missingCover struct {
	album         models.Album
	songs         []models.Song
	previousCover []byte
}

func withMissingCover(
	ctx context.Context,
	missingCovers []*missingCover,
	album models.Album,
	song models.Song,
	previousAlbum models.Album,
) ([]*missingCover, error) {
	index := slices.IndexFunc(missingCovers, func(missing *missingCover) bool { return missing.album.ID == album.ID })
	if index < 0 {
		hasCover, err := images.Exists(ctx, album.Cover)
		if hasCover || err != nil {
			return missingCovers, err
		}

		index = len(missingCovers)
		missingCovers = append(missingCovers, &missingCover{album: album})
	}

	missing := missingCovers[index]
	if missing.previousCover != nil {
		return missingCovers, nil
	}
	missing.songs = append(missing.songs, song)

	if previousAlbum.Cover == nil {
		return missingCovers, nil
	}

	var err error
	missing.previousCover, err = images.Get(ctx, *previousAlbum.Cover)

	return missingCovers, err
}

// fill gives the album the cover a scan would find for its songs, or else a copy of the previous album's.
func (missing *missingCover) fill(ctx context.Context) error {
	for _, song := range missing.songs {
		if song.StorageType() != enums.LocalStorage || !isFile(song.Path) {
			continue
		}

		information, err := ReadFile(song.Path)
		if err != nil {
			information = ScanInformation{}
		}

		if err := TrySetAlbumCoverFromSongFile(ctx, &missing.album, information.Cover, song.Path); err != nil {
			return err
		}

		hasCover, err := images.Exists(ctx, missing.album.Cover)
		if hasCover || err != nil {
			return err
		}
	}

	if missing.previousCover == nil {
		return nil
	}

	_, err := StoreAlbumCover(ctx, &missing.album, missing.previousCover)

	return err
}

// removeEmptied deletes the albums first, since an artist with an album stays.
func removeEmptied(ctx context.Context, albumIDs, artistIDs []string, result *SongEditResult) error {
	var err error
	if result.RemovedAlbums, err = lockEmptyAlbumsAmong(ctx, distinct(albumIDs)); err != nil {
		return err
	}

	if _, err := model.Destroy[models.Album](ctx, model.Keys(result.RemovedAlbums)...); err != nil {
		return err
	}

	if result.RemovedArtists, err = lockEmptyArtistsAmong(ctx, distinct(artistIDs)); err != nil {
		return err
	}

	if _, err := model.Destroy[models.Artist](ctx, model.Keys(result.RemovedArtists)...); err != nil {
		return err
	}

	if result.RemovedGenres, err = pruneGenres(ctx); err != nil {
		return err
	}

	return tags.DeleteEmpty(ctx)
}

func lockEmptyAlbumsAmong(ctx context.Context, ids []string) ([]models.Album, error) {
	candidates, err := repositories.GetEmptyAlbumsAmong(ctx, ids)
	if err != nil {
		return nil, err
	}

	return repositories.LockEmptyAlbums(ctx, idsOfAlbums(candidates))
}

func lockEmptyArtistsAmong(ctx context.Context, ids []string) ([]models.Artist, error) {
	candidates, err := repositories.GetEmptyArtistsAmong(ctx, ids)
	if err != nil {
		return nil, err
	}

	return repositories.LockEmptyArtists(ctx, idsOfArtists(candidates))
}

func distinct(ids []string) []string {
	slices.Sort(ids)

	return slices.Compact(ids)
}
