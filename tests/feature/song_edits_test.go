package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/events"
	"app/jobs"
	"app/models"
	"app/tests"
	"app/values"
)

func namedArtist(client *laraveltest.Client, name string, states ...func(*models.Artist)) models.Artist {
	return client.Create(factories.Artist, append(states, func(artist *models.Artist) { artist.StoredName = name })...)
}

func albumBy(client *laraveltest.Client, artist models.Artist, name string) models.Album {
	return client.Create(factories.Album.For("artist", artist), func(album *models.Album) {
		album.StoredName, album.UserID = name, artist.UserID
	})
}

func songOn(client *laraveltest.Client, album models.Album, artist models.Artist, states ...func(*models.Song)) models.Song {
	return client.Create(factories.Song.For("album", album).For("artist", artist), states...)
}

func reloadedSong(t *testing.T, client *laraveltest.Client, id string) models.Song {
	t.Helper()

	song, err := model.Query[models.Song]().With("artist", "album.artist", "genres").Find(client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return song
}

func editSongs(client *laraveltest.Client, data map[string]any, songs ...models.Song) {
	client.PutJSON("/api/songs", map[string]any{"songs": keysOf(songs), "data": data}).AssertOK()
}

func adminClient(t *testing.T, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	client := tests.New(t, append(with, laraveltest.FakeDisk("images"))...)
	admin := adminOf(client)

	return client.ActingAs(&admin)
}

func TestEditingASongMovesItToANewArtistAndAlbumAndRemovesTheEmptiedOnes(t *testing.T) {
	client := adminClient(t)
	artist := namedArtist(client, "Old Artist")
	album := albumBy(client, artist, "Old Album")
	song := songOn(client, album, artist, func(song *models.Song) { song.Track, song.Disc = new(int64(12)), 2 })

	client.PutJSON("/api/songs", map[string]any{
		"songs": []string{song.ID},
		"data":  map[string]any{"title": "New Title", "artist_name": "New Artist", "album_name": "New Album", "year": "1999", "track": nil},
	}).
		AssertOK().
		AssertJSON(map[string]any{
			"songs": []any{map[string]any{
				"title": "New Title", "title_sort": "New Title", "artist_name": "New Artist", "album_name": "New Album",
				"album_artist_name": "New Artist", "year": 1999, "track": 0, "disc": 1,
			}},
			"albums":  []any{map[string]any{"name": "New Album"}},
			"artists": []any{map[string]any{"name": "New Artist"}},
			"removed": map[string]any{"album_ids": []string{album.ID}, "artist_ids": []string{artist.ID}, "genre_ids": []string{}},
		}).
		AssertJSONCount("artists", 1)

	client.AssertModelMissing(&album).AssertModelMissing(&artist)
}

func TestEditingSeveralSongsKeepsWhatIsLeftBlank(t *testing.T) {
	client := adminClient(t)
	compilation := albumBy(client, namedArtist(client, models.VariousArtistName), "Compilation")
	performer := namedArtist(client, "Performer")
	first := songOn(client, compilation, performer, titled("First"), func(song *models.Song) { song.Track, song.StoredLyrics = new(int64(1)), "La la" })
	second := songOn(client, compilation, performer, titled("Second"), func(song *models.Song) { song.Track = new(int64(2)) })

	editSongs(client, map[string]any{"title": nil, "album_name": "Greatest Hits", "lyrics": nil}, first, second)

	for i, original := range []models.Song{first, second} {
		song := reloadedSong(t, client, original.ID)
		if song.Title() != original.Title() || song.Lyrics() != original.Lyrics() || *song.Track != int64(i+1) {
			t.Errorf("the song lost its title, lyrics or track: %+v", song)
		}

		if song.Album.Name() != "Greatest Hits" || song.Album.Artist.Name() != models.VariousArtistName || song.ArtistID == nil || *song.ArtistID != performer.ID {
			t.Errorf("the song is on %q by %q", song.Album.Name(), song.Album.Artist.Name())
		}
	}
}

func TestEditingSeveralSongsKeepsEachYearAndDiscLeftBlank(t *testing.T) {
	client := adminClient(t)
	first := client.Create(factories.Song, func(song *models.Song) { song.Year, song.Disc = new(int64(1999)), 2 })
	second := client.Create(factories.Song, func(song *models.Song) { song.Year, song.Disc = nil, 3 })

	for _, data := range []map[string]any{{"title": nil}, {"year": "", "disc": ""}, {"year": 0, "disc": 0}} {
		editSongs(client, data, first, second)

		if song := reloadedSong(t, client, first.ID); song.Year == nil || *song.Year != 1999 || song.Disc != 2 {
			t.Errorf("%v changed the first song's year to %v and its disc to %d", data, song.Year, song.Disc)
		}

		if song := reloadedSong(t, client, second.ID); song.Year != nil || song.Disc != 3 {
			t.Errorf("%v changed the second song's year to %v and its disc to %d", data, song.Year, song.Disc)
		}
	}
}

func TestEditingOneSongClearsAYearLeftBlank(t *testing.T) {
	client := adminClient(t)

	for _, data := range []map[string]any{{"title": nil}, {"year": ""}, {"year": 0}} {
		song := client.Create(factories.Song, func(song *models.Song) { song.Year = new(int64(1999)) })
		editSongs(client, data, song)

		if year := reloadedSong(t, client, song.ID).Year; year != nil {
			t.Errorf("%v left the year %d", data, *year)
		}
	}
}

func TestANewArtistGetsAlbumsOfTheSameNames(t *testing.T) {
	client := adminClient(t)
	artist := namedArtist(client, "Old Artist")
	first := songOn(client, albumBy(client, artist, "One"), artist)
	second := songOn(client, albumBy(client, artist, "Two"), artist)

	editSongs(client, map[string]any{"artist_name": "John Cena", "album_name": ""}, first, second)

	for id, albumName := range map[string]string{first.ID: "One", second.ID: "Two"} {
		if song := reloadedSong(t, client, id); song.Album.Name() != albumName || song.Album.Artist.Name() != "John Cena" {
			t.Errorf("the song is on %q by %q, want %q by John Cena", song.Album.Name(), song.Album.Artist.Name(), albumName)
		}
	}
}

func TestTheAlbumArtistDecidesWhereASongIsFiled(t *testing.T) {
	client := adminClient(t)
	compilation := albumBy(client, namedArtist(client, models.VariousArtistName), "Compilation")
	performer := namedArtist(client, "Performer")
	client.Create(factories.Song.For("album", compilation))

	for _, scenario := range []struct {
		name string
		data map[string]any
		want string
	}{
		{"left out", map[string]any{"track": 5}, models.VariousArtistName},
		{"blank", map[string]any{"album_artist_name": ""}, "Performer"},
		{"null", map[string]any{"album_artist_name": nil}, "Performer"},
		{"named", map[string]any{"album_artist_name": "John Lennon"}, "John Lennon"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			song := songOn(client, compilation, performer)
			editSongs(client, scenario.data, song)

			if got := reloadedSong(t, client, song.ID).Album.Artist.Name(); got != scenario.want {
				t.Errorf("the album artist is %q, want %q", got, scenario.want)
			}
		})
	}
}

func TestChangingASongsGenresRemovesTheGenreNoSongHasAnymore(t *testing.T) {
	client := adminClient(t)
	changes := eventtest.New(client, eventtest.Only(events.LibraryChanged{}))
	rock := client.Create(factories.Genre, func(genre *models.Genre) { genre.Name = "Rock" })
	song := songIn(client, rock)

	client.PutJSON("/api/songs", map[string]any{"songs": []string{song.ID}, "data": map[string]any{"genre": "Jazz, Blues"}}).
		AssertJSONPath("songs.0.genre", "Blues, Jazz").
		AssertJSONPath("removed.genre_ids", []string{rock.PublicID})
	changes.AssertDispatched[events.LibraryChanged]()
}

func TestAnAlbumAnEditCreatesTakesTheCoverOfThePreviousOne(t *testing.T) {
	client := adminClient(t)
	artist := namedArtist(client, "Artist")
	album := albumBy(client, artist, "Old Album")
	song := songOn(client, album, artist)
	client.PutJSON("/api/albums/"+album.ID, map[string]any{"name": "Old Album", "cover": pngDataURI()}).AssertOK()
	songOn(client, album, artist)

	client.PutJSON("/api/songs", map[string]any{"songs": []string{song.ID}, "data": map[string]any{"album_name": "New Album"}}).
		AssertOK().
		AssertJSONPathWhere("albums.0.cover", func(cover *string) bool { return cover != nil })
}

func TestOnlyThoseWhoManageSongsEditAndDeleteThem(t *testing.T) {
	client := tests.New(t)
	song := client.Create(factories.Song)
	client = tests.LogIn(client)

	client.PutJSON("/api/songs", map[string]any{"songs": []string{song.ID}, "data": map[string]any{"title": "Nope"}}).AssertForbidden()
	client.DeleteJSON("/api/songs", map[string]any{"songs": []string{song.ID}}).AssertForbidden()
	client.AssertModelExists(&song)
}

func TestEpisodesAreNotEditedNorDeleted(t *testing.T) {
	client := adminClient(t)
	podcast := client.Create(factories.Podcast)
	episode := client.Create(factories.Song, func(song *models.Song) { song.PodcastID = &podcast.ID })

	client.PutJSON("/api/songs", map[string]any{"songs": []string{episode.ID}, "data": map[string]any{"title": "Nope"}}).AssertInvalid("songs")
	client.DeleteJSON("/api/songs", map[string]any{"songs": []string{episode.ID}}).AssertInvalid("songs")
}

func TestDeletingSongsRemovesWhatTheyLeaveEmptyAndTheirFiles(t *testing.T) {
	client := adminClient(t)
	queue := queuetest.New(client)
	artist := namedArtist(client, "Artist")
	album := albumBy(client, artist, "Album")
	song := songOn(client, album, artist)
	transcode := client.Create(factories.Transcode.For("song", song))

	client.DeleteJSON("/api/songs", map[string]any{"songs": []string{song.ID}}).AssertNoContent()

	client.AssertModelMissing(&song).AssertModelMissing(&album).AssertModelMissing(&artist).AssertModelMissing(&transcode)
	queue.AssertPushed(func(job queuetest.Job[jobs.DeleteSongFiles]) bool {
		return len(job.Job.Files) == 1 && job.Job.Files[0].Location == song.Path &&
			len(job.Job.TranscodeFiles) == 1 && job.Job.TranscodeFiles[0].Location == transcode.Location
	})
}

func TestADeletedSongsFileIsBackedUpUnlessTurnedOffAndItsTranscodeNever(t *testing.T) {
	for backups, wantBackup := range map[string]bool{"true": true, "false": false} {
		t.Run("backups "+backups, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{"BACKUP_ON_DELETE": backups}))
			folder := tempFolder(t)
			song, transcode := filepath.Join(folder, "song.mp3"), filepath.Join(folder, "transcode.m4a")
			for _, path := range []string{song, transcode} {
				if err := os.WriteFile(path, []byte("audio"), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			client.Attempt(jobs.DeleteSongFiles{
				Files:          []values.StoredFile{{Location: song}},
				TranscodeFiles: []values.StoredFile{{Location: transcode}},
			}).AssertSucceeded()

			for path, want := range map[string]bool{song: false, song + ".bak": wantBackup, transcode: false, transcode + ".bak": false} {
				if _, err := os.Stat(path); (err == nil) != want {
					t.Errorf("%s should exist: %v", filepath.Base(path), want)
				}
			}
		})
	}
}
