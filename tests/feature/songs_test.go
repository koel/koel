package feature_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/tests"
)

type identified struct {
	ID string `json:"id"`
}

type listPage struct {
	Data []identified `json:"data"`
	Meta struct {
		NextCursor *string `json:"next_cursor"`
	} `json:"meta"`
}

func idsOf(items []identified) []string {
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}

	return ids
}

func keysOf[M any](items []M) []string {
	ids := make([]string, len(items))
	for i, key := range model.Keys(items) {
		ids[i] = fmt.Sprint(key)
	}

	return ids
}

func listedIDs(client *laraveltest.Client, path string) []string {
	return idsOf(client.GetJSON(path).AssertOK().JSON[[]identified]())
}

func walkPages(client *laraveltest.Client, path string) []string {
	var ids []string
	for cursor, pages := "", 0; pages < 10; pages++ {
		page := client.GetJSON(path + "&cursor=" + cursor).AssertOK().JSON[listPage]()
		ids = append(ids, idsOf(page.Data)...)
		if page.Meta.NextCursor == nil {
			break
		}
		cursor = *page.Meta.NextCursor
	}

	return ids
}

func assertIDs(t *testing.T, got []string, want ...string) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Fatalf("got the IDs %v, want %v", got, want)
	}
}

func titled(title string) func(*models.Song) {
	return func(song *models.Song) { song.StoredTitle = title }
}

func songIn(client *laraveltest.Client, genres ...models.Genre) models.Song {
	song := client.Create(factories.Song)
	attachGenre(client, song, genres...)

	return song
}

func attachGenre(client *laraveltest.Client, song models.Song, genres ...models.Genre) {
	for _, genre := range genres {
		if err := model.AttachTo(client.Context(), &song, "genres", genre); err != nil {
			panic(err)
		}
	}
}

func rate(client *laraveltest.Client, user models.User, song models.Song, stars int64) {
	client.Create(factories.Rating.For(user, "user").For(song, "rateable"), func(rating *models.Rating) { rating.Rating = stars })
}

func favorite(client *laraveltest.Client, user models.User, song models.Song) {
	client.Create(factories.Favorite.For(user, "user").For(song, "favoriteable"))
}

func analyze(client *laraveltest.Client, song models.Song) {
	err := db.Table("song_analyses").Insert(client.Context(), db.Values{
		"song_id": song.ID, "loudness": -9.5, "true_peak": 0.8, "waveform": "[0.1,0.5,0.25]",
	})
	if err != nil {
		panic(err)
	}
}

func TestSongsAreListedPageByPage(t *testing.T) {
	client := tests.New(t)
	client.CreateMany(51, factories.Song)
	client = tests.LogIn(client)

	client.GetJSON("/api/songs?page=2").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("links.next", nil).
		AssertJSONPath("meta.current_page", 2).
		AssertJSONPath("meta.per_page", 50).
		AssertJSONPath("meta.from", 51).
		AssertJSONPath("meta.to", 51)

	first := client.GetJSON("/api/songs?cursor=").
		AssertOK().
		AssertJSONCount("data", 50).
		AssertJSONPath("meta.prev_cursor", nil).
		AssertJSONPathWhere("links.next", func(link string) bool { return strings.Contains(link, "/api/songs?cursor=") })
	cursor := *first.JSON[listPage]().Meta.NextCursor

	client.GetJSON("/api/songs?cursor="+cursor).AssertOK().AssertJSONCount("data", 1).AssertJSONPath("meta.next_cursor", nil)
}

func TestACursorWalksEverySortWithoutSkippingOrRepeatingASong(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	rock, jazz := client.Create(factories.Genre), client.Create(factories.Genre)
	songs := client.CreateMany(60, factories.Song)
	for i, song := range songs {
		switch {
		case i < 20:
			rate(client, user, song, int64(i%5+1))
		case i < 30:
			favorite(client, user, song)
		case i < 50:
			attachGenre(client, song, rock, jazz)
		}
	}
	client = client.ActingAs(&user)
	want := keysOf(songs)
	slices.Sort(want)

	for _, sort := range []string{"title", "track", "length", "year", "artist_name", "album_name", "rating", "favorite", "genre", "created_at"} {
		for _, order := range []string{"asc", "desc"} {
			ids := walkPages(client, "/api/songs?sort="+sort+"&order="+order)
			slices.Sort(ids)

			if !slices.Equal(ids, want) {
				t.Errorf("sorting by %s %s lists %d songs, not each of the 60 once", sort, order, len(ids))
			}
		}
	}
}

func TestSongsSortByTheGivenColumns(t *testing.T) {
	client := tests.New(t)
	user, other := client.Create(factories.User), client.Create(factories.User)
	zebra := client.Create(factories.Song, titled("The Zebra"), func(song *models.Song) { song.Disc, song.Track = 2, new(int64(1)) })
	apple := client.Create(factories.Song, titled("Apple"), func(song *models.Song) { song.Disc, song.Track = 1, new(int64(3)) })
	mango := client.Create(factories.Song, titled("Mango"), func(song *models.Song) { song.Disc, song.Track = 1, new(int64(2)) })
	rate(client, user, apple, 2)
	rate(client, user, zebra, 5)
	rate(client, other, mango, 5)
	favorite(client, user, mango)
	favorite(client, other, apple)
	client = client.ActingAs(&user)

	for query, want := range map[string][]string{
		"sort=title":                     {apple.ID, mango.ID, zebra.ID},
		"sort=songs.title&order=desc":    {zebra.ID, mango.ID, apple.ID},
		"sort=track":                     {mango.ID, apple.ID, zebra.ID},
		"sort=rating&order=desc":         {zebra.ID, apple.ID, mango.ID},
		"sort=favorite,title&order=desc": {mango.ID, zebra.ID, apple.ID},
	} {
		t.Run(query, func(t *testing.T) {
			assertIDs(t, idsOf(client.GetJSON("/api/songs?" + query).AssertOK().JSON[listPage]().Data), want...)
		})
	}
}

func TestSortingByAlbumKeepsTheTrackOrderOfACompilation(t *testing.T) {
	client := tests.New(t)
	compilation := client.Create(factories.Album.For(namedArtist(client, models.VariousArtistName), "artist"), func(album *models.Album) { album.StoredName = "Hits" })
	inCompilation := func(artist string, track int64) models.Song {
		return client.Create(factories.Song.For(compilation, "album"), func(song *models.Song) {
			song.AlbumName, song.ArtistName, song.Track = new("Hits"), &artist, &track
		})
	}
	first := inCompilation("Zappa", 1)
	second := inCompilation("ABBA", 2)

	assertIDs(t, idsOf(tests.LogIn(client).GetJSON("/api/songs?sort=album_name").JSON[listPage]().Data), first.ID, second.ID)
}

func TestPagesSortedByGenreLoseNoSongOfSeveralGenres(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	rock := client.Create(factories.Genre, func(genre *models.Genre) { genre.Name = "Rock" })
	pop := client.Create(factories.Genre, func(genre *models.Genre) { genre.Name = "pop" })
	album := client.Create(factories.Album)
	for range 60 {
		attachGenre(client, songOn(client, album, *album.Artist), rock, pop)
	}
	client = client.ActingAs(&user)

	for _, order := range []string{"asc", "desc"} {
		ids := walkPages(client, "/api/songs?sort=genre&order="+order)
		slices.Sort(ids)
		if len(ids) != 60 || len(slices.Compact(ids)) != 60 {
			t.Errorf("the pages in %s order hold %d songs", order, len(ids))
		}
	}
}

func TestAnUnknownSortOrOrderIsInvalid(t *testing.T) {
	client := tests.LogIn(tests.New(t))

	client.GetJSON("/api/songs?sort=path").AssertInvalidMessage("sort", "Invalid sort column.")
	client.GetJSON("/api/songs?order=sideways").AssertInvalidMessage("order", "The selected order is invalid.")
}

func TestASongIsShownWithWhatTheUserDidWithIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	album := client.Create(factories.Album, func(album *models.Album) { album.Cover = new("cover.webp") })
	song := client.Create(factories.Song.For(album, "album").State(factories.OwnedBy(user)), func(song *models.Song) {
		song.FileSize = new(int64(12_345_678))
		song.MBID = new("4d1f7b6e-1d6e-4b3f-9a0d-8c2f1a5b6c7d")
	})
	analyze(client, song)
	rate(client, user, song, 4)
	favorite(client, user, song)
	client.Create(factories.Interaction.For(user, "user").For(song, "song"), func(interaction *models.Interaction) { interaction.PlayCount = 3 })

	client.ActingAs(&user).GetJSON("/api/songs/"+song.ID).
		AssertOK().
		AssertJSON(map[string]any{
			"type":            "songs",
			"id":              song.ID,
			"title":           song.Title(),
			"album_artist_id": album.ArtistID,
			"rating":          4,
			"favorite":        true,
			"liked":           true,
			"play_count":      3,
			"owner_id":        user.PublicID,
			"file_size":       12_345_678,
			"mbid":            "4d1f7b6e-1d6e-4b3f-9a0d-8c2f1a5b6c7d",
			"is_external":     false,
		}).
		AssertJSONPathWhere("album_small_cover", func(url string) bool { return strings.HasSuffix(url, "/cover.webp") }).
		AssertJSONMissingPath("loudness").
		AssertJSONMissingPath("path")

	tests.Plus(client).ActingAs(&user).GetJSON("/api/songs/"+song.ID).
		AssertJSONPath("loudness", -9.5).
		AssertJSONPath("true_peak", 0.8).
		AssertJSONPath("hidden", false)
}

func TestWithoutMusicBrainzTheMBIDIsLeftOut(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"USE_MUSICBRAINZ": "false"}))
	song := client.Create(factories.Song, func(song *models.Song) { song.MBID = new("4d1f7b6e-1d6e-4b3f-9a0d-8c2f1a5b6c7d") })

	tests.LogIn(client).GetJSON("/api/songs/" + song.ID).AssertOK().AssertJSONMissingPath("mbid")
}

func TestASongIsForbiddenToThoseWithoutAccessAndNotFoundWhenMissing(t *testing.T) {
	client := tests.Plus(tests.New(t))
	song := client.Create(factories.Song.State(factories.OwnedBy(client.Create(factories.User))))
	client = tests.LogIn(client)

	client.GetJSON("/api/songs/" + song.ID).AssertForbidden()
	client.GetJSON("/api/songs/00000000-0000-4000-8000-000000000000").AssertNotFound()
}

func TestAFavoriteEpisodeIsShownWithItsPodcast(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	podcast := client.Create(factories.Podcast, func(podcast *models.Podcast) {
		podcast.Title, podcast.Image = "A Podcast", "https://example.com/cover.jpg"
	})
	episode := client.Create(factories.Song, func(song *models.Song) { song.PodcastID = &podcast.ID })
	favorite(client, user, episode)

	client.ActingAs(&user).GetJSON("/api/songs/favorites").
		AssertOK().
		AssertJSONPath("0.type", "episodes").
		AssertJSONPath("0.podcast_title", "A Podcast").
		AssertJSONPath("0.episode_image", "https://example.com/cover.jpg").
		AssertJSONMissingPath("0.owner_id")
}

func TestFavoritesAreListedInTheOrderTheUserArranged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	songs := client.CreateMany(3, factories.Song)
	for i, position := range []int64{2, 1} {
		client.Create(factories.Favorite.For(user, "user").For(songs[i], "favoriteable"), func(favorite *models.Favorite) { favorite.Position = position })
	}

	assertIDs(t, listedIDs(client.ActingAs(&user), "/api/songs/favorite"), songs[1].ID, songs[0].ID)
}

func TestRecentlyPlayedSongsAreListedOnceLatestFirst(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	songs := client.CreateMany(3, factories.Song)
	playedAgo := func(song models.Song, ago time.Duration) {
		client.Create(factories.Interaction.For(user, "user").For(song, "song"), func(interaction *models.Interaction) {
			interaction.LastPlayedAt = new(client.Now().Add(-ago))
		})
	}
	playedAgo(songs[0], time.Minute)
	playedAgo(songs[1], 0)
	playedAgo(songs[1], 0)

	assertIDs(t, listedIDs(client.ActingAs(&user), "/api/songs/recently-played"), songs[1].ID, songs[0].ID)
}

func TestSongsByIDsLeaveOutWhatTheUserCannotAccess(t *testing.T) {
	client := tests.Plus(tests.New(t))
	user := client.Create(factories.User)
	own := client.CreateMany(2, factories.Song.State(factories.OwnedBy(user)))
	private := client.Create(factories.Song.State(factories.OwnedBy(client.Create(factories.User))))

	got := client.ActingAs(&user).PostJSON("/api/songs/by-ids", map[string]any{"ids": []string{own[1].ID, private.ID, own[0].ID}}).
		AssertOK().JSON[[]identified]()
	ids, want := idsOf(got), keysOf(own)
	slices.Sort(ids)
	slices.Sort(want)

	assertIDs(t, ids, want...)
}

func TestAListOfSongsCanNameMoreThanAThousand(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	album := client.Create(factories.Album)
	client.InsertMany(1100, factories.Song.For(album, "album").For(album.Artist, "artist"))
	ids, err := model.Query[models.Song]().Pluck[string](client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).PostJSON("/api/songs/by-ids", map[string]any{"ids": ids}).AssertOK().AssertJSONCount("", 1100)
}

func TestHidingSongsNeedsPlusAndAccessAndCanBeUndone(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	song := client.Create(factories.Song.State(factories.OwnedBy(user)))
	private := client.Create(factories.Song.State(factories.OwnedBy(client.Create(factories.User))))
	songs := map[string]any{"songs": []string{song.ID}}
	client = client.ActingAs(&user)

	client.GetJSON("/api/songs/hidden").AssertNotFound()
	tests.Plus(client)

	client.PostJSON("/api/songs/hide", map[string]any{"songs": []string{song.ID, song.ID}}).AssertNoContent()
	client.PostJSON("/api/songs/hide", songs).AssertNoContent()
	client.GetJSON("/api/songs/hidden").AssertJSONCount("", 1).AssertJSONPath("0.id", song.ID).AssertJSONPath("0.hidden", true)
	client.GetJSON("/api/queue/fetch?order=rand&limit=5").AssertOK().AssertJSONCount("", 0)

	client.PostJSON("/api/songs/hide", map[string]any{"songs": []string{private.ID}}).AssertForbidden()

	client.PostJSON("/api/songs/unhide", songs).AssertNoContent()
	client.GetJSON("/api/songs/hidden").AssertJSONCount("", 0)
}

func TestTheWaveformOfAnAnalyzedSongIsShown(t *testing.T) {
	client := tests.Plus(tests.New(t))
	user := client.Create(factories.User)
	song := client.Create(factories.Song.State(factories.OwnedBy(user)))
	client = client.ActingAs(&user)

	client.GetJSON("/api/songs/" + song.ID + "/waveform").AssertNotFound().AssertExactJSON(map[string]any{"message": ""})
	analyze(client, song)

	etag := client.GetJSON("/api/songs/" + song.ID + "/waveform").
		AssertOK().
		AssertExactJSON(map[string]any{"waveform": []float64{0.1, 0.5, 0.25}}).
		AssertHeaderPresent("ETag").Header.Get("ETag")
	client.WithHeader("If-None-Match", etag).GetJSON("/api/songs/" + song.ID + "/waveform").AssertNotModified()

	tests.LogIn(client).GetJSON("/api/songs/" + song.ID + "/waveform").AssertForbidden()
}

func TestTheOwnerMakesSongsPublicAndPrivate(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner, collaborator := client.Create(factories.User), client.Create(factories.User)
	shared := client.Create(factories.Song.State(factories.OwnedBy(owner)))
	unshared := client.Create(factories.Song.State(factories.OwnedBy(owner)))
	playlist := client.Create(sharedPlaylist(owner, collaborator))
	addToPlaylist(client, playlist, owner, shared)
	songs := map[string]any{"songs": []string{shared.ID, unshared.ID}}

	client.ActingAs(&collaborator).PutJSON("/api/songs/publicize", songs).AssertForbidden()
	client = client.ActingAs(&owner)
	client.PutJSON("/api/songs/publicize", songs).AssertNoContent()
	client.AssertDatabaseHas("songs", map[string]any{"id": shared.ID, "is_public": true})
	client.AssertDatabaseHas("songs", map[string]any{"id": unshared.ID, "is_public": true})

	client.PutJSON("/api/songs/privatize", songs).AssertOK().AssertExactJSON([]string{unshared.ID})
	client.AssertDatabaseHas("songs", map[string]any{"id": shared.ID, "is_public": true})
	client.AssertDatabaseHas("songs", map[string]any{"id": unshared.ID, "is_public": false})
}

func TestAQueueIsFetchedAtRandomOrSorted(t *testing.T) {
	client := tests.New(t)
	apple, mango, zebra := client.Create(factories.Song, titled("Apple")), client.Create(factories.Song, titled("Mango")), client.Create(factories.Song, titled("Zebra"))
	client = tests.LogIn(client)

	client.GetJSON("/api/queue/fetch?order=rand&limit=2").AssertOK().AssertJSONCount("", 2)
	assertIDs(t, listedIDs(client, "/api/queue/fetch?order=desc&sort=title&limit=2"), zebra.ID, mango.ID)
	assertIDs(t, listedIDs(client, "/api/queue/fetch?order=asc&sort=title&limit=1"), apple.ID)
	client.GetJSON("/api/queue/fetch?order=asc&sort=nope&limit=2").AssertInvalid("sort")
}

func adminOf(client *laraveltest.Client) models.User {
	return client.Create(factories.UserWithRole(enums.RoleAdmin))
}
