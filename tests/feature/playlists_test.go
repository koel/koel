package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/tests"
)

const ruleGroupID = "9e3c4b38-6b4b-4bb0-9a43-8d4a8b8d2a01"

func sharedPlaylist(owner, collaborator models.User) *factory.Factory[models.Playlist] {
	return factories.Playlist.AttachWith(map[int64]db.Values{
		owner.ID:        {"role": enums.PlaylistOwner},
		collaborator.ID: {"role": enums.PlaylistCollaborator},
	}, "users")
}

func addToPlaylist(client *laraveltest.Client, playlist models.Playlist, adder models.User, songs ...models.Song) {
	for i, song := range songs {
		client.Create(factories.PlaylistEntry.For(playlist, "playlist").For(song, "song").For(adder, "user"), func(entry *models.PlaylistEntry) {
			entry.Position = int64(i + 1)
		})
	}
}

func ruleGroups(subject, operator string, value ...any) []any {
	return []any{map[string]any{"id": ruleGroupID, "rules": []any{map[string]any{"model": subject, "operator": operator, "value": value}}}}
}

func storedRules(rules string) func(*models.Playlist) {
	return func(playlist *models.Playlist) { playlist.StoredRules = &rules }
}

const titleContainsWanted = `[{"id":"` + ruleGroupID + `","rules":[{"model":"title","operator":"contains","value":["wanted"]}]}]`

func TestPlaylistsAreListedWithTheOnesTheUserCollaboratesOnOnPlus(t *testing.T) {
	client := tests.New(t)
	user, other := client.Create(factories.User), client.Create(factories.User)
	own := client.Create(factories.PlaylistOwnedBy(user))
	shared := client.Create(sharedPlaylist(other, user))
	client.Create(factories.PlaylistOwnedBy(other))
	mine := client.Create(factories.PlaylistFolder.For(user, "user"))
	theirs := client.Create(factories.PlaylistFolder.For(other, "user"))
	if err := model.AttachTo(client.Context(), &shared, "folders", mine, theirs); err != nil {
		t.Fatal(err)
	}
	client = client.ActingAs(&user)

	client.GetJSON("/api/playlists").AssertOK().AssertJSONCount("", 1).AssertJSONPath("0.id", own.ID)

	tests.Plus(client).GetJSON("/api/playlists").
		AssertJSONCount("", 2).
		AssertJSONFragment(map[string]any{
			"id": own.ID, "is_collaborative": false, "folder_id": nil, "owner_id": user.PublicID, "user_id": user.PublicID,
			"permissions": map[string]any{"edit": true, "delete": true},
		}).
		AssertJSONFragment(map[string]any{
			"id": shared.ID, "is_collaborative": true, "folder_id": mine.ID, "owner_id": other.PublicID,
			"permissions": map[string]any{"edit": false, "delete": false},
		})
}

func TestAPlaylistIsCreatedWithSongsACoverAndANewFolder(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("images"))
	user := client.Create(factories.User)
	songs := client.CreateMany(2, factories.Song)
	client = client.ActingAs(&user)

	response := client.PostJSON("/api/playlists", map[string]any{
		"name": "Road trip", "description": "Loud", "songs": []string{songs[1].ID, songs[0].ID}, "folder_name": "Summer", "cover": pngDataURI(),
	}).
		AssertCreated().
		AssertJSON(map[string]any{"type": "playlists", "name": "Road trip", "description": "Loud", "is_smart": false, "rules": nil}).
		AssertJSONPathWhere("cover", func(url string) bool { return strings.HasSuffix(url, ".webp") }).
		AssertJSONPathWhere("folder_id", func(id *string) bool { return id != nil })

	client.AssertDatabaseHas("playlist_folders", db.Values{"name": "Summer", "user_id": user.ID})
	assertIDs(t, listedIDs(client, "/api/playlists/"+response.JSON[identified]().ID+"/songs"), songs[1].ID, songs[0].ID)
}

func TestASmartPlaylistIsCreatedWithRulesALimitAndAnOrder(t *testing.T) {
	client := tests.LogIn(tests.New(t))

	client.PostJSON("/api/playlists", map[string]any{
		"name": "Smart", "rules": ruleGroups("title", "contains", "wanted"), "limit": map[string]any{"value": 2, "unit": "hours"}, "order": "most_played",
	}).
		AssertCreated().
		AssertJSON(map[string]any{
			"is_smart": true, "limit": map[string]any{"value": 2, "unit": "hours"}, "order": "most_played",
			"rules": []any{map[string]any{"id": ruleGroupID, "rules": []any{map[string]any{"model": "title", "operator": "contains", "value": []string{"wanted"}}}}},
		})

	client.PostJSON("/api/playlists", map[string]any{"name": "Standard", "rules": []any{}, "limit": map[string]any{"value": 2, "unit": "hours"}, "order": "title"}).
		AssertCreated().
		AssertJSON(map[string]any{"is_smart": false, "limit": nil, "order": nil})
}

func TestAnInvalidPlaylistIsRefused(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	song := client.Create(factories.Song)
	folder := client.Create(factories.PlaylistFolder.For(user, "user"))
	someoneElses := client.Create(factories.PlaylistFolder)
	client = client.ActingAs(&user)

	for name, scenario := range map[string]struct {
		input          map[string]any
		field, message string
	}{
		"both songs and rules": {map[string]any{"songs": []string{song.ID}, "rules": ruleGroups("title", "is", "a")}, "songs", "A playlist cannot have both songs and rules"},
		"missing songs":        {map[string]any{"songs": []string{"missing"}}, "songs", ""},
		"unreadable rules":     {map[string]any{"rules": ruleGroups("title", "nope", "a")}, "rules", "Invalid smart playlist rules"},
		"rules not a list":     {map[string]any{"rules": "title"}, "rules", "The rules field must be an array."},
		"an unknown order":     {map[string]any{"order": "sideways"}, "order", ""},
		"an unknown unit":      {map[string]any{"limit": map[string]any{"value": 1, "unit": "days"}}, "limit.unit", ""},
		"two folders":          {map[string]any{"folder_id": folder.ID, "folder_name": "New"}, "folder_id", "The folder id field prohibits folder name from being present."},
		"another's folder":     {map[string]any{"folder_id": someoneElses.ID}, "folder_id", ""},
		"a broken cover":       {map[string]any{"cover": "%"}, "cover", "Invalid image for cover"},
	} {
		t.Run(name, func(t *testing.T) {
			scenario.input["name"] = "Playlist"
			client.PostJSON("/api/playlists", scenario.input).AssertInvalidMessage(scenario.field, scenario.message)
		})
	}

	client.PostJSON("/api/playlists", map[string]any{"name": "Playlist", "folder_id": "nope", "folder_name": "New"}).
		AssertJSONCount("errors.folder_id", 1)
}

func TestUpdatingAPlaylistChangesWhatIsSent(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("images"))
	user := client.Create(factories.User)
	folder := client.Create(factories.PlaylistFolder.For(user, "user"))
	playlist := client.Create(factories.PlaylistOwnedBy(user), storedRules(titleContainsWanted))
	client = client.ActingAs(&user)
	update := func(input map[string]any) map[string]any {
		t.Helper()

		input["name"] = "Renamed"
		if _, sent := input["rules"]; !sent {
			input["rules"] = ruleGroups("title", "contains", "wanted")
		}

		return client.PutJSON("/api/playlists/"+playlist.ID, input).AssertOK().JSON[map[string]any]()
	}

	filed := update(map[string]any{
		"description": "Loud", "cover": pngDataURI(), "folder_id": folder.ID, "limit": map[string]any{"value": 5, "unit": "songs"}, "order": "random",
	})
	if filed["name"] != "Renamed" || filed["description"] != "Loud" || filed["folder_id"] != folder.ID || filed["cover"] == nil {
		t.Errorf("the playlist is %v", filed)
	}

	kept := update(map[string]any{"rules": ruleGroups("title", "is", "new")})
	if kept["cover"] != filed["cover"] || kept["order"] != "random" || kept["limit"] == nil || kept["description"] != "" || kept["folder_id"] != nil {
		t.Errorf("after an update without them, the playlist is %v", kept)
	}

	cleared := update(map[string]any{"cover": "", "limit": nil, "order": nil})
	if cleared["cover"] != nil || cleared["limit"] != nil || cleared["order"] != nil {
		t.Errorf("after clearing them, the playlist is %v", cleared)
	}

	if count := storedImages(client); count != 0 {
		t.Errorf("%d files of the removed cover stayed", count)
	}
}

func TestOnlyTheOwnerUpdatesAndDeletesAPlaylist(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner, collaborator := client.Create(factories.User), client.Create(factories.User)
	playlist := client.Create(sharedPlaylist(owner, collaborator))
	path := "/api/playlists/" + playlist.ID

	client.ActingAs(&collaborator).PutJSON(path, map[string]any{}).AssertForbidden()
	client.ActingAs(&collaborator).DeleteJSON(path).AssertForbidden()
	client.ActingAs(&owner).PutJSON(path, map[string]any{}).AssertInvalid("name")
	client.ActingAs(&owner).DeleteJSON(path).AssertNoContent()
	client.AssertModelMissing(&playlist)
}

func TestThePlaylistSongsShowWhoAddedThemOnPlus(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	user := client.Create(factories.User.State(factories.InOrganizationOf(owner)))
	playlist := client.Create(sharedPlaylist(owner, user))
	songs := client.CreateMany(2, factories.Song.State(factories.OwnedBy(owner), factories.PublicSong))
	addToPlaylist(client, playlist, owner, songs[1], songs[0])
	path := "/api/playlists/" + playlist.ID + "/songs"

	tests.LogIn(client).GetJSON(path).AssertForbidden()
	client.ActingAs(&owner).GetJSON(path).AssertOK().AssertJSONMissingPath("0.collaboration")

	tests.Plus(client).ActingAs(&user).GetJSON(path).
		AssertOK().
		AssertJSONPath("0.id", songs[1].ID).
		AssertJSONPath("1.id", songs[0].ID).
		AssertJSONPath("0.collaboration.user.id", owner.PublicID).
		AssertJSONPathWhere("0.collaboration.fmt_added_at", func(text string) bool { return text != "" })
}

func TestASmartPlaylistListsMatchingSongsButTheHiddenOnes(t *testing.T) {
	client := tests.Plus(tests.New(t))
	user := client.Create(factories.User)
	playlist := client.Create(factories.PlaylistOwnedBy(user), storedRules(titleContainsWanted))
	shown := client.Create(factories.Song.State(factories.OwnedBy(user)), titled("Wanted one"))
	hidden := client.Create(factories.Song.State(factories.OwnedBy(user)), titled("Wanted two"))
	client.Create(factories.Song.State(factories.OwnedBy(user)), titled("Other"))
	client.Create(factories.HiddenSong.For(user, "user").For(hidden, "song"))

	assertIDs(t, listedIDs(client.ActingAs(&user), "/api/playlists/"+playlist.ID+"/songs"), shown.ID)
}

func TestSongsOfASmartPlaylistCannotBeChanged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	playlist := client.Create(factories.PlaylistOwnedBy(user), storedRules(titleContainsWanted))
	songs := map[string]any{"songs": []string{client.Create(factories.Song).ID}}
	path := "/api/playlists/" + playlist.ID + "/songs"
	client = client.ActingAs(&user)

	client.PostJSON(path, songs).AssertForbidden().AssertJSONPath("message", "Smart playlist content is automatically generated")
	client.DeleteJSON(path, songs).AssertForbidden()
}

func TestSongsAreAddedOnceAtTheEndAndRemoved(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	playlist := client.Create(factories.PlaylistOwnedBy(user))
	songs := client.CreateMany(3, factories.Song)
	addToPlaylist(client, playlist, user, songs[0], songs[1])
	path := "/api/playlists/" + playlist.ID + "/songs"

	tests.LogIn(client).PostJSON(path, map[string]any{"songs": keysOf(songs)}).AssertForbidden()
	tests.LogIn(client).DeleteJSON(path, map[string]any{"songs": keysOf(songs)}).AssertForbidden()

	client = client.ActingAs(&user)
	client.PostJSON(path, map[string]any{"songs": keysOf(songs[1:])}).AssertOK()
	assertIDs(t, listedIDs(client, path), keysOf(songs)...)

	client.DeleteJSON(path, map[string]any{"songs": keysOf(songs[:2])}).AssertNoContent()
	assertIDs(t, listedIDs(client, path), songs[2].ID)
}

func TestACollaboratorAddingSongsMakesTheirOwnPublic(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner := client.Create(factories.User)
	user := client.Create(factories.User.State(factories.InOrganizationOf(owner)))
	playlist := client.Create(sharedPlaylist(owner, user))
	ownersPrivate := client.Create(factories.Song.State(factories.OwnedBy(owner)))
	addToPlaylist(client, playlist, owner, ownersPrivate)
	song := client.Create(factories.Song.State(factories.OwnedBy(user)))

	client.ActingAs(&user).PostJSON("/api/playlists/"+playlist.ID+"/songs", map[string]any{"songs": []string{song.ID}}).
		AssertOK().
		AssertJSONPath("0.id", song.ID).
		AssertJSONPath("0.collaboration.user.id", user.PublicID)
	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "is_public": true})
	client.AssertDatabaseHas("songs", db.Values{"id": ownersPrivate.ID, "is_public": false})
}

func TestSongsMoveNextToTheTarget(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	playlist := client.Create(factories.PlaylistOwnedBy(user))
	songs := client.CreateMany(4, factories.Song)
	addToPlaylist(client, playlist, user, songs...)
	path := "/api/playlists/" + playlist.ID + "/songs"
	move := map[string]any{"songs": []string{songs[3].ID, songs[0].ID}, "target": songs[2].ID, "placement": "before"}

	tests.LogIn(client).PostJSON(path+"/move", move).AssertForbidden()
	client = client.ActingAs(&user)
	client.PostJSON(path+"/move", move).AssertNoContent()
	assertIDs(t, listedIDs(client, path), songs[1].ID, songs[3].ID, songs[0].ID, songs[2].ID)
}

func TestFoldersAreCreatedListedRenamedAndMoved(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.PlaylistFolder)
	client = client.ActingAs(&user)

	parent := client.PostJSON("/api/playlist-folders", map[string]any{"name": "Parent"}).AssertCreated().AssertJSONPath("parent_id", nil).JSON[identified]()
	child := client.PostJSON("/api/playlist-folders", map[string]any{"name": "Child", "parent_id": parent.ID}).
		AssertCreated().AssertJSONPath("parent_id", parent.ID).JSON[identified]()
	client.GetJSON("/api/playlist-folders").AssertOK().AssertJSONCount("", 2)

	client.PutJSON("/api/playlist-folders/"+child.ID, map[string]any{"name": "Renamed"}).
		AssertOK().AssertJSON(map[string]any{"name": "Renamed", "parent_id": parent.ID})
	client.PutJSON("/api/playlist-folders/"+child.ID, map[string]any{"parent_id": nil}).
		AssertOK().AssertJSON(map[string]any{"name": "Renamed", "parent_id": nil})
}

func TestAFolderIsNotMovedUnderItselfOrAnothersFolder(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	parent := client.Create(factories.PlaylistFolder.For(user, "user"))
	child := client.Create(factories.PlaylistFolder.For(user, "user"), func(folder *models.PlaylistFolder) { folder.ParentID = &parent.ID })
	grandchild := client.Create(factories.PlaylistFolder.For(user, "user"), func(folder *models.PlaylistFolder) { folder.ParentID = &child.ID })
	someoneElses := client.Create(factories.PlaylistFolder)
	client = client.ActingAs(&user)

	for _, target := range []models.PlaylistFolder{parent, grandchild, someoneElses} {
		client.PutJSON("/api/playlist-folders/"+parent.ID, map[string]any{"parent_id": target.ID}).AssertInvalid("parent_id")
	}
	client.PostJSON("/api/playlist-folders", map[string]any{"name": "New", "parent_id": someoneElses.ID}).AssertInvalid("parent_id")
	client.PutJSON("/api/playlist-folders/"+parent.ID, map[string]any{"parent_id": "nope"}).AssertJSONCount("errors.parent_id", 1)
	client.PutJSON("/api/playlist-folders/"+someoneElses.ID, map[string]any{"name": "Mine"}).AssertForbidden()
	client.DeleteJSON("/api/playlist-folders/" + someoneElses.ID).AssertForbidden()
}

func TestDeletingAFolderKeepsItsPlaylistsAndLiftsItsSubfolders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	folder := client.Create(factories.PlaylistFolder.For(user, "user"))
	child := client.Create(factories.PlaylistFolder.For(user, "user"), func(child *models.PlaylistFolder) { child.ParentID = &folder.ID })
	playlist := client.Create(factories.PlaylistOwnedBy(user).AttachTo("folders", folder))
	client = client.ActingAs(&user)

	client.DeleteJSON("/api/playlist-folders/" + folder.ID).AssertNoContent()
	client.GetJSON("/api/playlists").AssertJSONPath("0.id", playlist.ID).AssertJSONPath("0.folder_id", nil)
	client.GetJSON("/api/playlist-folders").AssertJSONCount("", 1).AssertJSONPath("0.id", child.ID).AssertJSONPath("0.parent_id", nil)
}

func TestFilingAPlaylistReplacesOnlyTheUsersOwnFolder(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner, user := client.Create(factories.User), client.Create(factories.User)
	ownersFolder := client.Create(factories.PlaylistFolder.For(owner, "user"))
	oldFolder := client.Create(factories.PlaylistFolder.For(user, "user"))
	newFolder := client.Create(factories.PlaylistFolder.For(user, "user"))
	playlist := client.Create(sharedPlaylist(owner, user).AttachTo("folders", ownersFolder, oldFolder))
	playlists := map[string]any{"playlists": []string{playlist.ID}}
	folderOf := func(user models.User) *string {
		return client.ActingAs(&user).GetJSON("/api/playlists").JSON[[]struct {
			FolderID *string `json:"folder_id"`
		}]()[0].FolderID
	}

	client.ActingAs(&user).PostJSON("/api/playlist-folders/"+newFolder.ID+"/playlists", playlists).AssertNoContent()
	if folder := folderOf(user); folder == nil || *folder != newFolder.ID {
		t.Errorf("the playlist is in the folder %v", folder)
	}

	client.ActingAs(&user).DeleteJSON("/api/playlist-folders/"+newFolder.ID+"/playlists", playlists).AssertNoContent()
	if folder := folderOf(user); folder != nil {
		t.Errorf("the playlist is still in the folder %s", *folder)
	}

	if folder := folderOf(owner); folder == nil || *folder != ownersFolder.ID {
		t.Errorf("the owner's folder became %v", folder)
	}

	private := client.Create(factories.PlaylistOwnedBy(owner))
	client.ActingAs(&user).PostJSON("/api/playlist-folders/"+newFolder.ID+"/playlists", map[string]any{"playlists": []string{private.ID}}).AssertInvalid("playlists")
	client.ActingAs(&user).PostJSON("/api/playlist-folders/"+ownersFolder.ID+"/playlists", playlists).AssertForbidden()
}

func TestAnInvitedUserJoinsAndTheOwnersSongsBecomePublic(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	user := client.Create(factories.User.State(factories.InOrganizationOf(owner)))
	playlist := client.Create(factories.PlaylistOwnedBy(owner))
	song := client.Create(factories.Song.State(factories.OwnedBy(owner)))
	addToPlaylist(client, playlist, owner, song)
	path := "/api/playlists/" + playlist.ID + "/collaborators"

	client.ActingAs(&owner).PostJSON(path+"/invite", nil).AssertNotFound()
	tests.Plus(client)
	client.ActingAs(&user).PostJSON(path+"/invite", nil).AssertForbidden()
	token := client.ActingAs(&owner).PostJSON(path+"/invite", nil).AssertCreated().AssertJSONPath("type", "playlist_collaboration_tokens").JSON[map[string]string]()["token"]

	client.ActingAs(&user).PostJSON("/api/playlists/collaborators/accept", map[string]any{"token": token}).
		AssertOK().
		AssertJSONPath("id", playlist.ID).
		AssertJSONPath("is_collaborative", true)
	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "is_public": true})
	client.ActingAs(&user).GetJSON(path).AssertOK().AssertJSONCount("", 2)
	tests.LogIn(client).GetJSON(path).AssertForbidden()
}

func TestAnInviteExpiresAfterAWeek(t *testing.T) {
	client := tests.Plus(tests.New(t))
	token := client.Create(factories.PlaylistCollaborationToken.For(factories.PlaylistOwnedBy(client.Create(factories.User)), "playlist"))

	tests.LogIn(client).Travel(8*24*time.Hour).PostJSON("/api/playlists/collaborators/accept", map[string]any{"token": token.Token}).AssertNotFound()
}

func TestASmartPlaylistTakesNoCollaborators(t *testing.T) {
	client := tests.Plus(tests.New(t))
	user := client.Create(factories.User)
	playlist := client.Create(factories.PlaylistOwnedBy(user), storedRules(titleContainsWanted))

	client.ActingAs(&user).PostJSON("/api/playlists/"+playlist.ID+"/collaborators/invite", nil).AssertForbidden()
}

func TestRemovingACollaboratorRemovesTheSongsTheyAdded(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner, user := client.Create(factories.User), client.Create(factories.User)
	playlist := client.Create(sharedPlaylist(owner, user))
	addToPlaylist(client, playlist, user, client.Create(factories.Song))
	path := "/api/playlists/" + playlist.ID + "/collaborators"

	client.ActingAs(&user).DeleteJSON(path, map[string]any{"collaborator": user.PublicID}).AssertForbidden()
	client = client.ActingAs(&owner)
	client.DeleteJSON(path, map[string]any{"collaborator": owner.PublicID}).AssertForbidden()
	client.DeleteJSON(path, map[string]any{"collaborator": client.Create(factories.User).PublicID}).AssertNotFound()
	client.DeleteJSON(path, map[string]any{"collaborator": strings.ToUpper(*user.PublicID)}).AssertNoContent()
	client.AssertDatabaseEmpty("playlist_song")
}

func TestTheOtherMembersHearOfNewSongsInTheirPlaylist(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)
	owner, collaborator := client.Create(factories.User), client.Create(factories.User)
	playlist := client.Create(sharedPlaylist(owner, collaborator))
	song := client.Create(factories.Song)

	client.ActingAs(&owner).PostJSON("/api/playlists/"+playlist.ID+"/songs", map[string]any{"songs": []string{song.ID}}).AssertOK()

	told := tests.EventsNamed(t, client, "playlist.content_changed")
	if len(told) != 1 || *told[0].UserID != collaborator.ID || told[0].Payload != `{"playlist_id":"`+playlist.ID+`"}` {
		t.Errorf("told %+v", told)
	}
}
