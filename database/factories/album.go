package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Album = factory.New(func(fake *factory.Faker) models.Album {
	return models.Album{ID: fake.ULID(), StoredName: fake.Sentence()}
}).For(Artist, "artist").For(User, "user")
