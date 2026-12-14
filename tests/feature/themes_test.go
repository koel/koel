package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

type shownTheme struct {
	ID string `json:"id"`
}

func TestAThemeIsCreatedListedAndDeletedWithItsImages(t *testing.T) {
	client := tests.LogIn(tests.Plus(tests.New(t, laraveltest.FakeDisk("images"))))

	theme := client.PostJSON("/api/themes", map[string]any{
		"name": "Night", "fg_color": "#fff", "bg_color": "<script>x</script>#000", "font_size": 14.5, "font_family": `"Foo", 'Bar'`, "bg_image": pngDataURI(),
	}).
		AssertCreated().
		AssertJSONPath("properties.--color-bg", "#000").
		AssertJSONPath("properties.--font-family", `"Foo", 'Bar'`).
		JSON[shownTheme]()
	if count := storedImages(client); count != 2 {
		t.Fatalf("want the background and its thumbnail, got %d images", count)
	}

	client.GetJSON("/api/themes").AssertOK().AssertJSONCount("", 1).AssertJSONPath("0.id", theme.ID)

	client.DeleteJSON(fmt.Sprintf("/api/themes/%s", theme.ID), nil).AssertNoContent()
	client.AssertDatabaseEmpty("themes")
	if storedImages(client) != 0 {
		t.Fatal("the images should be deleted")
	}
}

func TestAThemeOfSomeoneElseIsNeitherListedNorDeleted(t *testing.T) {
	client := tests.LogIn(tests.Plus(tests.New(t)))
	theme := client.Create(factories.Theme)

	client.GetJSON("/api/themes").AssertOK().AssertJSONCount("", 0)
	client.DeleteJSON("/api/themes/"+theme.ID, nil).AssertForbidden()
	client.AssertModelExists(&theme)
}
