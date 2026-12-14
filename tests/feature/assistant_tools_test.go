package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/repositories"
)

func (lab *lab) song(title string, states ...func(*models.Song)) models.Song {
	return lab.Create(factories.Song.State(factories.OwnedBy(lab.boss)), append(states, titled(title))...)
}

func (lab *lab) playlist(name string) models.Playlist {
	return lab.Create(factories.PlaylistOwnedBy(lab.boss), func(playlist *models.Playlist) { playlist.Name = name })
}

func (lab *lab) songIDsIn(playlist models.Playlist) []string {
	viewer, err := repositories.ViewerOf(lab.Context(), lab.boss)
	if err != nil {
		lab.t.Fatal(err)
	}
	entries, err := repositories.GetSongsOfStandardPlaylist(lab.Context(), viewer, playlist)
	if err != nil {
		lab.t.Fatal(err)
	}

	ids := []string{}
	for _, entry := range entries {
		ids = append(ids, entry.Song.ID)
	}

	return ids
}

func TestTheAssistantPlaysWhatTheLibraryHas(t *testing.T) {
	lab := newLab(t)
	artist := lab.Create(factories.Artist.For("user", lab.boss), named("Joni Mitchell"))
	album := lab.Create(factories.Album.For("user", lab.boss).For("artist", artist), albumNamed("Blue"))
	genre := lab.Create(factories.Genre, func(genre *models.Genre) { genre.Name = "Folk" })
	song := lab.song("River", func(song *models.Song) {
		song.AlbumID, song.ArtistID = &album.ID, &artist.ID
		song.AlbumName, song.ArtistName = new("Blue"), new("Joni Mitchell")
	})
	attachGenre(lab.Client, song, genre)
	play(lab.Client, lab.boss, song, 3)
	favorite(lab.Client, lab.boss, song)
	playlist := lab.playlist("Winter songs")
	addToPlaylist(lab.Client, playlist, lab.boss, song)

	for _, test := range []struct {
		tool      string
		arguments map[string]any
		want      string
	}{
		{"PlaySongs", map[string]any{"query": "River"}, "Found 1 song(s) and queued them for playback."},
		{"PlayArtist", map[string]any{"name": "Joni"}, "Playing 1 song(s) by Joni Mitchell."},
		{"PlayPlaylist", map[string]any{"name": "winter"}, `Playing "Winter songs" (1 songs).`},
		{"PlaySongsByGenre", map[string]any{"genre": "folk"}, "Found 1 Folk song(s) and queued them for playback."},
		{"PlayFavorites", nil, "Playing 1 favorite song(s)."},
		{"PlayMostPlayed", map[string]any{"limit": 5}, "Playing your top 1 most played song(s)."},
		{"PlayLeastPlayed", nil, "Playing 1 rarely or never played song(s)."},
		{"PlayRecentlyAdded", nil, "Playing 1 recently added song(s)."},
		{"PlayRecentlyPlayed", nil, "Playing 1 recently played song(s)."},
		{"PlayMostPlayedAlbum", nil, `Playing "Blue" (1 songs).`},
		{"PlayMostPlayedArtist", nil, "Playing 1 song(s) by Joni Mitchell."},
		{"PlayRecentlyAddedAlbum", nil, `Playing "Blue" (1 songs).`},
		{"PlayRecentlyAddedArtist", nil, "Playing 1 song(s) by Joni Mitchell."},
	} {
		t.Run(test.tool, func(t *testing.T) {
			lab.Travel(limitOfPrompts)
			lab.assertUse(test.want, test.tool, test.arguments).
				AssertJSONPath("action", "play_songs").
				AssertJSONPath("data.queue", false).
				AssertJSONPath("data.songs.0.id", song.ID)
		})
	}

	lab.Travel(limitOfPrompts)
	lab.assertUse("Added 1 favorite song(s) to the queue.", "PlayFavorites", map[string]any{"queue": true}).
		AssertJSONPath("data.queue", true)
	lab.assertUse(`No album matching "Hejira" found.`, "PlayAlbum", map[string]any{"name": "Hejira"}).
		AssertJSONPath("action", nil)
}

func TestTheAssistantSuggestsSimilarSongsBeforePlayingThem(t *testing.T) {
	lab := newLab(t)
	genre := lab.Create(factories.Genre)
	current, similar := lab.song("River"), lab.song("Carey")
	attachGenre(lab.Client, current, genre)
	attachGenre(lab.Client, similar, genre)
	context := map[string]any{"current_song_id": current.ID}

	lab.assertUse(`Found 1 song(s) similar to "River". Ask the user if they want to play or queue them.`, "PlaySimilarSongs", map[string]any{"preview": true}, context).
		AssertJSONPath("action", "suggest_songs").
		AssertJSONPath("data.songs.0.id", similar.ID).
		AssertJSONPath("data.list", "1. **Carey** — "+textOrEmpty(similar.ArtistName))
	lab.assertUse(`Playing 1 song(s) similar to "River".`, "PlaySimilarSongs", nil, context).
		AssertJSONPath("action", "play_songs")
}

func textOrEmpty(text *string) string {
	if text == nil {
		return ""
	}

	return *text
}

func TestTheAssistantFavoritesThePlayingSongOrWhatItFinds(t *testing.T) {
	lab := newLab(t)
	song := lab.song("River")
	artist := lab.Create(factories.Artist.For("user", lab.boss), named("Joni Mitchell"))
	album := lab.Create(factories.Album.For("user", lab.boss), albumNamed("Blue"))
	station := lab.Create(factories.RadioStation.For("user", lab.boss), func(station *models.RadioStation) { station.Name = "Jazz FM" })
	podcast := lab.Create(factories.Podcast, func(podcast *models.Podcast) { podcast.Title = "Song Exploder" })
	lab.Create(factories.PodcastSubscription.For("user", lab.boss).For("podcast", podcast))
	context := map[string]any{"current_song_id": song.ID}

	for _, test := range []struct {
		arguments              map[string]any
		name, itemsKey, itemID string
	}{
		{map[string]any{"type": "playable"}, "River", "songs", song.ID},
		{map[string]any{"type": "album", "query": "Blue"}, "Blue", "albums", album.ID},
		{map[string]any{"type": "artist", "query": "Joni"}, "Joni Mitchell", "artists", artist.ID},
		{map[string]any{"type": "radio-station", "query": "Jazz"}, "Jazz FM", "stations", station.ID},
		{map[string]any{"type": "podcast", "query": "Exploder"}, "Song Exploder", "podcasts", podcast.ID},
	} {
		t.Run(test.itemsKey, func(t *testing.T) {
			lab.Travel(limitOfPrompts)
			stored := db.Values{"user_id": lab.boss.ID, "favoriteable_id": test.itemID}

			lab.assertUse(fmt.Sprintf(`Added "%s" to your favorites.`, test.name), "AddToFavorites", test.arguments, context).
				AssertJSONPath("action", "add_to_favorites").
				AssertJSONPath("data.type", test.arguments["type"]).
				AssertJSONPath("data."+test.itemsKey+".0.id", test.itemID)
			lab.AssertDatabaseHas("favorites", stored)

			lab.assertUse(fmt.Sprintf(`Removed "%s" from your favorites.`, test.name), "RemoveFromFavorites", test.arguments, context).
				AssertJSONPath("action", "remove_from_favorites")
			lab.AssertDatabaseMissing("favorites", stored)
		})
	}
}

func TestTheAssistantChangesPlaylists(t *testing.T) {
	lab := newLab(t)
	song := lab.song("River")
	playlist := lab.playlist("Winter")
	lab.playlist("Winter 2025")
	context := map[string]any{"current_song_id": song.ID}

	lab.assertUse(`Added "River" to "Winter".`, "AddToPlaylist", map[string]any{"playlist_name": "winter"}, context).
		AssertJSONPath("action", "add_to_playlist").
		AssertJSONPath("data.playlist.id", playlist.ID).
		AssertJSONPath("data.songs.0.id", song.ID)
	assertIDs(t, lab.songIDsIn(playlist), song.ID)

	lab.assertUse(`Removed "River" from "Winter".`, "RemoveFromPlaylist", map[string]any{"playlist_name": "Winter", "song_query": "River"}).
		AssertJSONPath("action", "remove_from_playlist")
	assertIDs(t, lab.songIDsIn(playlist))

	lab.assertUse("Several playlists match \"wint\":\n- Winter\n- Winter 2025\n\nAsk the user which one they mean.", "DeletePlaylist", map[string]any{"playlist_name": "wint"})
	lab.assertUse(`Renamed "Winter" to "Summer".`, "RenamePlaylist", map[string]any{"current_name": "Winter", "new_name": "Summer"})
	lab.AssertDatabaseHas("playlists", db.Values{"id": playlist.ID, "name": "Summer"})
	lab.assertUse(`Deleted the playlist "Summer".`, "DeletePlaylist", map[string]any{"playlist_name": "summer"})
	lab.AssertModelMissing(&playlist)
}

func TestTheAssistantCreatesSmartPlaylistsOfValidRules(t *testing.T) {
	lab := newLab(t)
	groups := func(field, operator, value string) map[string]any {
		return map[string]any{"name": "Mine", "rule_groups": []any{map[string]any{"rules": []any{
			map[string]any{"model": field, "operator": operator, "value": []string{value}},
		}}}}
	}

	lab.assertUse(`Smart playlist "Mine" created successfully.`, "CreateSmartPlaylist", groups("favorite", "is", "true")).
		AssertJSONPath("action", "create_smart_playlist").
		AssertJSONPath("data.playlist.is_smart", true).
		AssertJSONPath("data.playlist.rules.0.rules.0.value.0", true)

	told, _ := lab.use("CreateSmartPlaylist", groups("mood", "is", "sad"))
	if !strings.HasPrefix(told, "Error creating rules:") {
		t.Errorf("told the lab %q", told)
	}
	lab.AssertDatabaseCount("playlists", 1)
}

func TestTheAssistantEditsDetailsAndLyrics(t *testing.T) {
	lab := newLab(t)
	artist := lab.Create(factories.Artist.For("user", lab.boss), named("Joni Mitchel"))
	album := lab.Create(factories.Album.For("user", lab.boss).For("artist", artist), albumNamed("Bleu"), func(album *models.Album) { album.Year = new(int64(1971)) })
	song := lab.song("River")
	context := map[string]any{"current_song_id": song.ID}

	lab.assertUse(`Updated "Blue": name to "Blue", removed the release year.`, "UpdateAlbumDetails", map[string]any{"query": "Bleu", "name": "Blue", "remove_year": true}).
		AssertJSONPath("action", "update_album").
		AssertJSONPath("data.album.name", "Blue").
		AssertJSONPath("data.album.year", nil)
	lab.AssertDatabaseHas("albums", db.Values{"id": album.ID, "name": "Blue", "year": nil})

	lab.assertUse(`Renamed "Joni Mitchel" to "Joni Mitchell".`, "UpdateArtistDetails", map[string]any{"current_name": "Joni Mitchel", "new_name": "Joni Mitchell"}).
		AssertJSONPath("action", "update_artist").
		AssertJSONPath("data.artist.name", "Joni Mitchell")

	lab.assertUse(fmt.Sprintf(`No lyrics available for "River" by %s.`, textOrEmpty(song.ArtistName)), "GetLyrics", nil, context)
	lab.use("UpdateSongLyrics", map[string]any{"lyrics": "[00:01.00] It's coming on Christmas"}, context)
	_, response := lab.use("GetLyrics", map[string]any{"query": "River"})
	response.AssertJSONPath("action", "show_lyrics").AssertJSONPath("data.lyrics", "[00:01.00] It's coming on Christmas")
}

func TestTheAssistantChangesOnlyWhatTheUserMayChange(t *testing.T) {
	lab := newLab(t)
	stranger := lab.Create(factories.UserWithRole(enums.RoleUser))
	colleague := colleagueOf(lab.Client, lab.boss, enums.RoleUser)
	secret := lab.Create(factories.Song.State(factories.OwnedBy(stranger)), titled("Secret"), func(song *models.Song) { song.IsPublic = false })
	shared := lab.song("Shared", func(song *models.Song) { song.IsPublic = true })
	playlist := lab.Create(factories.PlaylistOwnedBy(stranger), func(playlist *models.Playlist) { playlist.Name = "Private" })
	lab.Client = lab.ActingAs(&colleague)

	lab.assertUse("Nothing is currently playing.", "GetCurrentSong", nil, map[string]any{"current_song_id": secret.ID})
	lab.assertUse("No songs found matching the criteria.", "PlaySongs", map[string]any{"query": "Secret"})
	lab.assertUse(`No playlist matching "Private" found.`, "DeletePlaylist", map[string]any{"playlist_name": "Private"})
	lab.AssertModelExists(&playlist)
	lab.assertUse(`You don't have permission to edit the lyrics of "Shared".`, "UpdateSongLyrics", map[string]any{"lyrics": "Ha"}, map[string]any{"current_song_id": shared.ID})
	if lyrics := reloadedSong(t, lab.Client, shared.ID).Lyrics(); lyrics == "Ha" {
		t.Error("the lyrics changed")
	}
}

func TestACollaboratorMayNotRenameAPlaylist(t *testing.T) {
	lab := newLab(t)
	owner := colleagueOf(lab.Client, lab.boss, enums.RoleUser)
	lab.Create(sharedPlaylist(owner, lab.boss), func(playlist *models.Playlist) { playlist.Name = "Ours" })
	lab.song("River")

	lab.assertUse(`Added "River" to "Ours".`, "AddToPlaylist", map[string]any{"playlist_name": "Ours", "song_query": "River"})
	lab.assertUse(`You don't have permission to rename "Ours".`, "RenamePlaylist", map[string]any{"current_name": "Ours", "new_name": "Mine"})
	lab.assertUse(`You don't have permission to delete "Ours".`, "DeletePlaylist", map[string]any{"playlist_name": "Ours"})
}

func TestTheAssistantDescribesTheLibrary(t *testing.T) {
	lab := newLab(t)
	artist := lab.Create(factories.Artist.For("user", lab.boss), named("Radiohead"))
	album := lab.Create(factories.Album.For("user", lab.boss).For("artist", artist), albumNamed("OK Computer"), func(album *models.Album) { album.Year, album.ArtistName = new(int64(1997)), new("Radiohead") })
	lab.Create(factories.Album.For("user", lab.boss).For("artist", artist), albumNamed("Kid A"), func(album *models.Album) { album.Year = new(int64(2000)) })
	song := lab.song("Airbag", lasting(90_061), func(song *models.Song) { song.AlbumID = &album.ID })
	logPlay(lab.Client, lab.boss, song, 1)

	lab.assertUse("Found 1 result(s):\n- OK Computer by Radiohead (1997)", "FindInLibrary", map[string]any{"type": "albums", "from_year": 1997})
	lab.assertUse("Nothing in the library matches.", "FindInLibrary", map[string]any{"type": "albums", "query": "OK", "from_year": 2000, "to_year": 2001})
	lab.assertUse("Found 1 result(s):\n- Radiohead", "FindInLibrary", map[string]any{"type": "artists", "query": "Radio"})
	lab.assertUse("1 song(s), 1 day 1 hour of music in total.\n\nBiggest genres:\n- No genre: 1 song(s)", "GetLibraryStats", nil)

	told, _ := lab.use("GetListeningStats", map[string]any{"period": "week"})
	if !strings.HasPrefix(told, "1 play(s), ") || !strings.Contains(told, "Top songs:\n- Airbag by ") {
		t.Errorf("told the lab %q", told)
	}
}

func TestTheAssistantDescribesAlbumsAndArtists(t *testing.T) {
	lab := newLab(t)
	artist := lab.Create(factories.Artist.For("user", lab.boss), named("Radiohead"), func(artist *models.Artist) { artist.Description = new("<p>A band.</p>") })
	lab.Create(factories.Album.For("user", lab.boss).For("artist", artist), albumNamed("OK Computer"), func(album *models.Album) { album.Description = new("<b>An</b> album.") })

	lab.assertUse("\"OK Computer\" by Radiohead — 0 song(s) in your library.\n\nAn album.", "GetAlbumInfo", map[string]any{"name": "OK Computer"})
	lab.assertUse("\"Radiohead\" — 0 song(s) in your library.\n\nBio: A band.", "GetArtistInfo", map[string]any{"name": "Radiohead"})
}

func TestTheServerOpensOnlyURLsThatTheUserWrote(t *testing.T) {
	lab := newLab(t)
	lab.assertUse("Cannot add radio station: the user must write the URL in the chat.", "AddRadioStation", map[string]any{"name": "Jazz FM", "url": liveURL})
	lab.assertUse("Cannot subscribe to the podcast: the user must write the URL in the chat.", "SubscribeToPodcast", map[string]any{"url": "https://evil.example.com/feed"})

	lab.assertUse("Cannot subscribe to the podcast: the user must write the URL in the chat.", "SubscribeToPodcast",
		map[string]any{"url": "http://e.co"}, map[string]any{"prompt": "Follow http://example.e.com and https://e.co.example.com/feed"})

	lab.assertUse("Cannot add radio station: The url must point to a public URL.", "AddRadioStation",
		map[string]any{"name": "Router", "url": "http://192.168.0.1/"}, map[string]any{"prompt": "Add http://192.168.0.1"})

	lab.elsewhere = audioOf("")
	lab.assertUse(`Radio station "Jazz FM" added successfully.`, "AddRadioStation",
		map[string]any{"name": "Jazz FM", "url": liveURL}, map[string]any{"prompt": "Add Jazz FM (" + liveURL + ")."}).
		AssertJSONPath("action", "add_radio_station").
		AssertJSONPath("data.station.name", "Jazz FM")

	lab.elsewhere = podcastFeed("one")
	lab.use("SubscribeToPodcast", map[string]any{"url": "https://pod.example.com/feed"}, map[string]any{"prompt": "Follow pod.example.com/feed"})
	lab.AssertDatabaseCount("podcasts", 1).AssertDatabaseCount("radio_stations", 1)
	lab.assertUse("The user is already subscribed to this podcast.", "SubscribeToPodcast",
		map[string]any{"url": "https://pod.example.com/feed"}, map[string]any{"prompt": "Follow pod.example.com/feed"})
}

func TestVisitorsOfTheDemoAddNoFeeds(t *testing.T) {
	lab := newLab(t, laraveltest.Env(map[string]string{"KOEL_DEMO": "true"}))
	visitor := colleagueOf(lab.Client, lab.boss, enums.RoleUser)
	lab.Client = lab.ActingAs(&visitor)
	context := map[string]any{"prompt": "Add " + liveURL}

	lab.assertUse("This action is disabled in demo mode.", "AddRadioStation", map[string]any{"name": "Jazz", "url": liveURL}, context)
	lab.assertUse("This action is disabled in demo mode.", "SubscribeToPodcast", map[string]any{"url": liveURL}, context)
}

func TestTheAssistantPlaysPodcastsAndStations(t *testing.T) {
	lab := newLab(t)
	podcast := lab.Create(factories.Podcast, func(podcast *models.Podcast) { podcast.Title = "Song Exploder" })
	episode := lab.Create(factories.Song, titled("Pilot"), episodeOf(podcast.ID), lasting(100))
	subscription := lab.Create(factories.PodcastSubscription.For("user", lab.boss).For("podcast", podcast))
	station := lab.Create(factories.RadioStation.For("user", lab.boss), func(station *models.RadioStation) { station.Name = "Jazz FM" })
	exploder := map[string]any{"podcast": "exploder"}

	lab.assertUse(`Playing "Pilot" from "Song Exploder".`, "PlayLatestPodcastEpisode", exploder).
		AssertJSONPath("action", "play_episode").
		AssertJSONPath("data.position", 0)
	lab.assertUse(`The user has not started any episode of "Song Exploder" yet.`, "ResumePodcast", exploder)

	for progress, position := range map[int]int{42: 42, 100: 0} {
		state := fmt.Sprintf(`{"current_episode":"%s","progresses":{"%s":%d}}`, episode.ID, episode.ID, progress)
		if err := model.Update(lab.Context(), &subscription, db.Values{"state": state}); err != nil {
			t.Fatal(err)
		}
		lab.assertUse(`Continuing "Pilot" from "Song Exploder".`, "ResumePodcast", exploder).
			AssertJSONPath("data.episode.id", episode.ID).
			AssertJSONPath("data.position", position)
	}

	lab.assertUse(`Now streaming "Jazz FM".`, "PlayRadioStation", map[string]any{"name": "jazz"}).
		AssertJSONPath("action", "play_radio_station").
		AssertJSONPath("data.station.id", station.ID)
	lab.assertUse(fmt.Sprintf("Currently streaming radio station: **Jazz FM**\nURL: %s", station.URL), "GetCurrentSong", nil,
		map[string]any{"current_radio_station_id": station.ID})
}

func TestFeaturesThatAreOffHaveNoTools(t *testing.T) {
	lab := newLab(t, laraveltest.Env(map[string]string{"RADIO_ENABLED": "false", "PODCASTS_ENABLED": "false"}))
	lab.assertUse("The podcast feature is turned off on this server.", "AddToFavorites", map[string]any{"type": "podcast", "query": "Exploder"})

	for _, tool := range []string{"PlayRadioStation", "SubscribeToPodcast"} {
		for _, offered := range lab.asked[0].Tools {
			if offered.Function.Name == tool {
				t.Errorf("%s is offered", tool)
			}
		}
	}
}
