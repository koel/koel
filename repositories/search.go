package repositories

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/search"

	"app/models"
)

// maxSearchCandidates is how many of the best matches are checked for the viewer's access.
const maxSearchCandidates = 1000

// SearchSongs finds songs and episodes, the best matches first.
func SearchSongs(ctx context.Context, viewer Viewer, terms string, limit int) ([]models.Song, error) {
	ids, err := searchIDs(ctx, terms, model.Query[models.Song]().Scope(viewer.accessibleSongs), limit)
	if err != nil {
		return nil, err
	}

	return GetSongsInOrder(ctx, viewer, ids)
}

func SearchAlbums(ctx context.Context, viewer Viewer, terms string, favoritesOnly bool, limit int) ([]models.Album, error) {
	albums := model.Query[models.Album]().Scope(viewer.accessibleAlbums)
	if favoritesOnly {
		albums = albums.WhereHas("favorites", ofUser[models.Favorite](viewer.User))
	}

	ids, err := searchIDs(ctx, terms, albums, limit)
	if err != nil {
		return nil, err
	}

	return GetAlbumsInOrder(ctx, viewer, ids)
}

func SearchArtists(ctx context.Context, viewer Viewer, terms string, favoritesOnly bool, limit int) ([]ArtistWithCover, error) {
	artists := model.Query[models.Artist]().Scope(viewer.accessibleArtists)
	if favoritesOnly {
		artists = artists.WhereHas("favorites", ofUser[models.Favorite](viewer.User))
	}

	ids, err := searchIDs(ctx, terms, artists, limit)
	if err != nil {
		return nil, err
	}

	return GetArtistsInOrder(ctx, viewer, ids)
}

// SearchPodcasts finds podcasts the viewer subscribes to.
func SearchPodcasts(ctx context.Context, viewer Viewer, terms string, limit int) ([]models.PodcastSubscription, error) {
	subscriptions := db.Table("podcast_user").
		WhereColumn("podcast_user.podcast_id", "=", "podcasts.id").
		WhereEq("podcast_user.user_id", viewer.ID)

	ids, err := searchIDs(ctx, terms, model.Query[models.Podcast]().WhereExists(subscriptions), limit)
	if err != nil {
		return nil, err
	}

	found, err := getByIDs(ctx, viewer.subscriptionsWithDetails(), "podcast_id", ids)
	slices.SortFunc(found, func(a, b models.PodcastSubscription) int {
		return slices.Index(ids, a.PodcastID) - slices.Index(ids, b.PodcastID)
	})

	return found, err
}

func SearchRadioStations(ctx context.Context, viewer Viewer, terms string, limit int) ([]models.RadioStation, error) {
	stations := model.Query[models.RadioStation]().Scope(viewer.accessibleRadioStations)
	ids, err := searchIDs(ctx, terms, stations, limit)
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
func searchIDs[T any](ctx context.Context, terms string, accessible *model.Builder[T], limit int) ([]string, error) {
	keys, err := search.Query[T](terms).Limit(maxSearchCandidates).Keys(ctx)
	if err != nil {
		return nil, err
	}

	isAccessible := make(map[any]bool, len(keys))
	for chunk := range slices.Chunk(keys, idsPerQuery) {
		ids, err := accessible.WhereIn("id", chunk).Pluck[string](ctx, "id")
		if err != nil {
			return nil, err
		}

		for _, id := range ids {
			isAccessible[id] = true
		}
	}

	var ids []string
	for _, key := range keys {
		if id, _ := key.(string); isAccessible[id] && len(ids) < limit {
			ids = append(ids, id)
		}
	}

	return ids, nil
}
