package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Album = factory.New(func(fake *factory.Faker) models.Album {
	return models.Album{
		Name:       fake.Words(3),
		ArtistName: fake.Name(),
		Year:       new(int64(fake.Number(1960, 2026))),
	}
}).For("artist", Artist)
