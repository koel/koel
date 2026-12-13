package config

import (
	"testing"

	"go.laravel.com/config"
)

const origin = "http://localhost"

func koelWith(env map[string]string) Koel {
	return KoelFromEnv(config.NewEnv(env))
}

func TestStaticURLsWithoutACDNPointAtTheApplication(t *testing.T) {
	koel := koelWith(map[string]string{"CDN_URL": ""})

	if got := koel.StaticURL(origin, ""); got != "http://localhost/" {
		t.Errorf("the root is %s", got)
	}

	if got := koel.StaticURL(origin, "/foo.css "); got != "http://localhost/foo.css" {
		t.Errorf("the file is %s", got)
	}
}

func TestStaticURLsWithACDNPointAtTheCDN(t *testing.T) {
	koel := koelWith(map[string]string{"CDN_URL": "http://cdn.tld"})

	if got := koel.StaticURL(origin, ""); got != "http://cdn.tld/" {
		t.Errorf("the root is %s", got)
	}

	if got := koel.StaticURL(origin, "/foo.css "); got != "http://cdn.tld/foo.css" {
		t.Errorf("the file is %s", got)
	}
}

func TestClientURLsUseAHashWithoutCleanURLs(t *testing.T) {
	koel := koelWith(map[string]string{"CLEAN_URLS_ENABLED": "false"})

	if got := koel.ClientURL("https://music.example.com", "/albums/123"); got != "https://music.example.com/#/albums/123" {
		t.Errorf("the URL is %s", got)
	}
}

func TestClientURLsUseAPlainPathWithCleanURLs(t *testing.T) {
	koel := koelWith(map[string]string{"CLEAN_URLS_ENABLED": "true"})

	if got := koel.ClientURL("https://music.example.com/koel", "albums/123"); got != "https://music.example.com/koel/albums/123" {
		t.Errorf("the URL is %s", got)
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
