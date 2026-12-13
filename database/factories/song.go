package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Song = factory.New(func(fake *factory.Faker) models.Song {
	return models.Song{
		Title:      fake.Sentence(),
		AlbumName:  fake.Words(3),
		ArtistName: fake.Name(),
		Length:     fake.Float(30, 600),
		Track:      new(int64(fake.Number(1, 20))),
		Disc:       1,
		Path:       "/music/" + fake.Unique().Word() + ".mp3",
		Mtime:      fake.Now().Unix(),
		FileSize:   int64(fake.Number(1_000_000, 20_000_000)),
	}
}).For("album", Album).For("artist", Artist)
