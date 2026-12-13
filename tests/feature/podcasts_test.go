package feature_test

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/services"
	"app/services/users"
	"app/tests"
)

const podcastFeedURL = "https://feeds.example.com/show.xml"

func podcastFeed(guids ...string) httpclienttest.Response {
	var items strings.Builder
	for _, guid := range guids {
		fmt.Fprintf(&items, `<item><title>Episode %[1]s</title><guid>%[1]s</guid><enclosure url="https://cdn.example.com/%[1]s.mp3"/></item>`, guid)
	}

	return httpclienttest.Text(`<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel>
		<title>A Show</title><itunes:author>Host</itunes:author>` + items.String() + `</channel></rss>`)
}

func subscribe(client *laraveltest.Client, user models.User, url string) *webtest.Response {
	return client.ActingAs(&user).PostJSON("/api/podcasts", map[string]string{"url": url})
}

func TestTheFirstSubscriberAddsThePodcastAndTheLastOneTakesItAway(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond(podcastFeedURL, podcastFeed("one", "two")).PreventStrayRequests()
	first, second := client.Create(factories.User), client.Create(factories.User)

	podcast := subscribe(client, first, podcastFeedURL).
		AssertCreated().
		AssertJSONPath("title", "A Show").
		AssertJSONPath("author", "Host").
		JSON[identified]()
	subscribe(client, first, podcastFeedURL).AssertConflict().AssertJSONPath("message", "You have already subscribed to this podcast.")
	subscribe(client, second, podcastFeedURL).AssertOK().AssertJSONPath("id", podcast.ID)

	path := "/api/podcasts/" + podcast.ID
	client.ActingAs(&first).PutJSON(path+"/rating", map[string]int{"rating": 4}).AssertOK()
	client.ActingAs(&first).GetJSON(path).AssertOK().AssertJSONPath("rating", 4)
	client.ActingAs(&first).GetJSON(path+"/episodes").AssertOK().AssertJSONCount("", 2)

	client.ActingAs(&first).DeleteJSON(path+"/subscriptions", nil).AssertOK().AssertJSONCount("", 0)
	client.ActingAs(&first).DeleteJSON(path+"/subscriptions", nil).AssertBadRequest()
	client.ActingAs(&first).GetJSON(path).AssertForbidden()
	client.AssertDatabaseCount("podcasts", 1)

	client.ActingAs(&second).DeleteJSON(path+"/subscriptions", nil).AssertOK()
	client.AssertDatabaseCount("podcasts", 0)
	client.AssertDatabaseCount("songs", 0)
	client.ActingAs(&second).GetJSON(path).AssertNotFound()
}

func TestAnApplePodcastsLinkSubscribesToItsFeed(t *testing.T) {
	const page = "https://podcasts.apple.com/us/podcast/a-show/id123456"
	found := map[string]any{"results": []map[string]string{{"feedUrl": podcastFeedURL}}}

	client := tests.New(t)
	httpclienttest.New(client).
		Respond("https://podcasts.apple.com/*", httpclienttest.Status(http.StatusOK)).
		Respond("https://itunes.apple.com/lookup*", httpclienttest.NewSequence(
			httpclienttest.JSON(map[string]any{"results": []any{}}),
			httpclienttest.JSON(found),
		)).
		Respond(podcastFeedURL, podcastFeed("one"))
	user := client.Create(factories.User)

	for _, link := range []string{"https://podcasts.apple.com/us/browse", page} {
		subscribe(client, user, link).
			AssertUnprocessable().
			AssertJSONPath("errors.url.0", "Couldn't find this podcast's feed on Apple Podcasts.")
	}
	subscribe(client, user, page).AssertCreated().AssertJSONPath("url", podcastFeedURL)
}

func TestAPodcastNeedsAPublicURLThatAnswers(t *testing.T) {
	client := tests.New(t)
	fake := httpclienttest.New(client).
		Respond("https://moved.example.com/*", httpclienttest.Status(http.StatusFound).WithHeader("Location", "http://127.0.0.1/feed")).
		Respond("https://gone.example.com/*", httpclienttest.FailedConnection())
	user := client.Create(factories.User)

	for url, message := range map[string]string{
		"http://10.0.0.1/feed":          "The url must point to a public URL.",
		"https://moved.example.com/rss": "The url must point to a public URL.",
		"https://gone.example.com/rss":  "The url couldn't be reached.",
	} {
		subscribe(client, user, url).AssertUnprocessable().AssertJSONPath("errors.url.0", message)
	}

	fake.AssertNotSent(func(request *httpclienttest.Request) bool {
		return strings.Contains(request.URL, "10.0.0.1") || strings.Contains(request.URL, "127.0.0.1")
	})
}

func TestAGuestCannotSubscribe(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond(podcastFeedURL, podcastFeed("one"))

	subscribe(client, client.Create(factories.UserWithRole(enums.RoleGuest)), podcastFeedURL).AssertForbidden()
}

func TestASubscriberWhoIsStoredTwiceKeepsAccess(t *testing.T) {
	client := tests.New(t)
	subscription := client.Create(factories.PodcastSubscription)
	client.Create(factories.PodcastSubscription.For("user", subscription.User).For("podcast", subscription.Podcast))

	client.ActingAs(subscription.User).GetJSON("/api/podcasts/" + subscription.PodcastID).AssertOK()
}

func TestOnlyTheUsersOwnAndFavoritePodcastsAreListed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	plain := client.Create(factories.PodcastSubscription.For("user", user))
	favorite := client.Create(factories.PodcastSubscription.For("user", user))
	client.Create(factories.PodcastSubscription.For("podcast", favorite.Podcast))
	acting := client.ActingAs(&user)
	acting.PostJSON("/api/favorites/toggle", map[string]string{"type": string(enums.FavoritePodcast), "id": favorite.PodcastID}).AssertCreated()

	assertIDs(t, idsOf(acting.GetJSON("/api/podcasts").AssertOK().JSON[[]identified]()), plain.PodcastID, favorite.PodcastID)
	assertIDs(t, idsOf(acting.GetJSON("/api/podcasts?favorites_only=1").AssertOK().JSON[[]identified]()), favorite.PodcastID)
}

func TestRefreshingAddsNewEpisodesAndTellsTheSubscribersOnce(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	httpclienttest.New(client).Respond(podcastFeedURL, podcastFeed("one", "two"))
	podcast := client.Create(factories.Podcast, func(podcast *models.Podcast) { podcast.URL = podcastFeedURL })
	subscriptions := client.CreateMany(2, factories.PodcastSubscription.For("podcast", podcast))
	client.Create(factories.Song, episodeOf(podcast.ID), func(song *models.Song) { song.EpisodeGUID = new("one") })
	path := "/api/podcasts/" + podcast.ID + "/episodes"
	acting := client.ActingAs(subscriptions[0].User)

	acting.GetJSON(path).AssertOK().AssertJSONCount("", 1)
	acting.GetJSON(path+"?refresh=1").AssertOK().AssertJSONCount("", 2)
	acting.GetJSON(path+"?refresh=1").AssertOK().AssertJSONCount("", 2)

	if told := broadcasts.Named("podcast.episodes_added"); len(told) != 2 {
		t.Fatalf("told %d times", len(told))
	}
}

func TestTheSyncGoesOnPastAFeedThatFails(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond("https://broken.example.com/*", httpclienttest.FailedConnection()).
		Respond(podcastFeedURL, podcastFeed("one"))
	podcastAt := func(title, url string, age time.Duration) {
		client.Create(factories.Podcast, func(podcast *models.Podcast) {
			podcast.Title, podcast.URL, podcast.LastSyncedAt = title, url, client.Now().Add(-age)
		})
	}
	podcastAt("Broken", "https://broken.example.com/feed", 48*time.Hour)
	podcastAt("Stale", podcastFeedURL, 48*time.Hour)
	podcastAt("Fresh", "https://fresh.example.com/feed", time.Hour)

	client.Command("koel:podcasts:sync --jobs=2").
		AssertSuccessful().
		AssertErrorOutputContains("Syncing 3 podcast(s) with 2 parallel workers.").
		AssertErrorOutputContains(`Error syncing "Broken"`).
		AssertErrorOutputContains(`Synced "Stale"`).
		AssertErrorOutputContains(`Skipped "Fresh"`)
	client.AssertDatabaseCount("songs", 1)
}

// fakeEpisodeHost serves episodes, but keeps players on other sites out.
func fakeEpisodeHost(client *laraveltest.Client) *httpclienttest.Fake {
	return httpclienttest.New(client).Respond("https://cdn.example.com/*", httpclienttest.AnswerFunc(
		func(request *httpclienttest.Request) httpclienttest.Answer {
			if request.Method == http.MethodGet {
				return httpclienttest.Text("audio")
			}

			return httpclienttest.Status(http.StatusOK)
		}))
}

func TestAnEpisodePlaysAndDownloadsThroughKoelWhenItsHostKeepsPlayersOut(t *testing.T) {
	client := streamingClient(t)
	fake := fakeEpisodeHost(client)
	subscription := client.Create(factories.PodcastSubscription)
	user := *subscription.User
	episode := client.Create(factories.Song, episodeOf(subscription.PodcastID), func(song *models.Song) {
		song.Path = "https://cdn.example.com/one.mp3"
	})
	link := playURL(t, client, user, episode, "")

	assertBody(t, client.WithHeader("Range", "bytes=1-2").Get(link).
		AssertStatus(http.StatusPartialContent).
		AssertHeader("Content-Type", "audio/mpeg"), "ud")
	assertBody(t, client.Get(signedPathOf(t, client.ActingAs(&user).GetJSON("/api/songs/"+episode.ID+"/download-url"))).AssertOK(), "audio")

	file := services.From(client.Context()).Koel.ArtifactPath("episodes/" + episode.ID + ".mp3")
	if info, err := os.Stat(file); err != nil || info.Mode().Perm()&0o044 == 0 {
		t.Fatalf("other users can't read the file: %v, %v", info, err)
	}

	downloads := 0
	for _, request := range fake.Sent() {
		if request.Method == http.MethodGet {
			downloads++
		}
	}
	if downloads != 1 {
		t.Fatalf("the episode was downloaded %d times", downloads)
	}
}

func TestAnEpisodePlaysFromAHostThatLetsPlayersIn(t *testing.T) {
	client := streamingClient(t)
	httpclienttest.New(client).Respond("https://cdn.example.com/*", httpclienttest.Status(http.StatusOK).WithHeader("Access-Control-Allow-Origin", "*"))
	subscription := client.Create(factories.PodcastSubscription)
	episode := client.Create(factories.Song, episodeOf(subscription.PodcastID), func(song *models.Song) {
		song.Path = "https://cdn.example.com/one.mp3"
	})

	client.Get(playURL(t, client, *subscription.User, episode, "")).AssertFound().AssertHeader("Location", "https://cdn.example.com/one.mp3")
}

func TestAFailedEpisodeDownloadLeavesNoFile(t *testing.T) {
	artifacts := tempFolder(t)
	client := tests.New(t, laraveltest.Env(map[string]string{"ARTIFACTS_PATH": artifacts}))
	httpclienttest.New(client).Respond("*", httpclienttest.Status(http.StatusNotFound).WithBody([]byte("Not here")))
	subscription := client.Create(factories.PodcastSubscription)
	episode := client.Create(factories.Song, episodeOf(subscription.PodcastID), func(song *models.Song) {
		song.Path = "https://cdn.example.com/one.mp3"
	})

	client.Get(playURL(t, client, *subscription.User, episode, "")).AssertStatus(http.StatusInternalServerError)

	if files, err := os.ReadDir(filepath.Join(artifacts, "episodes")); len(files) != 0 || err != nil {
		t.Fatalf("left %v, %v", files, err)
	}
}

func TestADeletedUserLeavesNoPodcastFilesOrStationLogos(t *testing.T) {
	artifacts := tempFolder(t)
	client := tests.New(t, laraveltest.Env(map[string]string{"ARTIFACTS_PATH": artifacts}), laraveltest.FakeDisk("images"))
	httpclienttest.New(client).Respond("https://radio.example.com/*", httpclienttest.Status(http.StatusOK).WithHeader("Content-Type", "audio/mpeg"))
	admin(client)
	user := client.Create(factories.User)
	client.ActingAs(&user).PostJSON("/api/radio/stations", map[string]any{
		"url": "https://radio.example.com/live", "name": "Mine", "logo": pngDataURI(),
	}).AssertCreated()

	onlyTheirs := client.Create(factories.PodcastSubscription.For("user", user))
	shared := client.Create(factories.PodcastSubscription.For("user", user))
	client.Create(factories.PodcastSubscription.For("podcast", shared.Podcast))
	episode := client.Create(factories.Song, episodeOf(onlyTheirs.PodcastID))
	file := filepath.Join(artifacts, "episodes", episode.ID+".mp3")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := users.Delete(client.Context(), user); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(file); !os.IsNotExist(err) || storedImages(client) != 0 {
		t.Fatalf("%d images are left, and the episode's file: %v", storedImages(client), err)
	}
	client.AssertDatabaseMissing("podcasts", db.Values{"id": onlyTheirs.PodcastID})
	if _, err := model.Find[models.Podcast](client.Context(), shared.PodcastID); err != nil {
		t.Fatal(err)
	}
}
