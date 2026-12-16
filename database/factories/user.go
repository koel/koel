package factories

import (
	"context"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
	"app/repositories"
)

// Password is every factory user's password, hashed by PHP Koel as PasswordHash.
const (
	Password     = "password"
	PasswordHash = "$2y$10$Eo4gdbGn6uqPtZmAKZHh4OB2jAenYVthRhnkxDNetagAg2ewU82P."
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:     fake.Name(),
		Email:    fake.Unique().Email(),
		Password: new(PasswordHash),
		PublicID: new(fake.UUID()),
	}
}).For(Organization, "organization")

func WithTwoFactor(secret string, recoveryCodes ...string) func(*factory.Faker, *models.User) {
	return func(fake *factory.Faker, user *models.User) {
		user.TwoFactorSecret = new(crypt.NewEncrypted(secret))
		user.TwoFactorRecoveryCodes = new(crypt.NewEncrypted(recoveryCodes))
		user.TwoFactorConfirmedAt = new(fake.Now().Truncate(time.Second))
	}
}

func InOrganizationOf(member models.User) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		user.OrganizationID = member.OrganizationID
	}
}

// UserWithRole links the user to the role, as spatie/laravel-permission does.
func UserWithRole(role enums.Role) *factory.Factory[models.User] {
	return User.AfterCreating(func(ctx context.Context, user *models.User) error {
		stored, err := repositories.GetRoleByName(ctx, role)
		if err != nil {
			return err
		}

		return model.AttachTo(ctx, user, "roles", stored.ID)
	})
}
