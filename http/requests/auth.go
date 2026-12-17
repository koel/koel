package requests

import (
	"net/http"

	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/twofactor"
)

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (input *Credentials) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Email, rule.Required, rule.Email),
		rule.Field(&input.Password, rule.Required),
	)
}

type Code struct {
	Code string `json:"code"`
}

func (input *Code) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Code, rule.Required))
}

// VerifiedTwoFactorUser is the user, when the input has a valid code from their authenticator app or a recovery code.
func VerifiedTwoFactorUser(r *web.Request) (*models.User, error) {
	input, err := r.Validate[Code]()
	if err != nil {
		return nil, err
	}

	user := r.User[models.User]()

	verified, err := twofactor.Verify(r, user, input.Code)
	if err != nil {
		return nil, err
	}

	if !verified {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Invalid code.")
	}

	return user, nil
}

type TwoFactorChallenge struct {
	LoginToken string `json:"login_token"`
	Code       string `json:"code"`
}

func (input *TwoFactorChallenge) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.LoginToken, rule.Required),
		rule.Field(&input.Code, rule.Required),
	)
}

type OneTimeTokenLogin struct {
	Token *string `json:"token"`
}

type ForgotPassword struct {
	Email string `json:"email"`
}

func (input *ForgotPassword) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Email, rule.Required, rule.Email))
}

type ResetPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (input *ResetPassword) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Token, rule.Required),
		rule.Field(&input.Email, rule.Required, rule.Email),
		rule.Field(&input.Password, rule.Required, NewPassword, hash.Password),
	)
}

type ChangePassword struct {
	CurrentPassword *string `json:"current_password"`
	NewPassword     string  `json:"new_password"`
}

func (input *ChangePassword) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.NewPassword, rule.Required, NewPassword, hash.Password))
}

type PasskeyLogin struct {
	LoginToken string         `json:"login_token"`
	Credential map[string]any `json:"credential"`
}

func (input *PasskeyLogin) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.LoginToken, rule.Required),
		rule.Field(&input.Credential, rule.Required),
	)
}

// PasskeyRegistrationOptions confirms who's asking with a passkey, or with the password and two-factor code.
type PasskeyRegistrationOptions struct {
	Credential map[string]any `json:"credential"`
	Password   *string        `json:"password"`
	Code       *string        `json:"code"`
}

type StorePasskey struct {
	Name       string         `json:"name"`
	Credential map[string]any `json:"credential"`
}

func (input *StorePasskey) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Name, rule.Required, rule.Max(255)),
		rule.Field(&input.Credential, rule.Required),
	)
}
