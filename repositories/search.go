package repositories

import (
	"context"
	"slices"

	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/search"

	"app/models"
)

// FirstSearchMatches is how many of the best matches are checked for the viewer's access before asking for more. Tests
// lower it.
var FirstSearchMatches = 1000

const (
	searchMatchesGrowth = 10
	maxSearchMatches    = 100_000
	// maxLyricsCandidates is enough, since songs with neighboring words side by side come first.
	maxLyricsCandidates = 200
	maxNamesakes        = 100
)

// SearchSongs finds songs and episodes, the best matches first.
func SearchSongs(ctx context.Context, viewer Viewer, terms string, window Window) ([]models.Song, error) {
	return searchSongs(ctx, viewer, terms, model.Query[models.Song]().Scope(AccessibleSongs(viewer)), window, models.SongNameFields...)
}

// SearchInLyrics finds songs with every word of the terms anywhere in their lyrics, the best matches first.
func SearchInLyrics(ctx context.Context, viewer Viewer, terms, title string, filter SongFilterByID) ([]models.Song, error) {
	if hasDatabaseEngine(ctx) {
		return nil, nil
	}

	songs := model.Query[models.Song]().Scope(AccessibleSongs(viewer)).Scope(filter.apply)
	if title != "" {
		ids, err := searchIDs(ctx, viewer, title, songs, Window{Limit: FirstSearchMatches}, "title")
		if len(ids) == 0 {
			return nil, err
		}
		songs = songs.WhereIn("id", ids)
	}

	return searchSongs(ctx, viewer, terms, songs, Window{Limit: maxLyricsCandidates}, models.SongLyricsField)
}

func searchSongs(ctx context.Context, viewer Viewer, terms string, songs *model.Builder[models.Song], window Window, fields ...string) ([]models.Song, error) {
	ids, err := searchIDs(ctx, viewer, terms, songs, window, fields...)
	if err != nil {
		return nil, err
	}

	return GetSongsInOrder(ctx, viewer, ids)
}

// SongFilterByID keeps the songs with one of the IDs in each column, the best IDs first.
type SongFilterByID map[string][]string

func (filter SongFilterByID) apply(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
	for column, ids := range filter {
		songs = songs.WhereIn(column, ids)
	}

	return songs
}

// SearchFilteredSongs gives the best matches of the title first, or without one, the songs in the filter's order.
func SearchFilteredSongs(ctx context.Context, viewer Viewer, title string, filter SongFilterByID, limit int) ([]models.Song, error) {
	if title != "" {
		return searchSongs(ctx, viewer, title, model.Query[models.Song]().Scope(AccessibleSongs(viewer)).Scope(filter.apply), Window{Limit: limit}, "title")
	}

	return playablesWithDetails(viewer).
		Scope(filter.apply).
		InOrderOf("artist_id", anyOf(filter["artist_id"])...).
		InOrderOf("album_id", anyOf(filter["album_id"])...).
		OrderBy("album_name").
		OrderBy("album_id").
		OrderBy("disc").
		OrderBy("track").
		OrderBy("title_sort").
		OrderBy("id").
		Limit(limit).
		Get(ctx)
}

func anyOf(ids []string) []any {
	values := make([]any, len(ids))
	for i, id := range ids {
		values[i] = id
	}

	return values
}

// SearchNames finds the IDs of artists, or of albums with songs by the filter's artists.
func SearchNames(ctx context.Context, viewer Viewer, kind, name string, filter SongFilterByID) ([]string, error) {
	if kind == "artist" {
		return searchIDs(ctx, viewer, name, model.Query[models.Artist]().Scope(accessibleArtists(viewer)), Window{Limit: maxNamesakes}, "name")
	}

	albums := model.Query[models.Album]().Scope(accessibleAlbums(viewer))
	if artistIDs := filter["artist_id"]; artistIDs != nil {
		albums = albums.WhereHas("songs", func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
			return songs.WhereIn("artist_id", artistIDs)
		})
	}

	return searchIDs(ctx, viewer, name, albums, Window{Limit: maxNamesakes}, "name")
}

func SearchAlbums(ctx context.Context, viewer Viewer, terms string, favoritesOnly bool, window Window) ([]models.Album, error) {
	albums := model.Query[models.Album]().Scope(accessibleAlbums(viewer))
	if favoritesOnly {
		albums = albums.WhereHas("favorites", ofUser[models.Favorite](viewer.User))
	}

	ids, err := searchIDs(ctx, viewer, terms, albums, window)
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

	ids, err := searchIDs(ctx, viewer, terms, artists, Window{Limit: limit})
	if err != nil {
		return nil, err
	}

	return GetArtistsInOrder(ctx, viewer, ids)
}

func SearchArtistsWithAlbumCounts(ctx context.Context, viewer Viewer, terms string, window Window) ([]ArtistWithAlbumCount, error) {
	ids, err := searchIDs(ctx, viewer, terms, model.Query[models.Artist]().Scope(accessibleArtists(viewer)), window)
	if err != nil {
		return nil, err
	}

	return viewer.getArtistsWithAlbumCounts(ctx, ids)
}

// SearchPodcasts finds podcasts the viewer subscribes to.
func SearchPodcasts(ctx context.Context, viewer Viewer, terms string, limit int) ([]models.PodcastSubscription, error) {
	podcasts := model.Query[models.Podcast]().WhereExists(subscriptionToPodcast(viewer.User))
	ids, err := searchIDs(ctx, viewer, terms, podcasts, Window{Limit: limit})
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
	ids, err := searchIDs(ctx, viewer, terms, stations, Window{Limit: limit})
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

// hasDatabaseEngine reports whether searches read the tables, which takes no options.
func hasDatabaseEngine(ctx context.Context) bool { return config.From(ctx).Search.Engine == "database" }

// searchIDs is the IDs of the accessible rows that match best, in all fields unless some are named. While they don't
// fill the window, it asks for more matches, as the best ones may all be others'.
func searchIDs[T any](ctx context.Context, viewer Viewer, terms string, accessible *model.Builder[T], window Window, fields ...string) ([]string, error) {
	if window.Limit == 0 {
		return nil, nil
	}

	needed := window.Offset + window.Limit
	most := mostSearchMatches(ctx)

	var ids []string
	for checked, limit := 0, FirstSearchMatches; ; limit *= searchMatchesGrowth {
		matches, err := findMatches[T](ctx, viewer.OrganizationID, terms, limit, fields...)
		if err != nil {
			return nil, err
		}

		found, err := filterIDs(ctx, accessible, matches[min(checked, len(matches)):])
		if err != nil {
			return nil, err
		}
		ids = append(ids, found...)

		if len(ids) >= needed || len(matches) < limit || limit >= most {
			break
		}
		checked = len(matches)
	}
	ids = ids[min(window.Offset, len(ids)):]

	return ids[:min(window.Limit, len(ids))], nil
}

// mostSearchMatches is the first matches only for Meilisearch and Algolia, which don't give more than 1,000.
func mostSearchMatches(ctx context.Context) int {
	switch config.From(ctx).Search.Engine {
	case "bleve", "database":
		return maxSearchMatches
	default:
		return FirstSearchMatches
	}
}

func findMatches[T any](ctx context.Context, organizationID, terms string, limit int, fields ...string) ([]string, error) {
	query := search.Query[T](terms).Limit(limit)
	if _, isPodcast := any(new(T)).(*models.Podcast); !isPodcast && config.From(ctx).Search.Engine == "bleve" {
		query = query.WhereIn("organization_id", []any{organizationID, models.EveryOrganization})
	}
	if len(fields) > 0 && !hasDatabaseEngine(ctx) {
		query = query.Options(map[string]any{models.SearchedFields: fields})
	}

	keys, err := query.Keys(ctx)
	ids := make([]string, len(keys))
	for i, key := range keys {
		ids[i], _ = key.(string)
	}

	return ids, err
}
