package feature_test

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/enums"
	"app/jobs"
	"app/models"
	"app/services/scanning"
	"app/services/songstorage"
	"app/services/uploads"
	"app/tests"
)

type uploadTest struct {
	*laraveltest.Client
	user        models.User
	mediaPath   string
	storagePath string
}

func newUploadTest(t *testing.T, with ...laraveltest.Option) uploadTest {
	t.Helper()

	test := uploadTest{mediaPath: tempFolder(t), storagePath: tempFolder(t)}
	options := []laraveltest.Option{
		laraveltest.FakeDisk("images"),
		laraveltest.Env(map[string]string{"ARTIFACTS_PATH": test.storagePath}),
	}

	client := tests.Plus(tests.New(t, append(options, with...)...))
	configureMediaPath(t, client, test.mediaPath)
	test.user = client.Create(factories.User)
	test.Client = client.ActingAs(&test.user)

	return test
}

func (test uploadTest) upload(t *testing.T, fixture, name string) *webtest.Response {
	t.Helper()

	content, err := os.ReadFile(mediaFile(t, fixture))
	if err != nil {
		t.Fatal(err)
	}

	return test.Upload("/api/upload", nil, webtest.File{Field: "file", Name: name, Content: content})
}

func (test uploadTest) uploadsFolder() string {
	return filepath.Join(test.mediaPath, "__KOEL_UPLOADS_$"+strconv.FormatInt(test.user.ID, 10)+"__")
}

func filesUnder(t *testing.T, folder string) []string {
	t.Helper()

	var files []string
	err := filepath.WalkDir(folder, func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			files = append(files, strings.TrimPrefix(path, folder+"/"))
		}

		return err
	})
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}

	return files
}

func (test uploadTest) assertNothingLeft(t *testing.T) {
	t.Helper()

	test.AssertDatabaseCount("songs", 0).
		AssertDatabaseCount("albums", 0).
		AssertDatabaseCount("artists", 0).
		AssertDatabaseCount("duplicate_uploads", 0)

	if files := append(filesUnder(t, test.mediaPath), filesUnder(t, test.storagePath)...); len(files) > 0 {
		t.Fatalf("the upload left %v", files)
	}
}

func TestAnUploadBecomesASongOfTheUploader(t *testing.T) {
	test := newUploadTest(t)

	response := test.upload(t, "full.mp3", "full.mp3").AssertOK()

	response.AssertJSONPath("song.type", "songs").AssertJSONPath("album.type", "albums").AssertJSONPath("upload_key", nil)
	path := filepath.Join(test.uploadsFolder(), "full.mp3")
	test.AssertDatabaseHas("songs", db.Values{"path": path, "owner_id": test.user.ID, "is_public": false})
	test.AssertDatabaseHas("folders", db.Values{"path": filepath.Base(test.uploadsFolder())})

	if staged := filesUnder(t, test.storagePath); len(staged) > 0 {
		t.Fatalf("the upload left %v", staged)
	}
}

func TestAnUploadStaysInTheUploadersFolder(t *testing.T) {
	for name, want := range map[string]string{
		"../../escaped.mp3":               "escaped.mp3",
		`..\..\escaped.mp3`:               "escaped.mp3",
		"..":                              "",
		strings.Repeat("é", 200) + ".mp3": strings.Repeat("é", 122) + ".mp3",
	} {
		t.Run(name, func(t *testing.T) {
			test := newUploadTest(t)

			test.upload(t, "full.mp3", name).AssertOK()

			files := filesUnder(t, test.mediaPath)
			if len(files) != 1 || filepath.Join(test.mediaPath, filepath.Dir(files[0])) != test.uploadsFolder() {
				t.Fatalf("the upload went to %v", files)
			}

			if got := filepath.Base(files[0]); want != "" && got != want {
				t.Fatalf("the file is named %q, want %q", got, want)
			}
		})
	}
}

func TestAnUntaggedUploadIsTitledByItsOwnName(t *testing.T) {
	test := newUploadTest(t)
	if err := os.Mkdir(test.uploadsFolder(), 0o755); err != nil {
		t.Fatal(err)
	}
	copyFile(t, mediaFile(t, "full.mp3"), filepath.Join(test.uploadsFolder(), "My Song.mp3"))

	test.upload(t, "blank.mp3", "My Song.mp3").AssertOK().AssertJSONPath("song.title", "My Song")

	if files := filesUnder(t, test.mediaPath); len(files) != 2 {
		t.Fatalf("the media path holds %v", files)
	}
}

func TestAFileThatIsNotAudioIsRefused(t *testing.T) {
	test := newUploadTest(t)

	test.upload(t, "fake.mp3", "fake.mp3").AssertUnprocessable().AssertInvalid("file")

	test.assertNothingLeft(t)
}

func TestWhoMayUpload(t *testing.T) {
	t.Run("not a guest on Koel Plus", func(t *testing.T) {
		test := newUploadTest(t)
		guest := test.Create(factories.UserWithRole(enums.RoleGuest))
		test.user, test.Client = guest, test.ActingAs(&guest)

		test.upload(t, "full.mp3", "full.mp3").AssertForbidden()
		test.assertNothingLeft(t)
	})

	t.Run("not a regular user in the community edition", func(t *testing.T) {
		client := tests.LogIn(tests.New(t))

		client.Upload("/api/upload", nil, webtest.FakeFile("file", "full.mp3", 1)).AssertForbidden()
	})
}

func TestUploadsNeedAMediaPath(t *testing.T) {
	test := newUploadTest(t)
	if _, err := model.Query[models.Setting]().WhereEq("key", "media_path").Delete(test.Context()); err != nil {
		t.Fatal(err)
	}

	test.upload(t, "full.mp3", "full.mp3").AssertForbidden().AssertJSONPath("message", "The media path is not set.")
}

func TestAnUploadNeverCreatesAMissingMediaPath(t *testing.T) {
	test := newUploadTest(t)
	if err := os.Remove(test.mediaPath); err != nil {
		t.Fatal(err)
	}

	test.upload(t, "full.mp3", "full.mp3").AssertStatus(http.StatusBadRequest)

	if _, err := os.Stat(test.mediaPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the media path is back: %v", err)
	}
	test.assertNothingLeft(t)
}

func TestAnUploadIsRefusedWhenTheDriveOfTheLibraryIsMissing(t *testing.T) {
	for name, unmount := range map[string]func(mediaPath string) error{
		"empty folder":   func(string) error { return nil },
		"missing folder": os.Remove,
	} {
		t.Run(name, func(t *testing.T) {
			test := newUploadTest(t)
			test.Create(factories.Song, func(song *models.Song) { song.Path = filepath.Join(test.mediaPath, "song.mp3") })
			if err := unmount(test.mediaPath); err != nil {
				t.Fatal(err)
			}

			test.upload(t, "full.mp3", "full.mp3").AssertForbidden().
				AssertJSONPath("message", songstorage.ErrDriveMissing.Message).
				AssertReported(songstorage.ErrDriveMissing)

			if entries, err := os.ReadDir(test.mediaPath); len(entries) > 0 || err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("the upload left %v, %v", entries, err)
			}
		})
	}
}

func TestAnUploadSurvivesPrunesOfItsNewAlbum(t *testing.T) {
	deleteEmptyAlbums := func(ctx context.Context) error {
		_, err := model.Query[models.Album]().DoesntHave("songs").Delete(ctx)

		return err
	}

	var deleteNewAlbum sync.Once
	pruning := laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = append(options.Listeners,
			laravel.ListenAtDispatch(func(ctx context.Context, _ model.Created[models.Album]) error {
				var err error
				deleteNewAlbum.Do(func() { err = deleteEmptyAlbums(ctx) })

				return err
			}),
			laravel.ListenAtDispatch(func(ctx context.Context, _ model.Updated[models.Album]) error {
				return deleteEmptyAlbums(ctx)
			}),
		)
	})
	test := newUploadTest(t, pruning)

	test.upload(t, "full.mp3", "full.mp3").AssertOK()

	test.AssertDatabaseCount("songs", 1).AssertDatabaseMissing("albums", db.Values{"cover": nil})
}

func TestAnUploadSurvivesPrunesOfItsNewGenre(t *testing.T) {
	pruning := laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = append(options.Listeners, laravel.Listen(
			func(ctx context.Context, _ model.Created[models.Genre]) error {
				_, err := model.Query[models.Genre]().DoesntHave("songs").Delete(ctx)

				return err
			},
		))
	})
	test := newUploadTest(t, pruning)

	test.upload(t, "full.mp3", "full.mp3").AssertOK()

	test.AssertDatabaseCount("genre_song", 1)
}

func TestAScanDuringAnUploadLeavesTheSongToTheUploader(t *testing.T) {
	var uploadsFolder string
	var results []scanning.ScanResult
	scanDuringUpload := laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = append(options.Listeners, laravel.ListenAtDispatch(
			func(ctx context.Context, _ model.Created[models.Album]) error {
				path := filepath.Join(uploadsFolder, "full.mp3")
				results = append(results, scanning.HandleFile(ctx, path, scanConfig(models.User{})))

				return nil
			},
		))
	})
	test := newUploadTest(t, scanDuringUpload)
	uploadsFolder = test.uploadsFolder()

	test.upload(t, "full.mp3", "full.mp3").AssertOK()

	if len(results) != 1 || results[0].Type != enums.ScanSkipped {
		t.Errorf("the scan during the upload ended as %+v", results)
	}

	path := filepath.Join(uploadsFolder, "full.mp3")
	if result := scanning.HandleFile(test.Context(), path, forced(scanConfig(test.user))); result.Type != enums.ScanSuccess {
		t.Errorf("the scan after the upload ended as %+v", result)
	}
}

func TestAFailedUploadLeavesNothing(t *testing.T) {
	failure := &db.NotFoundError{Table: "folders"}
	failing := laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = append(options.Listeners, laravel.ListenAtDispatch(
			func(context.Context, model.Created[models.Folder]) error { return failure },
		))
	})
	test := newUploadTest(t, failing)

	test.upload(t, "full.mp3", "full.mp3").AssertStatus(http.StatusBadRequest).
		AssertJSONPath("message", "The file could not be processed.").
		AssertReported(failure)

	test.assertNothingLeft(t)
}

func TestAnUploadRefusedByAListenerSaysWhy(t *testing.T) {
	refuse := func(context.Context, model.Created[models.Song]) error {
		return &uploads.FailedError{Message: "No mixtapes, please."}
	}
	test := newUploadTest(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = append(slices.Clone(options.Listeners), laravel.ListenAtDispatch(refuse))
	}))

	test.upload(t, "full.mp3", "full.mp3").
		AssertBadRequest().
		AssertJSONPath("message", "No mixtapes, please.")

	test.AssertDatabaseCount("songs", 0)
	if files := filesUnder(t, test.mediaPath); len(files) > 0 {
		t.Fatalf("the upload left %v", files)
	}
}

func TestAnUploadOfAFileTheUserHasWaits(t *testing.T) {
	test := newUploadTest(t)
	test.upload(t, "full.mp3", "full.mp3").AssertOK()

	response := test.upload(t, "full.mp3", "again.mp3").AssertStatus(http.StatusConflict)

	response.AssertJSONPath("type", "duplicate-uploads").AssertJSONPath("filename", "again.mp3")
	test.AssertDatabaseCount("songs", 1)
	test.GetJSON("/api/duplicate-uploads").AssertOK().AssertJSONPath("0.filename", "again.mp3")
}

func TestUploadingAScannedSongAgainIsADuplicate(t *testing.T) {
	test := newUploadTest(t)
	content, err := os.ReadFile(mediaFile(t, "full.mp3"))
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(test.mediaPath, "full.mp3")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}

	if result := scanning.HandleFile(test.Context(), path, scanConfig(test.user)); result.Error != "" {
		t.Fatal(result.Error)
	}
	test.AssertDatabaseHas("songs", db.Values{"path": path, "hash": nil})

	test.upload(t, "full.mp3", "again.mp3").AssertStatus(http.StatusConflict)

	test.AssertDatabaseCount("songs", 1).AssertDatabaseMissing("songs", db.Values{"hash": nil})
}

func TestDuplicatesAreKeptWhenTheUserDoesNotLookForThem(t *testing.T) {
	test := newUploadTest(t)
	user := test.Create(factories.User, prefer("detect_duplicate_uploads", "false"))
	test.user, test.Client = user, test.ActingAs(&user)

	test.upload(t, "full.mp3", "full.mp3").AssertOK()
	test.upload(t, "full.mp3", "full.mp3").AssertOK()

	test.AssertDatabaseCount("songs", 2)
}

func TestTheSameFileUploadedTwiceAtOnceMakesOneSong(t *testing.T) {
	test := newUploadTest(t)
	source := mediaFile(t, "full.mp3")

	var group sync.WaitGroup
	outcomes := make([]error, 4)
	for i := range outcomes {
		group.Go(func() {
			_, outcomes[i] = uploads.Handle(test.Context(), source, "full.mp3", test.user)
		})
	}
	group.Wait()

	duplicates := 0
	for _, err := range outcomes {
		if _, ok := errors.AsType[*uploads.DuplicateError](err); ok {
			duplicates++
		} else if err != nil {
			t.Fatal(err)
		}
	}

	if files := filesUnder(t, test.mediaPath); duplicates != 3 || len(files) != 4 {
		t.Fatalf("%d duplicates wait, and the files are %v", duplicates, files)
	}
	test.AssertDatabaseCount("songs", 1)
}

func (test uploadTest) waitingDuplicate(t *testing.T) models.DuplicateUpload {
	t.Helper()

	test.upload(t, "full.mp3", "full.mp3").AssertOK()
	test.upload(t, "full.mp3", "again.mp3").AssertStatus(http.StatusConflict)

	upload, err := model.Query[models.DuplicateUpload]().First(test.Context())
	if err != nil {
		t.Fatal(err)
	}

	return upload
}

func TestKeepingADuplicateMakesItASong(t *testing.T) {
	test := newUploadTest(t)
	upload := test.waitingDuplicate(t)

	test.PostJSON("/api/duplicate-uploads/"+upload.ID, nil).AssertOK().AssertJSONPath("song.type", "songs")

	test.AssertDatabaseHas("songs", db.Values{"path": upload.Location}).AssertDatabaseCount("duplicate_uploads", 0)
}

func TestADuplicateThatCannotBeReadDoesNotStopTheOthers(t *testing.T) {
	test := newUploadTest(t)
	test.waitingDuplicate(t)
	missing := test.Create(factories.DuplicateUpload, func(upload *models.DuplicateUpload) {
		upload.UserID = test.user.ID
	})

	test.PostJSON("/api/duplicate-uploads", nil).AssertOK().AssertJSONCount("", 1)

	test.AssertModelExists(&missing).AssertDatabaseCount("songs", 2).AssertDatabaseCount("duplicate_uploads", 1)
}

func TestDiscardingADuplicateRemovesItsFile(t *testing.T) {
	test := newUploadTest(t, laraveltest.Env(map[string]string{"BACKUP_ON_DELETE": "false"}))
	upload := test.waitingDuplicate(t)

	test.DeleteJSON("/api/duplicate-uploads/"+upload.ID, nil).AssertNoContent()

	test.AssertDatabaseCount("duplicate_uploads", 0).AssertDatabaseCount("songs", 1)
	if files := filesUnder(t, test.mediaPath); len(files) != 1 || filepath.Base(files[0]) != "full.mp3" {
		t.Fatalf("the media path holds %v", files)
	}
}

func TestDiscardingEveryDuplicateLeavesOthersAlone(t *testing.T) {
	test := newUploadTest(t)
	test.waitingDuplicate(t)
	others := test.Create(factories.DuplicateUpload)

	test.DeleteJSON("/api/duplicate-uploads", nil).AssertNoContent()

	test.AssertDatabaseCount("duplicate_uploads", 1).AssertModelExists(&others)
}

func TestOnlyTheUploaderDecidesAboutADuplicate(t *testing.T) {
	test := newUploadTest(t)
	others := test.Create(factories.DuplicateUpload)

	test.PostJSON("/api/duplicate-uploads/"+others.ID, nil).AssertForbidden()
	test.DeleteJSON("/api/duplicate-uploads/"+others.ID, nil).AssertForbidden()
}

func TestAnUploadIsRefusedBeforeItGoesOnTheQueueWhenTheDriveIsMissing(t *testing.T) {
	test := newUploadTest(t, tests.WithLiveEvents, laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database"}))
	queued := queuetest.New(test.Client, queuetest.Only(jobs.HandleSongUpload{}))
	test.Create(factories.Song, func(song *models.Song) { song.Path = filepath.Join(test.mediaPath, "song.mp3") })

	test.upload(t, "full.mp3", "full.mp3").AssertForbidden()

	if pushed := queued.Pushed[jobs.HandleSongUpload](); len(pushed) > 0 {
		t.Fatalf("the upload went on the queue: %v", pushed)
	}
}

func TestAnUploadIsHandledOnTheQueueWhenBrowsersHearBack(t *testing.T) {
	test := newUploadTest(t, tests.WithLiveEvents, laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database"}))
	queued := queuetest.New(test.Client, queuetest.Only(jobs.HandleSongUpload{}))

	test.upload(t, "full.mp3", "full.mp3").AssertStatus(http.StatusAccepted)

	for _, job := range queued.Pushed[jobs.HandleSongUpload]() {
		test.Attempt(job.Job).AssertSucceeded()
	}
	test.AssertDatabaseCount("songs", 1)

	uploaded := tests.EventsNamed(t, test.Client, "song.uploaded")
	if len(uploaded) != 1 || *uploaded[0].UserID != test.user.ID || !strings.Contains(uploaded[0].Payload, `"type":"songs"`) {
		t.Fatalf("the uploader's browsers were told %v", uploaded)
	}

	changes := tests.EventsNamed(t, test.Client, "library.changed")
	if len(changes) != 1 || *changes[0].OrganizationID != test.user.OrganizationID {
		t.Fatalf("the organization's browsers were told %v", changes)
	}

	if staged := filesUnder(t, test.storagePath); len(staged) > 0 {
		t.Fatalf("the upload left %v", staged)
	}
}

func TestStaleDuplicatesAreCleanedUp(t *testing.T) {
	test := newUploadTest(t)
	recent := test.Create(factories.DuplicateUpload)
	test.Create(factories.DuplicateUpload, func(upload *models.DuplicateUpload) {
		upload.CreatedAt = new(time.Now().AddDate(0, 0, -8))
	})

	test.Command("koel:clean-up-duplicate-uploads").AssertSuccessful().AssertErrorOutputContains("1 stale duplicate upload(s) removed.")

	test.AssertDatabaseCount("duplicate_uploads", 1).AssertModelExists(&recent)
	test.Command("koel:clean-up-duplicate-uploads").AssertErrorOutputContains("No stale duplicate uploads found.")
}
