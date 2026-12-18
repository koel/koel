package feature_test

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/enums"
	"app/jobs"
	"app/models"
	"app/services"
	"app/services/remotedisk"
	"app/services/uploads"
	"app/support"
	"app/tests"
	"app/values"
)

// newRemoteStorageTest keeps the files of every storage in one fake bucket.
func newRemoteStorageTest(t *testing.T, driver string, with ...laraveltest.Option) uploadTest {
	t.Helper()

	options := []laraveltest.Option{
		laraveltest.FakeDisk("s3"),
		laraveltest.Env(map[string]string{
			"STORAGE_DRIVER":            driver,
			"AWS_BUCKET":                "music",
			"AWS_REGION":                "auto",
			"AWS_ENDPOINT":              "https://s3.example.com",
			"AWS_ACCESS_KEY_ID":         "key",
			"AWS_SECRET_ACCESS_KEY":     "secret",
			"PRESIGNED_UPLOAD_MAX_SIZE": "1",
		}),
	}
	test := newUploadTest(t, append(options, with...)...)
	disk := remotedisk.ConfiguredS3()
	services.From(test.Context()).Disks = remotedisk.Disks{S3: disk, Dropbox: disk, SFTP: disk, WebDAV: disk}

	return test
}

func (test uploadTest) putRemoteFile(t *testing.T, key, fixture string) {
	t.Helper()

	contents, err := os.ReadFile(mediaFile(t, fixture))
	if err != nil {
		t.Fatal(err)
	}

	if err := storage.Use("s3").Put(test.Context(), key, contents); err != nil {
		t.Fatal(err)
	}
}

func (test uploadTest) remoteFiles(t *testing.T) []string {
	t.Helper()

	var files []string
	for file, err := range storage.Use("s3").AllFiles(test.Context(), "") {
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	slices.Sort(files)

	return files
}

func (test uploadTest) assertRemoteFiles(t *testing.T, want ...string) {
	t.Helper()

	if files := test.remoteFiles(t); !slices.Equal(files, want) {
		t.Fatalf("the storage has %v, want %v", files, want)
	}
}

func (test uploadTest) remoteSong(t *testing.T, storageType enums.SongStorageType, key, fixture, mimeType string) models.Song {
	t.Helper()
	test.putRemoteFile(t, key, fixture)

	root := string(storageType) + "://"
	if storageType == enums.S3Storage || storageType == enums.S3LambdaStorage {
		root = "s3://music/"
	}

	return test.Create(factories.Song.State(factories.OwnedBy(test.user)), func(song *models.Song) {
		song.Path, song.Storage, song.MimeType, song.Length = root+key, &storageType, &mimeType, 10
	})
}

func (test uploadTest) onlySong(t *testing.T) models.Song {
	t.Helper()

	song, err := model.Query[models.Song]().Sole(test.Context())
	if err != nil {
		t.Fatal(err)
	}

	return song
}

func TestUploadsGoToTheConfiguredStorage(t *testing.T) {
	for driver, root := range map[string]string{
		"s3": "s3://music/", "dropbox": "dropbox://", "sftp": "sftp://", "webdav": "webdav://",
	} {
		t.Run(driver, func(t *testing.T) {
			test := newRemoteStorageTest(t, driver)

			test.upload(t, "full.mp3", "../full.mp3").AssertOK()

			song := test.onlySong(t)
			key, hasRoot := strings.CutPrefix(song.Path, root)
			shape := regexp.MustCompile(`^` + *test.user.PublicID + `__[0-9a-z]{26}__full\.mp3$`)
			if !hasRoot || !shape.MatchString(key) || string(song.StorageType()) != driver {
				t.Fatalf("the song is at %s in %s", song.Path, song.StorageType())
			}

			test.assertRemoteFiles(t, key)
			if files := append(filesUnder(t, test.mediaPath), filesUnder(t, test.storagePath)...); len(files) > 0 {
				t.Fatalf("the upload left %v", files)
			}
		})
	}
}

func TestAFailedUploadIsTakenBackFromRemoteStorage(t *testing.T) {
	test := newRemoteStorageTest(t, "sftp")

	test.Upload("/api/upload", nil, webtest.File{Field: "file", Name: "song.mp3", Content: []byte("ID3 not audio")})

	test.assertNothingLeft(t)
	test.assertRemoteFiles(t)
}

func TestADuplicateInRemoteStorageIsKeptOrDiscarded(t *testing.T) {
	test := newRemoteStorageTest(t, "webdav", laraveltest.Env(map[string]string{"BACKUP_ON_DELETE": "false"}))
	test.upload(t, "full.mp3", "full.mp3").AssertOK()
	test.upload(t, "full.mp3", "full.mp3").AssertStatus(http.StatusConflict)
	test.upload(t, "full.mp3", "full.mp3").AssertStatus(http.StatusConflict)
	waiting, err := model.Query[models.DuplicateUpload]().OrderBy("created_at").Get(test.Context())
	if err != nil {
		t.Fatal(err)
	}

	test.PostJSON("/api/duplicate-uploads/"+waiting[0].ID, nil).AssertSuccessful()
	test.DeleteJSON("/api/duplicate-uploads/"+waiting[1].ID, nil).AssertSuccessful()

	test.AssertDatabaseCount("duplicate_uploads", 0).AssertDatabaseCount("songs", 2)
	test.AssertDatabaseHas("songs", db.Values{"path": waiting[0].Location, "storage": "webdav"})
	if files := test.remoteFiles(t); len(files) != 2 {
		t.Fatalf("the storage has %v", files)
	}
}

func TestCloudSongsPlayAndDownloadFromALink(t *testing.T) {
	test := newRemoteStorageTest(t, "local")
	song := test.remoteSong(t, enums.S3Storage, "1__2__song.mp3", "full.mp3", "audio/mpeg")

	for _, route := range []string{"play-url", "download-url"} {
		link := signedPathOf(t, test.GetJSON("/api/songs/"+song.ID+"/"+route))

		location := test.WithoutRedirects().Get(link).AssertStatus(http.StatusFound).Header.Get("Location")
		if !strings.Contains(location, "1__2__song.mp3?") {
			t.Fatalf("%s leads to %s", route, location)
		}
	}
}

func TestSongsOnAFileServerPlayFromACopyThatStays(t *testing.T) {
	test := newRemoteStorageTest(t, "local")
	song := test.remoteSong(t, enums.SFTPStorage, "1__2__song.mp3", "full.mp3", "audio/mpeg")
	link := playURL(t, test.Client, test.user, song, "")

	test.Get(link).AssertOK().AssertHeader("Content-Type", "audio/mpeg")
	if err := storage.Use("s3").Delete(test.Context(), "1__2__song.mp3"); err != nil {
		t.Fatal(err)
	}

	test.WithHeader("Range", "bytes=0-2").Get(link).AssertStatus(http.StatusPartialContent)
	if copies := filesUnder(t, test.storagePath); len(copies) != 1 || !strings.HasPrefix(copies[0], "tmp/stream_") {
		t.Fatalf("the copies are %v", copies)
	}
}

func TestADownloadFromAFileServerLeavesNoCopy(t *testing.T) {
	test := newRemoteStorageTest(t, "local")
	song := test.remoteSong(t, enums.WebDAVStorage, "1__2__my__song.mp3", "full.mp3", "audio/mpeg")

	test.Get(signedPathOf(t, test.GetJSON("/api/songs/"+song.ID+"/download-url"))).
		AssertOK().
		AssertHeader("Content-Disposition", `attachment; filename="my__song.mp3"`)

	if copies := filesUnder(t, test.storagePath); len(copies) > 0 {
		t.Fatalf("the download left %v", copies)
	}
}

func TestTranscodesOfCloudSongsStayInTheCloud(t *testing.T) {
	requireFFmpeg(t)

	test := newRemoteStorageTest(t, "local")
	song := test.remoteSong(t, enums.S3Storage, "song.flac", "full-vorbis-comments.flac", "audio/flac")
	link := playURL(t, test.Client, test.user, song, "")

	first := test.WithoutRedirects().Get(link).AssertStatus(http.StatusFound).Header.Get("Location")
	second := test.WithoutRedirects().Get(link).AssertStatus(http.StatusFound).Header.Get("Location")

	transcode, err := model.Query[models.Transcode]().Sole(test.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(transcode.Location, "transcodes/128/") ||
		!strings.Contains(first, transcode.Location) || !strings.Contains(second, transcode.Location) {
		t.Fatalf("the transcode at %s was played from %s and %s", transcode.Location, first, second)
	}

	test.assertRemoteFiles(t, "song.flac", transcode.Location)
	if left := filesUnder(t, test.storagePath); len(left) > 0 {
		t.Fatalf("the transcode left %v", left)
	}
}

func TestAnUploadToRemoteStorageIsTranscodedFromTheCopyAtHand(t *testing.T) {
	requireFFmpeg(t)

	test := newRemoteStorageTest(t, "s3", laraveltest.Env(map[string]string{"TRANSCODE_ON_SCAN": "true", "PREVIEWS_ON_SCAN": "true"}))
	queue := queuetest.New(test.Client, queuetest.Only(jobs.TranscodeSong{}, jobs.CreateSongPreview{}))

	test.upload(t, "full-vorbis-comments.flac", "song.flac").AssertOK()

	queue.AssertNothingPushed()
	test.AssertDatabaseHas("transcodes", db.Values{"is_preview": true}).AssertDatabaseHas("transcodes", db.Values{"is_preview": false})
}

func TestDeletedSongsLeaveTheStorageTheyAreIn(t *testing.T) {
	for name, scenario := range map[string]struct {
		backsUp string
		left    []string
	}{
		"with a backup":    {"true", []string{"backup/cloud.mp3.bak", "lambda.mp3", "server.mp3.bak"}},
		"without a backup": {"false", []string{"lambda.mp3"}},
	} {
		t.Run(name, func(t *testing.T) {
			test := newRemoteStorageTest(t, "local", laraveltest.Env(map[string]string{"BACKUP_ON_DELETE": scenario.backsUp}))
			for _, name := range []string{"cloud.mp3", "server.mp3", "lambda.mp3", "transcodes/128/1.m4a"} {
				test.putRemoteFile(t, name, "full.mp3")
			}
			localTranscode := filepath.Join(test.storagePath, "dropbox.m4a")
			if err := os.WriteFile(localTranscode, nil, 0o600); err != nil {
				t.Fatal(err)
			}

			test.Attempt(jobs.DeleteSongFiles{
				Files: []values.StoredFile{
					{Location: "cloud.mp3", Storage: enums.S3Storage},
					{Location: "server.mp3", Storage: enums.SFTPStorage},
					{Location: "lambda.mp3", Storage: enums.S3LambdaStorage},
				},
				TranscodeFiles: []values.StoredFile{
					{Location: "transcodes/128/1.m4a", Storage: enums.S3Storage},
					{Location: localTranscode, Storage: enums.DropboxStorage},
				},
			}).AssertSucceeded()

			test.assertRemoteFiles(t, scenario.left...)
			if files := filesUnder(t, test.storagePath); len(files) > 0 {
				t.Fatalf("the transcodes %v are left", files)
			}
		})
	}
}

type presignedUpload struct {
	Key       string            `json:"key"`
	URL       string            `json:"url"`
	Headers   map[string]string `json:"headers"`
	ExpiresAt string            `json:"expires_at"`
}

func (test uploadTest) presign(t *testing.T, name string) presignedUpload {
	t.Helper()

	return test.PostJSON("/api/upload/presign", map[string]any{"file_name": name, "file_size": 1234}).
		AssertOK().JSON[presignedUpload]()
}

func (test uploadTest) complete(key string) *webtest.Response {
	return test.PostJSON("/api/upload/complete", map[string]any{"key": key})
}

func TestABrowserGetsALinkForOneNewFileOfOneSize(t *testing.T) {
	test := newRemoteStorageTest(t, "s3")

	upload := test.presign(t, "full.mp3")

	if !strings.HasPrefix(upload.Key, "pending/"+*test.user.PublicID+"__") ||
		!strings.HasPrefix(upload.URL, "https://music.s3.example.com/"+upload.Key+"?") ||
		!strings.Contains(upload.URL, "X-Amz-SignedHeaders=content-length%3Bhost%3Bif-none-match") ||
		upload.Headers["If-None-Match"] != "*" {
		t.Fatalf("unexpected upload %+v", upload)
	}
	if expiry, err := time.Parse(time.RFC3339, upload.ExpiresAt); err != nil || time.Until(expiry) > time.Hour {
		t.Fatalf("the link ends at %s", upload.ExpiresAt)
	}
}

func TestUnsuitableFilesGetNoLink(t *testing.T) {
	test := newRemoteStorageTest(t, "s3")

	test.PostJSON("/api/upload/presign", map[string]any{"file_name": "song.exe", "file_size": 1<<20 + 1}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("errors.file_name.0", "Unsupported audio file").
		AssertJSONPath("errors.file_size.0", "The file size field must not be greater than 1048576.")
}

func TestOnlyS3TakesFilesFromBrowsers(t *testing.T) {
	test := newRemoteStorageTest(t, "dropbox")

	test.PostJSON("/api/upload/presign", map[string]any{"file_name": "song.mp3", "file_size": 1}).
		AssertStatus(http.StatusNotImplemented)
	test.complete("pending/song.mp3").AssertStatus(http.StatusNotImplemented)
}

func TestACompletePresignedUploadMakesOneSong(t *testing.T) {
	test := newRemoteStorageTest(t, "s3")
	key := test.presign(t, "full.mp3").Key
	test.putRemoteFile(t, key, "full.mp3")

	test.complete(key).AssertOK().AssertJSONPath("song.type", "songs")

	destination := path.Base(key)
	test.AssertDatabaseHas("songs", db.Values{"path": "s3://music/" + destination, "storage": "s3", "owner_id": test.user.ID})
	test.assertRemoteFiles(t, destination)

	test.putRemoteFile(t, key, "blank.mp3")
	test.complete(key).AssertStatus(http.StatusConflict).AssertJSONPath("message", "This upload has already been completed.")
	test.AssertDatabaseCount("songs", 1)
}

func TestNobodyCompletesTheUploadOfAnother(t *testing.T) {
	test := newRemoteStorageTest(t, "s3")
	key := test.presign(t, "full.mp3").Key
	test.putRemoteFile(t, key, "full.mp3")
	other := test.Create(factories.User)
	test.Client = test.ActingAs(&other)

	for _, key := range []string{
		key,
		"pending/__01ARZ3NDEKTSV4RRFFQ69G5FAV__song.mp3",
		"pending/" + *other.PublicID + "__01ARZ3NDEKTSV4RRFFQ69G5FAV__../song.mp3",
		"x/" + key,
		path.Base(key),
	} {
		test.complete(key).AssertStatus(http.StatusForbidden)
	}

	test.AssertDatabaseCount("songs", 0)
}

func TestAnUploadCanBeCompletedOnceItsFileArrives(t *testing.T) {
	test := newRemoteStorageTest(t, "s3")
	key := test.presign(t, "full.mp3").Key

	test.complete(key).
		AssertStatus(http.StatusBadRequest).
		AssertJSONPath("message", "The uploaded file could not be stored.")

	test.putRemoteFile(t, key, "full.mp3")
	test.complete(key).AssertOK()
}

func TestAUsedFileIsNotReplacedAfterKoelForgotTheUpload(t *testing.T) {
	test := newRemoteStorageTest(t, "s3")
	key := test.presign(t, "full.mp3").Key
	test.putRemoteFile(t, key, "full.mp3")
	test.complete(key).AssertOK()
	if err := cache.Flush(test.Context()); err != nil {
		t.Fatal(err)
	}
	test.putRemoteFile(t, key, "blank.mp3")

	test.complete(key).AssertStatus(http.StatusConflict)
}

type objectOnlyDisk struct {
	remotedisk.S3
}

func (disk objectOnlyDisk) Size(ctx context.Context, path string) (int64, error) {
	size, err := disk.S3.Size(ctx, path)
	if err != nil {
		return 0, errors.New("403 Forbidden")
	}

	return size, nil
}

func TestCompletingAnUploadNeedsNoPermissionToListTheBucket(t *testing.T) {
	test := newRemoteStorageTest(t, "s3")
	services.From(test.Context()).Disks.S3 = objectOnlyDisk{remotedisk.ConfiguredS3()}
	key := test.presign(t, "full.mp3").Key
	test.putRemoteFile(t, key, "full.mp3")

	test.complete(key).AssertOK()
}

func TestAFileLargerThanAllowedIsNotCompleted(t *testing.T) {
	test := newRemoteStorageTest(t, "s3")
	key := test.presign(t, "full.mp3").Key
	if err := storage.Use("s3").Put(test.Context(), key, make([]byte, 1<<20+1)); err != nil {
		t.Fatal(err)
	}

	test.complete(key).AssertStatus(http.StatusRequestEntityTooLarge)

	test.assertRemoteFiles(t, key)
}

func TestBrowsersHearWhatBecameOfAPresignedUpload(t *testing.T) {
	test := newRemoteStorageTest(t, "s3", tests.WithLiveEvents, laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database"}))
	queued := queuetest.New(test.Client, queuetest.Only(jobs.HandlePresignedUpload{}))
	completeWith := func(fixture string) (jobs.HandlePresignedUpload, *queuetest.Result) {
		key := test.presign(t, "full.mp3").Key
		test.putRemoteFile(t, key, fixture)
		test.complete(key).AssertStatus(http.StatusAccepted)
		pushed := queued.Pushed[jobs.HandlePresignedUpload]()
		job := pushed[len(pushed)-1].Job

		return job, test.Attempt(job)
	}
	assertTold := func(name, key, detail string) {
		t.Helper()

		sent := tests.EventsNamed(t, test.Client, name)
		if len(sent) != 1 || *sent[0].UserID != test.user.ID ||
			!strings.Contains(sent[0].Payload, key) || !strings.Contains(sent[0].Payload, detail) {
			t.Fatalf("%s was told as %v", name, sent)
		}
	}

	uploaded, result := completeWith("full.mp3")
	result.AssertSucceeded()
	assertTold("song.uploaded", uploaded.UploadKey, `"type":"songs"`)

	duplicate, result := completeWith("full.mp3")
	result.AssertSucceeded()
	assertTold("song.upload_duplicated", duplicate.UploadKey, `"duplicate":{`)

	failed, result := completeWith("../cover.png")
	result.AssertFailed()
	if err := failed.Failed(test.Context(), errors.New("the password is secret")); err != nil {
		t.Fatal(err)
	}
	assertTold("song.upload_failed", failed.UploadKey, `"message":"The file could not be processed."`)

	test.assertRemoteFilesOf(t, uploaded.Location, duplicate.Location)
}

func (test uploadTest) assertRemoteFilesOf(t *testing.T, locations ...string) {
	t.Helper()

	var keys []string
	for _, location := range locations {
		keys = append(keys, enums.S3Storage.PathOf(location))
	}
	slices.Sort(keys)
	test.assertRemoteFiles(t, keys...)
}

func TestAJobThatDiesAfterItsWorkKeepsTheFile(t *testing.T) {
	test := newRemoteStorageTest(t, "s3")
	song := test.remoteSong(t, enums.S3Storage, "song.mp3", "full.mp3", "audio/mpeg")
	test.putRemoteFile(t, "waiting.mp3", "full.mp3")
	test.Create(factories.DuplicateUpload, func(upload *models.DuplicateUpload) {
		upload.Location, upload.Storage = "s3://music/waiting.mp3", enums.S3Storage
	})
	test.putRemoteFile(t, "unused.mp3", "full.mp3")

	for _, location := range []string{song.Path, "s3://music/waiting.mp3", "s3://music/unused.mp3"} {
		job := jobs.HandlePresignedUpload{Location: location, Uploader: test.user}
		if err := job.Failed(test.Context(), errors.New("stopped")); err != nil {
			t.Fatal(err)
		}
	}

	test.assertRemoteFiles(t, "song.mp3", "waiting.mp3")
}

type interruptedDisk struct {
	remotedisk.Disk
}

func (disk interruptedDisk) Upload(ctx context.Context, localPath, path string) error {
	return errors.Join(disk.Disk.Upload(ctx, localPath, path), errors.New("the connection was lost"))
}

func TestAnInterruptedUploadLeavesNothingInRemoteStorage(t *testing.T) {
	test := newRemoteStorageTest(t, "webdav")
	disks := &services.From(test.Context()).Disks
	disks.WebDAV = interruptedDisk{disks.WebDAV}

	test.upload(t, "full.mp3", "full.mp3").AssertStatus(http.StatusBadRequest)

	test.assertNothingLeft(t)
	test.assertRemoteFiles(t)
}

type brokenDisk struct {
	remotedisk.Disk
}

func (brokenDisk) Upload(context.Context, string, string) error {
	return errors.New("no space left")
}

func TestTheDoctorWritesToRemoteStorage(t *testing.T) {
	checkup := newCheckup(t, map[string]string{"STORAGE_DRIVER": "sftp"})
	tests.Plus(checkup.client)
	disks := &services.From(checkup.client.Context()).Disks

	disks.SFTP = brokenDisk{}
	checkup.assertReports(t, map[string]string{"Media storage setup (sftp)": "ERROR"})
}

func TestDropboxAuthorizationNeedsKoelPlus(t *testing.T) {
	client := tests.New(t)
	client.Get("/dropbox/authorize/foo").AssertNotFound()

	location := tests.Plus(client).Get("/dropbox/authorize/foo").AssertStatus(http.StatusFound).Header.Get("Location")

	want := "https://www.dropbox.com/oauth2/authorize?client_id=foo&response_type=code&token_access_type=offline"
	if location != want {
		t.Fatalf("the page leads to %s", location)
	}
}

func TestTheAppChoosesTheQueueOfUploadJobs(t *testing.T) {
	test := newRemoteStorageTest(t, "s3", tests.WithLiveEvents,
		laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database"}),
		tests.Registering(func(app *laravel.Registrar) {
			choices := uploads.JobQueueChoices()
			choices.Append(support.Named[uploads.JobQueueChoice]{
				Name: "per-uploader",
				Value: func(_ context.Context, _ string, uploader models.User) (string, error) {
					return "uploads-of-" + uploader.Name, nil
				},
			})
			app.Services(&choices)
		}),
	)
	queued := queuetest.New(test.Client, queuetest.Only(jobs.HandleSongUpload{}, jobs.HandlePresignedUpload{}))
	key := test.presign(t, "full.mp3").Key
	test.putRemoteFile(t, key, "full.mp3")

	test.upload(t, "full.mp3", "full.mp3").AssertStatus(http.StatusAccepted)
	test.complete(key).AssertStatus(http.StatusAccepted)

	queue := "uploads-of-" + test.user.Name
	queued.AssertPushed(func(job queuetest.Job[jobs.HandleSongUpload]) bool { return job.Queue == queue })
	queued.AssertPushed(func(job queuetest.Job[jobs.HandlePresignedUpload]) bool { return job.Queue == queue })
}
