package feature_test

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services/library"
	"app/tests"
)

func tempFolder(t *testing.T) string {
	t.Helper()

	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	return folder
}

func mediaFolder(t *testing.T) string {
	t.Helper()

	folder := tempFolder(t)
	copyFile(t, mediaFile(t, "subdir/sic.mp3"), filepath.Join(folder, "one.mp3"))
	copyFile(t, mediaFile(t, "lorem.mp3"), filepath.Join(folder, "Albums", "Second", "two.mp3"))
	if err := os.WriteFile(filepath.Join(folder, "notes.txt"), []byte("not music"), 0o644); err != nil {
		t.Fatal(err)
	}

	return folder
}

func configureMediaPath(t *testing.T, client *laraveltest.Client, folder string) {
	t.Helper()

	if _, err := library.UpdateMediaPath(client.Context(), folder); err != nil {
		t.Fatal(err)
	}
}

func TestSettingTheMediaPathScansIt(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("images"))
	owner := admin(client)
	folder := mediaFolder(t)

	client.ActingAs(&owner).PutJSON("/api/settings/media-path", map[string]any{"path": folder}).AssertNoContent()

	songs, err := model.Query[models.Song]().With("album").OrderBy("path").Get(client.Context())
	if err != nil || len(songs) != 2 || songs[0].StoredTitle != "Lorem" || !songs[0].IsPublic || !songs[1].IsPublic {
		t.Fatalf("the scan made %+v", songs)
	}

	client.AssertDatabaseHas("folders", db.Values{"id": *songs[0].FolderID, "path": "Albums/Second"})

	if err := os.Remove(filepath.Join(folder, "one.mp3")); err != nil {
		t.Fatal(err)
	}

	client.Travel(time.Minute)
	client.ActingAs(&owner).PutJSON("/api/settings/media-path", map[string]any{"path": folder}).AssertNoContent()

	client.AssertDatabaseCount("songs", 1)
	client.AssertDatabaseHas("songs", db.Values{"title": "Lorem"})
}

func TestAnEmptyScanKeepsTheLibrary(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("images"))
	owner := admin(client)

	client.ActingAs(&owner).PutJSON("/api/settings/media-path", map[string]any{"path": mediaFolder(t)}).AssertNoContent()
	client.Travel(time.Minute)
	client.ActingAs(&owner).PutJSON("/api/settings/media-path", map[string]any{"path": tempFolder(t)}).AssertNoContent()

	client.AssertDatabaseCount("songs", 2)
}

func TestTheMediaPathMustBeAFolder(t *testing.T) {
	client := tests.New(t)
	owner := admin(client)

	client.ActingAs(&owner).PutJSON("/api/settings/media-path", map[string]any{"path": "/no/such/folder"}).AssertUnprocessable()
}

func TestOnlyAnAdminSetsTheMediaPath(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PutJSON("/api/settings/media-path", map[string]any{"path": tempFolder(t)}).AssertForbidden()
}

func TestTheMediaPathCannotBeSetOnCloudStorage(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"STORAGE_DRIVER": "s3"}))
	owner := admin(client)

	client.ActingAs(&owner).PutJSON("/api/settings/media-path", map[string]any{"path": tempFolder(t)}).AssertUnprocessable()
}

func TestWithAQueueAndServerSentEventsTheMediaFolderIsScannedInTheBackground(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database", "BROADCAST_CONNECTION": "sse"}))
	pushed := queuetest.New(client)
	owner := admin(client)
	folder := tempFolder(t)

	client.ActingAs(&owner).PutJSON("/api/settings/media-path", map[string]any{"path": folder}).AssertStatus(http.StatusAccepted)

	pushed.AssertPushed(func(job queuetest.Job[jobs.ScanMediaFolder]) bool {
		return job.Job.Owner.ID == owner.ID && job.Job.MediaPath == folder
	})
}

func TestABackgroundScanTellsTheAdminsBrowsersHowItGoes(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("images"), tests.WithLiveEvents)
	owner := admin(client)

	client.Attempt(jobs.ScanMediaFolder{MediaPath: mediaFolder(t), Owner: owner}).AssertSucceeded()

	progressed := tests.EventsNamed(t, client, "library.scan_progressed")
	if len(progressed) == 0 {
		t.Fatal("no progress was reported")
	}

	if last := progressed[len(progressed)-1]; *last.UserID != owner.ID || last.Payload != `{"scanned":2,"total":2}` {
		t.Errorf("the last progress was %s for user %d", last.Payload, *last.UserID)
	}

	completed := tests.EventsNamed(t, client, "library.scan_completed")
	if len(completed) != 1 || *completed[0].UserID != owner.ID || completed[0].Payload != "{}" {
		t.Errorf("the completion was %+v", completed)
	}

	client.AssertDatabaseCount("songs", 2)
}

func TestAFailedBackgroundScanTellsTheAdminsBrowsers(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database", "BROADCAST_CONNECTION": "sse"}))
	owner := admin(client)
	folder := filepath.Join(tempFolder(t), "music")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).PutJSON("/api/settings/media-path", map[string]any{"path": folder}).AssertStatus(http.StatusAccepted)
	if err := errors.Join(os.Remove(folder), os.Symlink(folder, folder)); err != nil {
		t.Fatal(err)
	}

	client.Command("queue:work --stop-when-empty").AssertSuccessful()

	failed := tests.EventsNamed(t, client, "library.scan_failed")
	if len(failed) != 1 || !failed[0].IsForUser(owner) || failed[0].Payload != "{}" {
		t.Errorf("the failure was %+v", failed)
	}
}

func TestTheScanCommandScansTheMediaPath(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("images"))
	configureMediaPath(t, client, mediaFolder(t))

	client.Command("koel:scan --private").
		AssertSuccessful().
		AssertErrorOutputContains("Setting the first admin")

	client.AssertDatabaseCount("songs", 2)
	client.AssertDatabaseMissing("songs", db.Values{"is_public": true})
	client.AssertDatabaseHas("users", db.Values{"email": "admin@koel.dev"})
}

func TestTheScanCommandSetsTheOwner(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("images"))
	owner := client.Create(factories.User)
	configureMediaPath(t, client, mediaFolder(t))

	client.Command("koel:scan -O " + itoa(owner.ID)).
		AssertSuccessful().
		AssertErrorOutputContains("Setting owner to")

	client.AssertDatabaseMissing("songs", db.Values{"owner_id": nil})
	client.AssertDatabaseHas("songs", db.Values{"owner_id": owner.ID})
}

func TestTheScanCommandRefusesAnOwnerWhoDoesNotExist(t *testing.T) {
	client := tests.New(t)
	configureMediaPath(t, client, tempFolder(t))

	client.Command("koel:scan --owner 999").
		AssertExitCode(2).
		AssertErrorOutputContains("User with ID 999 does not exist.")
}

func TestTheScanCommandAppliesAWatchRecord(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("images"))
	folder := mediaFolder(t)
	configureMediaPath(t, client, folder)
	songPath := filepath.Join(folder, "one.mp3")

	client.CommandArgs([]string{"koel:scan", "CLOSE_WRITE,CLOSE " + songPath}).AssertSuccessful()

	client.AssertDatabaseCount("songs", 1)
	client.AssertDatabaseHas("songs", db.Values{"path": songPath})
}

func TestTheMediaPathIsStoredInItsCanonicalForm(t *testing.T) {
	client := tests.New(t)
	folder := tempFolder(t)

	configureMediaPath(t, client, folder+"//")

	if stored, _ := library.MediaPath(client.Context()); stored != folder {
		t.Errorf("the media path is stored as %q", stored)
	}
}

func TestScanningIgnoresCommaSeparatedTags(t *testing.T) {
	client := tests.New(t)
	configureMediaPath(t, client, tempFolder(t))

	client.CommandArgs([]string{"koel:scan", "--ignore", "title, album", "--ignore", "genre"}).
		AssertSuccessful().
		AssertErrorOutputContains("Ignoring tag(s): album, genre, title")
}

func TestScanningWithoutAMediaPathFailsWithoutAskingWhenNotInteractive(t *testing.T) {
	client := tests.New(t)

	client.Command("koel:scan -n").AssertExitCode(2)

	if stored, _ := library.MediaPath(client.Context()); stored != "" {
		t.Errorf("a media path %q was stored", stored)
	}
}

func TestScanningAsksForTheMediaPathWhenInteractive(t *testing.T) {
	client := tests.New(t)
	folder := tempFolder(t)

	client.Command("koel:scan", laraveltest.Answer("Absolute path to your media directory", folder)).AssertSuccessful()

	if stored, _ := library.MediaPath(client.Context()); stored != folder {
		t.Errorf("the media path is stored as %q", stored)
	}
}

func TestScanningRefusesAnUnreadableMediaPath(t *testing.T) {
	client := tests.New(t)

	client.Command("koel:scan", laraveltest.Answer("Absolute path to your media directory", tempFolder(t)+"/missing")).
		AssertFailed().
		AssertErrorOutputContains("The path does not exist or is not readable. Try again.")

	if stored, _ := library.MediaPath(client.Context()); stored != "" {
		t.Errorf("a media path %q was stored", stored)
	}
}

func TestScanningOnlySomeTagsIgnoresEveryOtherTag(t *testing.T) {
	client := tests.New(t)
	configureMediaPath(t, client, tempFolder(t))

	client.CommandArgs([]string{"koel:scan", "--only", "track, year"}).
		AssertSuccessful().
		AssertErrorOutputContains("Ignoring tag(s): album, albumartist, artist, cover, disc, genre, lyrics, title, title_sort")
}

func TestScanningRefusesBadTagOptions(t *testing.T) {
	client := tests.New(t)
	configureMediaPath(t, client, tempFolder(t))

	client.Command("koel:scan --ignore title --only album").
		AssertExitCode(2).
		AssertErrorOutputContains("Use either --ignore or --only, not both.")

	for _, options := range []string{"--only track,tempo", "--only ,", "--ignore titel", "--only mtime"} {
		client.Command("koel:scan " + options).AssertExitCode(2)
	}

	client.Command("koel:scan --ignore mtime").AssertSuccessful()
}

func TestScanningNeedsLocalStorage(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"STORAGE_DRIVER": "s3"}))

	for _, command := range []string{"koel:scan", "koel:watch", "koel:tags:collect year", "koel:extract-folders"} {
		client.Command(command).
			AssertExitCode(2).
			AssertErrorOutputContains("This command only works with the local storage driver.")
	}
}

func TestCollectingYearAndGenreRescansTheMediaFolder(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("images"))
	configureMediaPath(t, client, fixturesPath(t, "songs"))
	client.Command("koel:scan").AssertSuccessful()
	song := songAt(t, client, mediaFile(t, "full.mp3"))
	if err := model.Update(client.Context(), song, map[string]any{"year": nil, "title": "Edited"}); err != nil {
		t.Fatal(err)
	}

	client.Command("koel:tags:collect year").AssertSuccessful()

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "year": 2015, "title": "Edited"})
}

func TestCollectingRefusesOtherTags(t *testing.T) {
	client := tests.New(t)
	configureMediaPath(t, client, tempFolder(t))

	client.Command("koel:tags:collect title").AssertExitCode(2)
}

func TestExtractingFoldersNeedsAMediaPath(t *testing.T) {
	client := tests.New(t)

	client.Command("koel:extract-folders").
		AssertExitCode(2).
		AssertErrorOutputContains("The media path is not set. Please set it up first.")
}

func TestExtractingFoldersPutsSongsWithoutAFolderIntoTheTree(t *testing.T) {
	client := tests.New(t)
	configureMediaPath(t, client, "/music")
	song := client.Create(factories.Song, func(song *models.Song) { song.Path = "/music/Artist/Album/song.mp3" })

	client.Command("koel:extract-folders").AssertSuccessful()

	client.AssertDatabaseHas("folders", db.Values{"path": "Artist/Album"})
	client.AssertDatabaseMissing("songs", db.Values{"id": song.ID, "folder_id": nil})
}

func TestWatchingNeedsAMediaPath(t *testing.T) {
	client := tests.New(t)

	client.Command("koel:watch").
		AssertExitCode(2).
		AssertErrorOutputContains("Media path hasn't been configured. Run koel:scan to set it up.")
}

func itoa(number int64) string {
	return strconv.FormatInt(number, 10)
}
