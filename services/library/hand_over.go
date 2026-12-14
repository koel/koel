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
	"app/services"
)

// HandOverScannedLibraryOf gives another admin the user's songs from the media folder, and the artists and albums
// that others' songs use. On Koel Plus, where each user has artists and albums of their own, a name the heir already
// has is merged into theirs. Without another admin, nothing is handed over.
func HandOverScannedLibraryOf(ctx context.Context, user models.User) error {
	isPlus, err := services.IsPlus(ctx)
	if err != nil {
		return err
	}

	return retryConflicts(ctx, func() error {
		return db.Transaction(ctx, func(ctx context.Context) error {
			heir, err := repositories.LockHeirOfUser(ctx, user)
			if heir == nil || err != nil {
				return err
			}

			songIDs, err := repositories.GetIDsOfScannedSongsOwnedBy(ctx, user)
			if err != nil {
				return err
			}

			if err := setColumn[models.Song](ctx, songIDs, "owner_id", heir.ID); err != nil {
				return err
			}

			if err := handOverArtists(ctx, user, *heir, isPlus); err != nil {
				return err
			}

			if err := handOverAlbums(ctx, user, *heir, isPlus); err != nil {
				return err
			}

			return event.Dispatch(ctx, events.LibraryChanged{OrganizationIDs: []string{user.OrganizationID}})
		})
	})
}

func handOverArtists(ctx context.Context, user, heir models.User, isPlus bool) error {
	artists, err := repositories.GetArtistsOwnedByUserButUsedByOthers(ctx, user)
	if err != nil {
		return err
	}

	var movedIDs []string
	for _, artist := range artists {
		var namesake *models.Artist
		if isPlus {
			if namesake, err = repositories.FindArtistByName(ctx, artist.StoredName, &heir.ID); err != nil {
				return err
			}
		}

		if namesake == nil {
			movedIDs = append(movedIDs, artist.ID)
		} else if err := mergeArtist(ctx, artist, *namesake); err != nil {
			return err
		}
	}

	return setColumn[models.Artist](ctx, movedIDs, "user_id", heir.ID)
}

func handOverAlbums(ctx context.Context, user, heir models.User, isPlus bool) error {
	albums, err := repositories.GetAlbumsOwnedByUserButUsedByOthers(ctx, user)
	if err != nil {
		return err
	}

	var movedIDs []string
	for _, album := range albums {
		var namesake *models.Album
		if isPlus {
			if namesake, err = repositories.FindAlbumOfUserByArtistAndName(ctx, heir, album.ArtistID, album.StoredName); err != nil {
				return err
			}
		}

		if namesake == nil {
			movedIDs = append(movedIDs, album.ID)
		} else if err := mergeAlbum(ctx, album, *namesake); err != nil {
			return err
		}
	}

	return setColumn[models.Album](ctx, movedIDs, "user_id", heir.ID)
}

func setColumn[M any](ctx context.Context, ids []string, column string, value any) error {
	for chunk := range slices.Chunk(ids, idsPerQuery) {
		if _, err := model.Query[M]().WhereIn("id", chunk).Update(ctx, db.Values{column: value}); err != nil {
			return err
		}
	}

	return nil
}

// DeleteSongsOwnedBy deletes the files of the user's songs too.
func DeleteSongsOwnedBy(ctx context.Context, user models.User) error {
	ids, err := repositories.GetIDsOfSongsOwnedBy(ctx, user)
	if err != nil {
		return err
	}

	return DeleteSongs(ctx, ids)
}
