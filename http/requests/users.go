package requests

import (
	"context"
	"fmt"

	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/users"
	"app/values"
)

// AssignableRole is the role of that name if the license offers it and the logged-in user may give it. Validated input
// reaches it, so a form's other errors show first.
func AssignableRole(r *web.Request, name string) (enums.Role, error) {
	role, err := enums.ParseRole(name)
	if err != nil {
		return "", invalidRole("The selected role is invalid.")
	}

	isPlus, err := services.IsPlus(r)
	if err != nil {
		return "", err
	}

	if !role.IsAvailable(isPlus) {
		return "", invalidRole(fmt.Sprintf("Invalid role %s.", role))
	}

	ownRole, err := repositories.GetUserRole(r, *r.User[models.User]())
	if err != nil {
		return "", err
	}

	if !ownRole.CanManage(role) {
		return "", invalidRole(fmt.Sprintf("The role %s is not manageable by the current user's role %s.", role, ownRole))
	}

	return role, nil
}

func invalidRole(message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: "role", Messages: []string{message}}}}
}

type StoreUser struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (input *StoreUser) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Name, rule.Required),
		rule.Field(&input.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&input.Password, rule.Required, NewPassword, hash.Password),
		rule.Field(&input.Role, rule.Required),
	)
}

func (input *StoreUser) Details(role enums.Role) users.NewUser {
	return users.NewUser{Name: input.Name, Email: input.Email, Password: input.Password, Role: role}
}

type UpdateUser struct {
	Name     string  `json:"name"`
	Email    string  `json:"email"`
	Password *string `json:"password"`
	Role     string  `json:"role"`
}

func (input *UpdateUser) Rules(r *web.Request) (validation.Rules, error) {
	target, err := repositories.GetUserByPublicID(r, r.PathValue("user"))

	return validation.For(input,
		rule.Field(&input.Name, rule.Required),
		rule.Field(&input.Email, rule.Required, rule.Email, model.Unique[models.User]().Ignore(target.ID)),
		rule.Field(&input.Password, NewPassword, hash.Password),
		rule.Field(&input.Role, rule.Required),
	), err
}

func (input *UpdateUser) Details(role enums.Role) users.UserUpdate {
	return users.UserUpdate{Name: input.Name, Email: input.Email, Password: input.Password, Role: role}
}

type InviteUsers struct {
	Emails []string `json:"emails"`
	Role   string   `json:"role"`
}

func (input *InviteUsers) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Emails, rule.When(input.Emails == nil, rule.Required), rule.Each(
			rule.Required,
			rule.Email,
			model.Unique[models.User]("email").Message("The email is already registered."),
		)),
		rule.Field(&input.Role, rule.Required),
	)
}

type RevokeInvitation struct {
	Email string `json:"email"`
}

func (input *RevokeInvitation) Rules(r *web.Request) (validation.Rules, error) {
	organizationID := r.User[models.User]().OrganizationID
	outsideOrganization := model.Unique[models.User]().
		WhereGroup(func(users *model.Builder[models.User]) *model.Builder[models.User] {
			return users.WhereNe("organization_id", organizationID)
		})

	return validation.For(input, rule.Field(&input.Email, rule.Required, rule.Email, outsideOrganization)), nil
}

type InvitationToken struct {
	Token string `json:"token"`
}

func (input *InvitationToken) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Token, rule.Required))
}

type AcceptInvitation struct {
	Name     string `json:"name"`
	Token    string `json:"token"`
	Password string `json:"password"`
}

func (input *AcceptInvitation) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Name, rule.Required),
		rule.Field(&input.Token, rule.Required),
		rule.Field(&input.Password, rule.Required, NewPassword, hash.Password),
	)
}

type UpdateProfile struct {
	Name   string                        `json:"name"`
	Email  string                        `json:"email"`
	Avatar validation.Sometimes[*string] `json:"avatar"`
}

func (input *UpdateProfile) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(input,
		rule.Field(&input.Name, rule.Required),
		rule.Field(&input.Email, rule.Required, rule.Email, model.Unique[models.User]().Ignore(r.User[models.User]().ID)),
		rule.Field(&input.Avatar, rule.StartsWith("data:image/")),
	), nil
}

func (input *UpdateProfile) Details() users.ProfileUpdate {
	return users.ProfileUpdate{Name: input.Name, Email: input.Email, Avatar: input.Avatar}
}

type UpdatePreference struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

func (input *UpdatePreference) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Key, rule.Required, customizablePreference))
}

var customizablePreference = rule.Func(func(ctx context.Context, field validation.Field) error {
	if !services.From(ctx).CustomPreferences.IsCustomizable(field.String()) {
		return field.Fail("Invalid or uncustomizable user preference key.")
	}

	return nil
})

const highestGain = 20.0

type StoreEqualizerPreset struct {
	Name   string     `json:"name"`
	Preamp *float64   `json:"preamp"`
	Gains  []*float64 `json:"gains"`
}

func (input *StoreEqualizerPreset) Rules() validation.Rules {
	withinRange := rule.Between(-highestGain, highestGain)

	return validation.For(input,
		rule.Field(&input.Name, rule.Required),
		rule.Field(&input.Preamp, rule.Required, withinRange),
		rule.Field(&input.Gains, rule.Required, rule.Min(10), rule.Max(10), rule.Each(rule.Required, withinRange)),
	)
}

func (input *StoreEqualizerPreset) Preset() values.EqualizerPreset {
	preset := values.EqualizerPreset{Name: &input.Name, Preamp: *input.Preamp}
	for i, gain := range input.Gains {
		preset.Gains[i] = *gain
	}

	return preset
}
