package scanning

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/fsnotify/fsnotify"
)

func touch(t *testing.T, path string) {
	t.Helper()

	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

func mkdir(t *testing.T, path string) {
	t.Helper()

	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func records(events []WatchEvent, mediaPath string) []WatchRecord {
	return WatchRecords(events, mediaPath, mediaPath, true)
}

func TestANewAudioFileIsScanned(t *testing.T) {
	media := t.TempDir()
	song := filepath.Join(media, "song.mp3")
	touch(t, song)

	found := records([]WatchEvent{{Path: song, Op: fsnotify.Create}, {Path: song, Op: fsnotify.Write}}, media)

	if len(found) != 1 || !found[0].IsNewOrModified() || found[0].IsDirectory() || found[0].Path != song {
		t.Errorf("the records are %+v", found)
	}
}

func TestAChangeUnderALinkedMediaFolderIsNamedByTheLink(t *testing.T) {
	root := t.TempDir()
	realMedia := filepath.Join(root, "real")
	linkedMedia := filepath.Join(root, "linked")
	mkdir(t, realMedia)
	if err := os.Symlink(realMedia, linkedMedia); err != nil {
		t.Fatal(err)
	}
	touch(t, filepath.Join(realMedia, "song.mp3"))

	found := WatchRecords(
		[]WatchEvent{{Path: filepath.Join(realMedia, "song.mp3"), Op: fsnotify.Create}},
		linkedMedia,
		realMedia,
		true,
	)

	if len(found) != 1 || found[0].Path != filepath.Join(linkedMedia, "song.mp3") {
		t.Errorf("the records are %+v", found)
	}
}

func TestALostTrackOfChangesRescansTheNamedFolder(t *testing.T) {
	media := t.TempDir()

	found := records([]WatchEvent{{Path: media, Rescan: true}}, media)

	if len(found) != 1 || !found[0].IsNewOrModified() || !found[0].IsDirectory() {
		t.Errorf("the records are %+v", found)
	}
}

func TestALostTrackOfChangesWithoutAPathRescansTheLibrary(t *testing.T) {
	media := t.TempDir()

	found := records([]WatchEvent{{Rescan: true}}, media)

	if len(found) != 1 || found[0].Path != media {
		t.Errorf("the records are %+v", found)
	}
}

func TestAFileThatIsNotAudioIsIgnored(t *testing.T) {
	media := t.TempDir()
	cover := filepath.Join(media, "cover.jpg")
	touch(t, cover)

	if found := records([]WatchEvent{{Path: cover, Op: fsnotify.Create}}, media); len(found) != 0 {
		t.Errorf("the records are %+v", found)
	}
}

func TestAVanishedAudioFileIsDeleted(t *testing.T) {
	media := t.TempDir()

	found := records([]WatchEvent{{Path: filepath.Join(media, "gone.flac"), Op: fsnotify.Remove}}, media)

	if len(found) != 1 || !found[0].IsDeleted() || found[0].IsDirectory() {
		t.Errorf("the records are %+v", found)
	}
}

func TestAVanishedFolderIsDeletedAsAFolder(t *testing.T) {
	media := t.TempDir()

	found := records([]WatchEvent{{Path: filepath.Join(media, "Album"), Op: fsnotify.Rename}}, media)

	if len(found) != 1 || !found[0].IsDeleted() || !found[0].IsDirectory() {
		t.Errorf("the records are %+v", found)
	}
}

func TestAFolderIsRescannedOnlyWhenItAppears(t *testing.T) {
	media := t.TempDir()
	album := filepath.Join(media, "Album")
	mkdir(t, album)

	written := records([]WatchEvent{{Path: album, Op: fsnotify.Write}}, media)
	touched := records([]WatchEvent{{Path: album, Op: fsnotify.Chmod}}, media)
	created := records([]WatchEvent{{Path: album, Op: fsnotify.Create}}, media)

	if len(written) != 0 || len(touched) != 0 {
		t.Errorf("a folder that didn't appear was rescanned: %+v, %+v", written, touched)
	}

	if len(created) != 1 || !created[0].IsNewOrModified() || !created[0].IsDirectory() {
		t.Errorf("the records are %+v", created)
	}
}

func TestUploadsAreLeftToTheUploadFlow(t *testing.T) {
	media := t.TempDir()
	uploads := filepath.Join(media, "__KOEL_UPLOADS_$1__")
	mkdir(t, uploads)
	upload := filepath.Join(uploads, "song.mp3")
	touch(t, upload)

	found := records([]WatchEvent{{Path: uploads, Op: fsnotify.Create}, {Path: upload, Op: fsnotify.Create}}, media)

	if len(found) != 0 {
		t.Errorf("the records are %+v", found)
	}
}

func TestDotFilesAreSkippedUnlessConfiguredOtherwise(t *testing.T) {
	media := t.TempDir()
	hidden := filepath.Join(media, "._song.mp3")
	touch(t, hidden)
	events := []WatchEvent{{Path: hidden, Op: fsnotify.Create}}

	if found := WatchRecords(events, media, media, true); len(found) != 0 {
		t.Errorf("a dot file was scanned: %+v", found)
	}

	if found := WatchRecords(events, media, media, false); len(found) != 1 {
		t.Errorf("a dot file wasn't scanned: %+v", found)
	}
}

func TestAWatchRecordReadsInotifywaitOutput(t *testing.T) {
	cases := []struct {
		input                             string
		deleted, newOrModified, directory bool
	}{
		{"CLOSE_WRITE,CLOSE /media/new.mp3", false, true, false},
		{"MOVED_TO /media/moved.mp3", false, true, false},
		{"MOVED_FROM /media/away.mp3", true, false, false},
		{"DELETE,ISDIR /media/Album", true, false, true},
		{"CREATE,ISDIR /media/New Album", false, true, true},
	}

	for _, test := range cases {
		record := ParseWatchRecord(test.input)

		if record.IsDeleted() != test.deleted || record.IsNewOrModified() != test.newOrModified ||
			record.IsDirectory() != test.directory {
			t.Errorf("%q reads as %+v", test.input, record)
		}
	}

	if path := ParseWatchRecord("CREATE,ISDIR /media/New Album").Path; path != "/media/New Album" {
		t.Errorf("the path is %q", path)
	}
}
