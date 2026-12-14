package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// ArtistWithAlbumCount has the cover of some album to show for an artist without an image.
type ArtistWithAlbumCount struct {
	models.Artist
	AlbumCount int64
	HasCover   bool
}

type albumTotals struct {
	ArtistID   string
	AlbumCount int64
	Cover      *string
}

// GetAlbumArtistsWithAppearances is every standard artist with albums, by name. Their album counts include the albums
// of others that they appear on.
func GetAlbumArtistsWithAppearances(ctx context.Context, viewer Viewer) ([]ArtistWithAlbumCount, error) {
	ids, err := viewer.albumArtists().OrderBy("name").OrderBy("id").Pluck[string](ctx, "id")
	if err != nil {
		return nil, err
	}

	artists, err := viewer.getArtistsWithAlbumCounts(ctx, ids)
	if err != nil {
		return nil, err
	}

	appearances, err := viewer.countAppearances(ctx, artists)
	for i := range artists {
		artists[i].AlbumCount += appearances[artists[i].ID]
	}

	return artists, err
}

func GetAlbumArtistsInWindow(ctx context.Context, viewer Viewer, window Window) ([]ArtistWithAlbumCount, error) {
	ids, err := getIDsInWindow(ctx, viewer.albumArtists().OrderBy("name").Select("id"), "artists.id", window)
	if err != nil {
		return nil, err
	}

	return viewer.getArtistsWithAlbumCounts(ctx, ids)
}

func GetArtistWithAlbumCount(ctx context.Context, viewer Viewer, id string) (ArtistWithAlbumCount, error) {
	artists, err := viewer.getArtistsWithAlbumCounts(ctx, []string{id})
	if err != nil {
		return ArtistWithAlbumCount{}, err
	}

	if len(artists) == 0 {
		return ArtistWithAlbumCount{}, &ModelNotFoundError{model: "Artist"}
	}

	return artists[0], nil
}

// GetFavoriteArtists is in the order the viewer arranged them.
func GetFavoriteArtists(ctx context.Context, viewer Viewer) ([]ArtistWithAlbumCount, error) {
	ids, err := model.Query[models.Artist]().
		Scope(viewer.accessibleArtists).
		Scope(onlyStandardArtists).
		WhereHas("favorites", ofUser[models.Favorite](viewer.User)).
		OrderBySub(viewer.favoriteOf[models.Artist]("artists.id").Select("favorites.position")).
		OrderBy("id").
		Pluck[string](ctx, "id")
	if err != nil {
		return nil, err
	}

	return viewer.getArtistsWithAlbumCounts(ctx, ids)
}

func (viewer Viewer) getArtistsWithAlbumCounts(ctx context.Context, ids []string) ([]ArtistWithAlbumCount, error) {
	artists, err := getInOrder(ctx, viewer.artistsWithDetails(), ids, func(artist models.Artist) string { return artist.ID })
	if err != nil {
		return nil, err
	}

	totals := make(map[string]albumTotals, len(artists))
	for chunk := range chunksOfIDs(artists, func(artist models.Artist) string { return artist.ID }) {
		found, err := model.Query[models.Album]().
			Scope(viewer.accessibleAlbums).
			WhereIn("artist_id", chunk).
			GroupBy("artist_id").
			Select("artist_id").
			SelectRaw("COUNT(*) AS album_count, MAX(cover) AS cover").
			Get[albumTotals](ctx)
		if err != nil {
			return nil, err
		}

		for _, total := range found {
			totals[total.ArtistID] = total
		}
	}

	counted := make([]ArtistWithAlbumCount, len(artists))
	for i, artist := range artists {
		total := totals[artist.ID]
		counted[i] = ArtistWithAlbumCount{
			Artist:     artist,
			AlbumCount: total.AlbumCount,
			HasCover:   isFilled(artist.Image) || isFilled(total.Cover),
		}
	}

	return counted, nil
}

func isFilled(text *string) bool {
	return text != nil && *text != ""
}

// countAppearances counts, by artist, the albums of other artists with a song of theirs.
func (viewer Viewer) countAppearances(ctx context.Context, artists []ArtistWithAlbumCount) (map[string]int64, error) {
	counts := make(map[string]int64, len(artists))
	for chunk := range chunksOfIDs(artists, func(artist ArtistWithAlbumCount) string { return artist.ID }) {
		found, err := model.Query[models.Album]().
			Scope(viewer.accessibleAlbums).
			Join("songs as appearances", "appearances.album_id", "=", "id").
			WhereIn("appearances.artist_id", chunk).
			WhereColumn("appearances.artist_id", "!=", "albums.artist_id").
			GroupBy("appearances.artist_id").
			Select("appearances.artist_id").
			SelectRaw("COUNT(DISTINCT albums.id) AS album_count").
			Get[albumTotals](ctx)
		if err != nil {
			return nil, err
		}

		for _, total := range found {
			counts[total.ArtistID] = total.AlbumCount
		}
	}

	return counts, nil
}
