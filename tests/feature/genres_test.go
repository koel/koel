package feature_test

import (
	"slices"
	"strings"
	"testing"

	"app/database/factories"
	"app/models"
	"app/services/library"
	"app/tests"
)

func TestGenresAreListedWithTheirSongsAndTheOnesWithoutAGenre(t *testing.T) {
	client := tests.New(t)
	rock := client.Create(factories.Genre, func(genre *models.Genre) { genre.Name = "Rock" })
	jazz := client.Create(factories.Genre, func(genre *models.Genre) { genre.Name = "Jazz" })
	songIn(client, rock)
	songIn(client, rock, jazz)
	songIn(client)
	client = tests.LogIn(client)

	client.GetJSON("/api/genres").
		AssertOK().
		AssertJSONCount("", 3).
		AssertJSON([]any{
			map[string]any{"type": "genres", "id": "no-genre", "name": "", "song_count": 1},
			map[string]any{"id": jazz.PublicID, "name": "Jazz", "song_count": 1},
			map[string]any{"id": rock.PublicID, "name": "Rock", "song_count": 2},
		})
	client.GetJSON("/api/genres/"+rock.PublicID).AssertOK().AssertJSONPath("song_count", 2)
	client.GetJSON("/api/genres/no-genre").AssertOK().AssertJSONPath("song_count", 1)
	client.GetJSON("/api/genres/nope").AssertNotFound()
}

func TestGenreCountsAreKeptUntilTheLibraryChanges(t *testing.T) {
	client := tests.LogIn(tests.New(t))
	rock := client.Create(factories.Genre)
	songIn(client, rock)
	client.GetJSON("/api/genres").AssertJSONPath("0.song_count", 1)
	songIn(client, rock)
	client.GetJSON("/api/genres").AssertJSONPath("0.song_count", 1)

	if err := library.MarkChanged(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/genres").AssertJSONPath("0.song_count", 2)
}

func TestGenresCountOnlySongsTheUserCanSee(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner := client.Create(factories.User)
	user := client.Create(factories.User.State(factories.InOrganizationOf(owner)))
	rock := client.Create(factories.Genre)
	for _, song := range []models.Song{
		client.Create(factories.Song.State(factories.OwnedBy(owner))),
		client.Create(factories.Song.State(factories.OwnedBy(owner), factories.PublicSong)),
	} {
		attachGenre(client, song, rock)
	}

	client.ActingAs(&user).GetJSON("/api/genres").AssertJSONCount("", 1).AssertJSONPath("0.song_count", 1)
}

func TestAGenresSongsArePagedAndQueued(t *testing.T) {
	client := tests.New(t)
	rock := client.Create(factories.Genre)
	inRock := []string{songIn(client, rock).ID, songIn(client, rock).ID, songIn(client, rock).ID}
	without := songIn(client)
	client = tests.LogIn(client)

	client.GetJSON("/api/genres/"+rock.PublicID+"/songs").AssertOK().AssertJSONCount("data", 3)
	assertIDs(t, idsOf(client.GetJSON("/api/genres/no-genre/songs?cursor=").JSON[listPage]().Data), without.ID)

	for _, query := range []string{"limit=2&random=true", "limit=2"} {
		ids := listedIDs(client, "/api/genres/"+rock.PublicID+"/songs/queue?"+query)
		if len(ids) != 2 || !slices.Contains(inRock, ids[0]) || !slices.Contains(inRock, ids[1]) {
			t.Errorf("queuing with %s gives %v", query, ids)
		}
	}

	for _, query := range []string{"limit=5&random=true", "limit=5"} {
		assertIDs(t, listedIDs(client, "/api/genres/no-genre/songs/queue?"+query), without.ID)
	}
}

func TestAGenreIsFoundByItsPublicIDInCapitals(t *testing.T) {
	client := tests.New(t)
	rock := client.Create(factories.Genre)

	tests.LogIn(client).GetJSON("/api/genres/"+strings.ToUpper(rock.PublicID)).AssertOK().AssertJSONPath("id", rock.PublicID)
}
