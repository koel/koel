package factories

import (
	"go.laravel.com/factory"

	"app/enums"
	"app/models"
)

var Genre = factory.New(func(fake *factory.Faker) models.Genre {
	return models.Genre{PublicID: fake.ULID(), Name: fake.Unique().Word()}
})

var Tag = factory.New(func(fake *factory.Faker) models.Tag {
	return models.Tag{Name: fake.Unique().Word()}
}).For(User, "user")

var Folder = factory.New(func(fake *factory.Faker) models.Folder {
	return models.Folder{ID: fake.UUID(), Path: "/music/" + fake.Unique().Slug()}
})

var Transcode = factory.New(func(fake *factory.Faker) models.Transcode {
	return models.Transcode{
		ID:       fake.UUID(),
		BitRate:  int64(fake.Pick(128, 192, 256, 320)),
		Location: "/transcodes/" + fake.Unique().Slug() + ".m4a",
		Hash:     fake.Alphanumeric(32),
	}
}).For(Song, "song")

var DuplicateUpload = factory.New(func(fake *factory.Faker) models.DuplicateUpload {
	return models.DuplicateUpload{
		ID:       fake.UUID(),
		Location: "/uploads/" + fake.Unique().Slug() + ".mp3",
		Storage:  enums.LocalStorage,
	}
}).For(User, "user")

var ScannedFile = factory.New(func(fake *factory.Faker) models.ScannedFile {
	path := "/music/" + fake.Unique().Slug() + ".mp3"

	return models.ScannedFile{ScanID: fake.UUID(), Path: path, PathHash: fake.Alphanumeric(32), Type: string(enums.ScanSuccess)}
})
