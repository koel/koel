package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/storage"

	"app/tests"
)

func TestBrowsersKeepImagesForGood(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("images"))
	if err := storage.Use("images").Put(client.Context(), "cover.webp", []byte("image")); err != nil {
		t.Fatal(err)
	}

	client.Get("/storage/images/cover.webp").
		AssertOK().
		AssertHeader("Cache-Control", "public, max-age=31536000, immutable")
}

func TestOtherStoredFilesAreNotKeptForGood(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	if err := storage.Use("public").Put(client.Context(), "notes.txt", []byte("notes")); err != nil {
		t.Fatal(err)
	}

	client.Get("/storage/notes.txt").
		AssertOK().
		AssertHeaderMissing("Cache-Control")
}
