package feature_test

import (
	"slices"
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
		AttachTo("artists", client.Create(factories.Artist).ID).
		AttachTo("podcasts", client.Create(factories.Podcast).ID).
		AttachTo("radio_stations", client.Create(factories.RadioStation).ID), func(tag *models.Tag) { tag.Name = "Alpha" })
	tagNamed(client, user, "Beta")
	client.Create(factories.Tag)

	client.ActingAs(&user).GetJSON("/api/tags").
		AssertOK().
		AssertJSONCount("", 2).
		AssertJSONPath("0.type", "tags").
		AssertJSONPath("0.item_count", 6).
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
	client.GetJSON("/api/tags/" + tag.ID).AssertForbidden()
	client.GetJSON("/api/tags/" + tag.ID + "/songs").AssertForbidden()
	client.GetJSON("/api/tags/" + tag.ID + "/songs/queue?limit=500").AssertForbidden()
	client.GetJSON("/api/tags/" + tag.ID + "/albums").AssertForbidden()
	client.GetJSON("/api/tags/" + tag.ID + "/artists").AssertForbidden()
	client.GetJSON("/api/tags/" + tag.ID + "/podcasts").AssertForbidden()
	client.GetJSON("/api/tags/" + tag.ID + "/radio-stations").AssertForbidden()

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

func TestATagListsItsPodcastsAndRadioStationsPageByPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	subscription := client.Create(factories.PodcastSubscription.For(user, "user"))
	client.Create(factories.PodcastSubscription.For(user, "user"))
	station := client.Create(factories.RadioStation.For(user, "user"))
	client.Create(factories.RadioStation.For(user, "user"))
	tag := client.Create(factories.Tag.For(user, "user").AttachTo("podcasts", subscription.PodcastID).AttachTo("radio_stations", station.ID))
	client = client.ActingAs(&user)

	podcasts := client.GetJSON("/api/tags/" + tag.ID + "/podcasts?cursor=").AssertOK().JSON[listPage]()
	stations := client.GetJSON("/api/tags/" + tag.ID + "/radio-stations?cursor=").AssertOK().JSON[listPage]()

	assertIDs(t, idsOf(podcasts.Data), subscription.PodcastID)
	assertIDs(t, idsOf(stations.Data), station.ID)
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

func TestPodcastsAndRadioStationsAreTagged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	subscription := client.Create(factories.PodcastSubscription.For(user, "user"))
	station := client.Create(factories.RadioStation.For(user, "user"))
	client = client.ActingAs(&user)

	client.PutJSON("/api/tags/assignments", map[string]any{"type": "podcast", "ids": []string{subscription.PodcastID}, "add": []string{"Chill"}}).AssertOK()
	client.PutJSON("/api/tags/assignments", map[string]any{"type": "radio-station", "ids": []string{station.ID}, "add": []string{"Chill"}}).
		AssertOK().
		AssertJSONPath("0.item_count", 2)
}

func TestPodcastsAndRadioStationsTheUserMayNotAccessAreNotTagged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	client.PutJSON("/api/tags/assignments", map[string]any{"type": "podcast", "ids": []string{client.Create(factories.Podcast).ID}, "add": []string{"Chill"}}).
		AssertForbidden()
	client.PutJSON("/api/tags/assignments", map[string]any{"type": "radio-station", "ids": []string{client.Create(factories.RadioStation).ID}, "add": []string{"Chill"}}).
		AssertForbidden()

	client.AssertDatabaseEmpty("tags")
}

func TestUnsubscribingFromAPodcastTakesTheUsersTagsOffIt(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	user := client.Create(factories.User)
	podcast := client.Create(factories.Podcast)
	client.Create(factories.PodcastSubscription.For(user, "user").For(podcast, "podcast"))
	tag := client.Create(factories.Tag.For(user, "user").AttachTo("podcasts", podcast.ID))
	othersTag := client.Create(factories.Tag.AttachTo("podcasts", podcast.ID))

	client.ActingAs(&user).DeleteJSON("/api/podcasts/"+podcast.ID+"/subscriptions", nil).AssertOK()

	client.AssertModelMissing(&tag)
	client.AssertDatabaseHas("podcast_tag", db.Values{"tag_id": othersTag.ID, "podcast_id": podcast.ID})
}

func TestDeletingARadioStationDeletesTheTagsLeftEmpty(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	station := client.Create(factories.RadioStation.For(user, "user"))
	tag := client.Create(factories.Tag.AttachTo("radio_stations", station.ID))

	client.ActingAs(&user).DeleteJSON("/api/radio/stations/"+station.ID, nil).AssertNoContent()

	client.AssertModelMissing(&tag)
}

func TestATagTellsTheCountAndLengthOfItsSongs(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	lasting := func(song *models.Song) { song.Length = 30 }
	tag := client.Create(factories.Tag.For(user, "user").AttachTo("songs", keysOf(client.CreateMany(2, factories.Song, lasting))...))
	client.Create(factories.Song, lasting)

	client.ActingAs(&user).GetJSON("/api/tags/"+tag.ID).
		AssertOK().
		AssertJSONPath("song_count", 2).
		AssertJSONPath("length", 60)
}

func TestATagsSongsAreQueuedByTitleLeavingOutHiddenOnes(t *testing.T) {
	client := tests.Plus(tests.New(t))
	user := client.Create(factories.User)
	song := func(title string) models.Song {
		return client.Create(factories.Song, titled(title), func(song *models.Song) { song.OwnerID = &user.ID })
	}
	second, first, hidden := song("Bravo"), song("Alpha"), song("Aardvark")
	tag := client.Create(factories.Tag.For(user, "user").AttachTo("songs", first.ID, second.ID, hidden.ID, song("Charlie").ID))
	client.Create(factories.HiddenSong.For(user, "user").For(hidden, "song"))
	song("Aaron")

	assertIDs(t, listedIDs(client.ActingAs(&user), "/api/tags/"+tag.ID+"/songs/queue?limit=2"), first.ID, second.ID)
}

func TestATagsSongsAreQueuedAtRandom(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tagged := keysOf(client.CreateMany(3, factories.Song))
	tag := client.Create(factories.Tag.For(user, "user").AttachTo("songs", tagged...))
	client.Create(factories.Song)

	ids := listedIDs(client.ActingAs(&user), "/api/tags/"+tag.ID+"/songs/queue?limit=500&random=true")
	slices.Sort(ids)
	slices.Sort(tagged)
	assertIDs(t, ids, tagged...)
}
