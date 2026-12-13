package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/http/handlers/albums"
	"app/http/handlers/artistalbums"
	"app/http/handlers/songs"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/songs", songs.Index).Name("songs.index")
	route.Get("/albums/{album}", albums.Show).Name("albums.show")
	route.Get("/artists/{artist}/albums", artistalbums.Index).Name("artists.albums.index")
}
