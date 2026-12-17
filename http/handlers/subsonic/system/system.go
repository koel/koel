// Package system answers what a client asks about the server itself.
package system

import (
	"go.laravel.com/web"

	"app/http/subsonicapi"
	"app/models"
)

func Ping(r *web.Request) *web.Response {
	return subsonicapi.OK(r)
}

// License is always valid, as Koel needs none to answer clients.
func License(r *web.Request) *web.Response {
	return subsonicapi.Answer(r, "license", map[string]any{"valid": true, "email": r.User[models.User]().Email})
}

func Extensions(r *web.Request) *web.Response {
	type extension struct {
		Name     string `json:"name"`
		Versions []int  `json:"versions"`
	}

	return subsonicapi.Answer(r, "openSubsonicExtensions", []extension{
		{Name: "apiKeyAuthentication", Versions: []int{1}},
		{Name: "songLyrics", Versions: []int{1}},
	})
}

// MusicFolders is one folder for the whole library.
func MusicFolders(r *web.Request) *web.Response {
	folder := map[string]any{"id": 1, "name": "Music"}

	return subsonicapi.Answer(r, "musicFolders", map[string]any{"musicFolder": []any{folder}})
}

// NowPlaying is always empty, as Koel doesn't tell users what others play.
func NowPlaying(r *web.Request) *web.Response {
	return subsonicapi.Answer(r, "nowPlaying", map[string]any{})
}
