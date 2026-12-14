package feature_test

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/enums"
	"app/events"
	"app/models"
	"app/services/library"
	"app/tests"
)

func TestAnUploadAwaitingADuplicateDecisionIsSkipped(t *testing.T) {
	client := tests.New(t)
	owner := admin(client)
	path := filepath.Join(t.TempDir(), "__KOEL_UPLOADS_$1__", "full.mp3")
	copyFile(t, mediaFile(t, "full.mp3"), path)
	client.Create(factories.DuplicateUpload, func(upload *models.DuplicateUpload) {
		upload.UserID = owner.ID
		upload.Location = path
	})

	result := library.HandleFile(client.Context(), path, scanConfig(owner))

	if result.Type != enums.ScanSkipped {
		t.Errorf("the upload was scanned as %+v", result)
	}
}

func recordOneFile(t *testing.T, client *laraveltest.Client) string {
	t.Helper()

	recorder, err := library.StartScan(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if err := recorder.Record(client.Context(), library.ScanResult{Path: "/media/foo.mp3", Type: enums.ScanSuccess}); err != nil {
		t.Fatal(err)
	}

	summary, err := recorder.Finish(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return summary.ScanID
}

func TestStartingAScanClearsScansAbandonedForADay(t *testing.T) {
	client := tests.New(t)
	abandonedScanID := recordOneFile(t, client)
	client.Travel(25 * time.Hour)
	runningScanID := recordOneFile(t, client)
	client.Travel(2 * time.Hour)

	if _, err := library.StartScan(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("scanned_files", db.Values{"scan_id": abandonedScanID})
	client.AssertDatabaseHas("scanned_files", db.Values{"scan_id": runningScanID})
}

func TestRecordingWritesResultsInBatches(t *testing.T) {
	client := tests.New(t)
	recorder, err := library.StartScan(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	for index := range 501 {
		result := library.ScanResult{Path: fmt.Sprintf("/media/%d.mp3", index), Type: enums.ScanSuccess}
		if err := recorder.Record(client.Context(), result); err != nil {
			t.Fatal(err)
		}
	}

	client.AssertDatabaseCount("scanned_files", 500)

	summary, err := recorder.Finish(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("scanned_files", 501)
	if summary.SuccessCount != 501 {
		t.Errorf("the summary counts %d successes", summary.SuccessCount)
	}
}

func applyWatchRecord(t *testing.T, client *laraveltest.Client, record string) {
	t.Helper()

	if err := library.ScanWatchRecord(client.Context(), library.ParseWatchRecord(record), scanConfig(admin(client))); err != nil {
		t.Fatal(err)
	}
}

func TestAWrittenFileIsAdded(t *testing.T) {
	client := newLibraryClient(t)
	if _, err := library.UpdateMediaPath(client.Context(), fixturesPath(t, "songs")); err != nil {
		t.Fatal(err)
	}
	path := mediaFile(t, "blank.mp3")

	applyWatchRecord(t, client, "CLOSE_WRITE,CLOSE "+path)

	client.AssertDatabaseHas("songs", db.Values{"path": path})
}

func TestADeletedFileIsRemoved(t *testing.T) {
	client := newLibraryClient(t)
	song := client.Create(factories.Song)
	dispatched := eventtest.New(client, eventtest.Only(events.LibraryChanged{}))

	applyWatchRecord(t, client, "DELETE "+song.Path)

	client.AssertDatabaseMissing("songs", db.Values{"id": song.ID})
	dispatched.AssertDispatched[events.LibraryChanged]()
}

func TestAMovedAwayDirectoryRemovesItsSongs(t *testing.T) {
	client := newLibraryClient(t)
	scanFixtures(t, client, scanConfig(admin(client)))
	client.AssertDatabaseHas("songs", db.Values{"path": mediaFile(t, "subdir/sic.mp3")})

	applyWatchRecord(t, client, "MOVED_FROM,ISDIR "+mediaFile(t, "subdir"))

	for _, name := range []string{"sic.mp3", "no-name.mp3", "back-in-black.ogg"} {
		client.AssertDatabaseMissing("songs", db.Values{"path": mediaFile(t, "subdir/"+name)})
	}

	client.AssertDatabaseHas("songs", db.Values{"path": mediaFile(t, "full.mp3")})
}

func TestAWatchedNewDirectoryIsScanned(t *testing.T) {
	client := newLibraryClient(t)
	if _, err := library.UpdateMediaPath(client.Context(), fixturesPath(t, "songs")); err != nil {
		t.Fatal(err)
	}

	applyWatchRecord(t, client, "CREATE,ISDIR "+mediaFile(t, "subdir"))

	client.AssertDatabaseHas("songs", db.Values{"path": mediaFile(t, "subdir/sic.mp3")})
	client.AssertDatabaseMissing("songs", db.Values{"path": mediaFile(t, "full.mp3")})
}

func TestAScanRemovesOnlyTheLocalSongsItDidNotFind(t *testing.T) {
	client := tests.New(t)
	found := client.Create(factories.Song)
	missing := client.Create(factories.Song)
	inTheCloud := client.Create(factories.Song, func(song *models.Song) { song.Storage = new(enums.S3Storage) })
	podcast := client.Create(factories.Podcast)
	episode := client.Create(factories.Song, func(song *models.Song) { song.PodcastID = &podcast.ID })
	client.Travel(time.Minute)
	listedAt := date.Now(client.Context())
	addedMeanwhile := client.Create(factories.Song)
	recorder, err := library.StartScan(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if err := recorder.Record(client.Context(), library.ScanResult{Path: found.Path, Type: enums.ScanSkipped}); err != nil {
		t.Fatal(err)
	}

	if err := recorder.Record(client.Context(), library.ScanResult{Path: missing.Path, Type: enums.ScanError}); err != nil {
		t.Fatal(err)
	}

	summary, err := recorder.Finish(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	deleted, err := library.DeleteLocalSongsMissingFromScan(client.Context(), summary.ScanID, listedAt)
	if err != nil {
		t.Fatal(err)
	}

	if deleted != 1 {
		t.Errorf("%d songs were deleted", deleted)
	}

	client.AssertDatabaseMissing("songs", db.Values{"id": missing.ID})
	for _, kept := range []models.Song{found, inTheCloud, episode, addedMeanwhile} {
		client.AssertDatabaseHas("songs", db.Values{"id": kept.ID})
	}
}
