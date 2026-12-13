package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/enums"
	"app/models"
)

var Playlist = factory.New(func(fake *factory.Faker) models.Playlist {
	return models.Playlist{ID: fake.UUID(), Name: fake.Sentence()}
})

func PlaylistOwnedBy(owner models.User) *factory.Factory[models.Playlist] {
	return Playlist.AttachWith("users", map[int64]db.Values{owner.ID: {"role": enums.PlaylistOwner}})
}

var PlaylistFolder = factory.New(func(fake *factory.Faker) models.PlaylistFolder {
	return models.PlaylistFolder{ID: fake.UUID(), Name: fake.Word()}
}).For("user", User)

var PlaylistEntry = factory.New(func(fake *factory.Faker) models.PlaylistEntry {
	return models.PlaylistEntry{}
}).For("playlist", Playlist).For("song", Song).For("user", User)

var PlaylistCollaborationToken = factory.New(func(fake *factory.Faker) models.PlaylistCollaborationToken {
	return models.PlaylistCollaborationToken{}
}).For("playlist", Playlist)

var PlaylistRadio = factory.New(func(fake *factory.Faker) models.PlaylistRadio {
	return models.PlaylistRadio{Token: fake.UUID(), StartedAt: fake.Now()}
}).For("playlist", Playlist)
