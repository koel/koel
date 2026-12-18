package users

import (
	"context"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
)

// KoelRules let a manager manage someone else in their organization whose role theirs may manage, and whoever has
// the permission manage the settings.
type KoelRules struct{}

func (KoelRules) ManagesUser(_ context.Context, manager models.User, managerRole enums.Role, target models.User, targetRole enums.Role) (bool, error) {
	return target.ID != manager.ID && target.OrganizationID == manager.OrganizationID && managerRole.CanManage(targetRole), nil
}

func (KoelRules) ManagesSettings(ctx context.Context, user models.User) (bool, error) {
	return repositories.UserHasPermission(ctx, user, enums.ManageSettings)
}

// RulesOf gives the user rules of the app running Koel, or Koel's own.
func RulesOf(ctx context.Context) services.UserRules {
	if rules := services.From(ctx).UserRules; rules != nil {
		return rules
	}

	return KoelRules{}
}
