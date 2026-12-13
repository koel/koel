// Package overview answers with the lists of the home screen.
package overview

import (
	"context"

	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/resources"
	"app/services"
)

const (
	songCount            = 6
	otherCount           = 15
	similarSongSeedCount = 5
)

func Index(r *web.Request) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	recentlyPlayed, err := repositories.GetRecentlyPlayedSongs(r, view.Viewer, songCount)
	if err != nil {
		return web.Fail(err)
	}

	seeds := recentlyPlayed[:min(len(recentlyPlayed), similarSongSeedCount)]
	similar, err := repositories.GetSongsSimilarTo(r, view.Viewer, seeds, songCount)
	if err != nil {
		return web.Fail(err)
	}

	lists := listReader{ctx: r, view: view}
	overview := resources.OverviewResource{
		MostPlayedAlbums:     lists.albums(repositories.GetMostPlayedAlbums),
		MostPlayedArtists:    lists.artists(repositories.GetMostPlayedArtists),
		MostPlayedSongs:      lists.songs(repositories.GetMostPlayedSongs),
		RandomAlbums:         lists.albums(repositories.GetRandomAlbums),
		RandomArtists:        lists.artists(repositories.GetRandomArtists),
		RecentlyAddedAlbums:  lists.albums(repositories.GetRecentlyAddedAlbums),
		RecentlyAddedArtists: lists.artists(repositories.GetRecentlyAddedArtists),
		RecentlyAddedSongs:   lists.songs(repositories.GetRecentlyAddedSongs),
		RecentlyPlayedSongs:  resources.Songs(recentlyPlayed, view),
		LeastPlayedSongs:     lists.songs(repositories.GetLeastPlayedSongs),
		RandomSongs:          lists.songs(repositories.GetRandomSongs),
		SimilarSongs:         resources.Songs(similar, view),
	}
	if services.From(r).Koel.UsesPodcasts {
		overview.RecentlyAddedEpisodes = lists.songs(repositories.GetNewestEpisodes)
		overview.RecentlySubscribedPodcasts = lists.podcasts(repositories.GetRecentPodcastSubscriptions)
	}
	if services.From(r).Koel.UsesRadio {
		overview.RecentlyAddedRadioStations = lists.radioStations(repositories.GetRecentRadioStations)
	}

	if lists.err != nil {
		return web.Fail(lists.err)
	}

	return web.JSON(overview)
}

type listGetter[T any] func(ctx context.Context, viewer repositories.Viewer, limit int) ([]T, error)

// listReader reads one list after the other, until one fails.
type listReader struct {
	ctx  context.Context
	view resources.View
	err  error
}

func (lists *listReader) songs(get listGetter[models.Song]) []resources.SongResource {
	return readList(lists, get, songCount, func(songs []models.Song, view resources.View) ([]resources.SongResource, error) {
		return resources.Songs(songs, view), nil
	})
}

func (lists *listReader) albums(get listGetter[models.Album]) []resources.AlbumResource {
	return readList(lists, get, otherCount, resources.Albums)
}

func (lists *listReader) artists(get listGetter[repositories.ArtistWithCover]) []resources.ArtistResource {
	return readList(lists, get, otherCount, resources.Artists)
}

func (lists *listReader) podcasts(get listGetter[models.PodcastSubscription]) []resources.PodcastResource {
	return readList(lists, get, otherCount, func(subscriptions []models.PodcastSubscription, _ resources.View) ([]resources.PodcastResource, error) {
		return resources.Podcasts(subscriptions), nil
	})
}

func (lists *listReader) radioStations(get listGetter[models.RadioStation]) []resources.RadioStationResource {
	return readList(lists, get, otherCount, resources.RadioStations)
}

func readList[T, R any](lists *listReader, get listGetter[T], limit int, resource func([]T, resources.View) ([]R, error)) []R {
	if lists.err != nil {
		return nil
	}

	items, err := get(lists.ctx, lists.view.Viewer, limit)
	if err != nil {
		lists.err = err

		return nil
	}

	data, err := resource(items, lists.view)
	lists.err = err

	return data
}
