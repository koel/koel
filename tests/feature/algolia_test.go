package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/search"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func withAlgolia(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.Env(map[string]string{
		"SEARCH_ENGINE": "algolia", "ALGOLIA_APP_ID": "app", "ALGOLIA_SECRET": "secret",
	}))
}

func TestAlgoliaReceivesTheSongs(t *testing.T) {
	client := withAlgolia(t)
	service := httpclienttest.New(client).
		Respond("*/indexes/*/batch", httpclienttest.JSON(map[string]any{"taskID": 1, "objectIDs": []string{}}))
	client.Create(factories.Song, titled("Wonderwall"), func(song *models.Song) { song.ID = "wonderwall" })

	client.Command("search:import Song").AssertSuccessful()

	for _, sent := range []string{`"action":"addObject"`, `"objectID":"wonderwall"`, `"title":"Wonderwall"`} {
		service.AssertSent(func(request *httpclienttest.Request) bool {
			return strings.Contains(request.URL, "/indexes/songs/batch") &&
				request.HasHeader("x-algolia-api-key", "secret") &&
				strings.Contains(string(request.Body), sent)
		})
	}
}

func TestAlgoliaSearchesGiveTheSongsInItsOrder(t *testing.T) {
	client := withAlgolia(t)
	httpclienttest.New(client).
		Respond("*/indexes/songs/query", httpclienttest.JSON(map[string]any{
			"hits": []map[string]any{{"objectID": "second"}, {"objectID": "first"}}, "nbHits": 2,
		})).
		Respond("*", httpclienttest.JSON(map[string]any{"taskID": 1, "objectIDs": []string{}}))
	first := client.Create(factories.Song, func(song *models.Song) { song.ID = "first" })
	second := client.Create(factories.Song, func(song *models.Song) { song.ID = "second" })

	assertFound(t, client, "wonderwall", second, first)
}

func TestAlgoliaIsAskedForItsFirstMatchesOnly(t *testing.T) {
	client := tests.Plus(withAlgolia(t))
	service := httpclienttest.New(client).
		Respond("*/indexes/songs/query", httpclienttest.JSON(map[string]any{
			"hits": []map[string]any{{"objectID": "second"}, {"objectID": "first"}}, "nbHits": 3,
		}))
	user := client.Create(factories.User)
	checkFirstMatchesOfSearches(t, 2)

	assertIDs(t, listedIDs(client.ActingAs(&user), "/api/search/songs?q=wonderwall"))
	service.AssertSentCount(1)
}

func TestASearchOfAMissingAlgoliaIndexFindsNothing(t *testing.T) {
	client := withAlgolia(t)
	httpclienttest.New(client).
		Respond("*", httpclienttest.JSON(map[string]any{"message": "Index songs does not exist", "status": 404}).WithStatus(404))

	assertFound(t, client, "wonderwall")
}

func TestWithoutAlgoliaCredentialsOnlySearchingFails(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SEARCH_ENGINE": "algolia"}))

	tests.LogIn(client).GetJSON("/api/albums").AssertOK()

	if _, err := search.Query[models.Song]("wonderwall").Keys(client.Context()); err == nil {
		t.Error("a search without credentials found something")
	}
}

func TestAlgoliaSearchesNamesAndLyricsApart(t *testing.T) {
	client := tests.LogIn(withAlgolia(t))
	service := httpclienttest.New(client).
		Respond("*", httpclienttest.JSON(map[string]any{"hits": []map[string]any{}, "nbHits": 0}))

	client.GetJSON("/api/search?q=little+lamb").AssertOK()

	for _, fields := range []string{`["title","artist_name","episode_description"]`, `["lyrics_text"]`} {
		service.AssertSent(func(request *httpclienttest.Request) bool {
			return strings.Contains(request.URL, "/indexes/songs/query") &&
				strings.Contains(string(request.Body), `"restrictSearchableAttributes":`+fields)
		})
	}
}
