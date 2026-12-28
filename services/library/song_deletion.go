package library

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
	"app/repositories"
	"app/services/searchindex"
	"app/services/tags"
	"app/values"
)

// DeleteSongs deletes the songs, and what they leave empty, in batches. Their files and transcodes go once the
// records are gone.
func DeleteSongs(ctx context.Context, ids []string) error {
	var deleted []models.Song
	for batch := range slices.Chunk(ids, idsPerQuery) {
		songs, err := deleteSongBatch(ctx, batch)
		if err != nil {
			return err
		}
		deleted = append(deleted, songs...)
	}

	if len(deleted) == 0 {
		return nil
	}

	return dispatchLibraryChangeOfOwners(ctx, deleted)
}

// DeleteSongRecords deletes the songs' records and their search entries, and says how many. Unlike DeleteSongs, it
// doesn't prune what they leave empty or dispatch SongsDeleted.
func DeleteSongRecords(ctx context.Context, ids []string) (int64, error) {
	var deleted int64
	for chunk := range slices.Chunk(ids, idsPerQuery) {
		count, err := model.Query[models.Song]().WhereIn("id", chunk).Delete(ctx)
		if err != nil {
			return deleted, err
		}

		deleted += count
	}

	songs := make([]models.Song, len(ids))
	for i, id := range ids {
		songs[i].ID = id
	}

	return deleted, searchindex.SyncAfterCommit(ctx, songs)
}

func deleteSongBatch(ctx context.Context, ids []string) ([]models.Song, error) {
	songs, err := repositories.GetSongsByIDs(ctx, ids)
	if len(songs) == 0 || err != nil {
		return nil, err
	}

	transcodes, err := repositories.GetTranscodesOfSongs(ctx, ids)
	if err != nil {
		return nil, err
	}

	return songs, retryConflicts(ctx, func() error {
		return db.Transaction(ctx, func(ctx context.Context) error {
			if _, err := DeleteSongRecords(ctx, ids); err != nil {
				return err
			}

			if err := pruneAlbumsAndArtistsOfSongs(ctx, songs); err != nil {
				return err
			}

			if _, err := pruneGenres(ctx); err != nil {
				return err
			}

			if err := tags.DeleteEmpty(ctx); err != nil {
				return err
			}

			return event.Dispatch(ctx, songsDeleted(songs, transcodes))
		})
	})
}

// ForgetSongAt deletes the record of a song that couldn't be stored completely, along with what it leaves empty, and
// leaves the file to the caller.
func ForgetSongAt(ctx context.Context, path string, owner models.User) error {
	song, err := repositories.FindSongByPath(ctx, path)
	if err != nil {
		return err
	}

	if song != nil {
		err := retryConflicts(ctx, func() error {
			return db.Transaction(ctx, func(ctx context.Context) error {
				if _, err := DeleteSongRecords(ctx, []string{song.ID}); err != nil {
					return err
				}

				return pruneAlbumsAndArtistsOfSongs(ctx, []models.Song{*song})
			})
		})
		if err != nil {
			return err
		}
	}

	return event.Dispatch(ctx, events.LibraryChanged{OrganizationIDs: []string{owner.OrganizationID}})
}

func songsDeleted(songs []models.Song, transcodes []models.Transcode) events.SongsDeleted {
	var deleted events.SongsDeleted

	songsByID := make(map[string]models.Song, len(songs))
	for _, song := range songs {
		songsByID[song.ID] = song
		deleted.Files = append(deleted.Files, values.StoredFile{
			Location: song.StorageType().PathOf(song.Path),
			Storage:  song.StorageType(),
		})
	}

	for _, transcode := range transcodes {
		deleted.TranscodeFiles = append(deleted.TranscodeFiles, values.StoredFile{
			Location: transcode.Location,
			Storage:  songsByID[transcode.SongID].StorageType(),
		})
	}

	return deleted
}

// pruneAlbumsAndArtistsOfSongs deletes through queries, so like in PHP a pruned album's cover stays in storage.
func pruneAlbumsAndArtistsOfSongs(ctx context.Context, songs []models.Song) error {
	var albumIDs, artistIDs []string
	for _, song := range songs {
		if song.AlbumID != nil {
			albumIDs = append(albumIDs, *song.AlbumID)
		}

		if song.ArtistID != nil {
			artistIDs = append(artistIDs, *song.ArtistID)
		}
	}

	albums, err := repositories.GetEmptyAlbumsAmong(ctx, distinct(albumIDs))
	if err != nil {
		return err
	}

	for _, album := range albums {
		artistIDs = append(artistIDs, album.ArtistID)
	}

	if _, err := deleteEmptyAlbums(ctx, albums); err != nil {
		return err
	}

	artists, err := repositories.GetEmptyArtistsAmong(ctx, distinct(artistIDs))
	if err != nil {
		return err
	}

	_, err = deleteEmptyArtists(ctx, artists)

	return err
}

func dispatchLibraryChangeOfOwners(ctx context.Context, songs []models.Song) error {
	var ownerIDs []int64
	for _, song := range songs {
		if song.OwnerID != nil {
			ownerIDs = append(ownerIDs, *song.OwnerID)
		}
	}
	slices.Sort(ownerIDs)

	organizationIDs, err := repositories.GetOrganizationIDsOfUsers(ctx, slices.Compact(ownerIDs))
	if err != nil {
		return err
	}

	return event.Dispatch(ctx, events.LibraryChanged{OrganizationIDs: organizationIDs})
}
