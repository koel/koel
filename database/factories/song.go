package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Song = factory.New(func(fake *factory.Faker) models.Song {
	return models.Song{
		ID:          fake.UUID(),
		StoredTitle: fake.Sentence(),
		Length:      fake.Float(10, 600),
		Path:        "/music/" + fake.Unique().Slug() + ".mp3",
		Mtime:       int64(fake.Number(1_600_000_000, 1_700_000_000)),
	}
}).For("album", Album).For("artist", Artist)

func PublicSong(_ *factory.Faker, song *models.Song) {
	song.IsPublic = true
}

func OwnedBy(owner models.User) func(*factory.Faker, *models.Song) {
	return func(_ *factory.Faker, song *models.Song) {
		song.OwnerID = new(owner.ID)
	}
}
