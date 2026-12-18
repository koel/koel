package services

import (
	"context"

	"app/enums"
	"app/models"
)

// UserRules decide what a user may do with other users and with the settings.
type UserRules interface {
	// ManagesUser is whether the manager, who has the permission to manage users, may edit or delete the target.
	ManagesUser(ctx context.Context, manager models.User, managerRole enums.Role, target models.User, targetRole enums.Role) (bool, error)

	ManagesSettings(ctx context.Context, user models.User) (bool, error)
}
