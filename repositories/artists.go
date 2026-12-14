package repositories

import (
	"context"
	"maps"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const artistsPerPage = 60

// ArtistWithCover is an artist with the album cover that stands in for them when they have no image.
type ArtistWithCover struct {
	models.Artist
	AlbumCover *string
}

// ArtistSort is what the artist list can be sorted by.
type ArtistSort int

const (
	SortArtistsByName ArtistSort = iota
	SortArtistsByCreatedAt
	SortArtistsByRating
	SortArtistsByFavorite
)

var artistSorts = map[string]ArtistSort{
	"name":               SortArtistsByName,
	"artists.name":       SortArtistsByName,
	"created_at":         SortArtistsByCreatedAt,
	"artists.created_at": SortArtistsByCreatedAt,
	"rating":             SortArtistsByRating,
	"favorite":           SortArtistsByFavorite,
}

func ParseArtistSort(name string) (ArtistSort, bool) {
	sort, ok := artistSorts[name]

	return sort, ok
}

// PaginateArtists is a page of the standard artists with albums that the viewer can access.
func PaginateArtists(ctx context.Context, viewer Viewer, sort ArtistSort, direction db.Direction, favoritesOnly bool, request PageRequest) (Page[ArtistWithCover], error) {
	artists := viewer.albumArtists().Scope(viewer.withArtistDetails)
	if favoritesOnly {
		artists = artists.WhereHas("favorites", ofUser[models.Favorite](viewer.User))
	}

	page, err := paginate(ctx, artists, viewer.artistSortKeys(sort, direction), func(artist models.Artist) any { return artist.ID }, request, artistsPerPage)
	if err != nil {
		return Page[ArtistWithCover]{}, err
	}

	items, err := withAlbumCovers(ctx, viewer, page.Items)
	covered := Page[ArtistWithCover]{Items: items, PerPage: page.PerPage, NextCursor: page.NextCursor}
	if page.Numbered != nil {
		covered.Numbered = page.Numbered.Map(func(artist models.Artist) ArtistWithCover { return ArtistWithCover{Artist: artist} })
	}

	return covered, err
}

func (viewer Viewer) artistSortKeys(sort ArtistSort, direction db.Direction) []sortKey[models.Artist] {
	switch sort {
	case SortArtistsByCreatedAt:
		return []sortKey[models.Artist]{sortByNullableColumn("created_at", direction, func(artist models.Artist) any { return valueOrNil(artist.CreatedAt) })}
	case SortArtistsByRating:
		return []sortKey[models.Artist]{sortBySub("rating", viewer.ratingOf[models.Artist]("artists.id"), direction, func(artist models.Artist) any { return artist.Rating() })}
	case SortArtistsByFavorite:
		return []sortKey[models.Artist]{sortBySub("favorite", viewer.favoriteCountOf[models.Artist]("artists.id"), direction, func(artist models.Artist) any { return len(artist.Favorites) })}
	default:
		return []sortKey[models.Artist]{sortByColumn("name", direction, func(artist models.Artist) any { return artist.StoredName })}
	}
}

func FindArtist(ctx context.Context, id string) (models.Artist, error) {
	return model.Query[models.Artist]().Find(ctx, id)
}

func GetArtistForViewer(ctx context.Context, viewer Viewer, id string) (ArtistWithCover, error) {
	artist, err := orModelNotFound(viewer.artistsWithDetails().Find(ctx, id))
	if err != nil {
		return ArtistWithCover{}, err
	}

	artists, err := withAlbumCovers(ctx, viewer, []models.Artist{artist})
	if err != nil {
		return ArtistWithCover{}, err
	}

	return artists[0], nil
}

// GetStandardArtists is the standard artists among the IDs that the viewer may access, in no particular order.
func GetStandardArtists(ctx context.Context, viewer Viewer, ids []string) ([]ArtistWithCover, error) {
	artists, err := getByIDs(ctx, viewer.artistsWithDetails().Scope(onlyStandardArtists), "id", ids)
	if err != nil {
		return nil, err
	}

	return withAlbumCovers(ctx, viewer, artists)
}

func FilterAccessibleArtistIDs(ctx context.Context, viewer Viewer, ids []string) ([]string, error) {
	return filterIDs(ctx, model.Query[models.Artist]().Scope(viewer.accessibleArtists), ids)
}

func GetArtistsInOrder(ctx context.Context, viewer Viewer, ids []string) ([]ArtistWithCover, error) {
	artists, err := getInOrder(ctx, viewer.artistsWithDetails(), ids, func(artist models.Artist) string { return artist.ID })
	if err != nil {
		return nil, err
	}

	return withAlbumCovers(ctx, viewer, artists)
}

func GetRandomArtists(ctx context.Context, viewer Viewer, limit int) ([]ArtistWithCover, error) {
	ids, err := viewer.albumArtists().InRandomOrder().Limit(limit).Pluck[string](ctx, "id")
	if err != nil {
		return nil, err
	}

	return GetArtistsInOrder(ctx, viewer, ids)
}

// GetMostPlayedArtists counts the viewer's plays of all the artist's songs.
func GetMostPlayedArtists(ctx context.Context, viewer Viewer, limit int) ([]ArtistWithCover, error) {
	ids, err := viewer.albumArtists().
		Select("id").
		JoinSub(viewer.playCountsBySongColumn("artist_id"), "play_counts", "play_counts.artist_id", "=", "artists.id").
		OrderByDesc("play_counts.play_count").
		OrderBy("artists.id").
		Limit(limit).
		Pluck[string](ctx, "artists.id")
	if err != nil {
		return nil, err
	}

	return GetArtistsInOrder(ctx, viewer, ids)
}

func GetRecentlyAddedArtists(ctx context.Context, viewer Viewer, limit int) ([]ArtistWithCover, error) {
	ids, err := viewer.albumArtists().OrderByDesc("created_at").OrderBy("id").Limit(limit).Pluck[string](ctx, "id")
	if err != nil {
		return nil, err
	}

	return GetArtistsInOrder(ctx, viewer, ids)
}

// FindOtherArtistWithName finds another artist by that name, ignoring case. On Koel Plus, only artists of the same
// owner count.
func FindOtherArtistWithName(ctx context.Context, artist models.Artist, name string, isPlus bool) (*models.Artist, error) {
	return optional(model.Query[models.Artist]().
		WhereRaw("LOWER(name) = LOWER(?)", name).
		WhereNe("id", artist.ID).
		When(isPlus, func(artists *model.Builder[models.Artist]) *model.Builder[models.Artist] {
			return artists.WhereEq("user_id", artist.UserID)
		}).
		First(ctx))
}

func onlyStandardArtists(artists *model.Builder[models.Artist]) *model.Builder[models.Artist] {
	return artists.WhereNotIn("name", []string{models.UnknownArtistName, models.VariousArtistName})
}

func CountArtistsOfViewer(ctx context.Context, viewer Viewer) (int, error) {
	return viewer.albumArtists().Count(ctx)
}

// albumArtists is the viewer's standard artists who have albums.
func (viewer Viewer) albumArtists() *model.Builder[models.Artist] {
	return model.Query[models.Artist]().Scope(onlyStandardArtists).Has("albums").Scope(viewer.accessibleArtists)
}

func (viewer Viewer) artistsWithDetails() *model.Builder[models.Artist] {
	return model.Query[models.Artist]().Scope(viewer.accessibleArtists).Scope(viewer.withArtistDetails)
}

// withArtistDetails loads what an artist resource shows the viewer, except for the album cover.
func (viewer Viewer) withArtistDetails(artists *model.Builder[models.Artist]) *model.Builder[models.Artist] {
	return artists.
		WithQuery("favorites", ofUser[models.Favorite](viewer.User)).
		WithQuery("ratings", ofUser[models.Rating](viewer.User))
}

// withAlbumCovers gives each artist without an image the cover of the accessible album the viewer played most, and
// of the newest among equals.
func withAlbumCovers(ctx context.Context, viewer Viewer, artists []models.Artist) ([]ArtistWithCover, error) {
	var ids []string
	for _, artist := range artists {
		if artist.Image == nil || *artist.Image == "" {
			ids = append(ids, artist.ID)
		}
	}

	covers := map[string]string{}
	for chunk := range slices.Chunk(ids, idsPerQuery) {
		found, err := getAlbumCoversByArtist(ctx, viewer, chunk)
		if err != nil {
			return nil, err
		}
		maps.Copy(covers, found)
	}

	withCovers := make([]ArtistWithCover, len(artists))
	for i, artist := range artists {
		withCovers[i].Artist = artist
		if cover, ok := covers[artist.ID]; ok {
			withCovers[i].AlbumCover = &cover
		}
	}

	return withCovers, nil
}

func getAlbumCoversByArtist(ctx context.Context, viewer Viewer, artistIDs []string) (map[string]string, error) {
	type albumCover struct {
		ArtistID string
		Cover    string
	}

	found, err := model.Query[models.Album]().
		Scope(viewer.accessibleAlbums).
		WhereIn("artist_id", artistIDs).
		WhereNe("cover", "").
		LeftJoin("songs", "songs.album_id", "=", "id").
		LeftJoinOn("interactions", func(on *db.Query) *db.Query {
			return on.WhereColumn("interactions.song_id", "=", "songs.id").WhereEq("interactions.user_id", viewer.ID)
		}).
		GroupBy("artist_id", "id", "cover", "created_at").
		OrderByRaw("COALESCE(SUM(interactions.play_count), 0) DESC").
		OrderByDesc("created_at").
		Select("artist_id", "cover").
		Get[albumCover](ctx)
	if err != nil {
		return nil, err
	}

	covers := make(map[string]string, len(found))
	for _, album := range found {
		if _, ok := covers[album.ArtistID]; !ok {
			covers[album.ArtistID] = album.Cover
		}
	}

	return covers, nil
}
