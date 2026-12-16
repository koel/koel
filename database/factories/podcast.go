package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Podcast = factory.New(func(fake *factory.Faker) models.Podcast {
	return models.Podcast{
		ID:           fake.UUID(),
		URL:          fake.URL() + "/" + fake.Unique().Slug() + ".xml",
		Link:         fake.URL(),
		Title:        fake.Sentence(),
		Image:        fake.URL() + "/cover.jpg",
		Description:  fake.Paragraph(),
		Language:     "en",
		LastSyncedAt: fake.Now(),
	}
})

var PodcastSubscription = factory.New(func(fake *factory.Faker) models.PodcastSubscription {
	return models.PodcastSubscription{}
}).For(User, "user").For(Podcast, "podcast")
