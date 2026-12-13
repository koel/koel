package factories

import (
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:     fake.Name(),
		Email:    fake.Unique().Email(),
		Password: new(fake.Password()),
		PublicID: new(fake.UUID()),
	}
}).For("organization", Organization)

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
