package repositories

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Window is the part of a list that a client asks for by its place in it.
type Window struct {
	Limit  int
	Offset int
}

// getIDsInWindow breaks the ties of the rows' order, so no window repeats or skips a row of another one.
func getIDsInWindow(ctx context.Context, rows *db.Query, idColumn string, window Window) ([]string, error) {
	if window.Limit == 0 {
		return nil, nil
	}

	return rows.OrderBy(idColumn).Offset(window.Offset).Limit(window.Limit).Pluck[string](ctx, idColumn)
}

// AlbumList picks and orders some of the viewer's standard albums.
type AlbumList func(viewer Viewer) *db.Query

func GetAlbumsInWindow(ctx context.Context, viewer Viewer, list AlbumList, window Window) ([]models.Album, error) {
	ids, err := getIDsInWindow(ctx, list(viewer), "albums.id", window)
	if err != nil {
		return nil, err
	}

	return GetAlbumsInOrder(ctx, viewer, ids)
}

func NewestAlbums(viewer Viewer) *db.Query {
	return viewer.standardAlbums().OrderByDesc("created_at").Select("id")
}

// MostPlayedAlbums counts the viewer's plays of all the songs on each album.
func MostPlayedAlbums(viewer Viewer) *db.Query {
	return viewer.standardAlbums().
		Select("id").
		JoinSub(viewer.playCountsBySongColumn("album_id"), "play_counts", "play_counts.album_id", "=", "albums.id").
		OrderByDesc("play_counts.play_count")
}

func RecentlyPlayedAlbums(viewer Viewer) *db.Query {
	lastPlays := viewer.lastPlaysByAlbum().WhereNotNull("songs.album_id")

	return viewer.standardAlbums().
		Select("id").
		JoinSub(lastPlays, "last_plays", "last_plays.album_id", "=", "albums.id").
		OrderByDesc("last_plays.last_played_at")
}

func (viewer Viewer) lastPlaysByAlbum() *db.Query {
	return model.Query[models.Song]().
		Scope(viewer.accessibleSongs).
		Join("interactions", "interactions.song_id", "=", "id").
		WhereEq("interactions.user_id", viewer.ID).
		WhereNotNull("interactions.last_played_at").
		GroupBy("album_id").
		Select("album_id").
		SelectRaw("MAX(interactions.last_played_at) AS last_played_at")
}

func HighestRatedAlbums(viewer Viewer) *db.Query {
	rating := viewer.ratingOf[models.Album]("albums.id")

	return viewer.standardAlbums().WhereSub(rating, ">", 0).OrderBySubDesc(rating).OrderBy("name").Select("id")
}

// FavoriteAlbums is in the order the viewer arranged them.
func FavoriteAlbums(viewer Viewer) *db.Query {
	return viewer.standardAlbums().
		WhereHas("favorites", ofUser[models.Favorite](viewer.User)).
		OrderBySub(viewer.favoriteOf[models.Album]("albums.id").Select("favorites.position")).
		Select("id")
}

func GetFavoriteAlbums(ctx context.Context, viewer Viewer) ([]models.Album, error) {
	ids, err := FavoriteAlbums(viewer).OrderBy("albums.id").Pluck[string](ctx, "albums.id")
	if err != nil {
		return nil, err
	}

	return GetAlbumsInOrder(ctx, viewer, ids)
}

func AlbumsByName(viewer Viewer) *db.Query {
	return viewer.standardAlbums().OrderBy("name").Select("id")
}

func AlbumsByArtistName(viewer Viewer) *db.Query {
	return viewer.standardAlbums().OrderBy("artist_name").OrderBy("name").Select("id")
}

// AlbumsOfYears starts with the first year given, which may be the later one.
func AlbumsOfYears(from, to int64) AlbumList {
	direction := db.Asc
	if from > to {
		direction = db.Desc
	}

	return func(viewer Viewer) *db.Query {
		return viewer.standardAlbums().
			WhereBetween("year", min(from, to), max(from, to)).
			OrderByDirection("year", direction).
			OrderBy("name").
			Select("id")
	}
}

func AlbumsInGenre(name string) AlbumList {
	return func(viewer Viewer) *db.Query {
		return viewer.standardAlbums().
			WhereHas("songs", func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
				return songs.WhereRelationEq("genres", "name", name)
			}).
			OrderBy("name").
			Select("id")
	}
}

// AlbumListening sums up the songs of an album that the viewer may access, and tells when they last played one.
type AlbumListening struct {
	SongCount    int64
	Length       float64
	LastPlayedAt *time.Time
}

func GetAlbumListening(ctx context.Context, viewer Viewer, albums []models.Album) (map[string]AlbumListening, error) {
	listening := make(map[string]AlbumListening, len(albums))
	for chunk := range chunksOfIDs(albums, func(album models.Album) string { return album.ID }) {
		counts, err := model.Query[models.Song]().
			Scope(viewer.accessibleSongs).
			WhereIn("album_id", chunk).
			GroupBy("album_id").
			Select("album_id").
			SelectRaw("COUNT(*) AS song_count, SUM(songs.length) AS length").
			Get[struct {
			AlbumID   string
			SongCount int64
			Length    float64
		}](ctx)
		if err != nil {
			return nil, err
		}

		lastPlays, err := viewer.lastPlaysByAlbum().WhereIn("songs.album_id", chunk).Get[struct {
			AlbumID      string
			LastPlayedAt time.Time
		}](ctx)
		if err != nil {
			return nil, err
		}

		for _, album := range counts {
			listening[album.AlbumID] = AlbumListening{SongCount: album.SongCount, Length: album.Length}
		}
		for _, album := range lastPlays {
			known := listening[album.AlbumID]
			known.LastPlayedAt = &album.LastPlayedAt
			listening[album.AlbumID] = known
		}
	}

	return listening, nil
}
