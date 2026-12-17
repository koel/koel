package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestAPIAndSubsonicAnswersAreCompressed(t *testing.T) {
	app := tests.New(t)
	user := app.Create(factories.User)
	for range 10 {
		app.Create(factories.Song)
	}
	client := app.WithHeader("Accept-Encoding", "gzip")

	client.ActingAs(&user).Get("/api/songs").
		AssertOK().
		AssertHeader("Content-Encoding", "gzip")
	client.Get("/rest/getRandomSongs?f=xml&apiKey="+user.SubsonicAPIKey.Value).
		AssertOK().
		AssertHeader("Content-Encoding", "gzip")
}
