package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

var Organization = factory.New(func(fake *factory.Faker) models.Organization {
	return models.Organization{ID: lowerULID(fake), Name: fake.Company()}
})

func lowerULID(fake *factory.Faker) string {
	return strings.ToLower(fake.ULID())
}
