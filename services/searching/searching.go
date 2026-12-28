// Package searching finds what a user may see by its name.
package searching

import (
	"context"
	"slices"

	laravel "go.laravel.com"

	"app/models"
	"app/repositories"
	"app/services/searchindex"
)

const (
	excerptLimit     = 6
	maxLyricsMatches = 5
)

// Excerpt is the best few matches of each kind.
type Excerpt struct {
	Songs         []models.Song
	Artists       []repositories.ArtistWithCover
	Albums        []models.Album
	Podcasts      []models.PodcastSubscription
	RadioStations []models.RadioStation
	LyricsMatches []models.Song
}

// SearchSongs searches the fields in the terms, such as artist:, or else the terms as they are.
func SearchSongs(ctx context.Context, viewer repositories.Viewer, terms string, limit int) ([]models.Song, error) {
	found, terms, err := searchFields(ctx, viewer, terms, limit)
	if terms == "" {
		return found.Songs, err
	}

	songs, err := repositories.SearchSongs(ctx, viewer, terms, repositories.Window{Limit: limit})
	if err != nil {
		return nil, err
	}

	return addTaggedSongs(ctx, viewer, terms, songs, limit)
}

// SearchExcerpt searches the fields in the terms, such as artist:, or else the terms as they are. It leaves out a kind
// whose search fails, and reports why.
func SearchExcerpt(ctx context.Context, viewer repositories.Viewer, terms string) Excerpt {
	found, terms, err := searchFields(ctx, viewer, terms, excerptLimit)
	if err != nil {
		laravel.Report(ctx, err)
	}
	if terms == "" {
		return found
	}

	var excerpt Excerpt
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

	if err = addTaggedItems(ctx, viewer, terms, &excerpt); err != nil {
		laravel.Report(ctx, err)
	}

	if searchindex.HasSeveralWords(terms) {
		excerpt.LyricsMatches, err = searchLyrics(ctx, viewer, terms, "", repositories.SongFilterByID{}, excerpt.Songs, maxLyricsMatches)
		if err != nil {
			laravel.Report(ctx, err)
		}
	}

	return excerpt
}

// searchLyrics leaves out the songs that are shown already.
func searchLyrics(ctx context.Context, viewer repositories.Viewer, terms, title string, filter repositories.SongFilterByID, shown []models.Song, limit int) ([]models.Song, error) {
	phrase, err := searchindex.PhraseOf(terms)
	if err != nil {
		return nil, err
	}

	var matches []models.Song
	songs, err := repositories.SearchInLyrics(ctx, viewer, terms, title, filter)
	for _, song := range songs {
		isShown := slices.ContainsFunc(shown, func(other models.Song) bool { return other.ID == song.ID })
		if isShown || len(matches) == limit {
			continue
		}

		if phrase.IsIn(song.LyricsText()) {
			matches = append(matches, song)
		}
	}

	return matches, err
}
