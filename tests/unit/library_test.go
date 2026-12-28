package unit_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"

	"app/database/factories"
	"app/events"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/repositories"
	"app/services/images"
	"app/services/library"
	"app/tests"
)

func pngOf(t *testing.T, width, height int) []byte {
	t.Helper()

	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	for x := range width {
		for y := range height {
			picture.Set(x, y, color.RGBA{R: uint8(x * 40), G: uint8(y * 40), B: 200, A: 255})
		}
	}

	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		t.Fatal(err)
	}

	return encoded.Bytes()
}

func imagesClient(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.FakeDisk("images"))
}

func putImages(t *testing.T, client *laraveltest.Client, fileNames ...string) {
	t.Helper()

	for _, fileName := range fileNames {
		if err := storage.Use("images").Put(client.Context(), fileName, []byte("image")); err != nil {
			t.Fatal(err)
		}
	}
}

func albumWithCovers(client *laraveltest.Client, cover string, smallCover *string) models.Album {
	return client.Create(factories.Album, func(album *models.Album) {
		album.Cover = &cover
		album.SmallCover = smallCover
	})
}

func freshAlbum(t *testing.T, client *laraveltest.Client, album models.Album) models.Album {
	t.Helper()

	fresh, err := model.Fresh(client.Context(), &album)
	if err != nil {
		t.Fatal(err)
	}

	return fresh
}

func TestARasterImageIsStoredAsWebP(t *testing.T) {
	client := imagesClient(t)

	fileName, err := images.StoreBytes(client.Context(), pngOf(t, 4, 4), images.DefaultWritingConfig, "")
	if err != nil {
		t.Fatal(err)
	}

	stored, err := storage.Use("images").Get(client.Context(), fileName)
	if err != nil {
		t.Fatal(err)
	}

	_, format, err := image.DecodeConfig(bytes.NewReader(stored))
	if err != nil || format != "webp" || filepath.Ext(fileName) != ".webp" {
		t.Errorf("%s was stored as %q", fileName, format)
	}
}

func TestAnImageIsScaledDownButNeverUp(t *testing.T) {
	client := imagesClient(t)
	config := images.DefaultWritingConfig
	config.MaxWidth = 8

	for width, want := range map[int]int{4: 4, 16: 8} {
		fileName, err := images.StoreBytes(client.Context(), pngOf(t, width, width), config, "")
		if err != nil {
			t.Fatal(err)
		}

		stored, _ := storage.Use("images").Get(client.Context(), fileName)
		decoded, _, err := image.DecodeConfig(bytes.NewReader(stored))
		if err != nil || decoded.Width != want {
			t.Errorf("a %d pixel wide image was stored %d wide", width, decoded.Width)
		}
	}
}

func TestAMissingOrEmptyCoverDeletesNothing(t *testing.T) {
	client := imagesClient(t)
	putImages(t, client, "cover.webp")

	for _, fileName := range []*string{nil, new("")} {
		if err := images.DeleteReplaced(client.Context(), fileName, true); err != nil {
			t.Fatal(err)
		}
	}

	client.Disk("images").AssertExists("cover.webp")
}

func TestEmptyImageNamesAreSkippedWhenDeleting(t *testing.T) {
	client := imagesClient(t)
	putImages(t, client, "cover.webp", "other.webp")

	if err := images.Delete(client.Context(), "", "cover.webp", ""); err != nil {
		t.Fatal(err)
	}

	client.Disk("images").AssertMissing("cover.webp").AssertExists("other.webp")
}

func TestAnImageThatIsTooWideOrTooTallIsRefused(t *testing.T) {
	client := imagesClient(t)

	for _, size := range []image.Point{{X: 10_001, Y: 1}, {X: 1, Y: 10_001}} {
		header := pngOf(t, 1, 1)
		binary.BigEndian.PutUint32(header[16:], uint32(size.X))
		binary.BigEndian.PutUint32(header[20:], uint32(size.Y))
		binary.BigEndian.PutUint32(header[29:], crc32.ChecksumIEEE(header[12:29]))

		if _, err := images.StoreBytes(client.Context(), header, images.DefaultWritingConfig, ""); !errors.Is(err, images.ErrImageTooLarge) {
			t.Errorf("an image of %v pixels got the error %v", size, err)
		}
	}
}

func TestAProgressiveJPEGMayHaveFewerPixelsThanABaselineOne(t *testing.T) {
	client := imagesClient(t)
	const baseline, progressive = 0xC0, 0xC2
	headerOf := func(frame byte) []byte {
		return []byte{
			0xFF, 0xD8,
			0xFF, frame, 0, 17, 8, 0x1B, 0x58, 0x1B, 0x58, 3, 1, 0x11, 0, 2, 0x11, 0, 3, 0x11, 0,
			0xFF, 0xDA, 0, 2,
		}
	}

	for frame, isRefused := range map[byte]bool{baseline: false, progressive: true} {
		_, err := images.StoreBytes(client.Context(), headerOf(frame), images.DefaultWritingConfig, "")
		if errors.Is(err, images.ErrImageTooLarge) != isRefused {
			t.Errorf("7000 pixels squared with the frame marker %X got the error %v", frame, err)
		}
	}
}

func TestAMissingImageReadsAsNothing(t *testing.T) {
	client := imagesClient(t)

	if contents, err := images.Get(client.Context(), "missing.webp"); contents != nil || err != nil {
		t.Errorf("got %d bytes and the error %v", len(contents), err)
	}
}

func TestAThumbnailKeepsTheImagesExtension(t *testing.T) {
	client := imagesClient(t)
	putImages(t, client, "cover.with.dots.png", "cover.with.dots_thumb.png")

	if err := images.DeleteReplaced(client.Context(), new("cover.with.dots.png"), true); err != nil {
		t.Fatal(err)
	}

	client.Disk("images").AssertMissing("cover.with.dots.png").AssertMissing("cover.with.dots_thumb.png")
}

func TestCreatingAnAlbumWithACoverQueuesItsThumbnailAndSmallCover(t *testing.T) {
	client := imagesClient(t)
	pushed := queuetest.New(client)

	albumWithCovers(client, "cover.webp", nil)
	albumWithCovers(client, "other.webp", new("small.webp"))

	pushed.AssertPushedTimes[jobs.GenerateAlbumThumbnail](2)
	pushed.AssertPushedTimes[jobs.GenerateAlbumSmallCover](1)
}

func TestChangingAnAlbumsCoverQueuesItsThumbnail(t *testing.T) {
	client := imagesClient(t)
	album := client.Create(factories.Album)
	pushed := queuetest.New(client)

	if err := model.Update(client.Context(), &album, map[string]any{"cover": "new-cover.webp"}); err != nil {
		t.Fatal(err)
	}

	pushed.AssertPushedTimes[jobs.GenerateAlbumThumbnail](1)
}

func TestAnAlbumWithoutACoverQueuesNothing(t *testing.T) {
	client := imagesClient(t)
	pushed := queuetest.New(client)

	album := albumWithCovers(client, "", nil)
	if err := model.Update(client.Context(), &album, map[string]any{"name": "Renamed"}); err != nil {
		t.Fatal(err)
	}

	pushed.AssertNothingPushed()
}

func TestReplacingAnAlbumsCoverRemovesTheOldCoverThumbnailAndSmallCover(t *testing.T) {
	client := imagesClient(t)
	queuetest.New(client)
	putImages(t, client, "old.webp", "old_thumb.webp", "small.webp")
	album := albumWithCovers(client, "old.webp", new("small.webp"))

	if err := model.Update(client.Context(), &album, map[string]any{"cover": "new.webp"}); err != nil {
		t.Fatal(err)
	}

	if freshAlbum(t, client, album).SmallCover != nil {
		t.Error("the album kept its small cover")
	}

	client.Disk("images").AssertMissing("old.webp").AssertMissing("old_thumb.webp").AssertMissing("small.webp")
}

func TestDeletingAnAlbumDeletesItsImages(t *testing.T) {
	client := imagesClient(t)
	queuetest.New(client)
	putImages(t, client, "cover.webp", "cover_thumb.webp", "small.webp")
	album := albumWithCovers(client, "cover.webp", new("small.webp"))

	if err := model.Delete(client.Context(), &album); err != nil {
		t.Fatal(err)
	}

	client.Disk("images").AssertMissing("cover.webp").AssertMissing("cover_thumb.webp").AssertMissing("small.webp")
}

func TestAReplacedOrDeletedArtistImageIsDeleted(t *testing.T) {
	client := imagesClient(t)
	putImages(t, client, "old.webp", "new.webp")
	artist := client.Create(factories.Artist, func(artist *models.Artist) { artist.Image = new("old.webp") })

	if err := model.Update(client.Context(), &artist, map[string]any{"image": "new.webp"}); err != nil {
		t.Fatal(err)
	}

	client.Disk("images").AssertMissing("old.webp").AssertExists("new.webp")

	if err := model.Delete(client.Context(), &artist); err != nil {
		t.Fatal(err)
	}

	client.Disk("images").AssertMissing("new.webp")
}

func coverFolder(t *testing.T, fileName string, contents []byte) string {
	t.Helper()

	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, fileName), contents, 0o644); err != nil {
		t.Fatal(err)
	}

	return folder
}

func assertHasStoredCover(t *testing.T, client *laraveltest.Client, album models.Album) {
	t.Helper()

	cover := freshAlbum(t, client, album).Cover
	if exists, err := images.Exists(client.Context(), cover); !exists || err != nil {
		t.Errorf("the album's cover %v isn't stored", cover)
	}
}

func TestEveryAlbumInAFolderGetsTheFolderCover(t *testing.T) {
	client := imagesClient(t)
	queuetest.New(client)
	folder := coverFolder(t, "cover.png", pngOf(t, 4, 4))
	first, second := client.Create(factories.Album), client.Create(factories.Album)

	for _, album := range []*models.Album{&first, &second} {
		if err := library.TrySetAlbumCoverFromDirectory(client.Context(), album, folder); err != nil {
			t.Fatal(err)
		}
	}

	assertHasStoredCover(t, client, first)
	assertHasStoredCover(t, client, second)
}

func TestTheFolderCoverIsFoundAgainAfterItIsRenamed(t *testing.T) {
	client := imagesClient(t)
	queuetest.New(client)
	folder := coverFolder(t, "cover.png", pngOf(t, 4, 4))
	first, second := client.Create(factories.Album), client.Create(factories.Album)

	if err := library.TrySetAlbumCoverFromDirectory(client.Context(), &first, folder); err != nil {
		t.Fatal(err)
	}

	if err := os.Rename(filepath.Join(folder, "cover.png"), filepath.Join(folder, "Folder.PNG")); err != nil {
		t.Fatal(err)
	}

	if err := library.TrySetAlbumCoverFromDirectory(client.Context(), &second, folder); err != nil {
		t.Fatal(err)
	}

	assertHasStoredCover(t, client, second)
}

func TestAFolderImageThatIsNotAnImageIsNoCover(t *testing.T) {
	client := imagesClient(t)
	folder := coverFolder(t, "cover.jpg", []byte("not an image"))
	album := client.Create(factories.Album)

	if err := library.TrySetAlbumCoverFromDirectory(client.Context(), &album, folder); err != nil {
		t.Fatal(err)
	}

	if cover := freshAlbum(t, client, album).Cover; cover != nil && *cover != "" {
		t.Errorf("the album got the cover %q", *cover)
	}
}

func TestTheEmbeddedCoverWinsOverTheFolderCover(t *testing.T) {
	client := imagesClient(t)
	queuetest.New(client)
	folder := coverFolder(t, "cover.png", pngOf(t, 16, 16))
	album := client.Create(factories.Album)

	err := library.TrySetAlbumCoverFromSongFile(client.Context(), &album, pngOf(t, 4, 4), filepath.Join(folder, "song.mp3"))
	if err != nil {
		t.Fatal(err)
	}

	stored, _ := images.Get(client.Context(), *freshAlbum(t, client, album).Cover)
	decoded, _, err := image.DecodeConfig(bytes.NewReader(stored))
	if err != nil || decoded.Width != 4 {
		t.Errorf("the album's cover is %d pixels wide, not the embedded 4", decoded.Width)
	}
}

func TestACoverGetsAThumbnailAndASmallCopy(t *testing.T) {
	client := imagesClient(t)
	album := client.Create(factories.Album)

	fileName, err := library.StoreAlbumCover(client.Context(), &album, pngOf(t, 200, 200))
	if err != nil {
		t.Fatal(err)
	}

	smallCover := freshAlbum(t, client, album).SmallCover
	if smallCover == nil {
		t.Fatal("the album has no small cover")
	}

	client.Disk("images").AssertExists(images.ThumbnailFileName(fileName)).AssertExists(*smallCover)
}

func TestASmallCoverTheAlbumGotMeanwhileIsKept(t *testing.T) {
	client := imagesClient(t)
	album := client.Create(factories.Album)
	if _, err := library.StoreAlbumCover(client.Context(), &album, pngOf(t, 4, 4)); err != nil {
		t.Fatal(err)
	}
	smallCover := freshAlbum(t, client, album).SmallCover

	if err := library.GenerateAlbumSmallCover(client.Context(), &album); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("albums", db.Values{"id": album.ID, "small_cover": *smallCover})
	if files := maps.Collect(storage.Use("images").AllFiles(client.Context(), "")); len(files) != 3 {
		t.Errorf("the images are %v", files)
	}
}

func TestASongGetsTheFolderStructureAboveIt(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	if _, err := library.UpdateMediaPath(ctx, "/media"); err != nil {
		t.Fatal(err)
	}

	song := client.Create(factories.Song, func(song *models.Song) { song.Path = "/media/foo/bar/baz.mp3" })
	sibling := client.Create(factories.Song, func(song *models.Song) { song.Path = "/media/foo/bar/qux.mp3" })
	inRoot := client.Create(factories.Song, func(song *models.Song) { song.Path = "/media/baz.mp3" })
	outside := client.Create(factories.Song, func(song *models.Song) { song.Path = "/etc/album/track.mp3" })

	for _, each := range []*models.Song{&song, &sibling, &inRoot, &outside} {
		if err := library.MaybeCreateFolderStructureForSong(ctx, each); err != nil {
			t.Fatal(err)
		}
	}

	foo, _ := model.Query[models.Folder]().WhereEq("path", "foo").First(ctx)
	bar, _ := model.Query[models.Folder]().WhereEq("path", "foo/bar").First(ctx)
	if *bar.ParentID != foo.ID || *song.FolderID != bar.ID || *sibling.FolderID != bar.ID {
		t.Error("the songs aren't in foo/bar")
	}

	if inRoot.FolderID != nil || outside.FolderID != nil {
		t.Error("a song in the root or outside the media path got a folder")
	}

	client.AssertDatabaseCount("folders", 2)
}

func TestWhatGainedASongSinceItWasFoundEmptyIsNotPruned(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	empty := client.Create(factories.Album)
	song := client.Create(factories.Song)
	genre := client.Create(factories.Genre)
	if err := model.AttachTo(ctx, &song, "genres", genre.ID); err != nil {
		t.Fatal(err)
	}

	albums, err := repositories.LockEmptyAlbums(ctx, []string{empty.ID, *song.AlbumID})
	if err != nil || len(albums) != 1 || albums[0].ID != empty.ID {
		t.Errorf("the empty albums are %v, %v", albums, err)
	}

	artists, err := repositories.LockEmptyArtists(ctx, []string{empty.ArtistID, *song.ArtistID})
	if err != nil || len(artists) != 0 {
		t.Errorf("the empty artists are %v, %v", artists, err)
	}

	genres, err := repositories.LockEmptyGenres(ctx, []int64{genre.ID})
	if err != nil || len(genres) != 0 {
		t.Errorf("the empty genres are %v, %v", genres, err)
	}

	emptyFolder := client.Create(factories.Folder)
	parent := client.Create(factories.Folder)
	folderWithSong := folderUnder(client, &parent.ID)
	songInFolder(client, folderWithSong)

	folders, err := repositories.LockEmptyFolders(ctx, []string{emptyFolder.ID, parent.ID, folderWithSong.ID})
	if err != nil || len(folders) != 1 || folders[0].ID != emptyFolder.ID {
		t.Errorf("the empty folders are %v, %v", folders, err)
	}
}

func folderUnder(client *laraveltest.Client, parentID *string) models.Folder {
	return client.Create(factories.Folder, func(folder *models.Folder) { folder.ParentID = parentID })
}

func songInFolder(client *laraveltest.Client, folder models.Folder) {
	client.Create(factories.Song, func(song *models.Song) { song.FolderID = &folder.ID })
}

func TestAnEmptyFolderAndTheParentsLeftEmptyAreDeleted(t *testing.T) {
	client := tests.New(t)
	music := client.Create(factories.Folder)
	rock := folderUnder(client, &music.ID)
	folderUnder(client, &rock.ID)

	if err := library.DeleteEmptyFolders(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("folders", 0)
}

func TestAFolderWithSongsIsKept(t *testing.T) {
	client := tests.New(t)
	folder := client.Create(factories.Folder)
	songInFolder(client, folder)

	if err := library.DeleteEmptyFolders(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("folders", db.Values{"id": folder.ID})
}

func TestAFolderWhoseSubfolderHasSongsIsKept(t *testing.T) {
	client := tests.New(t)
	music := client.Create(factories.Folder)
	songInFolder(client, folderUnder(client, &music.ID))

	if err := library.DeleteEmptyFolders(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("folders", 2)
}

func TestPruningTheLibraryDeletesEmptyFolders(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Folder)

	if err := (jobs.PruneLibrary{}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("folders", 0)
}

func TestAScanDeletesTheFoldersItLeftEmpty(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Folder)

	if err := listeners.DeleteNonExistingRecordsPostScan(client.Context(), events.MediaScanCompleted{SuccessCount: 1}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("folders", 0)
}
