package users

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/library"
	"app/services/listeningsessions"
	"app/services/playlists"
	"app/services/podcasts"
	"app/services/radiostations"
	"app/services/searchindex"
	"app/services/tokens"
)

// InvitationLifetime is how long an invitation can be accepted.
const InvitationLifetime = 7 * 24 * time.Hour

const (
	demoUserDomain   = "demo.koel.dev"
	demoUserLifetime = 7 * 24 * time.Hour
)

// RequestDeletion signs the user out at once. The rest goes in the background, as a large library takes a while.
func RequestDeletion(ctx context.Context, user *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, user, db.Values{"deletion_requested_at": date.Now(ctx)}); err != nil {
			return err
		}

		if err := tokens.DestroyAll(ctx, *user); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.UserDeletionRequested{User: *user})
	})
}

// Delete hands the user's scanned songs over to another admin, then deletes the user with their uploads, their
// playlists, their radio stations, the podcasts nobody else subscribes to, and the rest. The Listen Together sessions
// they host end. It can run again after it stopped halfway.
func Delete(ctx context.Context, user models.User) error {
	if err := listeningsessions.RemoveUser(ctx, user); err != nil {
		return err
	}

	if err := library.HandOverScannedLibraryOf(ctx, user); err != nil {
		return err
	}

	if err := library.DeleteSongsOwnedBy(ctx, user); err != nil {
		return err
	}

	if err := playlists.DeleteOwnedBy(ctx, user); err != nil {
		return err
	}

	if err := radiostations.DeleteOwnedBy(ctx, user); err != nil {
		return err
	}

	if err := podcasts.UnsubscribeFromAll(ctx, user); err != nil {
		return err
	}

	return DeleteRecord(ctx, user)
}

// DeleteRecord deletes the user with the rows that no foreign key deletes along.
func DeleteRecord(ctx context.Context, user models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := tokens.DestroyAll(ctx, user); err != nil {
			return err
		}

		if _, err := model.Query[models.Favorite]().WhereEq("user_id", user.ID).Delete(ctx); err != nil {
			return err
		}

		for _, relationship := range []string{"roles", "permissions"} {
			if _, err := model.Sync(ctx, &user, relationship, []int64{}); err != nil {
				return err
			}
		}

		library, err := repositories.GetLibraryDeletedAlongWithUser(ctx, user)
		if err != nil {
			return err
		}

		if err := model.Delete(ctx, &user); err != nil {
			return err
		}

		return searchindex.SyncAfterCommit(ctx, library.Songs, library.Albums, library.Artists, library.RadioStations)
	})
}

// Prune deletes prospects whose invitation ran out, and on the demo, accounts idle for a week.
func Prune(ctx context.Context) error {
	now := date.Now(ctx)

	prunable, err := repositories.GetProspectsInvitedBefore(ctx, now.Add(-InvitationLifetime))
	if err != nil {
		return err
	}

	if services.From(ctx).Koel.IsDemo {
		idle, err := repositories.GetUsersOfEmailDomainInactiveSince(ctx, demoUserDomain, now.Add(-demoUserLifetime))
		if err != nil {
			return err
		}
		prunable = append(prunable, idle...)
	}

	for _, user := range prunable {
		if err := Delete(ctx, user); err != nil {
			return err
		}
	}

	return nil
}
