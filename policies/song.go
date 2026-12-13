package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"

	"app/enums"
	"app/models"
	"app/repositories"
)

func AccessSong(song *models.Song) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		accessible, err := canAccessSong(ctx, user, song)
		if err != nil {
			return err
		}

		return auth.Allow(accessible)
	}
}

// StreamSong lets members of a Listen Together session also play the songs queued in it.
func StreamSong(song *models.Song) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		accessible, err := canAccessSong(ctx, user, song)
		if accessible || err != nil {
			return err
		}

		queued, err := repositories.IsSongQueuedForSessionMember(ctx, song.ID, *user, date.Now(ctx))
		if err != nil {
			return err
		}

		return auth.Allow(queued)
	}
}

func DownloadSong(song *models.Song) auth.Ability[models.User] {
	return AccessSong(song)
}

func OwnSong(song *models.Song) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(song.BelongsToUser(*user))
	}
}

// EditSong lets anyone who manages songs edit them in the community edition, and only the owner on Koel Plus.
func EditSong(song *models.Song) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		plus, err := isPlus(ctx)
		if err != nil {
			return err
		}

		if plus {
			return auth.Allow(song.BelongsToUser(*user))
		}

		manages, err := hasPermission(ctx, user, enums.ManageSongs)
		if err != nil {
			return err
		}

		return auth.Allow(manages)
	}
}

func DeleteSong(song *models.Song) auth.Ability[models.User] {
	return EditSong(song)
}

func canAccessSong(ctx context.Context, user *models.User, song *models.Song) (bool, error) {
	plus, err := isPlus(ctx)
	if !plus || err != nil {
		return !plus, err
	}

	return repositories.IsSongAccessibleBy(ctx, *song, *user)
}
