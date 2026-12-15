package feature_test

import (
	"context"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/blevesearch/bleve/v2"
	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/search"

	"app/database/factories"
	"app/models"
	"app/services/searchindex"
	"app/tests"
	"app/values"
)

func withSearchIndex(t *testing.T) (*laraveltest.Client, string) {
	t.Helper()

	folder := t.TempDir()

	return tests.New(t, laraveltest.Env(map[string]string{"SEARCH_ENGINE": "bleve", "SEARCH_INDEX_PATH": folder}), laraveltest.FakeDisk("images")), folder
}

func assertFound(t *testing.T, client *laraveltest.Client, terms string, songs ...models.Song) {
	t.Helper()

	keys, err := search.Query[models.Song](terms).Keys(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	ids := make([]string, len(keys))
	for i, key := range keys {
		ids[i] = key.(string)
	}
	assertIDs(t, ids, keysOf(songs)...)
}

func deleteIndex(t *testing.T, folder string) {
	t.Helper()

	if err := os.RemoveAll(filepath.Join(folder, "koel-go-3", "songs")); err != nil {
		t.Fatal(err)
	}
}

func corruptSongsIndex(t *testing.T, folder string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(folder, "koel-go-3", "songs", "store", "root.bolt"), []byte("not an index"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func buildIndexes(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	if err := client.Tick(searchindex.BuildTick); err != nil {
		t.Fatal(err)
	}
}

func TestASearchForgivesTyposByTheLengthOfTheWord(t *testing.T) {
	client, _ := withSearchIndex(t)
	song := client.Create(factories.Song, titled("Supersonic Cat"))
	client.Create(factories.Song, titled("Champagne Supernova"))

	assertFound(t, client, "suprsnic cat", song)
	assertFound(t, client, "supersonic cot")
}

func TestTheLastSearchedWordMatchesTheStartOfAWord(t *testing.T) {
	client, _ := withSearchIndex(t)
	song := client.Create(factories.Song, titled("Here Comes Wonderwall"))

	assertFound(t, client, "here com", song)
	assertFound(t, client, "here wodner", song)
	assertFound(t, client, "com here")
}

func TestASearchIgnoresCaseAndAccents(t *testing.T) {
	client, _ := withSearchIndex(t)
	song := client.Create(factories.Song, titled("Jóga & Björk"))

	assertFound(t, client, "JOGA bjork", song)
}

func TestAShortFormIsFoundWithAndWithoutItsApostrophe(t *testing.T) {
	client, _ := withSearchIndex(t)
	yours := client.Create(factories.Song, titled("I'm Yours"))
	plan := client.Create(factories.Song, titled("God's Plan"))
	dont := client.Create(factories.Song, titled("Dont Stop"))

	for terms, song := range map[string]models.Song{
		"im yours": yours, "I’m yours": yours, "i m yours": yours, "god plan": plan, "don't stop": dont,
	} {
		assertFound(t, client, terms, song)
	}
}

func TestExactMatchesRankAboveTypos(t *testing.T) {
	client, _ := withSearchIndex(t)
	client.Create(factories.Song, titled("Yesterdays"))
	exact := client.Create(factories.Song, titled("Yesterday"))
	client.CreateMany(5, factories.Song, titled("Yesterday Once"))

	keys, err := search.Query[models.Song]("yesterday").Limit(1).Keys(client.Context())
	if err != nil || len(keys) != 1 || keys[0] != exact.ID {
		t.Fatalf("got %v and %v, want %s first", keys, err, exact.ID)
	}
}

func TestACommonExactMatchRanksAboveRareOthers(t *testing.T) {
	client, _ := withSearchIndex(t)
	exact := client.CreateMany(60, factories.Artist, named("Love"))
	client.Create(factories.Artist, named("Loverboy"))
	client.Create(factories.Artist, named("Dove"))

	keys, err := search.Query[models.Artist]("love").Limit(len(exact)).Keys(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if slices.ContainsFunc(exact, func(artist models.Artist) bool { return !slices.Contains(keys, any(artist.ID)) }) {
		t.Error("an artist called Love isn't among the first")
	}
}

func TestAVeryLongWordFindsNothing(t *testing.T) {
	client, _ := withSearchIndex(t)
	client.Create(factories.Song)

	for _, word := range []string{strings.Repeat("a", 39), strings.Repeat("a", 8000), strings.Repeat("wonder", 300)} {
		assertFound(t, client, word)
	}
}

func TestTitlesRankAboveEpisodeDescriptions(t *testing.T) {
	client, _ := withSearchIndex(t)
	title := client.Create(factories.Song, titled("Wonderwall"))
	episode := client.Create(factories.Song, titled("Episode 12"), func(song *models.Song) {
		song.EpisodeMetadata = &values.Lenient[values.EpisodeMetadata]{V: values.EpisodeMetadata{
			Description: new("This week we talk about a wonder of the world, the pyramids, and the people who built them."),
		}}
	})

	assertFound(t, client, "wonder", title, episode)
}

func TestTermsWithoutLettersFindOnlyATitleThatIsExactlyThem(t *testing.T) {
	client, _ := withSearchIndex(t)
	divide := client.Create(factories.Song, titled("÷"))
	client.Create(factories.Song, titled("Wonderwall"))

	assertFound(t, client, "÷", divide)
	assertFound(t, client, "!!!")
}

func TestChineseAndJapaneseTitlesMatchPartOfAWord(t *testing.T) {
	client, _ := withSearchIndex(t)
	japanese := client.Create(factories.Song, titled("東京事変"))
	chinese := client.Create(factories.Song, titled("月亮代表我的心"))

	assertFound(t, client, "京事", japanese)
	assertFound(t, client, "代表我", chinese)
	assertFound(t, client, "京代")
}

func TestSearchedWordsPastTheTenthAreIgnored(t *testing.T) {
	client, _ := withSearchIndex(t)
	song := client.Create(factories.Song, titled("one two three four five six seven eight nine ten"))

	assertFound(t, client, "one two three four five six seven eight nine ten eleven", song)
}

func TestOnlyStandardArtistsAreIndexed(t *testing.T) {
	client, _ := withSearchIndex(t)
	client.Create(factories.Artist, func(artist *models.Artist) { artist.StoredName = models.VariousArtistName })
	artist := client.Create(factories.Artist, func(artist *models.Artist) { artist.StoredName = "Various Cruelties" })

	keys, err := search.Query[models.Artist]("various").Keys(client.Context())
	if err != nil || len(keys) != 1 || keys[0] != artist.ID {
		t.Fatalf("got %v and %v, want only %s", keys, err, artist.ID)
	}
}

func TestFlushingLeavesABuiltIndexEmpty(t *testing.T) {
	client, _ := withSearchIndex(t)
	client.Create(factories.Song, titled("Fake Plastic Trees"))
	buildIndexes(t, client)

	client.Command("search:flush Song").AssertSuccessful()
	buildIndexes(t, client)

	assertFound(t, client, "plastic")
}

func TestAMissingIndexFindsNothingUntilItIsBuilt(t *testing.T) {
	client, folder := withSearchIndex(t)
	song := client.Create(factories.Song, titled("Bitter Sweet Symphony"))
	deleteIndex(t, folder)
	assertFound(t, client, "bitter")

	queue := queuetest.New(client)
	buildIndexes(t, client)

	assertFound(t, client, "bitter", song)
	queue.AssertNothingPushed()
}

func TestAnOutdatedIndexIsBuiltAgain(t *testing.T) {
	client, folder := withSearchIndex(t)
	song := client.Create(factories.Song, titled("Lucky Man"))
	buildIndexes(t, client)
	gone := client.Create(factories.Song, titled("Lucky Star"))
	if _, err := model.Query[models.Song]().WhereEq("id", gone.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	index, err := bleve.Open(filepath.Join(folder, "koel-go-3", "songs"))
	if err != nil {
		t.Fatal(err)
	}
	if err := index.SetInternal([]byte("koel fingerprint"), []byte("older")); err != nil {
		t.Fatal(err)
	}
	if err := index.Close(); err != nil {
		t.Fatal(err)
	}
	buildIndexes(t, client)

	assertFound(t, client, "lucky", song)
}

func TestACorruptIndexIsBuiltAgain(t *testing.T) {
	client, folder := withSearchIndex(t)
	song := client.Create(factories.Song, titled("Karma Police"))
	buildIndexes(t, client)
	corruptSongsIndex(t, folder)

	if _, err := search.Query[models.Song]("karma").Keys(client.Context()); err == nil {
		t.Fatal("a corrupt index was searched without an error")
	}

	buildIndexes(t, client)

	assertFound(t, client, "karma", song)
}

func TestALibraryThatAnotherKoelChangedIsIndexedAgain(t *testing.T) {
	client, _ := withSearchIndex(t)
	song := client.Create(factories.Song, titled("Street Spirit"))
	buildIndexes(t, client)
	later := client.Now().Add(time.Minute)
	if _, err := model.Query[models.Song]().WhereEq("id", song.ID).Update(client.Context(), db.Values{"title": "Fade Out", "updated_at": later}); err != nil {
		t.Fatal(err)
	}

	buildIndexes(t, client)
	assertFound(t, client, "fade")

	if err := searchindex.BuildMissingIndexes().Run(client.Context()); err != nil {
		t.Fatal(err)
	}
	assertFound(t, client, "fade", song)
}

func TestSearchingGoesOnWhileAnIndexCatchesUp(t *testing.T) {
	onQuery := func() {}
	folder := t.TempDir()
	client := tests.New(t, laraveltest.Env(map[string]string{"SEARCH_ENGINE": "bleve", "SEARCH_INDEX_PATH": folder}),
		laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
			options.QueryListener = func(context.Context, db.ExecutedQuery) { onQuery() }
		}))
	song := client.Create(factories.Song, titled("Street Spirit"))
	gone := client.Create(factories.Song, titled("Street Life"))
	buildIndexes(t, client)
	if _, err := model.Query[models.Song]().WhereEq("id", gone.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	searches := 0
	onQuery = func() {
		searches++
		assertFound(t, client, "spirit", song)
	}
	if err := searchindex.BuildMissingIndexes().Run(client.Context()); err != nil {
		t.Fatal(err)
	}
	onQuery = func() {}

	if searches == 0 {
		t.Error("nothing was searched while the index caught up")
	}
	assertFound(t, client, "street", song)
}

func TestAnIdleKoelWritesNothingToTheIndexes(t *testing.T) {
	client, folder := withSearchIndex(t)
	client.Create(factories.Song)
	buildIndexes(t, client)
	before := writeTimesIn(t, folder)

	buildIndexes(t, client)
	if err := searchindex.BuildMissingIndexes().Run(client.Context()); err != nil {
		t.Fatal(err)
	}

	if after := writeTimesIn(t, folder); !maps.Equal(after, before) {
		t.Errorf("files changed from %v to %v", before, after)
	}
}

func writeTimesIn(t *testing.T, folder string) map[string]time.Time {
	t.Helper()

	times := map[string]time.Time{}
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		info, err := entry.Info()
		times[path] = info.ModTime()

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	return times
}

func TestAnImportWaitsForAnotherBuildAndSaysSo(t *testing.T) {
	client, _ := withSearchIndex(t)
	build := cache.Lock("search index build", time.Minute)
	if acquired, err := build.Acquire(client.Context()); !acquired || err != nil {
		t.Fatal(acquired, err)
	}

	waited := false
	err := searchindex.ImportAll(client.Context(), func() {
		waited = true
		if _, err := build.Release(client.Context()); err != nil {
			t.Error(err)
		}
	})
	if err != nil || !waited {
		t.Fatalf("waited: %t, %v", waited, err)
	}
}

func TestAFolderKoelDidNotMakeIsLeftAlone(t *testing.T) {
	client, folder := withSearchIndex(t)
	song := filepath.Join(folder, "koel-go-3", "songs", "Radiohead", "Creep.mp3")
	if err := os.MkdirAll(filepath.Dir(song), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(song, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := client.Tick(searchindex.BuildTick); err == nil {
		t.Error("the index was built in a folder that isn't Koel's")
	}
	client.Command("koel:search:import").AssertFailed()

	if _, err := os.Stat(song); err != nil {
		t.Error(err)
	}
}

func TestAnIndexThatCannotBeOpenedForNowIsKept(t *testing.T) {
	client, folder := withSearchIndex(t)
	song := client.Create(factories.Song, titled("Paranoid Android"))
	buildIndexes(t, client)
	file := filepath.Join(folder, "koel-go-3", "songs", "store", "root.bolt")
	if err := os.Chmod(file, 0); err != nil {
		t.Fatal(err)
	}

	if err := client.Tick(searchindex.BuildTick); err == nil {
		t.Error("an index that can't be opened was reported as fine")
	}
	if err := os.Chmod(file, 0o600); err != nil {
		t.Fatal(err)
	}

	assertFound(t, client, "paranoid", song)
}

func TestImportingBuildsEveryIndexAgain(t *testing.T) {
	client, folder := withSearchIndex(t)
	song := client.Create(factories.Song, titled("Clocks"))
	deleteIndex(t, folder)

	client.Command("koel:search:import").AssertSuccessful()

	assertFound(t, client, "clocks", song)
	for _, name := range []string{"songs", "albums", "artists", "podcasts", "radio_stations"} {
		if built, err := searchindex.NewBleve(folder).IsBuilt(client.Context(), name); !built || err != nil {
			t.Errorf("the index %s isn't built: %v", name, err)
		}
	}
}
