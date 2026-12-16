package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Interaction = factory.New(func(fake *factory.Faker) models.Interaction {
	return models.Interaction{PlayCount: int64(fake.Number(1, 100)), LastPlayedAt: new(fake.Past(30 * day))}
}).For(User, "user").For(Song, "song")

var Favorite = factory.New(func(fake *factory.Faker) models.Favorite {
	return models.Favorite{}
}).For(User, "user").For(Song, "favoriteable")

var Rating = factory.New(func(fake *factory.Faker) models.Rating {
	return models.Rating{Rating: int64(fake.Number(1, 5))}
}).For(User, "user").For(Song, "rateable")

var Play = factory.New(func(fake *factory.Faker) models.Play {
	return models.Play{PlayedAt: fake.Past(30 * day)}
}).For(User, "user").For(Song, "song")

var HiddenSong = factory.New(func(fake *factory.Faker) models.HiddenSong {
	return models.HiddenSong{}
}).For(User, "user").For(Song, "song")

var QueueState = factory.New(func(fake *factory.Faker) models.QueueState {
	return models.QueueState{}
}).For(User, "user")
