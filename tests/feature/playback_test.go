package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func episodeOf(podcastID string) func(*models.Song) {
	return func(song *models.Song) { song.PodcastID = &podcastID }
}

func TestPlaysAreCountedPerSong(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	song := client.Create(factories.Song)

	client.ActingAs(&user).PostJSON("/api/interaction/play", map[string]any{"song": song.ID}).
		AssertCreated().
		AssertJSONPath("song_id", song.ID).
		AssertJSONPath("play_count", 1)
	client.ActingAs(&user).PostJSON("/api/interaction/play", map[string]any{"song": song.ID}).
		AssertOK().
		AssertJSONPath("playCount", 2)

	client.AssertDatabaseCount("plays", 2)
	assertIDs(t, listedIDs(client.ActingAs(&user), "/api/songs/recently-played"), song.ID)
}

func TestPlaysOfEpisodesAreCountedButLeftOutOfTheListeningStatistics(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	episode := client.Create(factories.Song, episodeOf(client.Create(factories.Podcast).ID))

	client.ActingAs(&user).PostJSON("/api/interaction/play", map[string]any{"song": episode.ID}).AssertCreated()

	client.AssertDatabaseEmpty("plays")
}

func TestPlaysOfInaccessibleSongsAreRefused(t *testing.T) {
	client := tests.Plus(tests.New(t))
	user := client.Create(factories.User)
	song := client.Create(factories.Song)

	client.ActingAs(&user).PostJSON("/api/interaction/play", map[string]any{"song": song.ID}).AssertForbidden()
	client.ActingAs(&user).PutJSON("/api/queue/playback-status", map[string]any{"song": song.ID, "position": 1}).AssertNotFound()
	client.ActingAs(&user).PutJSON("/api/queue/state", map[string]any{"songs": []string{song.ID}}).
		AssertInvalidMessage("songs", "Not all songs or episodes exist in the database or are accessible by the user.")

	client.AssertDatabaseEmpty("interactions").AssertDatabaseEmpty("queue_states")
}

func TestTheQueueIsSavedAndRestored(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	ids := keysOf(client.CreateMany(3, factories.Song))

	client.ActingAs(&user).PutJSON("/api/queue/playback-status", map[string]any{"song": ids[1], "position": 42}).AssertNoContent()
	client.ActingAs(&user).PutJSON("/api/queue/state", map[string]any{"songs": []string{ids[2], ids[0], ids[1]}}).AssertNoContent()

	client.ActingAs(&user).GetJSON("/api/queue/state").AssertOK().
		AssertJSONCount("songs", 3).
		AssertJSONPath("songs.0.id", ids[2]).
		AssertJSONPath("current_song.id", ids[1]).
		AssertJSONPath("playback_position", 42)

	client.ActingAs(&user).PutJSON("/api/queue/state", map[string]any{"songs": []string{}}).AssertNoContent()
	client.ActingAs(&user).GetJSON("/api/queue/state").AssertJSONCount("songs", 0).AssertJSONPath("playback_position", 42)
	client.AssertDatabaseCount("queue_states", 1)
}

func TestThePositionInAnEpisodeIsKeptWithTheSubscription(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	subscription := client.Create(factories.PodcastSubscription.For(user, "user"))
	episodes := client.CreateMany(2, factories.Song, episodeOf(subscription.PodcastID))

	for i, episode := range episodes {
		client.ActingAs(&user).
			PutJSON("/api/queue/playback-status", map[string]any{"song": episode.ID, "position": 10 * (i + 1)}).
			AssertNoContent()
	}

	stored, err := model.Fresh(client.Context(), &subscription)
	if err != nil {
		t.Fatal(err)
	}

	state := stored.PlaybackState()
	if *state.CurrentEpisode != episodes[1].ID || state.Progresses[episodes[0].ID] != 10 || state.Progresses[episodes[1].ID] != 20 {
		t.Errorf("the subscription keeps %+v", state)
	}
}
