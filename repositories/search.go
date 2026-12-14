package repositories

import (
	"context"
	"slices"

	"go.laravel.com/model"
	"go.laravel.com/search"

	"app/models"
)

// maxSearchCandidates is how many of the best matches are checked for the viewer's access.
const maxSearchCandidates = 1000

// SearchSongs finds songs and episodes, the best matches first.
func SearchSongs(ctx context.Context, viewer Viewer, terms string, window Window) ([]models.Song, error) {
	ids, err := searchIDs(ctx, terms, model.Query[models.Song]().Scope(accessibleSongs(viewer)), window)
	if err != nil {
		return nil, err
	}

	return GetSongsInOrder(ctx, viewer, ids)
}

func SearchAlbums(ctx context.Context, viewer Viewer, terms string, favoritesOnly bool, window Window) ([]models.Album, error) {
	albums := model.Query[models.Album]().Scope(accessibleAlbums(viewer))
	if favoritesOnly {
		albums = albums.WhereHas("favorites", ofUser[models.Favorite](viewer.User))
	}

	ids, err := searchIDs(ctx, terms, albums, window)
	if err != nil {
		return nil, err
	}

	return GetAlbumsInOrder(ctx, viewer, ids)
}

func SearchArtists(ctx context.Context, viewer Viewer, terms string, favoritesOnly bool, limit int) ([]ArtistWithCover, error) {
	artists := model.Query[models.Artist]().Scope(accessibleArtists(viewer))
	if favoritesOnly {
		artists = artists.WhereHas("favorites", ofUser[models.Favorite](viewer.User))
	}

	ids, err := searchIDs(ctx, terms, artists, Window{Limit: limit})
	if err != nil {
		return nil, err
	}

	return GetArtistsInOrder(ctx, viewer, ids)
}

func SearchArtistsWithAlbumCounts(ctx context.Context, viewer Viewer, terms string, window Window) ([]ArtistWithAlbumCount, error) {
	ids, err := searchIDs(ctx, terms, model.Query[models.Artist]().Scope(accessibleArtists(viewer)), window)
	if err != nil {
		return nil, err
	}

	return viewer.getArtistsWithAlbumCounts(ctx, ids)
}

// SearchPodcasts finds podcasts the viewer subscribes to.
func SearchPodcasts(ctx context.Context, viewer Viewer, terms string, limit int) ([]models.PodcastSubscription, error) {
	podcasts := model.Query[models.Podcast]().WhereExists(subscriptionToPodcast(viewer.User))
	ids, err := searchIDs(ctx, terms, podcasts, Window{Limit: limit})
	if err != nil {
		return nil, err
	}

	found, err := getByIDs(ctx, subscriptionsWithDetails(viewer), "podcast_id", ids)
	slices.SortFunc(found, func(a, b models.PodcastSubscription) int {
		return slices.Index(ids, a.PodcastID) - slices.Index(ids, b.PodcastID)
	})

	return found, err
}

func SearchRadioStations(ctx context.Context, viewer Viewer, terms string, limit int) ([]models.RadioStation, error) {
	stations := model.Query[models.RadioStation]().Scope(accessibleRadioStations(viewer))
	ids, err := searchIDs(ctx, terms, stations, Window{Limit: limit})
	if err != nil {
		return nil, err
	}

	return getInOrder(ctx, stations.WithQuery("favorites", ofUser[models.Favorite](viewer.User)), ids,
		func(station models.RadioStation) string { return station.ID })
}

// TrySearching fails when the search engine doesn't answer.
func TrySearching(ctx context.Context) error {
	_, err := search.Query[models.Song]("foo").Limit(1).Keys(ctx)

	return err
}

// searchIDs is the IDs of the accessible rows that match best.
func searchIDs[T any](ctx context.Context, terms string, accessible *model.Builder[T], window Window) ([]string, error) {
	if window.Limit == 0 {
		return nil, nil
	}

	keys, err := search.Query[T](terms).Limit(maxSearchCandidates).Keys(ctx)
	if err != nil {
		return nil, err
	}

	matches := make([]string, len(keys))
	for i, key := range keys {
		matches[i], _ = key.(string)
	}

	ids, err := filterIDs(ctx, accessible, matches)
	if err != nil {
		return nil, err
	}
	ids = ids[min(window.Offset, len(ids)):]

	return ids[:min(window.Limit, len(ids))], nil
}
