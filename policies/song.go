package policies

import (
	"context"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/date"

	"app/enums"
	"app/models"
	"app/repositories"
)

func AccessSong(song *models.Song) auth.Ability[models.User] {
	return AccessSongs([]models.Song{*song})
}

func AccessSongs(songs []models.Song) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		return denyUnless(canAccessSongs(ctx, user, songs))
	}
}

// StreamSong lets members of a Listen Together session also play the songs queued in it.
func StreamSong(song *models.Song) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		accessible, err := canAccessSongs(ctx, user, []models.Song{*song})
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

func OwnSongs(songs []models.Song) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(ownsSongs(user, songs))
	}
}

// EditSongs lets anyone who manages songs edit them in the community edition, and only the owner on Koel Plus.
func EditSongs(songs []models.Song) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		plus, err := isPlus(ctx)
		if err != nil {
			return err
		}

		if plus {
			return auth.Allow(ownsSongs(user, songs))
		}

		return denyUnless(hasPermission(ctx, user, enums.ManageSongs))
	}
}

func DeleteSongs(songs []models.Song) auth.Ability[models.User] {
	return EditSongs(songs)
}

func ownsSongs(user *models.User, songs []models.Song) bool {
	return !slices.ContainsFunc(songs, func(song models.Song) bool { return !song.BelongsToUser(*user) })
}

func canAccessSongs(ctx context.Context, user *models.User, songs []models.Song) (bool, error) {
	plus, err := isPlus(ctx)
	if !plus || err != nil {
		return !plus, err
	}

	return repositories.AreSongsAccessibleBy(ctx, songs, *user)
}
