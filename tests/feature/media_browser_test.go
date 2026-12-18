package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/support"
	"app/tests"
)

type mediaBrowser struct {
	*laraveltest.Client
	user, other                           models.User
	rock, queen, jazz, uploads, others    models.Folder
	atRoot, inRock, inQueen, upload, deep models.Song
}

func newMediaBrowser(t *testing.T) mediaBrowser {
	client := tests.Plus(tests.New(t, laraveltest.Env(map[string]string{"MEDIA_BROWSER_ENABLED": "true"})))
	browser := mediaBrowser{user: client.Create(factories.User), other: client.Create(factories.User)}

	folderAt := func(path string, parent *models.Folder) models.Folder {
		return client.Create(factories.Folder, func(folder *models.Folder) {
			folder.Path, folder.Hash = path, new(support.SimpleHash(path))
			if parent != nil {
				folder.ParentID = &parent.ID
			}
		})
	}
	songAt := func(name string, folder *models.Folder, owner models.User) models.Song {
		return client.Create(factories.Song.For(owner, "owner"), func(song *models.Song) {
			song.Path = "/media/" + name
			if folder != nil {
				song.Path, song.FolderID = "/media/"+folder.Path+"/"+name, &folder.ID
			}
		})
	}

	browser.rock = folderAt("Rock", nil)
	browser.queen = folderAt("Rock/Queen", &browser.rock)
	browser.jazz = folderAt("Rock/Queen/jazz", &browser.queen)
	browser.uploads = folderAt(models.UploadsFolderNameOf(browser.user), nil)
	browser.others = folderAt(models.UploadsFolderNameOf(browser.other), nil)

	browser.atRoot = songAt("root.mp3", nil, browser.user)
	browser.inRock = songAt("z.mp3", &browser.rock, browser.user)
	browser.inQueen = songAt("a.mp3", &browser.queen, browser.user)
	browser.deep = songAt("deep.mp3", &browser.jazz, browser.user)
	browser.upload = songAt("upload.mp3", &browser.others, browser.other)
	songAt("private.mp3", &browser.rock, browser.other)

	browser.Client = client.ActingAs(&browser.user)

	return browser
}

func TestTheMediaBrowserIsMissingWhenItIsOff(t *testing.T) {
	client := tests.Plus(tests.New(t))
	user := client.Create(factories.User)

	client.ActingAs(&user).GetJSON("/api/browse/folders").AssertNotFound()
}

func TestFoldersAreBrowsedUpAndDown(t *testing.T) {
	browser := newMediaBrowser(t)

	browser.Get("/api/browse/folders").AssertOK().
		AssertJSONPath("current", nil).
		AssertJSONPath("ancestors", []any{}).
		AssertJSONCount("subfolders", 2).
		AssertJSONFragment(object{"name": "Rock", "is_uploads": false}).
		AssertJSONFragment(object{"name": "Your uploads", "is_uploads": true})

	browser.Get("/api/browse/folders?folder="+browser.jazz.ID).AssertOK().
		AssertJSONPath("current", object{
			"type": "folders", "id": browser.jazz.ID, "parent_id": browser.queen.ID, "name": "jazz", "is_uploads": false,
		}).
		AssertJSONCount("ancestors", 2).
		AssertJSONPath("ancestors.0.id", browser.rock.ID).
		AssertJSONPath("ancestors.1.id", browser.queen.ID).
		AssertJSONPath("subfolders", []any{})
}

func TestSongsAreListedRightInAFolderOrAnywhereUnderIt(t *testing.T) {
	browser := newMediaBrowser(t)

	browser.Get("/api/songs/in-folder").AssertOK().AssertJSONCount("", 1).AssertJSONPath("0.id", browser.atRoot.ID)
	browser.Get("/api/songs/in-folder?folder="+browser.rock.ID).AssertOK().
		AssertJSONCount("", 1).
		AssertJSONPath("0.id", browser.inRock.ID).
		AssertJSONPath("0.basename", "z.mp3")

	folders := object{"folders": []string{browser.queen.ID, browser.rock.ID, browser.others.ID, "unknown"}}
	found := browser.PostJSON("/api/songs/by-folders", folders).AssertOK().JSON[[]identified]()
	assertIDs(t, idsOf(found), browser.inQueen.ID, browser.deep.ID, browser.inRock.ID)
	browser.PostJSON("/api/songs/by-folders", object{}).AssertOK().AssertExactJSON([]any{})
	browser.PostJSON("/api/songs/by-folders", object{"folders": "rock"}).AssertInvalidMessage("folders", "The folders field must be an array.")
}

func TestSomeoneElsesUploadsAreOffLimitsAtAnyDepth(t *testing.T) {
	browser := newMediaBrowser(t)
	nested := browser.Create(factories.Folder, func(folder *models.Folder) {
		folder.ParentID, folder.Path = &browser.others.ID, browser.others.Path+"/nested"
	})

	for _, folder := range []models.Folder{browser.others, nested} {
		for _, path := range []string{"/api/browse/folders", "/api/browse/songs", "/api/songs/in-folder"} {
			browser.GetJSON(path+"?folder="+folder.ID).AssertForbidden().
				AssertJSONPath("message", "You do not have permission to browse this folder.")
		}
	}
}

func TestAFoldersSongsAreReadPageByPage(t *testing.T) {
	browser := newMediaBrowser(t)
	for i := range 60 {
		browser.Create(factories.Song.For(browser.user, "owner"), func(song *models.Song) {
			song.Path, song.FolderID = "/media/Rock/"+strconv.Itoa(100+i)+".mp3", &browser.rock.ID
		})
	}

	type page struct {
		Data []struct {
			Basename string `json:"basename"`
		} `json:"data"`
		Meta struct {
			NextCursor string `json:"next_cursor"`
		} `json:"meta"`
	}
	path := "/api/browse/songs?folder=" + browser.rock.ID
	first := browser.Get(path).AssertOK().JSON[page]()
	second := browser.Get(path + "&cursor=" + first.Meta.NextCursor).AssertOK().JSON[page]()

	if len(first.Data) != 50 || len(second.Data) != 11 || second.Data[0].Basename != "150.mp3" || second.Meta.NextCursor != "" {
		t.Errorf("the pages have %d and %d songs, and the second starts with %+v", len(first.Data), len(second.Data), second.Data)
	}
}
