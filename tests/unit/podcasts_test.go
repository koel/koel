package unit_test

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/podcasts"
	"app/support"
	"app/tests"
)

const feedURL = "https://feeds.example.com/show.xml"

func feedFile(t *testing.T, name string) httpclienttest.Response {
	t.Helper()

	contents, err := os.ReadFile(filepath.Join("testdata", "feeds", name))
	if err != nil {
		t.Fatal(err)
	}

	return httpclienttest.Text(string(contents))
}

func feedOf(items ...string) httpclienttest.Response {
	return httpclienttest.Text(`<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><title>A Show</title>` +
		strings.Join(items, "") + `</channel></rss>`)
}

func feedItem(guid, extra string) string {
	return fmt.Sprintf(`<item><title>Episode %s</title><guid>%s</guid><enclosure url="https://cdn.example.com/%s.mp3"/>%s</item>`, guid, guid, guid, extra)
}

func addPodcast(t *testing.T, client *laraveltest.Client, feed httpclienttest.Answer) models.Podcast {
	t.Helper()

	httpclienttest.New(client).Respond(feedURL, feed).PreventStrayRequests()

	podcast, isNew, err := podcasts.Add(client.Context(), feedURL, client.Create(factories.User))
	if !isNew || err != nil {
		t.Fatalf("got a new podcast: %t, %v", isNew, err)
	}

	return podcast
}

func episodesOf(t *testing.T, client *laraveltest.Client, podcast models.Podcast) map[string]models.Song {
	t.Helper()

	songs, err := model.Query[models.Song]().WhereEq("podcast_id", podcast.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	episodes := make(map[string]models.Song, len(songs))
	for _, song := range songs {
		episodes[*song.EpisodeGUID] = song
	}

	return episodes
}

func TestAFeedBecomesAPodcastWithItsEpisodes(t *testing.T) {
	client := tests.New(t)

	podcast := addPodcast(t, client, feedFile(t, "podcast.xml"))

	metadata := podcast.Metadata()
	categories := podcast.Categories.V
	if podcast.Title != "Podcast Feed Parser" || podcast.Image != "https://github.com/phanan.png" || podcast.Language != "en-US" ||
		*podcast.Author != "Phan An (phanan)" || podcast.Explicit {
		t.Fatalf("got the podcast %+v", podcast)
	}
	if len(metadata.Fundings) != 2 || metadata.Fundings[0].URL != "https://github.com/sponsors/phanan" ||
		len(metadata.Txts) != 2 || *metadata.Txts[1].Purpose != "verify" || *metadata.Type != "episodic" {
		t.Fatalf("got the metadata %+v", metadata)
	}
	if len(categories) != 1 || categories[0].Text != "News" || categories[0].SubCategory.Text != "Tech News" {
		t.Fatalf("got the categories %+v", categories)
	}

	episodes := episodesOf(t, client, podcast)
	if len(episodes) != 8 {
		t.Fatalf("got %d episodes", len(episodes))
	}

	mountHood := episodes["22BCFEBF-44FB-4A19-8229-7AC678629F57"]
	details := mountHood.Metadata()
	if mountHood.Length != 1024 || mountHood.TitleSort != "S02 EP04 Mt. Hood, Oregon" || *details.Season != 2 || *details.Episode != 4 ||
		*details.Type != "full" || mountHood.PathHash == nil || !mountHood.IsPublic {
		t.Fatalf("got the episode %+v", mountHood)
	}

	published := time.Date(2019, time.April, 30, 18, 0, 0, 0, time.UTC)
	if createdAt := episodes["BE486CAA-B3D5-4FB0-8298-EFEBE71C5982"].CreatedAt; !createdAt.Equal(published) {
		t.Fatalf("the episode was published at %s", createdAt)
	}
}

func TestAFeedKeepsOnlyUsableEpisodes(t *testing.T) {
	client := tests.New(t)

	podcast := addPodcast(t, client, feedOf(
		feedItem("kept", "<itunes:duration>1:02:03</itunes:duration>"),
		feedItem("minutes", "<itunes:duration>3:05</itunes:duration>"),
		feedItem("KEPT", ""),
		feedItem("undated", "<pubDate>some day</pubDate>"),
		feedItem("ancient", "<pubDate>Mon, 01 Jan 0001 00:00:00 GMT</pubDate>"),
		feedItem("soon", "<itunes:duration>soon</itunes:duration>"),
		feedItem(strings.Repeat("long", 100), ""),
		`<item><title>No GUID</title><enclosure url="https://cdn.example.com/a.mp3"/></item>`,
		`<item><title>No enclosure</title><guid>silent</guid></item>`,
		`<item><guid>untitled</guid><enclosure url="https://cdn.example.com/a.mp3"/></item>`,
	))

	episodes := episodesOf(t, client, podcast)
	if len(episodes) != 2 || episodes["kept"].Length != 3723 || episodes["minutes"].Length != 185 {
		t.Fatalf("got the episodes %v", episodes)
	}
}

func TestAFeedKeepsOnlyWebLinks(t *testing.T) {
	for link, want := range map[string]string{"javascript:alert(1)": "", "https://example.com/show": "https://example.com/show"} {
		t.Run(link, func(t *testing.T) {
			client := tests.New(t)

			podcast := addPodcast(t, client, httpclienttest.Text(`<rss version="2.0"><channel><title>A Show</title><link>`+link+`</link>`+
				feedItem("linked", "<link>"+link+"</link>")+`</channel></rss>`))

			if podcast.Link != want {
				t.Fatalf("got the podcast link %q", podcast.Link)
			}
			if got := support.ValueOf(episodesOf(t, client, podcast)["linked"].Metadata().Link); got != want {
				t.Fatalf("got the episode link %q", got)
			}
		})
	}
}

func TestEpisodesOnInternalHostsAreLeftOut(t *testing.T) {
	client := tests.New(t)

	podcast := addPodcast(t, client, feedFile(t, "podcast-with-unsafe-enclosures.xml"))

	episodes := episodesOf(t, client, podcast)
	if len(episodes) != 1 || episodes["safe-1"].Path != "https://example.com/episodes/safe.mp3" {
		t.Fatalf("got the episodes %v", episodes)
	}
}

func TestABrokenFeedAddsNothing(t *testing.T) {
	endless := `<rss version="2.0"><channel><title>` + strings.Repeat("a", 33<<20) + `</title></channel></rss>`

	for name, answer := range map[string]httpclienttest.Answer{
		"malformed":   httpclienttest.Text("<rss><channel><title>A Show</title><item><title>Cut o"),
		"not a feed":  httpclienttest.Text("<html><body>Hello</body></html>").WithStatus(http.StatusNotFound),
		"no channel":  httpclienttest.Text(`<rss version="2.0"/>`),
		"too large":   httpclienttest.Text(endless),
		"unreachable": httpclienttest.FailedConnection(),
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			httpclienttest.New(client).Respond(feedURL, answer)

			_, _, err := podcasts.Add(client.Context(), feedURL, client.Create(factories.User))
			if err == nil || err.Error() != "Failed to parse the podcast feed at "+feedURL+"." {
				t.Fatalf("got %v", err)
			}

			client.AssertDatabaseCount("podcasts", 0)
		})
	}
}

func TestAPodcastIsCheckedAfterTwelveHoursWhenItsFeedChanged(t *testing.T) {
	const day = 24 * time.Hour

	for name, test := range map[string]struct {
		syncedAgo time.Duration
		head      httpclienttest.Answer
		refreshes bool
	}{
		"synced lately":       {11 * time.Hour, httpclienttest.Status(http.StatusOK), false},
		"feed unchanged":      {day, modified(2 * day), false},
		"feed changed":        {day, modified(time.Hour), true},
		"feed doesn't say":    {day, httpclienttest.Status(http.StatusOK), true},
		"feed can't be asked": {day, httpclienttest.FailedConnection(), true},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			httpclienttest.New(client).Respond(feedURL, httpclienttest.AnswerFunc(
				func(request *httpclienttest.Request) httpclienttest.Answer {
					if request.Method == http.MethodHead {
						return test.head
					}

					return feedOf(feedItem("new", ""))
				}))
			podcast := client.Create(factories.Podcast, func(podcast *models.Podcast) {
				podcast.URL, podcast.LastSyncedAt = feedURL, client.Now().Add(-test.syncedAgo)
			})

			refreshed, err := podcasts.RefreshObsolete(client.Context(), podcast)
			if refreshed != test.refreshes || err != nil {
				t.Fatalf("refreshed: %t, %v", refreshed, err)
			}

			if episodes := episodesOf(t, client, podcast); len(episodes) == 1 != test.refreshes {
				t.Fatalf("got the episodes %v", episodes)
			}
		})
	}
}

func TestAFeedFromBeforeTheLastSyncChangesNothing(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond(feedURL, feedOf("<lastBuildDate>Thu, 02 May 2019 06:44:38 +0000</lastBuildDate>", feedItem("new", "")))
	podcast := client.Create(factories.Podcast, func(podcast *models.Podcast) { podcast.URL = feedURL })

	if err := podcasts.Refresh(client.Context(), podcast); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("podcasts", db.Values{"id": podcast.ID, "title": podcast.Title})
	client.AssertDatabaseCount("songs", 0)
}

func TestAnEpisodePlaysFromItsHostOnlyWhenTheHostAllowsIt(t *testing.T) {
	const address = "https://cdn.example.com/one.mp3"
	open := httpclienttest.Status(http.StatusOK).WithHeader("Access-Control-Allow-Origin", "*")

	for name, test := range map[string]struct {
		answers []httpclienttest.Answer
		want    string
	}{
		"open":                  {[]httpclienttest.Answer{open}, address},
		"open to one site":      {[]httpclienttest.Answer{open.WithHeader("Access-Control-Allow-Origin", "https://example.com")}, ""},
		"refuses OPTIONS":       {[]httpclienttest.Answer{httpclienttest.Status(http.StatusMethodNotAllowed), open}, address},
		"refuses both":          {[]httpclienttest.Answer{httpclienttest.Status(http.StatusForbidden), httpclienttest.Status(http.StatusForbidden)}, ""},
		"unreachable":           {[]httpclienttest.Answer{httpclienttest.FailedConnection()}, ""},
		"moves to another host": {[]httpclienttest.Answer{movedTo("https://example.org/one.mp3"), open}, "https://example.org/one.mp3"},
		"moves inside":          {[]httpclienttest.Answer{movedTo("http://192.168.0.1/one.mp3"), open}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			httpclienttest.New(client).Respond("*", httpclienttest.NewSequence(test.answers...))

			if url := podcasts.FindStreamableURL(client.Context(), models.Song{Path: address}); url != test.want {
				t.Fatalf("got %q", url)
			}
		})
	}
}

func modified(ago time.Duration) httpclienttest.Response {
	return httpclienttest.Status(http.StatusOK).WithHeader("Last-Modified", time.Now().Add(-ago).UTC().Format(http.TimeFormat))
}

func movedTo(address string) httpclienttest.Response {
	return httpclienttest.Status(http.StatusFound).WithHeader("Location", address)
}
