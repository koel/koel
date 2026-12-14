package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func EndListeningSession(session *models.ListeningSession) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(session.HostID == user.ID)
	}
}
