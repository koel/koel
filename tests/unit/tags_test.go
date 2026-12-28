package unit_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/repositories"
	"app/services/library"
	"app/services/tags"
	"app/tests"
)

func namedTag(client *laraveltest.Client, user models.User, name string, states ...func(*models.Tag)) models.Tag {
	return client.Create(factories.Tag.For(user, "user"), append(states, func(tag *models.Tag) { tag.Name = name })...)
}

func idsTagged[R any](t *testing.T, client *laraveltest.Client, tag models.Tag, relation string) []string {
	t.Helper()

	ids, err := model.Related[R](&tag, relation).OrderBy(relation + ".id").Pluck[string](client.Context(), relation+".id")
	if err != nil {
		t.Fatal(err)
	}

	return ids
}

func sortedIDs(ids ...string) []string {
	ids = slices.Clone(ids)
	slices.Sort(ids)

	return ids
}

func assertSameIDs(t *testing.T, got, want []string) {
	t.Helper()

	if !slices.Equal(got, sortedIDs(want...)) {
		t.Errorf("got %v, want %v", got, sortedIDs(want...))
	}
}

func TestAddedTagsGoOnEveryItemAndTheMissingOnesAreCreated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	songs := client.CreateMany(2, factories.Song)
	chill := namedTag(client, user, "Chill")
	ids := []string{songs[0].ID, songs[1].ID}

	if err := tags.UpdateAssignments(client.Context(), user, enums.TaggablePlayable, ids, []string{"chill", " Road Trip ", "road trip"}, nil); err != nil {
		t.Fatal(err)
	}

	found, err := repositories.GetTagsOfUser(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 2 || found[0].Name != "Chill" || found[1].Name != "Road Trip" {
		t.Fatalf("the user has the tags %v, want Chill and Road Trip", found)
	}
	assertSameIDs(t, idsTagged[models.Song](t, client, chill, "songs"), ids)
	assertSameIDs(t, idsTagged[models.Song](t, client, found[1], "songs"), ids)
}

func TestRemovedTagsComeOffTheItemsRegardlessOfCase(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	albums := client.CreateMany(3, factories.Album)
	tag := client.Create(factories.Tag.For(user, "user").AttachTo("albums", albums[0].ID, albums[1].ID, albums[2].ID), func(tag *models.Tag) { tag.Name = "Chill" })

	err := tags.UpdateAssignments(client.Context(), user, enums.TaggableAlbum, []string{albums[0].ID, albums[1].ID}, nil, []string{"CHILL"})
	if err != nil {
		t.Fatal(err)
	}

	assertSameIDs(t, idsTagged[models.Album](t, client, tag, "albums"), []string{albums[2].ID})
}

func TestRemovingTagsLeavesOtherUsersTagsAlone(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	song := client.Create(factories.Song)
	someoneElses := client.Create(factories.Tag.AttachTo("songs", song.ID), func(tag *models.Tag) { tag.Name = "Chill" })

	if err := tags.UpdateAssignments(client.Context(), user, enums.TaggablePlayable, []string{song.ID}, nil, []string{"Chill"}); err != nil {
		t.Fatal(err)
	}

	assertSameIDs(t, idsTagged[models.Song](t, client, someoneElses, "songs"), []string{song.ID})
}

func TestATagThatRemovalLeavesEmptyIsDeleted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	song := client.Create(factories.Song)
	tag := client.Create(factories.Tag.For(user, "user").AttachTo("songs", song.ID), func(tag *models.Tag) { tag.Name = "Chill" })

	if err := tags.UpdateAssignments(client.Context(), user, enums.TaggablePlayable, []string{song.ID}, nil, []string{"Chill"}); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&tag)
}

func TestRenamingATagToAnotherOfTheUsersMovesEverythingOntoIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	songs := client.CreateMany(2, factories.Song)
	album, artist := client.Create(factories.Album), client.Create(factories.Artist)
	podcast, station := client.Create(factories.Podcast), client.Create(factories.RadioStation)
	mellow := client.Create(factories.Tag.For(user, "user").AttachTo("songs", songs[0].ID), func(tag *models.Tag) { tag.Name = "Mellow" })
	chill := client.Create(factories.Tag.For(user, "user").
		AttachTo("songs", songs[0].ID, songs[1].ID).
		AttachTo("albums", album.ID).
		AttachTo("artists", artist.ID).
		AttachTo("podcasts", podcast.ID).
		AttachTo("radio_stations", station.ID))

	renamed, err := tags.Rename(client.Context(), chill, "mellow")
	if err != nil {
		t.Fatal(err)
	}

	if renamed.ID != mellow.ID || renamed.Name != "Mellow" {
		t.Errorf("the rename gave %s %q, want %s Mellow", renamed.ID, renamed.Name, mellow.ID)
	}
	client.AssertModelMissing(&chill)
	assertSameIDs(t, idsTagged[models.Song](t, client, mellow, "songs"), []string{songs[0].ID, songs[1].ID})
	assertSameIDs(t, idsTagged[models.Album](t, client, mellow, "albums"), []string{album.ID})
	assertSameIDs(t, idsTagged[models.Artist](t, client, mellow, "artists"), []string{artist.ID})
	assertSameIDs(t, idsTagged[models.Podcast](t, client, mellow, "podcasts"), []string{podcast.ID})
	assertSameIDs(t, idsTagged[models.RadioStation](t, client, mellow, "radio_stations"), []string{station.ID})
}

func TestMergingTagsPointsTheUsersSmartPlaylistRulesAtTheRemainingTag(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	mellow := namedTag(client, user, "Mellow")
	chill := namedTag(client, user, "Chill")
	jazz := namedTag(client, user, "Jazz")
	playlist := client.Create(factories.PlaylistOwnedBy(user), func(playlist *models.Playlist) {
		playlist.StoredRules = new("[" + strings.Join([]string{
			ruleGroup("tag", "is", fmt.Sprintf("[%q]", chill.ID)),
			ruleGroup("tag", "is", fmt.Sprintf("[%q]", jazz.ID)),
			ruleGroup("title", "is", fmt.Sprintf("[%q]", chill.ID)),
		}, ",") + "]")
	})

	if _, err := tags.Rename(client.Context(), chill, "Mellow"); err != nil {
		t.Fatal(err)
	}

	fresh, err := model.Fresh(client.Context(), &playlist)
	if err != nil {
		t.Fatal(err)
	}
	groups, _ := fresh.RuleGroups()
	for i, want := range []string{mellow.ID, jazz.ID, chill.ID} {
		if value := groups[i].Rules[0].Text(0); value != want {
			t.Errorf("rule %d has %s, want %s", i, value, want)
		}
	}
}

func TestATagMayBeRenamedToTheSameNameInAnotherCase(t *testing.T) {
	client := tests.New(t)
	tag := namedTag(client, client.Create(factories.User), "Chill")

	renamed, err := tags.Rename(client.Context(), tag, "chill")
	if err != nil {
		t.Fatal(err)
	}

	if renamed.ID != tag.ID {
		t.Errorf("the rename gave the tag %s, want %s", renamed.ID, tag.ID)
	}
	client.AssertDatabaseHas("tags", map[string]any{"id": tag.ID, "name": "chill"})
}

func TestTheSharedTagsAreTheUsersOwnOnEveryItemNamedOnceOrMore(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	songs := client.CreateMany(2, factories.Song)
	both := []string{songs[0].ID, songs[1].ID}
	shared := client.Create(factories.Tag.For(user, "user").AttachTo("songs", both...))
	client.Create(factories.Tag.For(user, "user").AttachTo("songs", songs[0].ID))
	client.Create(factories.Tag.AttachTo("songs", both...))

	found, err := repositories.GetTagsSharedByTaggables(client.Context(), user, enums.TaggablePlayable, append(both, songs[0].ID))
	if err != nil {
		t.Fatal(err)
	}

	if len(found) != 1 || found[0].ID != shared.ID {
		t.Errorf("the shared tags are %v, want only %s", found, shared.ID)
	}
}

func TestEpisodesAreNoTaggableSongs(t *testing.T) {
	client := tests.New(t)
	song := client.Create(factories.Song)
	podcast := client.Create(factories.Podcast)
	episode := client.Create(factories.Song, func(song *models.Song) { song.PodcastID = &podcast.ID })

	ids, err := repositories.GetIDsOfTaggables(client.Context(), enums.TaggablePlayable, []string{song.ID, episode.ID})
	if err != nil {
		t.Fatal(err)
	}

	assertSameIDs(t, ids, []string{song.ID})
}

func TestPruningTheLibraryDeletesTheTagsWithNothingLeftOnThem(t *testing.T) {
	client := tests.New(t)
	empty := client.Create(factories.Tag)
	ofAnEmptyAlbum := client.Create(factories.Tag.AttachTo("albums", client.Create(factories.Album).ID))
	withSongs := client.Create(factories.Tag.AttachTo("songs", client.Create(factories.Song).ID))
	client.Travel(2 * time.Minute)

	if _, err := library.Prune(client.Context(), false); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&empty).AssertModelMissing(&ofAnEmptyAlbum).AssertModelExists(&withSongs)
}

func TestDeletingSongsDeletesTheTagsTheyLeaveEmpty(t *testing.T) {
	client := tests.New(t)
	songs := client.CreateMany(2, factories.Song)
	emptied := client.Create(factories.Tag.AttachTo("songs", songs[0].ID))
	kept := client.Create(factories.Tag.AttachTo("songs", songs[0].ID, songs[1].ID))

	if err := library.DeleteSongs(client.Context(), []string{songs[0].ID}); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&emptied).AssertModelExists(&kept)
}

func TestMergingAlbumsMovesTheirTagsToTheTarget(t *testing.T) {
	client := tests.New(t)
	source, target := client.Create(factories.Album), client.Create(factories.Album)
	tag := client.Create(factories.Tag.AttachTo("albums", source.ID))

	if err := library.MergeAlbums(client.Context(), source, target); err != nil {
		t.Fatal(err)
	}

	assertSameIDs(t, idsTagged[models.Album](t, client, tag, "albums"), []string{target.ID})
}

func TestMergingArtistsMovesTheirTagsToTheTarget(t *testing.T) {
	client := tests.New(t)
	source, target := client.Create(factories.Artist), client.Create(factories.Artist)
	tag := client.Create(factories.Tag.AttachTo("artists", source.ID))

	if err := library.MergeArtists(client.Context(), source, target); err != nil {
		t.Fatal(err)
	}

	assertSameIDs(t, idsTagged[models.Artist](t, client, tag, "artists"), []string{target.ID})
}
