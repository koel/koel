package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/repositories"
)

// AccessPodcast lets the user play a podcast once they subscribe to it.
func AccessPodcast(podcast *models.Podcast) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		return denyUnless(repositories.IsSubscribedToPodcast(ctx, *user, podcast.ID))
	}
}

func ViewPodcast(podcast *models.Podcast) auth.Ability[models.User] {
	return AccessPodcast(podcast)
}

func CreatePodcast() auth.Ability[models.User] {
	return notGuest
}

func notGuest(ctx context.Context, user *models.User) error {
	guest, err := isGuest(ctx, user)

	return denyUnless(!guest, err)
}
