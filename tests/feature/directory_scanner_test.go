package feature_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/enums"
	"app/events"
	"app/jobs"
	"app/models"
	"app/services/library"
	"app/services/scanning"
	"app/tests"
)

func TestAScanAddsTheAudioFilesWithTheirArtistsAndAlbums(t *testing.T) {
	client := newLibraryClient(t)
	owner := admin(client)
	dispatched := eventtest.New(client, eventtest.Only(events.MediaScanCompleted{}))

	scanFixtures(t, client, scanConfig(owner))

	full := songAt(t, client, mediaFile(t, "full.mp3"))
	if full == nil || *full.Track != 5 || *full.OwnerID != owner.ID {
		t.Fatalf("full.mp3 was scanned as %+v", full)
	}

	ogg := songAt(t, client, mediaFile(t, "subdir/back-in-black.ogg"))
	if ogg == nil || ogg.Album.Cover == nil || *ogg.Album.Cover == "" {
		t.Fatal("the ogg's album didn't get the folder's cover")
	}

	if songAt(t, client, mediaFile(t, "subdir/uppercase-extension.MP3")) == nil {
		t.Error("a file with an uppercase extension wasn't scanned")
	}

	if songAt(t, client, mediaFile(t, "fake.mp3")) != nil {
		t.Error("a fake file was scanned")
	}

	client.AssertDatabaseHas("artists", db.Values{"name": "Cuckoo", "user_id": owner.ID})
	client.AssertDatabaseHas("artists", db.Values{"name": "Koel", "user_id": owner.ID})

	compilationSong := songAt(t, client, mediaFile(t, "compilation.mp3"))
	if compilationSong.Artist.Name() != "Cuckoo" || compilationSong.Album.Artist.Name() != "Koel" {
		t.Errorf("the compilation song is by %s on an album by %s", compilationSong.Artist.Name(), compilationSong.Album.Artist.Name())
	}

	dispatched.AssertDispatched[events.MediaScanCompleted]()
}

func TestAModifiedFileIsRescanned(t *testing.T) {
	client := newLibraryClient(t)
	config := scanConfig(admin(client))
	scanFixtures(t, client, config)
	song := firstSong(t, client)
	mtime := song.Mtime
	if err := model.Update(client.Context(), &song, map[string]any{"mtime": mtime + 1000}); err != nil {
		t.Fatal(err)
	}

	scanFixtures(t, client, config)

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "mtime": mtime})
}

func TestAModifiedFileLosesItsOldHash(t *testing.T) {
	client := newLibraryClient(t)
	config := scanConfig(admin(client))
	scanFixtures(t, client, config)
	song := firstSong(t, client)
	if err := model.Update(client.Context(), &song, map[string]any{"mtime": song.Mtime + 1000, "hash": "old"}); err != nil {
		t.Fatal(err)
	}

	scanFixtures(t, client, config)

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "hash": nil})
}

func TestAForcedScanKeepsTheHashOfAnUnchangedFile(t *testing.T) {
	client := newLibraryClient(t)
	config := scanConfig(admin(client))
	scanFixtures(t, client, config)
	song := firstSong(t, client)
	if err := model.Update(client.Context(), &song, map[string]any{"hash": "uploaded"}); err != nil {
		t.Fatal(err)
	}

	scanFixtures(t, client, forced(config))

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "hash": "uploaded"})
}

func editTitleAndLyrics(t *testing.T, client *laraveltest.Client, song *models.Song) {
	t.Helper()

	if err := model.Update(client.Context(), song, map[string]any{"title": "It's John Cena!", "lyrics": "Booom Wroooom"}); err != nil {
		t.Fatal(err)
	}
}

func TestARescanWithoutForceKeepsEditedData(t *testing.T) {
	client := newLibraryClient(t)
	config := scanConfig(admin(client))
	scanFixtures(t, client, config)
	song := firstSong(t, client)
	editTitleAndLyrics(t, client, &song)

	scanFixtures(t, client, config)

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "title": "It's John Cena!", "lyrics": "Booom Wroooom"})
}

func TestAForcedScanResetsEditedDataButKeepsTheOwner(t *testing.T) {
	client := newLibraryClient(t)
	owner := admin(client)
	scanFixtures(t, client, scanConfig(owner))
	song := firstSong(t, client)
	editTitleAndLyrics(t, client, &song)

	scanFixtures(t, client, forced(scanConfig(admin(client))))

	rescanned := songAt(t, client, song.Path)
	if rescanned.StoredTitle == "It's John Cena!" || rescanned.StoredLyrics == "Booom Wroooom" {
		t.Error("the forced scan kept the edits")
	}

	if *rescanned.OwnerID != owner.ID || rescanned.Artist.UserID != owner.ID || rescanned.Album.UserID != owner.ID {
		t.Error("the forced scan handed the song to the scan's owner")
	}
}

func TestIgnoredTagsStayEvenOnAForcedScan(t *testing.T) {
	client := newLibraryClient(t)
	owner := admin(client)
	scanFixtures(t, client, scanConfig(owner))
	song := firstSong(t, client)
	editTitleAndLyrics(t, client, &song)

	scanFixtures(t, client, forced(scanConfig(owner), enums.TagTitle))

	client.AssertDatabaseHas("songs", db.Values{"id": song.ID, "title": "It's John Cena!"})
	client.AssertDatabaseMissing("songs", db.Values{"id": song.ID, "lyrics": "Booom Wroooom"})
}

func TestANewFileGetsEveryTagRegardlessOfIgnoredOnes(t *testing.T) {
	client := newLibraryClient(t)
	owner := admin(client)
	scanFixtures(t, client, scanConfig(owner))
	song := firstSong(t, client)
	if err := model.Delete(client.Context(), &song); err != nil {
		t.Fatal(err)
	}

	scanFixtures(t, client, forced(scanConfig(owner), enums.TagTitle, enums.TagDisc, enums.TagTrack))

	rescanned := songAt(t, client, song.Path)
	if rescanned.StoredTitle != song.StoredTitle || *rescanned.Track != *song.Track || rescanned.Disc != song.Disc ||
		*rescanned.PathHash != *song.PathHash || rescanned.Mtime != song.Mtime {
		t.Errorf("the song came back as %+v, not %+v", rescanned, song)
	}
}

func TestHiddenFilesAndFoldersAreSkippedWhenConfiguredSo(t *testing.T) {
	client := newLibraryClient(t)

	scanFixtures(t, client, scanConfig(admin(client)))

	client.AssertDatabaseMissing("albums", db.Values{"name": "Hidden Album"})
}

func TestHiddenFilesAndFoldersAreScannedWhenConfiguredSo(t *testing.T) {
	client := newLibraryClient(t, laraveltest.Env(map[string]string{"IGNORE_DOT_FILES": "false"}))

	scanFixtures(t, client, scanConfig(admin(client)))

	client.AssertDatabaseHas("albums", db.Values{"name": "Hidden Album"})
}

func TestAScanReportsWhatItFoundAndLeavesNoScannedFilesBehind(t *testing.T) {
	client := newLibraryClient(t)
	dispatched := eventtest.New(client, eventtest.Only(events.MediaScanCompleted{}))

	summary := scanFixtures(t, client, scanConfig(admin(client)))

	client.AssertDatabaseCount("songs", summary.SuccessCount)
	if summary.SkippedCount != 0 || summary.ErrorCount == 0 {
		t.Errorf("the scan summed up as %+v", summary)
	}

	client.AssertDatabaseCount("scanned_files", 0)
	dispatched.AssertDispatched(func(event events.MediaScanCompleted) bool { return event.ScanID == summary.ScanID })
}

func TestAParallelScanCreatesEachArtistAlbumAndGenreOnce(t *testing.T) {
	client := newLibraryClient(t)
	folder := t.TempDir()
	for track := range 8 {
		copyFile(t, mediaFile(t, "full.mp3"), filepath.Join(folder, string(rune('1'+track))+".mp3"))
	}

	scanFolder(t, client, folder, scanConfig(admin(client)), 8)

	client.AssertDatabaseCount("songs", 8)
	client.AssertDatabaseCount("albums", 1)
	client.AssertDatabaseCount("genres", 1)
	count, err := model.Query[models.Artist]().WhereNe("name", models.VariousArtistName).Count(client.Context())
	if err != nil || count != 1 {
		t.Errorf("the scan made %d artists", count)
	}
}

func TestParallelScansOfAFileMakeOneSong(t *testing.T) {
	client := newLibraryClient(t)
	config := scanConfig(admin(client))
	folder := t.TempDir()
	files := scanning.MediaFiles{ListedAt: time.Now()}
	for track := range 16 {
		path := filepath.Join(folder, strconv.Itoa(track)+".mp3")
		copyFile(t, mediaFile(t, "full.mp3"), path)
		files.Paths = append(files.Paths, slices.Repeat([]string{path}, 8)...)
	}

	summary, err := scanning.Scan(client.Context(), files, config, 8, func(scanning.ScanResult) {})

	if err != nil || summary.ErrorCount != 0 {
		t.Errorf("the scan summed up as %+v with the error %v", summary, err)
	}
	client.AssertDatabaseCount("songs", 16)
}

func TestAScanMakesOneSmallCoverPerAlbum(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("images"))
	pushed := queuetest.New(client)
	folder := t.TempDir()
	copyFile(t, mediaFile(t, "full.mp3"), filepath.Join(folder, "full.mp3"))

	scanFolder(t, client, folder, scanConfig(admin(client)), 1)

	pushed.AssertPushedTimes[jobs.GenerateAlbumSmallCover](1)
	client.AssertDatabaseMissing("albums", db.Values{"cover": nil}).AssertDatabaseMissing("albums", db.Values{"year": nil})
}

func TestGatheringFollowsLinksToCanonicalPathsWithoutLooping(t *testing.T) {
	client := tests.New(t)
	media := tempFolder(t)
	elsewhere := tempFolder(t)
	copyFile(t, mediaFile(t, "blank.mp3"), filepath.Join(media, "own.mp3"))
	copyFile(t, mediaFile(t, "blank.mp3"), filepath.Join(elsewhere, "Album", "linked.mp3"))
	for link, target := range map[string]string{"Jazz": elsewhere, "Loop": media} {
		if err := os.Symlink(target, filepath.Join(media, link)); err != nil {
			t.Fatal(err)
		}
	}

	files, err := scanning.GatherFiles(client.Context(), media)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{filepath.Join(elsewhere, "Album", "linked.mp3"), filepath.Join(media, "own.mp3")}
	slices.Sort(want)
	if !slices.Equal(files.Paths, want) {
		t.Errorf("gathered %v", files.Paths)
	}
}

func TestLabeledTracksAreNumberedInLabelOrder(t *testing.T) {
	client := tests.New(t)
	config := scanConfig(admin(client))

	for _, label := range []string{"B1", "A10", "A2"} {
		info := library.ScanInformation{
			Title:      label,
			ArtistName: "Koel",
			AlbumName:  "Vinyl",
			TrackLabel: &label,
			Disc:       1,
			Path:       filepath.Join(t.TempDir(), label+".mp3"),
		}
		if _, err := library.CreateOrUpdateSongFromScan(client.Context(), info, config); err != nil {
			t.Fatal(err)
		}
	}

	client.AssertDatabaseHas("songs", db.Values{"title": "A2", "track": 1})
	client.AssertDatabaseHas("songs", db.Values{"title": "A10", "track": 2})
	client.AssertDatabaseHas("songs", db.Values{"title": "B1", "track": 3})
}
