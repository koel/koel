package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/tests"
)

func favoriteIDsOf(t *testing.T, client *laraveltest.Client, user models.User) []string {
	t.Helper()

	ids, err := model.Query[models.Favorite]().
		WhereEq("user_id", user.ID).
		OrderBy("position").
		Pluck[string](client.Context(), "favoriteable_id")
	if err != nil {
		t.Fatal(err)
	}

	return ids
}

func TestTogglingMarksEveryTypeOfItemAndUnmarksItAgain(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	subscription := client.Create(factories.PodcastSubscription.For(user, "user"))
	colleague := client.Create(factories.User.State(factories.InOrganizationOf(user)))
	radioStation := client.Create(factories.RadioStation.For(colleague, "user"), publicStation)

	for itemType, id := range map[enums.FavoriteableType]string{
		enums.FavoritePlayable:     client.Create(factories.Song).ID,
		enums.FavoriteAlbum:        client.Create(factories.Album).ID,
		enums.FavoriteArtist:       client.Create(factories.Artist).ID,
		enums.FavoritePodcast:      subscription.PodcastID,
		enums.FavoriteRadioStation: radioStation.ID,
	} {
		item := map[string]any{"type": itemType, "id": id}

		client.ActingAs(&user).PostJSON("/api/favorites/toggle", item).
			AssertCreated().
			AssertJSONPath("favoriteable_type", string(itemType)).
			AssertJSONPath("favoriteable_id", id)
		client.ActingAs(&user).PostJSON("/api/favorites/toggle", item).AssertNoContent()
	}

	client.AssertDatabaseEmpty("favorites")
}

func TestTogglingRefusesMissingItems(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/api/favorites/toggle", map[string]any{"type": "album", "id": "missing"}).AssertNotFound()
}

func TestItemsTheUserMayNotAccessCannotBecomeFavorites(t *testing.T) {
	client := tests.Plus(tests.New(t))
	user := client.Create(factories.User)

	for itemType, id := range map[enums.FavoriteableType]string{
		enums.FavoritePlayable:     client.Create(factories.Song).ID,
		enums.FavoriteAlbum:        client.Create(factories.Album).ID,
		enums.FavoriteArtist:       client.Create(factories.Artist).ID,
		enums.FavoritePodcast:      client.Create(factories.Podcast).ID,
		enums.FavoriteRadioStation: client.Create(factories.RadioStation).ID,
	} {
		client.ActingAs(&user).
			PostJSON("/api/favorites", map[string]any{"type": itemType, "ids": []string{id}}).
			AssertForbidden()
	}

	client.AssertDatabaseEmpty("favorites")
}

func TestABatchOfFavoritesFollowsTheOthersInTheOrderGiven(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	songs := client.CreateMany(4, factories.Song)
	first, second, third, fourth := songs[0].ID, songs[1].ID, songs[2].ID, songs[3].ID

	for _, batch := range [][]string{{first, second}, {fourth, "missing", third, fourth, first}} {
		client.ActingAs(&user).
			PostJSON("/api/favorites", map[string]any{"type": "playable", "ids": batch}).
			AssertNoContent()
	}
	assertIDs(t, favoriteIDsOf(t, client, user), second, fourth, third, first)

	client.ActingAs(&user).
		DeleteJSON("/api/favorites", map[string]any{"type": "playable", "ids": []string{second, third}}).
		AssertNoContent()
	assertIDs(t, favoriteIDsOf(t, client, user), fourth, first)
}

func TestOlderClientsLikeSongs(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	songs := client.CreateMany(2, factories.Song)
	batch := map[string]any{"songs": keysOf(songs)}

	client.ActingAs(&user).PostJSON("/api/interaction/like", map[string]any{"song": songs[0].ID}).AssertCreated()
	client.ActingAs(&user).PostJSON("/api/interaction/batch/like", batch).AssertNoContent()
	assertIDs(t, favoriteIDsOf(t, client, user), keysOf(songs)...)

	client.ActingAs(&user).PostJSON("/api/interaction/batch/unlike", batch).AssertNoContent()
	client.AssertDatabaseEmpty("favorites")

	client.ActingAs(&user).
		PostJSON("/api/interaction/batch/like", map[string]any{"songs": []string{songs[0].ID, "missing"}}).
		AssertInvalidMessage("songs", "The selected songs is invalid.")
}

func TestFavoriteSongsMoveNextToAnotherOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	ids := keysOf(client.CreateMany(4, factories.Song))
	client.ActingAs(&user).PostJSON("/api/favorites", map[string]any{"type": "playable", "ids": ids}).AssertNoContent()

	move := func(target, placement string, songs ...string) {
		client.ActingAs(&user).
			PostJSON("/api/favorites/move", map[string]any{"songs": songs, "target": target, "placement": placement}).
			AssertNoContent()
	}

	move(ids[1], "before", ids[3], ids[2])
	assertIDs(t, listedIDs(client.ActingAs(&user), "/api/songs/favorites"), ids[0], ids[3], ids[2], ids[1])

	move(ids[2], "after", ids[0])
	assertIDs(t, listedIDs(client.ActingAs(&user), "/api/songs/favorites"), ids[3], ids[2], ids[0], ids[1])
}

func TestOnlyTheUsersFavoriteSongsMoveAndNeverNextToThemselves(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	songs := client.CreateMany(2, factories.Song)
	favorite(client, user, songs[0])
	favorite(client, client.Create(factories.User), songs[1])

	client.ActingAs(&user).
		PostJSON("/api/favorites/move", map[string]any{"songs": []string{songs[1].ID}, "target": songs[0].ID, "placement": "after"}).
		AssertInvalid("songs.0")
	client.ActingAs(&user).
		PostJSON("/api/favorites/move", map[string]any{"songs": []string{songs[0].ID}, "target": songs[0].ID, "placement": "after"}).
		AssertInvalidMessage("target", "The selected target is invalid.")
}

func TestRatingAnItemReplacesTheUsersEarlierRatingUntilZeroClearsIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	subscription := client.Create(factories.PodcastSubscription.For(user, "user"))

	for _, path := range []string{
		"/api/songs/" + client.Create(factories.Song).ID + "/rating",
		"/api/albums/" + client.Create(factories.Album).ID + "/rating",
		"/api/artists/" + client.Create(factories.Artist).ID + "/rating",
		"/api/podcasts/" + subscription.PodcastID + "/rating",
	} {
		for _, stars := range []int{3, 5} {
			client.ActingAs(&user).PutJSON(path, map[string]any{"rating": stars}).AssertOK().AssertJSONPath("rating", stars)
			client.AssertDatabaseCount("ratings", 1)
		}

		client.ActingAs(&user).PutJSON(path, map[string]any{"rating": 0}).AssertOK().AssertJSONPath("rating", 0)
		client.AssertDatabaseEmpty("ratings")
		client.ActingAs(&user).PutJSON(path, map[string]any{"rating": 6}).AssertInvalid("rating")
		client.ActingAs(&user).PutJSON(path, map[string]any{}).AssertInvalid("rating")
	}
}

func TestPodcastsAreRatedBySubscribersOnly(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	podcast := client.Create(factories.Podcast)

	client.ActingAs(&user).PutJSON("/api/podcasts/"+podcast.ID+"/rating", map[string]any{"rating": 3}).AssertForbidden()
}
