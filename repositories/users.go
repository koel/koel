// Package repositories holds the queries that read models.
package repositories

import (
	"context"
	"slices"

	"go.laravel.com/model"

	"app/enums"
	"app/models"
)

// FirstUser is the user who has been around the longest.
func FirstUser(ctx context.Context) (models.User, error) {
	return model.Query[models.User]().OrderBy("id").First(ctx)
}

func FindUser(ctx context.Context, id int64) (*models.User, error) {
	return optional(model.Query[models.User]().Find(ctx, id))
}

func FindUserByEmail(ctx context.Context, email string) (*models.User, error) {
	return optional(model.Query[models.User]().WhereEq("email", email).First(ctx))
}

func GetUserByPublicID(ctx context.Context, publicID string) (models.User, error) {
	return model.Query[models.User]().WhereEq("public_id", publicID).First(ctx)
}

// FindUserBySSO finds the user by the SSO account first, then by the email address.
func FindUserBySSO(ctx context.Context, provider, ssoID, email string) (*models.User, error) {
	user, err := optional(model.Query[models.User]().
		WhereEq("sso_provider", provider).
		WhereEq("sso_id", ssoID).
		First(ctx))
	if user != nil || err != nil {
		return user, err
	}

	return FindUserByEmail(ctx, email)
}

// GetUserRole is the user's one role. A user without exactly one known role is a plain user.
func GetUserRole(ctx context.Context, user models.User) (enums.Role, error) {
	names, err := model.Related[models.Role](&user, "roles").Pluck[string](ctx, "name")
	if err != nil || len(names) != 1 {
		return enums.RoleUser, err
	}

	role, err := enums.ParseRole(names[0])
	if err != nil {
		return enums.RoleUser, nil
	}

	return role, nil
}

// UserHasPermission reports whether the user holds the permission directly or through a role.
func UserHasPermission(ctx context.Context, user models.User, permission enums.Permission) (bool, error) {
	direct, err := model.Related[models.Permission](&user, "permissions").WhereEq("name", string(permission)).Exists(ctx)
	if direct || err != nil {
		return direct, err
	}

	return model.Related[models.Role](&user, "roles").
		WhereHas("permissions", func(permissions *model.Builder[models.Permission]) *model.Builder[models.Permission] {
			return permissions.WhereEq("name", string(permission))
		}).
		Exists(ctx)
}

// GetPermissionsThroughRoles is what the user's roles let them do, without permissions given to the user directly.
func GetPermissionsThroughRoles(ctx context.Context, user models.User) ([]string, error) {
	roles, err := model.Related[models.Role](&user, "roles").With("permissions").Get(ctx)
	if err != nil {
		return nil, err
	}

	names := []string{}
	for _, role := range roles {
		for _, permission := range role.Permissions {
			names = append(names, permission.Name)
		}
	}
	slices.Sort(names)

	return slices.Compact(names), nil
}

func GetOrganizationIDsOfUsers(ctx context.Context, userIDs []int64) ([]string, error) {
	return model.Query[models.User]().WhereIn("id", userIDs).Distinct().Pluck[string](ctx, "organization_id")
}

func GetRoleByName(ctx context.Context, role enums.Role) (models.Role, error) {
	return model.Query[models.Role]().WhereEq("name", string(role)).WhereEq("guard_name", "api").First(ctx)
}

func GetPasskeysOfUser(ctx context.Context, user models.User) ([]models.Passkey, error) {
	return model.Related[models.Passkey](&user, "passkeys").OrderBy("id").Get(ctx)
}

func UserHasPasskeys(ctx context.Context, user models.User) (bool, error) {
	return model.Related[models.Passkey](&user, "passkeys").Exists(ctx)
}

func FindPasskeyByCredentialID(ctx context.Context, credentialID string) (*models.Passkey, error) {
	return optional(model.Query[models.Passkey]().WhereEq("credential_id", credentialID).First(ctx))
}

func FindPersonalAccessToken(ctx context.Context, id int64) (*models.PersonalAccessToken, error) {
	return optional(model.Query[models.PersonalAccessToken]().Find(ctx, id))
}

func FindPersonalAccessTokenByHash(ctx context.Context, hash string) (*models.PersonalAccessToken, error) {
	return optional(model.Query[models.PersonalAccessToken]().WhereEq("token", hash).First(ctx))
}
