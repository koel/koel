package feature_test

import (
	"testing"

	"app/tests"
)

func TestAMissingModelIsNamed(t *testing.T) {
	client := tests.LogIn(tests.Plus(tests.New(t)))
	const missing = "00000000-0000-4000-8000-000000000000"

	for path, modelName := range map[string]string{
		"/api/albums/" + missing:               "Album",
		"/api/artists/" + missing:              "Artist",
		"/api/genres/" + missing:               "Genre",
		"/api/playlists/" + missing + "/songs": "Playlist",
	} {
		client.GetJSON(path).AssertNotFound().AssertJSONPath("message", "No query results for model `"+modelName+"`.")
	}

	client.PostJSON("/api/playlists/collaborators/accept", map[string]any{"token": missing}).
		AssertNotFound().
		AssertJSONPath("message", "No query results for model `PlaylistCollaborationToken`.")
}
