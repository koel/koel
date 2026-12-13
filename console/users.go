package console

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/login"
	"app/services/tokens"
	"app/services/users"
)

type ShowSubsonicAPIKey struct{}

func (*ShowSubsonicAPIKey) Name() string        { return "koel:subsonic:apikey" }
func (*ShowSubsonicAPIKey) Description() string { return "Show a user's Subsonic API key" }

func (*ShowSubsonicAPIKey) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "email", Description: "The user's email", Required: true}}
}

func (*ShowSubsonicAPIKey) Run(ctx context.Context, c *console.Console) error {
	user, err := requireUserByEmail(ctx, c, c.Args[0])
	if err != nil {
		return err
	}

	if user.SubsonicAPIKey != nil {
		c.Line(user.SubsonicAPIKey.Value)
	}

	return nil
}

type SetUserRole struct{}

func (*SetUserRole) Name() string        { return "koel:admin:set-user-role" }
func (*SetUserRole) Description() string { return "Set a user's role" }

func (*SetUserRole) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "email", Description: "The user's email", Required: true}}
}

func (*SetUserRole) Run(ctx context.Context, c *console.Console) error {
	user, err := requireUserByEmail(ctx, c, c.Args[0])
	if err != nil {
		return err
	}

	isPlus, err := services.IsPlus(ctx)
	if err != nil {
		return err
	}

	var choices []console.Item[enums.Role]
	for _, role := range enums.RoleAdmin.Assignable(isPlus) {
		choices = append(choices, console.Item[enums.Role]{Value: role, Label: role.Label()})
	}

	currentRole, err := repositories.GetUserRole(ctx, user)
	if err != nil {
		return err
	}

	var options []console.Option
	if currentRole.IsAvailable(isPlus) {
		options = append(options, console.Default(currentRole))
	}

	role, err := c.Select(ctx, "What role should the user have?", choices, options...)
	if err != nil {
		return err
	}

	if err := users.ChangeRole(ctx, user, role); err != nil {
		return err
	}

	c.Infof("The user's role has been set to '%s'.", role)

	return nil
}

type ChangePassword struct{}

func (*ChangePassword) Name() string        { return "koel:admin:change-password" }
func (*ChangePassword) Description() string { return "Change a user's password" }

func (*ChangePassword) Arguments() []laravel.Argument {
	return []laravel.Argument{{
		Name:        "email",
		Description: "The user's email. If empty, will get the default admin user.",
	}}
}

func (*ChangePassword) Run(ctx context.Context, c *console.Console) error {
	user, err := userToChangePasswordOf(ctx, c)
	if err != nil {
		return err
	}

	c.Linef("Changing the user's password (ID: %d, email: %s)", user.ID, user.Email)

	password, err := askForPassword(ctx, c)
	if err != nil {
		return err
	}

	if err := login.ChangePassword(ctx, &user, password); err != nil {
		return err
	}

	if err := tokens.DestroyAll(ctx, user); err != nil {
		return err
	}

	c.Line("Alrighty, the new password has been saved. Enjoy!")

	return nil
}

func userToChangePasswordOf(ctx context.Context, c *console.Console) (models.User, error) {
	if len(c.Args) == 0 {
		return users.GetOrCreateFirstAdmin(ctx)
	}

	return requireUserByEmail(ctx, c, c.Args[0])
}

func askForPassword(ctx context.Context, c *console.Console) (string, error) {
	for {
		password, err := c.Secret(ctx, "Your desired password", console.Required())
		if err != nil {
			return "", err
		}

		confirmation, err := c.Secret(ctx, "Again, just to be sure")
		if err != nil {
			return "", err
		}

		if password == confirmation {
			return password, nil
		}

		c.Error("The passwords do not match. Try again maybe?")
	}
}

func requireUserByEmail(ctx context.Context, c *console.Console, email string) (models.User, error) {
	user, err := repositories.FindUserByEmail(ctx, email)
	if err != nil {
		return models.User{}, err
	}

	if user == nil {
		c.Error("The user account cannot be found.")

		return models.User{}, console.Exit(1)
	}

	return *user, nil
}
