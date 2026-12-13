package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_13_000001_create_artists_table", Run: createArtistsTable},
	{Name: "2026_12_13_000002_create_albums_table", Run: createAlbumsTable},
	{Name: "2026_12_13_000003_create_songs_table", Run: createSongsTable},
}
