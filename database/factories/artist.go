package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Artist = factory.New(func(fake *factory.Faker) models.Artist {
	return models.Artist{ID: lowerULID(fake), StoredName: fake.Name()}
}).For("user", User)
