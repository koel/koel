package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func tagNamed(client *laraveltest.Client, user models.User, name string) models.Tag {
	return client.Create(factories.Tag.For(user, "user"), func(tag *models.Tag) { tag.Name = name })
}

func TestTheTagListHoldsTheUsersOwnTagsWithTheirItemsCounted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	songs := client.CreateMany(2, factories.Song)
	client.Create(factories.Tag.For(user, "user").
		AttachTo("songs", keysOf(songs)...).
		AttachTo("albums", client.Create(factories.Album).ID).
		AttachTo("artists", client.Create(factories.Artist).ID), func(tag *models.Tag) { tag.Name = "Alpha" })
	tagNamed(client, user, "Beta")
	client.Create(factories.Tag)

	client.ActingAs(&user).GetJSON("/api/tags").
		AssertOK().
		AssertJSONCount("", 2).
		AssertJSONPath("0.type", "tags").
		AssertJSONPath("0.item_count", 4).
		AssertJSONPath("1.item_count", 0)
}

func TestRenamingATag(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tag := tagNamed(client, user, "Chill")

	client.ActingAs(&user).PutJSON("/api/tags/"+tag.ID, map[string]any{"name": "Mellow"}).
		AssertOK().
		AssertJSONPath("name", "Mellow")

	client.AssertDatabaseHas("tags", db.Values{"id": tag.ID, "name": "Mellow"})
}

func TestRenamingATagToANameTheUserHasMergesTheTags(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	mellow := tagNamed(client, user, "Mellow")
	tag := tagNamed(client, user, "Chill")

	client.ActingAs(&user).PutJSON("/api/tags/"+tag.ID, map[string]any{"name": "Mellow"}).
		AssertOK().
		AssertJSONPath("id", mellow.ID)

	client.AssertModelMissing(&tag)
}

func TestOnlyTheOwnerRenamesDeletesOrListsTheItemsOfATag(t *testing.T) {
	client := tests.LogIn(tests.New(t))
	tag := client.Create(factories.Tag, func(tag *models.Tag) { tag.Name = "Chill" })

	client.PutJSON("/api/tags/"+tag.ID, map[string]any{"name": "Mellow"}).AssertForbidden()
	client.DeleteJSON("/api/tags/"+tag.ID, nil).AssertForbidden()
	client.GetJSON("/api/tags/" + tag.ID + "/songs").AssertForbidden()
	client.GetJSON("/api/tags/" + tag.ID + "/albums").AssertForbidden()
	client.GetJSON("/api/tags/" + tag.ID + "/artists").AssertForbidden()

	client.AssertDatabaseHas("tags", db.Values{"id": tag.ID, "name": "Chill"})
}

func TestDeletingATag(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tag := client.Create(factories.Tag.For(user, "user").AttachTo("songs", client.Create(factories.Song).ID))

	client.ActingAs(&user).DeleteJSON("/api/tags/"+tag.ID, nil).AssertNoContent()

	client.AssertModelMissing(&tag)
}

func TestATagListsItsAlbumsAndArtistsPageByPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	album, artist := client.Create(factories.Album), client.Create(factories.Artist)
	tag := client.Create(factories.Tag.For(user, "user").AttachTo("albums", album.ID).AttachTo("artists", artist.ID))
	client.Create(factories.Album)
	client.Create(factories.Artist)
	client = client.ActingAs(&user)

	albums := client.GetJSON("/api/tags/" + tag.ID + "/albums?cursor=").AssertOK().JSON[listPage]()
	artists := client.GetJSON("/api/tags/" + tag.ID + "/artists?cursor=").AssertOK().JSON[listPage]()

	assertIDs(t, idsOf(albums.Data), album.ID)
	assertIDs(t, idsOf(artists.Data), artist.ID)
}

func TestATagsSongsArePaged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tag := client.Create(factories.Tag.For(user, "user").AttachTo("songs", keysOf(client.CreateMany(51, factories.Song))...))
	client.Create(factories.Song)
	client = client.ActingAs(&user)

	first := client.GetJSON("/api/tags/"+tag.ID+"/songs?cursor=").AssertOK().AssertJSONCount("data", 50)
	cursor := *first.JSON[listPage]().Meta.NextCursor

	client.GetJSON("/api/tags/"+tag.ID+"/songs?cursor="+cursor).
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("meta.next_cursor", nil)
}

func TestATagsSongsAreSorted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	alpha, bravo := client.Create(factories.Song, titled("Alpha")), client.Create(factories.Song, titled("Bravo"))
	tag := client.Create(factories.Tag.For(user, "user").AttachTo("songs", alpha.ID, bravo.ID))

	page := client.ActingAs(&user).GetJSON("/api/tags/" + tag.ID + "/songs?cursor=&sort=title&order=desc").AssertOK()

	assertIDs(t, idsOf(page.JSON[listPage]().Data), bravo.ID, alpha.ID)
}

func TestTheTagsSharedByItemsAreTheOnesEachHas(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	artists := client.CreateMany(2, factories.Artist)
	shared := client.Create(factories.Tag.For(user, "user").AttachTo("artists", keysOf(artists)...))
	client.Create(factories.Tag.For(user, "user").AttachTo("artists", artists[0].ID))

	client.ActingAs(&user).PostJSON("/api/tags/shared", map[string]any{"type": "artist", "ids": keysOf(artists)}).
		AssertOK().
		AssertJSONCount("", 1).
		AssertJSONPath("0.id", shared.ID)
}

func TestTagsArePutOnAndTakenOffSeveralItems(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	songs := client.CreateMany(2, factories.Song)
	rock := client.Create(factories.Tag.For(user, "user").AttachTo("songs", keysOf(songs)...), func(tag *models.Tag) { tag.Name = "Rock" })

	client.ActingAs(&user).PutJSON("/api/tags/assignments", map[string]any{
		"type":   "playable",
		"ids":    keysOf(songs),
		"add":    []string{"Chill"},
		"remove": []string{"Rock"},
	}).
		AssertOK().
		AssertJSONCount("", 1).
		AssertJSONPath("0.name", "Chill").
		AssertJSONPath("0.item_count", 2)

	client.AssertModelMissing(&rock)
}

func TestOnPlusSongsTheUserMayNotAccessAreNotTagged(t *testing.T) {
	client := tests.Plus(tests.New(t))
	user := client.Create(factories.User)
	song := client.Create(factories.Song)

	client.ActingAs(&user).PutJSON("/api/tags/assignments", map[string]any{
		"type": "playable",
		"ids":  []string{song.ID},
		"add":  []string{"Chill"},
	}).AssertForbidden()

	client.AssertDatabaseEmpty("tags")
}

func TestAnEditThatRemovesAnAlbumDeletesItsTags(t *testing.T) {
	client := adminClient(t)
	queuetest.New(client)
	song := client.Create(factories.Song)
	tag := client.Create(factories.Tag.AttachTo("albums", *song.AlbumID))

	editSongs(client, map[string]any{"album_name": "New Album"}, song)

	client.AssertModelMissing(&tag)
}
