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
	LyricsMatches []LyricsMatch
}

// LyricsMatch is a song with the line of its lyrics that was searched for.
type LyricsMatch struct {
	Song models.Song
	Line string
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

	if excerpt.LyricsMatches, err = searchLyrics(ctx, viewer, terms, excerpt.Songs); err != nil {
		laravel.Report(ctx, err)
	}

	return excerpt
}

// searchLyrics leaves out the songs that are shown already, and takes at least two words.
func searchLyrics(ctx context.Context, viewer repositories.Viewer, terms string, shown []models.Song) ([]LyricsMatch, error) {
	if !searchindex.HasSeveralWords(terms) {
		return nil, nil
	}

	phrase, err := searchindex.PhraseOf(terms)
	if err != nil {
		return nil, err
	}

	var matches []LyricsMatch
	songs, err := repositories.SearchInLyrics(ctx, viewer, terms)
	for _, song := range songs {
		isShown := slices.ContainsFunc(shown, func(other models.Song) bool { return other.ID == song.ID })
		if isShown || len(matches) == maxLyricsMatches {
			continue
		}

		if line := phrase.FindIn(song.LyricsLines()); line != "" {
			matches = append(matches, LyricsMatch{Song: song, Line: line})
		}
	}

	return matches, err
}
