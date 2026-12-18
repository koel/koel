// Package repositories holds the queries that read models.
package repositories

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
)

func CountUsers(ctx context.Context) (int, error) {
	return model.Query[models.User]().Count(ctx)
}

func FindUser(ctx context.Context, id int64) (*models.User, error) {
	return optional(model.Query[models.User]().Find(ctx, id))
}

func FindUserByEmail(ctx context.Context, email string) (*models.User, error) {
	return optional(model.Query[models.User]().WhereEq("email", email).First(ctx))
}

func FindUserBySubsonicAPIKeyHash(ctx context.Context, hash string) (*models.User, error) {
	return optional(model.Query[models.User]().WhereEq("subsonic_api_key_hash", hash).First(ctx))
}

func FindUserByEmailInOrganization(ctx context.Context, email, organizationID string) (*models.User, error) {
	return optional(model.Query[models.User]().
		WhereEq("email", email).
		WhereEq("organization_id", organizationID).
		First(ctx))
}

func GetUsersByIDs(ctx context.Context, ids []int64) (map[int64]models.User, error) {
	users, err := model.Query[models.User]().WhereIn("id", ids).Get(ctx)

	return keyBy(users, func(user models.User) int64 { return user.ID }), err
}

func GetUserByPublicID(ctx context.Context, publicID string) (models.User, error) {
	return orModelNotFound(model.Query[models.User]().WhereEq("public_id", strings.ToLower(publicID)).First(ctx))
}

// GetUserByRouteKey finds the user by the public ID a route names, in any case, and fails as route binding does.
func GetUserByRouteKey(ctx context.Context, publicID string) (models.User, error) {
	return model.Query[models.User]().WhereEq("public_id", strings.ToLower(publicID)).First(ctx)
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
	roles, err := model.Related[models.Role](&user, "roles").Get(ctx)

	return models.SoleRole(roles), err
}

// UserHasPermission reports whether the user holds the permission directly or through a role.
func UserHasPermission(ctx context.Context, user models.User, permission enums.Permission) (bool, error) {
	direct, err := model.Related[models.Permission](&user, "permissions").WhereEq("name", string(permission)).Exists(ctx)
	if direct || err != nil {
		return direct, err
	}

	return model.Related[models.Role](&user, "roles").
		HasWhere("permissions", func(permissions *model.Builder[models.Permission]) *model.Builder[models.Permission] {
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

// GetUsersInOrganization loads each user's roles.
func GetUsersInOrganization(ctx context.Context, organizationID string) ([]models.User, error) {
	return model.Query[models.User]().WhereEq("organization_id", organizationID).With("roles").OrderBy("id").Get(ctx)
}

// FindProspectByToken finds no one once the invitation has expired.
func FindProspectByToken(ctx context.Context, token string, invitedSince time.Time) (*models.User, error) {
	return optional(model.Query[models.User]().
		WhereEq("invitation_token", token).
		WhereGe("invited_at", invitedSince).
		First(ctx))
}

func GetProspectsInvitedBefore(ctx context.Context, invitedBefore time.Time) ([]models.User, error) {
	return model.Query[models.User]().
		WhereNotNull("invitation_token").
		WhereLt("invited_at", invitedBefore).
		Get(ctx)
}

// GetUsersOfEmailDomainInactiveSince is the users with an address of the domain who signed up before then and have
// played nothing since.
func GetUsersOfEmailDomainInactiveSince(ctx context.Context, domain string, since time.Time) ([]models.User, error) {
	played := db.Table("interactions").
		WhereColumn("interactions.user_id", "=", "users.id").
		WhereGe("interactions.last_played_at", since)

	return model.Query[models.User]().
		WhereLe("created_at", since).
		WhereLike("email", "%@"+domain, false).
		WhereNotExists(played).
		Get(ctx)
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

func GetPersonalAccessTokensByIDs(ctx context.Context, ids []int64) (map[int64]models.PersonalAccessToken, error) {
	tokens, err := model.Query[models.PersonalAccessToken]().WhereIn("id", ids).Get(ctx)

	return keyBy(tokens, func(token models.PersonalAccessToken) int64 { return token.ID }), err
}

func FindPersonalAccessTokenByHash(ctx context.Context, hash string) (*models.PersonalAccessToken, error) {
	return optional(model.Query[models.PersonalAccessToken]().WhereEq("token", hash).First(ctx))
}
