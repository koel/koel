package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Artist = factory.New(func(fake *factory.Faker) models.Artist {
	return models.Artist{ID: fake.ULID(), StoredName: fake.Name()}
}).For(User, "user")
