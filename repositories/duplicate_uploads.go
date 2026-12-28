package repositories

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// GetDuplicateUploadsOfUser is the latest first, with the songs they duplicate.
func GetDuplicateUploadsOfUser(ctx context.Context, user models.User) ([]models.DuplicateUpload, error) {
	return model.Query[models.DuplicateUpload]().
		WhereEq("user_id", user.ID).
		With("existing_song").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Get(ctx)
}

// FindDuplicateUpload finds the upload with its uploader.
func FindDuplicateUpload(ctx context.Context, id string) (*models.DuplicateUpload, error) {
	return optional(model.Query[models.DuplicateUpload]().With("user").Find(ctx, id))
}

func HasDuplicateUploadAt(ctx context.Context, location string) (bool, error) {
	return model.Query[models.DuplicateUpload]().WhereEq("location", location).Exists(ctx)
}

func GetDuplicateUploadsCreatedBefore(ctx context.Context, moment time.Time) ([]models.DuplicateUpload, error) {
	return model.Query[models.DuplicateUpload]().WhereLt("created_at", moment).Get(ctx)
}

// FindSongOfOwnerByHash finds the owner's song whose file has any of the hashes.
func FindSongOfOwnerByHash(ctx context.Context, owner models.User, hashes []string) (*models.Song, error) {
	return optional(model.Query[models.Song]().WhereEq("owner_id", owner.ID).WhereIn("hash", hashes).First(ctx))
}

func GetLocalSongsOfOwnerWithoutHash(ctx context.Context, owner models.User, fileSize int64) ([]models.Song, error) {
	return localSongs().WhereEq("owner_id", owner.ID).WhereNull("hash").WhereEq("file_size", fileSize).Get(ctx)
}
