package tools

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/str"

	"app/models"
	"app/repositories"
	"app/services/library"
	"app/support"
	"app/values"
)

const (
	mostFound = 25
	noGenre   = "No genre"
)

func (prompt *Prompt) albumNamed(ctx context.Context, name string) (*models.Album, error) {
	return first(repositories.SearchAlbums(ctx, prompt.Viewer, name, false, repositories.Window{Limit: 1}))
}

func (prompt *Prompt) artistNamed(ctx context.Context, name string) (*repositories.ArtistWithCover, error) {
	return first(repositories.SearchArtists(ctx, prompt.Viewer, name, false, 1))
}

type findInput struct {
	Type     string `json:"type" enum:"songs,albums,artists" description:"What to list: songs, albums or artists"`
	Query    string `json:"query,omitempty" description:"Search keywords, such as an artist name, album name or song title"`
	FromYear int64  `json:"from_year,omitempty" description:"Albums only: the first release year to include"`
	ToYear   int64  `json:"to_year,omitempty" description:"Albums only: the last release year to include"`
}

func (prompt *Prompt) findInLibrary(ctx context.Context, input findInput) (string, error) {
	lines, err := prompt.listMatches(ctx, input)
	if err != nil {
		return "", err
	}

	if len(lines) == 0 {
		return "Nothing in the library matches.", nil
	}

	reply := fmt.Sprintf("Found %d result(s):\n- %s", len(lines), strings.Join(lines, "\n- "))
	if len(lines) == mostFound {
		reply += fmt.Sprintf("\n\nOnly the first %d are listed; there may be more.", mostFound)
	}

	return reply, nil
}

func (prompt *Prompt) listMatches(ctx context.Context, input findInput) ([]string, error) {
	switch input.Type {
	case "albums":
		return prompt.listAlbums(ctx, input)
	case "artists":
		return prompt.listArtists(ctx, input.Query)
	}

	if input.Query == "" {
		return nil, nil
	}

	songs, err := repositories.SearchSongs(ctx, prompt.Viewer, input.Query, repositories.Window{Limit: mostFound})

	return describeEach(songs, func(song models.Song) string {
		return fmt.Sprintf("%s by %s, on %s", song.Title(), support.ValueOf(song.ArtistName), support.ValueOf(song.AlbumName))
	}), err
}

func (prompt *Prompt) listArtists(ctx context.Context, query string) ([]string, error) {
	if query == "" {
		return nil, nil
	}

	artists, err := repositories.SearchArtists(ctx, prompt.Viewer, query, false, mostFound)

	return describeEach(artists, func(artist repositories.ArtistWithCover) string { return artist.Name() }), err
}

func (prompt *Prompt) listAlbums(ctx context.Context, input findInput) ([]string, error) {
	firstYear, lastYear, hasYears := input.years()
	var albums []models.Album
	var err error

	switch {
	case input.Query == "" && !hasYears:
		return nil, nil
	case input.Query == "":
		albums, err = repositories.GetAlbumsFromYears(ctx, prompt.Viewer, firstYear, lastYear, mostFound)
	case !hasYears:
		albums, err = repositories.SearchAlbums(ctx, prompt.Viewer, input.Query, false, repositories.Window{Limit: mostFound})
	default:
		albums, err = repositories.SearchAlbums(ctx, prompt.Viewer, input.Query, false, repositories.Window{Limit: mostSongs})
		albums = slices.DeleteFunc(albums, func(album models.Album) bool {
			return album.Year == nil || *album.Year < firstYear || *album.Year > lastYear
		})
		albums = albums[:min(len(albums), mostFound)]
	}

	return describeEach(albums, func(album models.Album) string {
		line := fmt.Sprintf("%s by %s", album.Name(), support.ValueOf(album.ArtistName))
		if album.Year != nil && *album.Year != 0 {
			line += fmt.Sprintf(" (%d)", *album.Year)
		}

		return line
	}), err
}

// years takes one year alone as both ends.
func (input findInput) years() (firstYear, lastYear int64, ok bool) {
	if input.FromYear == 0 && input.ToYear == 0 {
		return 0, 0, false
	}

	from, to := input.FromYear, input.ToYear
	if from == 0 {
		from = to
	}
	if to == 0 {
		to = from
	}

	return min(from, to), max(from, to), true
}

func describeEach[T any](items []T, describe func(T) string) []string {
	lines := make([]string, len(items))
	for i, item := range items {
		lines[i] = describe(item)
	}

	return lines
}

type noInput struct{}

func (prompt *Prompt) describeLibrary(ctx context.Context, _ noInput) (string, error) {
	count, err := library.SongCount(ctx, prompt.Viewer)
	if err != nil {
		return "", err
	}

	if count == 0 {
		return "The library has no songs yet.", nil
	}

	length, err := library.SongLength(ctx, prompt.Viewer)
	if err != nil {
		return "", err
	}

	genres, err := library.GenreSummaries(ctx, prompt.Viewer)
	if err != nil {
		return "", err
	}

	genres = slices.Clone(genres)
	slices.SortStableFunc(genres, func(a, b values.GenreSummary) int { return b.SongCount - a.SongCount })
	lines := describeEach(genres[:min(len(genres), 10)], func(genre values.GenreSummary) string {
		return fmt.Sprintf("%s: %d song(s)", cmp.Or(genre.Name, noGenre), genre.SongCount)
	})

	return sections(
		fmt.Sprintf("%d song(s), %s of music in total.", count, duration(length)),
		list("Biggest genres", lines),
	), nil
}

// list is empty without lines.
func list(heading string, lines []string) string {
	if len(lines) == 0 {
		return ""
	}

	return heading + ":\n- " + strings.Join(lines, "\n- ")
}

func sections(texts ...string) string {
	return strings.Join(slices.DeleteFunc(texts, func(text string) bool { return text == "" }), "\n\n")
}

var durationUnits = []struct {
	name    string
	seconds int64
}{
	{"year", 12 * 4 * 7 * 24 * 3600},
	{"month", 4 * 7 * 24 * 3600},
	{"week", 7 * 24 * 3600},
	{"day", 24 * 3600},
	{"hour", 3600},
	{"minute", 60},
	{"second", 1},
}

// duration names the two largest units, as in "3 days 4 hours", where a month is four weeks.
func duration(seconds float64) string {
	remaining := int64(seconds)
	var parts []string
	for _, unit := range durationUnits {
		count := remaining / unit.seconds
		remaining %= unit.seconds
		if count > 0 && len(parts) < 2 {
			parts = append(parts, strconv.FormatInt(count, 10)+" "+str.Plural(unit.name, int(count)))
		}
	}

	if len(parts) == 0 {
		return "0 seconds"
	}

	return strings.Join(parts, " ")
}
