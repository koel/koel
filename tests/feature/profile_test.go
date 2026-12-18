package feature_test

import (
	"fmt"
	"math"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/services/users"
	"app/tests"
	"app/values"
)

func actingAsStored(t *testing.T, client *laraveltest.Client, user models.User) *laraveltest.Client {
	t.Helper()

	stored := reloadedUser(t, client, user)

	return client.ActingAs(&stored)
}

func profileOf(user models.User) map[string]any {
	return map[string]any{"name": user.Name, "email": user.Email}
}

func TestWithoutAMailerANewEmailTakesEffectAtOnce(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PutJSON("/api/me", map[string]string{"name": "Renamed", "email": "new@koel.dev"}).
		AssertOK().
		AssertJSONPath("name", "Renamed").
		AssertJSONPath("email", "new@koel.dev")

	if reloadedUser(t, client, user).Email != "new@koel.dev" {
		t.Fatal("the new email should be saved")
	}
}

func TestANameWithALineBreakIsRefusedButOneWithATabIsKept(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PutJSON("/api/me", map[string]string{"name": "Jane\r\nBcc: x@example.com", "email": user.Email}).
		AssertInvalid("name")
	client.ActingAs(&user).PutJSON("/api/me", map[string]string{"name": "Jane\tDoe", "email": user.Email}).
		AssertOK().
		AssertJSONPath("name", "Jane\tDoe")
}

func TestAnAvatarIsStoredKeptAndRemoved(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("images"))
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	profile := profileOf(user)
	profile["avatar"] = pngDataURI()
	client.PutJSON("/api/me", profile).AssertOK()
	if storedImages(client) != 1 {
		t.Fatal("the avatar should be stored")
	}

	client.PutJSON("/api/me", profileOf(user)).AssertOK()
	if reloadedUser(t, client, user).AvatarFile == nil {
		t.Fatal("the avatar should stay")
	}

	actingAsStored(t, client, user).PutJSON("/api/me", profile).AssertOK()
	if count := storedImages(client); count != 1 {
		t.Fatalf("the new avatar should replace the old one, got %d images", count)
	}

	profile["avatar"] = nil
	actingAsStored(t, client, user).PutJSON("/api/me", profile).AssertOK()
	if reloadedUser(t, client, user).AvatarFile != nil || storedImages(client) != 0 {
		t.Fatal("the avatar should be removed with its file")
	}

	profile["avatar"] = "https://example.com/avatar.png"
	client.PutJSON("/api/me", profile).AssertUnprocessable().AssertInvalid("avatar")
}

func TestTheProfileCannotBeChangedInDemoMode(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"KOEL_DEMO": "true"}))
	user := client.Create(factories.User)

	client.ActingAs(&user).PutJSON("/api/me", map[string]string{"name": "Renamed", "email": user.Email}).AssertNoContent()

	if reloadedUser(t, client, user).Name != user.Name {
		t.Fatal("the name should stay")
	}
}

func TestAPreferenceIsSaved(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	client.PatchJSON("/api/me/preferences", map[string]any{"key": "volume", "value": "3.5"}).AssertNoContent()

	actingAsStored(t, client, user).GetJSON("/api/me").AssertOK().AssertJSONPath("preferences.volume", 3.5)
}

func TestOnlyCustomizablePreferencesAreSaved(t *testing.T) {
	client := tests.LogIn(tests.New(t))

	for _, key := range []string{"", "unknown", "equalizer_presets", "lastfm_session_key"} {
		client.PatchJSON("/api/me/preferences", map[string]any{"key": key, "value": "x"}).
			AssertUnprocessable().
			AssertInvalid("key")
	}
}

func TestACustomPreferenceIsKeptNextToKoelsOwn(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).CustomPreferences = values.CustomPreferences{
		"shows_lyrics_first": values.BooleanPreference(false),
	}
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	client.GetJSON("/api/me").AssertJSONPath("preferences.shows_lyrics_first", false)
	client.PatchJSON("/api/me/preferences", map[string]any{"key": "shows_lyrics_first", "value": true}).AssertNoContent()
	client.PatchJSON("/api/me/preferences", map[string]any{"key": "volume", "value": 2}).AssertNoContent()

	actingAsStored(t, client, user).GetJSON("/api/me").
		AssertJSONPath("preferences.shows_lyrics_first", true).
		AssertJSONPath("preferences.volume", 2)
}

func TestAPreferenceKeepsOnesSavedAfterTheUserWasLoaded(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	if err := users.SavePreference(client.Context(), user, "volume", 2.0); err != nil {
		t.Fatal(err)
	}
	if err := users.SavePreference(client.Context(), user, "albums_sort_field", "year"); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if volume := stored.Preferences(128).Volume; math.Abs(volume-2) > 0.001 {
		t.Fatalf("the volume went back to %v", volume)
	}
}

func equalizerPreset(name string) map[string]any {
	return map[string]any{"name": name, "preamp": 0, "gains": []float64{0, 1, 2, 3, 4, 5, -20, 20, 8, 9}}
}

func TestEqualizerPresetsAreSortedByNameAndRemoved(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	client.PostJSON("/api/me/equalizer-presets", equalizerPreset("Rock")).AssertOK()
	jazz := client.PostJSON("/api/me/equalizer-presets", equalizerPreset("jazz")).
		AssertOK().
		AssertJSONPath("gains.7", 20).
		JSON[map[string]any]()

	actingAsStored(t, client, user).GetJSON("/api/me").
		AssertJSONPath("preferences.equalizer_presets.0.name", "jazz").
		AssertJSONPath("preferences.equalizer_presets.1.name", "Rock")

	client.DeleteJSON("/api/me/equalizer-presets/unknown", nil).AssertNoContent()
	client.DeleteJSON(fmt.Sprintf("/api/me/equalizer-presets/%s", jazz["id"]), nil).AssertNoContent()

	actingAsStored(t, client, user).GetJSON("/api/me").
		AssertJSONCount("preferences.equalizer_presets", 1).
		AssertJSONPath("preferences.equalizer_presets.0.name", "Rock")
}

func TestAnEqualizerPresetNeedsTenGainsWithinRange(t *testing.T) {
	client := tests.LogIn(tests.New(t))

	tooFew := equalizerPreset("Short")
	tooFew["gains"] = []float64{0, 0}
	tooLoud := equalizerPreset("Loud")
	tooLoud["gains"] = []float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 20.5}

	client.PostJSON("/api/me/equalizer-presets", tooFew).AssertUnprocessable().AssertInvalid("gains")
	client.PostJSON("/api/me/equalizer-presets", tooLoud).AssertUnprocessable().AssertInvalid("gains.9")
}

func TestRegeneratingTheSubsonicAPIKeyReplacesIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	previous := user.SubsonicAPIKey.Value

	shown := client.ActingAs(&user).PostJSON("/api/me/subsonic-api-key/regenerate", nil).AssertOK().JSON[shownUser]()

	stored := reloadedUser(t, client, user)
	if *shown.SubsonicAPIKey == previous || stored.SubsonicAPIKey.Value != *shown.SubsonicAPIKey {
		t.Fatal("the key should be a new one")
	}
	if *stored.SubsonicAPIKeyHash == *user.SubsonicAPIKeyHash {
		t.Fatal("the hash should follow the key")
	}
}
