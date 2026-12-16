package repositories

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	albumsPerPage              = 60
	randomSongsSampledPerAlbum = 4
)

// AlbumSort is what the album list can be sorted by.
type AlbumSort int

const (
	SortAlbumsByName AlbumSort = iota
	SortAlbumsByYear
	SortAlbumsByCreatedAt
	SortAlbumsByArtistName
	SortAlbumsByLength
	SortAlbumsByRating
	SortAlbumsByFavorite
)

var albumSorts = map[string]AlbumSort{
	"name":               SortAlbumsByName,
	"albums.name":        SortAlbumsByName,
	"year":               SortAlbumsByYear,
	"albums.year":        SortAlbumsByYear,
	"created_at":         SortAlbumsByCreatedAt,
	"albums.created_at":  SortAlbumsByCreatedAt,
	"artist_name":        SortAlbumsByArtistName,
	"albums.artist_name": SortAlbumsByArtistName,
	"length":             SortAlbumsByLength,
	"rating":             SortAlbumsByRating,
	"favorite":           SortAlbumsByFavorite,
}

func ParseAlbumSort(name string) (AlbumSort, bool) {
	sort, ok := albumSorts[name]

	return sort, ok
}

// PaginateAlbums is a page of the viewer's standard albums.
func PaginateAlbums(ctx context.Context, viewer Viewer, sort AlbumSort, direction db.Direction, favoritesOnly bool, request PageRequest) (Page[models.Album], error) {
	albums := standardAlbums(viewer).Scope(withAlbumDetails(viewer))
	if favoritesOnly {
		albums = albums.HasWhere("favorites", ofUser[models.Favorite](viewer.User))
	}

	return paginate(ctx, albums, albumSortKeys(viewer, sort, direction), func(album models.Album) any { return album.ID }, request, albumsPerPage)
}

func albumSortKeys(viewer Viewer, sort AlbumSort, direction db.Direction) []sortKey[models.Album] {
	byName := sortByColumn("name", db.Asc, func(album models.Album) any { return album.StoredName })

	switch sort {
	case SortAlbumsByYear:
		return []sortKey[models.Album]{sortByNullableColumn("year", direction, func(album models.Album) any { return valueOrNil(album.Year) }), byName}
	case SortAlbumsByCreatedAt:
		return []sortKey[models.Album]{sortByNullableColumn("created_at", direction, func(album models.Album) any { return valueOrNil(album.CreatedAt) })}
	case SortAlbumsByArtistName:
		return []sortKey[models.Album]{sortByNullableColumn("artist_name", direction, func(album models.Album) any { return valueOrNil(album.ArtistName) }), byName}
	case SortAlbumsByLength:
		length := db.Table("songs").SelectRaw("COALESCE(SUM(songs.length), 0)").WhereColumn("songs.album_id", "=", "albums.id")

		return []sortKey[models.Album]{sortBySub("length", length, direction, func(album models.Album) any { return album.Length() })}
	case SortAlbumsByRating:
		return []sortKey[models.Album]{sortBySub("rating", viewer.ratingOf[models.Album]("albums.id"), direction, func(album models.Album) any { return album.Rating() })}
	case SortAlbumsByFavorite:
		return []sortKey[models.Album]{sortBySub("favorite", viewer.favoriteCountOf[models.Album]("albums.id"), direction, func(album models.Album) any { return len(album.Favorites) }), byName}
	default:
		byName.direction = direction

		return []sortKey[models.Album]{byName}
	}
}

func GetAlbumForViewer(ctx context.Context, viewer Viewer, id string) (models.Album, error) {
	return orModelNotFound(albumsWithDetails(viewer).Find(ctx, id))
}

// GetStandardAlbums is the standard albums among the IDs that the viewer may access, in no particular order.
func GetStandardAlbums(ctx context.Context, viewer Viewer, ids []string) ([]models.Album, error) {
	return getByIDs(ctx, standardAlbums(viewer).Scope(withAlbumDetails(viewer)), "id", ids)
}

func FilterAccessibleAlbumIDs(ctx context.Context, viewer Viewer, ids []string) ([]string, error) {
	return filterIDs(ctx, model.Query[models.Album]().Scope(accessibleAlbums(viewer)), ids)
}

func GetAlbumsInOrder(ctx context.Context, viewer Viewer, ids []string) ([]models.Album, error) {
	return getInOrder(ctx, albumsWithDetails(viewer), ids, func(album models.Album) string { return album.ID })
}

// GetRandomAlbums picks albums through a random sample of songs.
func GetRandomAlbums(ctx context.Context, viewer Viewer, limit int) ([]models.Album, error) {
	var ids []string
	for len(ids) < limit {
		candidates := standardAlbums(viewer).
			Join("songs as random_songs", "random_songs.album_id", "=", "id").
			WhereNotIn("id", ids).
			Select("id")

		sampled, err := pluckFromRandomHash(ctx, candidates, "random_songs.path_hash", "albums.id", (limit-len(ids))*randomSongsSampledPerAlbum)
		if err != nil {
			return nil, err
		}

		if len(sampled) == 0 {
			break
		}

		for _, id := range sampled {
			if len(ids) < limit && !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	shuffle(ids)

	return GetAlbumsInOrder(ctx, viewer, ids)
}

func GetMostPlayedAlbums(ctx context.Context, viewer Viewer, limit int) ([]models.Album, error) {
	return GetAlbumsInWindow(ctx, viewer, MostPlayedAlbums, Window{Limit: limit})
}

func (viewer Viewer) playCountsBySongColumn(column string) *db.Query {
	return db.Table("interactions").
		Select("songs."+column).
		SelectRaw("SUM(interactions.play_count) AS play_count").
		Join("songs", "songs.id", "=", "interactions.song_id").
		WhereEq("interactions.user_id", viewer.ID).
		WhereGt("interactions.play_count", 0).
		GroupBy("songs." + column)
}

func GetRecentlyAddedAlbums(ctx context.Context, viewer Viewer, limit int) ([]models.Album, error) {
	return GetAlbumsInWindow(ctx, viewer, NewestAlbums, Window{Limit: limit})
}

// GetAlbumsOfArtist is the artist's albums, and albums the artist appears on.
func GetAlbumsOfArtist(ctx context.Context, viewer Viewer, artist models.Artist) ([]models.Album, error) {
	return albumsWithDetails(viewer).
		WhereGroup(func(albums *model.Builder[models.Album]) *model.Builder[models.Album] {
			return albums.WhereEq("artist_id", artist.ID).OrWhereRelationEq("songs", "artist_id", artist.ID)
		}).
		OrderBy("name").
		Get(ctx)
}

// FindOtherAlbumWithName finds another album of the same artist by that name, ignoring case.
func FindOtherAlbumWithName(ctx context.Context, album models.Album, name string) (*models.Album, error) {
	return FindAlbumOfArtistIgnoringCase(ctx, album.ArtistID, name, album.ID)
}

// FindAlbumOfArtistIgnoringCase finds the artist's album by that name, except the one with the excluded ID.
func FindAlbumOfArtistIgnoringCase(ctx context.Context, artistID, name, excludedID string) (*models.Album, error) {
	return optional(model.Query[models.Album]().
		WhereEq("artist_id", artistID).
		WhereRaw("LOWER(name) = LOWER(?)", name).
		WhereNe("id", excludedID).
		First(ctx))
}

func FindAlbumOfUserByName(ctx context.Context, user models.User, name string) (*models.Album, error) {
	return optional(model.Query[models.Album]().WhereEq("user_id", user.ID).WhereEq("name", name).OrderBy("id").First(ctx))
}

// GetAlbumsFromYears is the standard albums released from the first year to the last.
func GetAlbumsFromYears(ctx context.Context, viewer Viewer, firstYear, lastYear int64, limit int) ([]models.Album, error) {
	return standardAlbums(viewer).
		Scope(withAlbumDetails(viewer)).
		WhereBetween("year", firstYear, lastYear).
		OrderBy("year").
		OrderBy("name").
		OrderBy("id").
		Limit(limit).
		Get(ctx)
}

func CountAlbumsOfViewer(ctx context.Context, viewer Viewer) (int, error) {
	return standardAlbums(viewer).Count(ctx)
}

func standardAlbums(viewer Viewer) *model.Builder[models.Album] {
	return model.Query[models.Album]().WhereNe("name", models.UnknownAlbumName).Scope(accessibleAlbums(viewer))
}

func albumsWithDetails(viewer Viewer) *model.Builder[models.Album] {
	return model.Query[models.Album]().Scope(accessibleAlbums(viewer)).Scope(withAlbumDetails(viewer))
}

// withAlbumDetails loads what an album resource shows the viewer.
func withAlbumDetails(viewer Viewer) func(*model.Builder[models.Album]) *model.Builder[models.Album] {
	return func(albums *model.Builder[models.Album]) *model.Builder[models.Album] {
		return albums.
			With("artist").
			WithWhere("favorites", ofUser[models.Favorite](viewer.User)).
			WithWhere("ratings", ofUser[models.Rating](viewer.User)).
			WithSum("songs", "length")
	}
}
