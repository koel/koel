package library

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/models"
	"app/repositories"
	"app/services/broadcasting"
	"app/services/images"
	"app/services/tags"
	"app/support"
)

type AlbumEdit struct {
	Name        string
	Year        *int64
	Cover       validation.Sometimes[*string]
	Description validation.Sometimes[*string]
}

// EditAlbum changes nothing and gives the album that has the name already, when the artist has one, ignoring case.
func EditAlbum(ctx context.Context, album *models.Album, edit AlbumEdit) (*models.Album, error) {
	namesake, err := repositories.FindOtherAlbumWithName(ctx, *album, edit.Name)
	if namesake != nil || err != nil {
		return namesake, err
	}

	err = model.Update(ctx, album, db.Values{
		"name":        edit.Name,
		"year":        edit.Year,
		"cover":       images.StoreReplacement(ctx, edit.Cover),
		"description": sanitizedDescription(edit.Description),
	})
	if err != nil {
		return nil, err
	}

	return nil, announceLibraryChangeOfOwner(ctx, album.UserID)
}

func sanitizedDescription(description validation.Sometimes[*string]) validation.Sometimes[*string] {
	if description.Value != nil {
		description.Value = support.SanitizeRichText(*description.Value)
	}

	return description
}

// MergeAlbums moves the source's songs, favorites, ratings and tags to the target, which keeps its own details, and
// deletes the source.
func MergeAlbums(ctx context.Context, source, target models.Album) error {
	err := retryConflicts(ctx, func() error {
		return db.Transaction(ctx, func(ctx context.Context) error {
			return mergeAlbum(ctx, source, target)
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

func mergeAlbum(ctx context.Context, source, target models.Album) error {
	if err := repositories.LockAlbum(ctx, source.ID); err != nil {
		return err
	}

	_, err := model.Related[models.Song](&source, "songs").
		Update(ctx, db.Values{"album_id": target.ID, "album_name": target.Name()})
	if err != nil {
		return err
	}

	if err := transferFavoritesAndRatings[models.Album](ctx, source.ID, target.ID); err != nil {
		return err
	}

	if err := tags.Transfer(ctx, &source, &target); err != nil {
		return err
	}

	return model.Delete(ctx, &source)
}

// transferFavoritesAndRatings leaves out the ones of users who already have one for the target.
func transferFavoritesAndRatings[T any](ctx context.Context, sourceID, targetID string) error {
	if err := transferMorphRows[models.Favorite](ctx, "favoriteable", model.MorphName[T](), sourceID, targetID); err != nil {
		return err
	}

	return transferMorphRows[models.Rating](ctx, "rateable", model.MorphName[T](), sourceID, targetID)
}

func transferMorphRows[R any](ctx context.Context, name, morphName, sourceID, targetID string) error {
	rowsOf := func(id string) *model.Builder[R] {
		return model.Query[R]().WhereEq(name+"_type", morphName).WhereEq(name+"_id", id)
	}

	userIDs, err := rowsOf(targetID).Pluck[int64](ctx, "user_id")
	if err != nil {
		return err
	}

	_, err = rowsOf(sourceID).WhereNotIn("user_id", userIDs).Update(ctx, db.Values{name + "_id": targetID})
	if err != nil {
		return err
	}

	_, err = rowsOf(sourceID).Delete(ctx)

	return err
}

func announceLibraryChangeOfOwner(ctx context.Context, ownerID int64) error {
	organizationIDs, err := repositories.GetOrganizationIDsOfUsers(ctx, []int64{ownerID})
	if err != nil {
		return err
	}

	for _, organizationID := range organizationIDs {
		if err := broadcasting.AnnounceLibraryChange(ctx, organizationID); err != nil {
			return err
		}
	}

	return nil
}

// AlbumThumbnail is the file name of the album's thumbnail, made again when storage lost it, or empty for an album
// without a cover or with an SVG one.
func AlbumThumbnail(ctx context.Context, album models.Album) (string, error) {
	if !hasRasterCover(album) {
		return "", nil
	}

	thumbnail := images.ThumbnailFileName(*album.Cover)
	exists, err := images.Exists(ctx, &thumbnail)
	if exists || err != nil {
		return thumbnail, err
	}

	return thumbnail, GenerateAlbumThumbnail(ctx, album)
}

// CopyAlbumNameToSongs updates the name the album's songs carry.
func CopyAlbumNameToSongs(ctx context.Context, album models.Album) error {
	_, err := model.Related[models.Song](&album, "songs").
		Update(ctx, db.Values{"album_name": album.StoredName})

	return err
}
