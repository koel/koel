// Package searching finds what a user may see by its name.
package searching

import (
	"context"

	laravel "go.laravel.com"

	"app/models"
	"app/repositories"
)

const excerptLimit = 6

// Excerpt is the best few matches of each kind.
type Excerpt struct {
	Songs         []models.Song
	Artists       []repositories.ArtistWithCover
	Albums        []models.Album
	Podcasts      []models.PodcastSubscription
	RadioStations []models.RadioStation
}

// SearchExcerpt leaves out a kind whose search fails, and reports why.
func SearchExcerpt(ctx context.Context, viewer repositories.Viewer, terms string) Excerpt {
	var excerpt Excerpt
	var err error

	if excerpt.Songs, err = repositories.SearchSongs(ctx, viewer, terms, repositories.Window{Limit: excerptLimit}); err != nil {
		laravel.Report(ctx, err)
	}

	if excerpt.Artists, err = repositories.SearchArtists(ctx, viewer, terms, false, excerptLimit); err != nil {
		laravel.Report(ctx, err)
	}

	if excerpt.Albums, err = repositories.SearchAlbums(ctx, viewer, terms, false, repositories.Window{Limit: excerptLimit}); err != nil {
		laravel.Report(ctx, err)
	}

	if excerpt.Podcasts, err = repositories.SearchPodcasts(ctx, viewer, terms, excerptLimit); err != nil {
		laravel.Report(ctx, err)
	}

	if excerpt.RadioStations, err = repositories.SearchRadioStations(ctx, viewer, terms, excerptLimit); err != nil {
		laravel.Report(ctx, err)
	}

	return excerpt
}
