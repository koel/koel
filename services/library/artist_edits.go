package library

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/models"
	"app/repositories"
	"app/services"
	"app/services/images"
	"app/services/searchindex"
	"app/services/tags"
)

type ArtistEdit struct {
	Name        string
	Image       validation.Sometimes[*string]
	Description validation.Sometimes[*string]
}

// EditArtist changes nothing and gives the artist that has the name already, when there is one, ignoring case. On
// Koel Plus, each user has artists of their own.
func EditArtist(ctx context.Context, artist *models.Artist, edit ArtistEdit) (*models.Artist, error) {
	isPlus, err := services.IsPlus(ctx)
	if err != nil {
		return nil, err
	}

	namesake, err := repositories.FindOtherArtistWithName(ctx, *artist, edit.Name, isPlus)
	if namesake != nil || err != nil {
		return namesake, err
	}

	err = model.Update(ctx, artist, db.Values{
		"name":        edit.Name,
		"image":       images.StoreReplacement(ctx, edit.Image),
		"description": sanitizedDescription(edit.Description),
	})
	if err != nil {
		return nil, err
	}

	return nil, announceLibraryChangeOfOwner(ctx, artist.UserID)
}

// MergeArtists moves the source's songs, albums, favorites, ratings, radios and tags to the target and deletes the
// source. An album named like one of the target's merges into it.
func MergeArtists(ctx context.Context, source, target models.Artist) error {
	err := retryConflicts(ctx, func() error {
		return db.Transaction(ctx, func(ctx context.Context) error {
			return mergeArtist(ctx, source, target)
		})
	})
	if err != nil {
		return err
	}

	if err := MarkChanged(ctx); err != nil {
		return err
	}

	return announceLibraryChangeOfOwner(ctx, target.UserID)
}

func mergeArtist(ctx context.Context, source, target models.Artist) error {
	if err := repositories.LockArtist(ctx, source.ID); err != nil {
		return err
	}

	if err := mergeAlbumsNamedAlike(ctx, source, target); err != nil {
		return err
	}

	changes := db.Values{"artist_id": target.ID, "artist_name": target.Name()}
	if _, err := model.Related[models.Album](&source, "albums").Update(ctx, changes); err != nil {
		return err
	}

	if _, err := model.Related[models.Song](&source, "songs").Update(ctx, changes); err != nil {
		return err
	}

	if err := transferFavoritesAndRatings[models.Artist](ctx, source.ID, target.ID); err != nil {
		return err
	}

	if err := transferRadios(ctx, source, target); err != nil {
		return err
	}

	if err := tags.Transfer(ctx, &source, &target); err != nil {
		return err
	}

	if err := model.Delete(ctx, &source); err != nil {
		return err
	}

	return syncSongsAndAlbumsOfArtist(ctx, target)
}

// transferRadios keeps the links of the source's radios, except for users who have one of the target too.
func transferRadios(ctx context.Context, source, target models.Artist) error {
	ownerIDs, err := model.Query[models.PlaylistRadio]().WhereEq("artist_id", target.ID).Pluck[int64](ctx, "owner_id")
	if err != nil {
		return err
	}

	_, err = model.Query[models.PlaylistRadio]().
		WhereEq("artist_id", source.ID).
		WhereNotIn("owner_id", ownerIDs).
		Update(ctx, db.Values{"artist_id": target.ID})

	return err
}

func mergeAlbumsNamedAlike(ctx context.Context, source, target models.Artist) error {
	albums, err := repositories.GetAlbumsOfArtistID(ctx, source.ID)
	if err != nil {
		return err
	}

	for _, album := range albums {
		namesake, err := repositories.FindAlbumOfArtistIgnoringCase(ctx, target.ID, album.Name(), album.ID)
		if err != nil {
			return err
		}

		if namesake != nil {
			if err := mergeAlbum(ctx, album, *namesake); err != nil {
				return err
			}
		}
	}

	return nil
}

// CopyArtistNameToSongsAndAlbums updates the name the artist's songs and albums carry.
func CopyArtistNameToSongsAndAlbums(ctx context.Context, artist models.Artist) error {
	name := db.Values{"artist_name": artist.StoredName}

	if _, err := model.Related[models.Song](&artist, "songs").Update(ctx, name); err != nil {
		return err
	}

	if _, err := model.Related[models.Album](&artist, "albums").Update(ctx, name); err != nil {
		return err
	}

	return syncSongsAndAlbumsOfArtist(ctx, artist)
}

func syncSongsAndAlbumsOfArtist(ctx context.Context, artist models.Artist) error {
	return searchindex.SyncAfterCommit(ctx,
		model.Related[models.Song](&artist, "songs"),
		model.Related[models.Album](&artist, "albums"),
	)
}
