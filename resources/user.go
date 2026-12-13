package resources

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strings"

	"go.laravel.com/crypt"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/values"
)

// CurrentUserResource is the user to themselves, with their preferences and sign-in details.
type CurrentUserResource struct {
	Type           string                 `json:"type"`
	ID             *string                `json:"id"`
	Name           string                 `json:"name"`
	Email          string                 `json:"email"`
	Avatar         string                 `json:"avatar"`
	Preferences    values.UserPreferences `json:"preferences"`
	IsProspect     bool                   `json:"is_prospect"`
	SSOProvider    *string                `json:"sso_provider"`
	SSOID          *string                `json:"sso_id"`
	IsAdmin        bool                   `json:"is_admin"`
	Role           enums.Role             `json:"role"`
	Abilities      []string               `json:"abilities"`
	SubsonicAPIKey *string                `json:"subsonic_api_key"`
	TwoFactor      bool                   `json:"two_factor"`
	HasPassword    bool                   `json:"has_password"`
	OrganizationID string                 `json:"organization_id"`
	Permissions    Permissions            `json:"permissions"`
}

// CurrentUser shows no permissions, as nobody manages their own account through the users screen.
func CurrentUser(ctx context.Context, view View) (CurrentUserResource, error) {
	user := view.Viewer.User

	role, err := repositories.GetUserRole(ctx, user)
	if err != nil {
		return CurrentUserResource{}, err
	}

	abilities, err := repositories.GetPermissionsThroughRoles(ctx, user)
	if err != nil {
		return CurrentUserResource{}, err
	}

	preferences := user.Preferences(view.koel.DefaultTranscodeQuality())
	preferences.LastFMSessionKey = decrypted(ctx, preferences.LastFMSessionKey)
	preferences.ListenBrainzToken = decrypted(ctx, preferences.ListenBrainzToken)

	resource := CurrentUserResource{
		Type:           "users",
		ID:             user.PublicID,
		Name:           user.Name,
		Email:          user.Email,
		Avatar:         view.avatarURL(user),
		Preferences:    preferences,
		IsProspect:     user.IsProspect(),
		SSOProvider:    user.SSOProvider,
		SSOID:          user.SSOID,
		IsAdmin:        role == enums.RoleAdmin,
		Role:           role,
		Abilities:      abilities,
		TwoFactor:      user.HasTwoFactorEnabled(),
		HasPassword:    user.Password != nil,
		OrganizationID: user.OrganizationID,
	}
	if user.SubsonicAPIKey != nil {
		resource.SubsonicAPIKey = &user.SubsonicAPIKey.Value
	}

	return resource, nil
}

func decrypted(ctx context.Context, secret *string) *string {
	if secret == nil {
		return nil
	}

	plain, err := crypt.DecryptString(ctx, *secret)
	if err != nil {
		return nil
	}

	return &plain
}

// avatarURL links to the uploaded or remote avatar, or else to the email address's Gravatar.
func (view View) avatarURL(user models.User) string {
	if user.AvatarFile != nil && *user.AvatarFile != "" {
		if avatar := *user.AvatarFile; strings.HasPrefix(avatar, "http://") || strings.HasPrefix(avatar, "https://") {
			return avatar
		}

		return *view.imageURL(user.AvatarFile)
	}

	hash := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(user.Email))))
	query := url.Values{"s": {"192"}, "d": {view.koel.GravatarDefault}}

	return view.koel.GravatarURL + "/" + hex.EncodeToString(hash[:]) + "?" + query.Encode()
}

type RoleResource struct {
	ID          enums.Role `json:"id"`
	Label       string     `json:"label"`
	Level       int        `json:"level"`
	IsDefault   bool       `json:"is_default"`
	Description string     `json:"description"`
}

func Role(role enums.Role) RoleResource {
	return RoleResource{
		ID:          role,
		Label:       role.Label(),
		Level:       role.Level(),
		IsDefault:   role.IsDefault(),
		Description: role.Description(false),
	}
}

func Roles(roles []enums.Role) []RoleResource {
	return mapTo(roles, Role)
}
