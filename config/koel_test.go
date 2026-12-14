package config

import (
	"testing"

	"go.laravel.com/config"
)

const origin = "http://localhost"

func koelWith(env map[string]string) Koel {
	return KoelFromEnv(config.NewEnv(env))
}

func TestStaticURLsPointAtTheCDNOrElseAtTheApplication(t *testing.T) {
	for _, c := range []struct{ cdnURL, name, want string }{
		{"", "", "http://localhost/"},
		{"", "/foo.css ", "http://localhost/foo.css"},
		{"http://cdn.tld", "", "http://cdn.tld/"},
		{"http://cdn.tld", "/foo.css ", "http://cdn.tld/foo.css"},
	} {
		koel := koelWith(map[string]string{"CDN_URL": c.cdnURL})

		if got := koel.StaticURL(origin, c.name); got != c.want {
			t.Errorf("with the CDN %q, the URL of %q is %s, not %s", c.cdnURL, c.name, got, c.want)
		}
	}
}

func TestClientURLsUseAHashUnlessCleanURLsAreOn(t *testing.T) {
	for _, c := range []struct{ cleanURLs, origin, path, want string }{
		{"false", "https://music.example.com", "/albums/123", "https://music.example.com/#/albums/123"},
		{"true", "https://music.example.com/koel", "albums/123", "https://music.example.com/koel/albums/123"},
	} {
		koel := koelWith(map[string]string{"CLEAN_URLS_ENABLED": c.cleanURLs})

		if got := koel.ClientURL(c.origin, c.path); got != c.want {
			t.Errorf("with clean URLs set to %s, the URL is %s, not %s", c.cleanURLs, got, c.want)
		}
	}
}

func TestImageURLsAreBuiltFromTheApplicationWithoutAStorageURL(t *testing.T) {
	koel := koelWith(nil)
	want := koel.StaticURL(origin, koel.ImageDirectory()+"/cover.webp")

	if got := koel.ImageURL(origin, "cover.webp"); got != want {
		t.Errorf("the URL is %s, want %s", got, want)
	}
}

func TestImageURLsAreBuiltFromTheStorageURLWhenThereIsOne(t *testing.T) {
	koel := koelWith(map[string]string{"IMAGE_STORAGE_URL": "https://img.example.com/"})

	if got := koel.ImageURL(origin, "cover.webp"); got != "https://img.example.com/cover.webp" {
		t.Errorf("the URL is %s", got)
	}
}

func TestThereIsNoImageURLWithoutAFileName(t *testing.T) {
	if got := koelWith(nil).ImageURL(origin, ""); got != "" {
		t.Errorf("the URL is %s", got)
	}
}
