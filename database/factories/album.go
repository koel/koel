package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Album = factory.New(func(fake *factory.Faker) models.Album {
	return models.Album{ID: lowerULID(fake), StoredName: fake.Sentence()}
}).For("artist", Artist).For("user", User)
