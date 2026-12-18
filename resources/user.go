package resources

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/crypt"

	"app/enums"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/services"
	"app/values"
)

// UserResource is a user as others see them, with details of their own only for the viewer.
type UserResource struct {
	Type        string      `json:"type"`
	ID          *string     `json:"id"`
	Name        string      `json:"name"`
	Email       string      `json:"email"`
	Avatar      string      `json:"avatar"`
	IsProspect  bool        `json:"is_prospect"`
	SSOProvider *string     `json:"sso_provider"`
	SSOID       *string     `json:"sso_id"`
	IsAdmin     bool        `json:"is_admin"`
	Role        enums.Role  `json:"role"`
	Permissions Permissions `json:"permissions"`
	*CurrentUserDetails
}

// CurrentUserDetails are the user's preferences, abilities and sign-in details.
type CurrentUserDetails struct {
	Preferences    PreferencesResource `json:"preferences"`
	Abilities      []string            `json:"abilities"`
	SubsonicAPIKey *string             `json:"subsonic_api_key"`
	TwoFactor      bool                `json:"two_factor"`
	HasPassword    bool                `json:"has_password"`
	OrganizationID string              `json:"organization_id"`
}

type PreferencesResource struct {
	values.UserPreferences
	Custom map[string]any `json:",embed"`
}

// CurrentUser is the viewer as they are now, which may be later than the view. Nobody manages their own account through the users screen, so it shows no permissions.
func CurrentUser(ctx context.Context, user models.User, view View) (UserResource, error) {
	role, err := repositories.GetUserRole(ctx, user)
	if err != nil {
		return UserResource{}, err
	}

	return userWithRole(ctx, user, role, false, view)
}

// Users shows users loaded with their roles.
func Users(ctx context.Context, users []models.User, view View) ([]UserResource, error) {
	rights, err := policies.UserRightsOf(ctx, view.Viewer.User)
	if err != nil {
		return nil, err
	}

	shown := make([]UserResource, len(users))
	for i, user := range users {
		role := models.SoleRole(user.Roles)
		isManaged, err := rights.Manages(ctx, user, role)
		if err != nil {
			return nil, err
		}

		if shown[i], err = userWithRole(ctx, user, role, isManaged, view); err != nil {
			return nil, err
		}
	}

	return shown, nil
}

func userWithRole(ctx context.Context, user models.User, role enums.Role, isManaged bool, view View) (UserResource, error) {
	resource := UserResource{
		Type:        "users",
		ID:          user.PublicID,
		Name:        user.Name,
		Email:       user.Email,
		Avatar:      view.avatarURL(user),
		IsProspect:  user.IsProspect(),
		SSOProvider: user.SSOProvider,
		SSOID:       user.SSOID,
		IsAdmin:     role == enums.RoleAdmin,
		Role:        role,
		Permissions: Permissions{Edit: isManaged, Delete: isManaged},
	}
	if user.ID != view.Viewer.ID {
		return resource, nil
	}

	details, err := currentUserDetails(ctx, user, view)
	resource.CurrentUserDetails = &details

	return resource, err
}

func currentUserDetails(ctx context.Context, user models.User, view View) (CurrentUserDetails, error) {
	abilities, err := abilitiesOf(ctx, user)
	if err != nil {
		return CurrentUserDetails{}, err
	}

	preferences := user.Preferences(services.From(ctx).Streaming.BitRate())
	preferences.LastFMSessionKey = decrypted(ctx, preferences.LastFMSessionKey)
	preferences.ListenBrainzToken = decrypted(ctx, preferences.ListenBrainzToken)

	details := CurrentUserDetails{
		Preferences: PreferencesResource{
			UserPreferences: preferences,
			Custom:          user.CustomPreferences(services.From(ctx).CustomPreferences),
		},
		Abilities:      abilities,
		TwoFactor:      user.HasTwoFactorEnabled(),
		HasPassword:    user.Password != nil,
		OrganizationID: user.OrganizationID,
	}
	if user.SubsonicAPIKey != nil {
		details.SubsonicAPIKey = &user.SubsonicAPIKey.Value
	}

	return details, nil
}

// UserProspectResource is someone invited who hasn't accepted yet.
type UserProspectResource struct {
	Type       string     `json:"type"`
	ID         *string    `json:"id"`
	Name       string     `json:"name"`
	Email      string     `json:"email"`
	Avatar     string     `json:"avatar"`
	Role       enums.Role `json:"role"`
	IsProspect bool       `json:"is_prospect"`
}

func UserProspect(prospect models.User, role enums.Role, view View) UserProspectResource {
	return UserProspectResource{
		Type:       "users",
		ID:         prospect.PublicID,
		Name:       prospect.Name,
		Email:      prospect.Email,
		Avatar:     view.avatarURL(prospect),
		Role:       role,
		IsProspect: prospect.IsProspect(),
	}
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

func roleResource(role enums.Role, isPlus bool) RoleResource {
	return RoleResource{
		ID:          role,
		Label:       role.Label(),
		Level:       role.Level(),
		IsDefault:   role.IsDefault(),
		Description: role.Description(isPlus),
	}
}

func AssignableRoles(role enums.Role, isPlus bool) []RoleResource {
	return mapTo(role.Assignable(isPlus), func(assignable enums.Role) RoleResource {
		return roleResource(assignable, isPlus)
	})
}

// abilitiesOf lists managing the settings as the app's user rules decide, when it has its own.
func abilitiesOf(ctx context.Context, user models.User) ([]string, error) {
	abilities, err := repositories.GetPermissionsThroughRoles(ctx, user)
	rules := services.From(ctx).UserRules
	if err != nil || rules == nil {
		return abilities, err
	}

	managesSettings, err := rules.ManagesSettings(ctx, user)
	abilities = slices.DeleteFunc(abilities, func(ability string) bool { return ability == string(enums.ManageSettings) })
	if managesSettings {
		abilities = append(abilities, string(enums.ManageSettings))
		slices.Sort(abilities)
	}

	return abilities, err
}
