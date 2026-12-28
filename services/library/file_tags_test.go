package library

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/zeebo/xxh3"
	"go.senan.xyz/taglib"

	"app/models"
)

func fixture(name string) string {
	return filepath.Join("..", "..", "tests", "feature", "testdata", name)
}

func read(t *testing.T, path string) ScanInformation {
	t.Helper()

	info, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return info
}

func copyOf(t *testing.T, name, fileName string) string {
	t.Helper()

	contents, err := os.ReadFile(fixture(name))
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), fileName)
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		t.Fatal(err)
	}

	return path
}

func generated(t *testing.T, fileName string, metadata ...string) string {
	t.Helper()

	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg isn't installed")
	}

	path := filepath.Join(t.TempDir(), fileName)
	args := []string{"-loglevel", "error", "-f", "lavfi", "-i", "sine=duration=1"}
	for i := 0; i < len(metadata); i += 2 {
		args = append(args, "-metadata", metadata[i]+"="+metadata[i+1])
	}

	if output, err := exec.Command("ffmpeg", append(args, "-y", path)...).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg failed: %s", output)
	}

	return path
}

func TestAScanReadsTheFilesTagsAndProperties(t *testing.T) {
	path := fixture("songs/full.mp3")
	cover, _ := os.ReadFile(fixture("cover.png"))
	mtime, _ := LastModified(path)

	info := read(t, path)

	if info.ArtistName != "Koel" || info.AlbumName != "Koel Testing Vol. 1" || info.Title != "Amet" ||
		info.Track != 5 || info.Disc != 3 || info.Lyrics != "Foo\rbar" || info.AlbumArtistName != "" ||
		*info.Year != 2015 || info.MimeType != "audio/mpeg" || info.FileSize != 72_081 || info.Mtime != mtime ||
		info.Path != path || info.Length < 9.9 || info.Length > 10.1 {
		t.Errorf("full.mp3 reads as %+v", info)
	}

	if !bytes.Equal(info.Cover, cover) {
		t.Error("the embedded cover isn't cover.png")
	}

	if info.MBID != nil || info.AlbumMBID != nil || info.ArtistMBID != nil || info.AlbumArtistMBID != nil {
		t.Error("an untagged file has MusicBrainz IDs")
	}
}

func TestAScanReadsTheVorbisCommentsOfAFLACFile(t *testing.T) {
	cover, _ := os.ReadFile(fixture("cover.png"))

	info := read(t, fixture("songs/full-vorbis-comments.flac"))

	if info.ArtistName != "Koel" || info.AlbumName != "Koel Testing Vol. 1" || info.AlbumArtistName != "Koel" ||
		info.Title != "Amet" || info.Track != 5 || info.Disc != 3 || info.Lyrics != "Foo\r\nbar" ||
		*info.Year != 2015 || info.MimeType != "audio/flac" || info.FileSize != 532_201 {
		t.Errorf("the FLAC file reads as %+v", info)
	}

	if !bytes.Equal(info.Cover, cover) {
		t.Error("the embedded cover isn't cover.png")
	}

	if *info.MBID != "11111111-1111-1111-1111-111111111111" ||
		*info.AlbumMBID != "22222222-2222-2222-2222-222222222222" ||
		*info.ArtistMBID != "33333333-3333-3333-3333-333333333333" ||
		*info.AlbumArtistMBID != "44444444-4444-4444-4444-444444444444" {
		t.Error("the MusicBrainz IDs weren't read")
	}
}

func TestASongWithoutATitleTakesItsFileName(t *testing.T) {
	if title := read(t, fixture("songs/blank.mp3")).Title; title != "blank" {
		t.Errorf("the title is %q", title)
	}
}

func TestAFileWithoutAudioIsAnError(t *testing.T) {
	if _, err := ReadFile(fixture("songs/fake.mp3")); err == nil {
		t.Error("a file without audio was read")
	}
}

func TestAnLRCFileIsIgnoredWhenTheFileHasLyrics(t *testing.T) {
	path := copyOf(t, "songs/full.mp3", "song.mp3")
	copyFileTo(t, fixture("simple.lrc"), filepath.Join(filepath.Dir(path), "song.lrc"))

	if lyrics := read(t, path).Lyrics; lyrics != "Foo\rbar" {
		t.Errorf("the lyrics are %q", lyrics)
	}
}

func TestAnLRCFileIsReadWhenTheFileHasNoLyrics(t *testing.T) {
	path := copyOf(t, "songs/blank.mp3", "song.mp3")
	copyFileTo(t, fixture("simple.lrc"), filepath.Join(filepath.Dir(path), "song.LRC"))

	if lyrics := read(t, path).Lyrics; lyrics != "Line 1\nLine 2\nLine 3" {
		t.Errorf("the lyrics are %q", lyrics)
	}
}

func copyFileTo(t *testing.T, source, destination string) {
	t.Helper()

	contents, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(destination, contents, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMillisecondSyncedLyricsBecomeLRCAndWinOverUnsynchronizedLyrics(t *testing.T) {
	lyrics := read(t, fixture("tagged/synced-lyrics.mp3")).Lyrics

	if lyrics != "[00:12.34]First line\n[01:05.06]Second line" {
		t.Errorf("the lyrics are %q", lyrics)
	}
}

func TestSyncedLyricsTimedByMPEGFramesAreLeftOut(t *testing.T) {
	if lyrics := read(t, fixture("tagged/frame-timed-lyrics.mp3")).Lyrics; lyrics != "Plain lyrics" {
		t.Errorf("the lyrics are %q", lyrics)
	}
}

func TestTheRecordingIdentifierIsReadFromTheMusicBrainzUFIDFrame(t *testing.T) {
	if mbid := read(t, fixture("tagged/musicbrainz-ufid.mp3")).MBID; *mbid != "99999999-9999-9999-9999-999999999999" {
		t.Errorf("the MBID is %q", *mbid)
	}
}

func TestHTMLEntitiesInTagsAreDecoded(t *testing.T) {
	path := copyOf(t, "songs/blank.mp3", "song.mp3")
	err := taglib.WriteID3v2Frames(path, map[string][]string{
		"TIT2": {"&#27700;&#35895;&#24195;&#23455;"},
		"TALB": {"&#23567;&#23721;&#20117;&#12371; Random"},
		"TPE1": {"&#20304;&#20489;&#32190;&#38899; Unknown"},
	}, 0)
	if err != nil {
		t.Fatal(err)
	}

	info := read(t, path)

	if info.ArtistName != "佐倉綾音 Unknown" || info.AlbumName != "小岩井こ Random" || info.Title != "水谷広実" {
		t.Errorf("the tags read as %q, %q, %q", info.ArtistName, info.AlbumName, info.Title)
	}
}

func TestACompilationWithoutAnAlbumArtistBelongsToVariousArtists(t *testing.T) {
	for _, fileName := range []string{"song.mp3", "song.flac"} {
		path := generated(t, fileName, "title", "Track", "artist", "Track Artist", "compilation", "1")

		if name := read(t, path).AlbumArtistName; name != models.VariousArtistName {
			t.Errorf("the album artist of %s is %q", fileName, name)
		}
	}
}

func TestACompilationFlagSetToFalseIsNotACompilation(t *testing.T) {
	path := generated(t, "song.flac", "title", "Track", "compilation", "false")

	if name := read(t, path).AlbumArtistName; name != "" {
		t.Errorf("the album artist is %q", name)
	}
}

func TestTheTitleSortTagIsRead(t *testing.T) {
	for fileName, key := range map[string]string{"song.mp3": "title-sort", "song.flac": "TITLESORT"} {
		path := generated(t, fileName, "title", "The Song", key, "Song (Sorted)")

		if sortTitle := read(t, path).TitleSort; sortTitle == nil || *sortTitle != "Song (Sorted)" {
			t.Errorf("the sort title of %s is %v", fileName, sortTitle)
		}
	}
}

func TestTheTitleSortStaysEmptyWithABlankTag(t *testing.T) {
	path := generated(t, "song.flac", "title", "The Song", "TITLESORT", "   ")

	if sortTitle := read(t, path).TitleSort; sortTitle != nil {
		t.Errorf("the sort title is %q", *sortTitle)
	}
}

func TestTheDiscNumberIsReadFromANumberWithATotal(t *testing.T) {
	if disc := read(t, generated(t, "song.flac", "title", "Track", "disc", "2/2")).Disc; disc != 2 {
		t.Errorf("the disc is %d", disc)
	}
}

func TestTheTrackNumberAndVinylLabelAreRead(t *testing.T) {
	cases := []struct {
		tag   string
		track int64
		label string
	}{
		{"5", 5, ""},
		{"5/12", 5, ""},
		{"B2", 2, "B2"},
		{"A1/12", 1, "A1"},
		{"AA1", 1, "AA1"},
		{"C", 0, "C"},
		{"Bonus Track", 0, ""},
	}

	for _, test := range cases {
		info := read(t, generated(t, "song.flac", "title", "Track", "TRACKNUMBER", test.tag))

		label := ""
		if info.TrackLabel != nil {
			label = *info.TrackLabel
		}

		if info.Track != test.track || label != test.label {
			t.Errorf("the track tag %q reads as track %d labeled %q", test.tag, info.Track, label)
		}
	}
}

func TestAnAlbumArtistTaggedWithASpaceIsRead(t *testing.T) {
	path := generated(t, "song.flac", "title", "Track", "ALBUM ARTIST", "Various Artists")

	if name := read(t, path).AlbumArtistName; name != "Various Artists" {
		t.Errorf("the album artist is %q", name)
	}
}

func TestAnUploadedFileIsHashedWithXXH128(t *testing.T) {
	path := generated(t, "song.flac", "title", "Track")
	contents, _ := os.ReadFile(path)
	sum := xxh3.Hash128(contents).Bytes()

	info, err := ReadUploadedFile(path, "song.flac")
	if err != nil {
		t.Fatal(err)
	}

	if *info.Hash != fmt.Sprintf("%x", sum[:]) {
		t.Errorf("the hash is %s", *info.Hash)
	}
}

func TestMusicBrainzIdentifiersAreReadFromID3v2TextFrames(t *testing.T) {
	info := read(t, generated(t, "song.mp3",
		"title", "Track",
		"MusicBrainz Album Id", "66666666-6666-6666-6666-666666666666",
		"MusicBrainz Artist Id", "77777777-7777-7777-7777-777777777777",
		"MusicBrainz Album Artist Id", "88888888-8888-8888-8888-888888888888",
		"MusicBrainz Release Track Id", "55555555-5555-5555-5555-555555555555",
	))

	if *info.AlbumMBID != "66666666-6666-6666-6666-666666666666" ||
		*info.ArtistMBID != "77777777-7777-7777-7777-777777777777" ||
		*info.AlbumArtistMBID != "88888888-8888-8888-8888-888888888888" {
		t.Error("the MusicBrainz IDs weren't read")
	}

	if info.MBID != nil {
		t.Errorf("the release track ID was read as the recording ID %q", *info.MBID)
	}
}
