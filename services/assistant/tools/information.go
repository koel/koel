package tools

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services/encyclopedia"
	"app/services/statistics"
	"app/support"
	"app/values"
)

const topEntries = 5

type albumNameInput struct {
	Name string `json:"name" description:"The album name to look up"`
}

func (prompt *Prompt) describeAlbum(ctx context.Context, input albumNameInput) (string, error) {
	album, err := prompt.albumNamed(ctx, input.Name)
	if err != nil {
		return "", err
	}

	if album == nil {
		return fmt.Sprintf(`No album matching "%s" found in the library.`, input.Name), nil
	}

	songs, err := repositories.GetSongsOnAlbum(ctx, prompt.Viewer, *album)
	if err != nil {
		return "", err
	}

	reply := fmt.Sprintf(`"%s" by %s — %d song(s) in your library.`, album.Name(), album.Artist.Name(), len(songs))

	// The error only says that MusicBrainz was too busy to add anything.
	information, _ := encyclopedia.OfAlbum(ctx, album)
	if information == nil {
		return reply, nil
	}

	var tracks []string
	for i, track := range information.Tracks {
		tracks = append(tracks, fmt.Sprintf("%d. %s", i+1, support.ValueOf(track.Title)))
	}

	var trackListing string
	if len(tracks) > 0 {
		trackListing = "Track listing:\n" + strings.Join(tracks, "\n")
	}

	return sections(reply, models.StripTags(information.Wiki.Summary), trackListing, moreInfo(information.URL)), nil
}

func moreInfo(url *string) string {
	if support.ValueOf(url) == "" {
		return ""
	}

	return "More info: " + *url
}

type artistNameInput struct {
	Name string `json:"name" description:"The artist name to look up"`
}

func (prompt *Prompt) describeArtist(ctx context.Context, input artistNameInput) (string, error) {
	artist, err := prompt.artistNamed(ctx, input.Name)
	if err != nil {
		return "", err
	}

	if artist == nil {
		return fmt.Sprintf(`No artist matching "%s" found in the library.`, input.Name), nil
	}

	songs, err := repositories.GetSongsOfArtist(ctx, prompt.Viewer, artist.Artist)
	if err != nil {
		return "", err
	}

	reply := fmt.Sprintf(`"%s" — %d song(s) in your library.`, artist.Name(), len(songs))

	information, _ := encyclopedia.OfArtist(ctx, &artist.Artist)
	if information == nil {
		return reply, nil
	}

	var bio string
	if information.Bio.Summary != "" {
		bio = "Bio: " + models.StripTags(information.Bio.Summary)
	}

	return sections(reply, bio, moreInfo(information.URL)), nil
}

func (prompt *Prompt) describeCurrentSong(ctx context.Context, _ noInput) (string, error) {
	station, err := prompt.currentStation(ctx)
	if err != nil {
		return "", err
	}

	if station != nil {
		return fmt.Sprintf("Currently streaming radio station: **%s**\nURL: %s", station.Name, station.URL), nil
	}

	song, err := prompt.currentSong(ctx)
	if err != nil {
		return "", err
	}

	if song == nil {
		return "Nothing is currently playing.", nil
	}

	parts := []string{fmt.Sprintf("Currently playing: **%s**", song.Title())}
	add := func(label, value string) {
		if value != "" {
			parts = append(parts, label+": "+value)
		}
	}

	add("Artist", support.ValueOf(song.ArtistName))
	add("Album", support.ValueOf(song.AlbumName))
	if song.Year != nil && *song.Year != 0 {
		add("Year", fmt.Sprint(*song.Year))
	}
	add("Genre", song.Genre())

	if song.Artist != nil {
		if information, _ := encyclopedia.OfArtist(ctx, song.Artist); information != nil {
			add("\nAbout the artist", models.StripTags(information.Bio.Summary))
		}
	}

	if song.Album != nil {
		if information, _ := encyclopedia.OfAlbum(ctx, song.Album); information != nil {
			add("\nAbout the album", models.StripTags(information.Wiki.Summary))
		}
	}

	return strings.Join(parts, "\n"), nil
}

func (prompt *Prompt) currentStation(ctx context.Context) (*models.RadioStation, error) {
	if prompt.CurrentRadioStationID == "" || !prompt.Koel.UsesRadio {
		return nil, nil
	}

	return repositories.FindRadioStationForViewer(ctx, prompt.Viewer, prompt.CurrentRadioStationID)
}

type periodInput struct {
	Period enums.ListeningPeriod `json:"period,omitempty" enum:"week,month,year,all" description:"The period to look at: the last week, month, year, or all time. Default \"month\". One of: week, month, year, all"`
}

func (prompt *Prompt) describeListening(ctx context.Context, input periodInput) (string, error) {
	period := enums.PeriodMonth
	if input.Period != "" {
		period = input.Period
	}

	listening, err := statistics.ListeningOf(ctx, prompt.Viewer.User, period)
	if err != nil {
		return "", err
	}

	summary := listening.Summary
	if summary.Plays == 0 {
		return "No listening history for this period.", nil
	}

	songs, err := prompt.describeTopSongs(ctx, listening.Songs)
	if err != nil {
		return "", err
	}

	artists, err := prompt.describeTopArtists(ctx, listening.Artists)
	if err != nil {
		return "", err
	}

	albums, err := prompt.describeTopAlbums(ctx, listening.Albums)
	if err != nil {
		return "", err
	}

	genres := describeEach(top(listening.Genres), func(genre values.GenreListeningTime) string {
		return fmt.Sprintf("%s (%s)", cmp.Or(genre.Name, noGenre), duration(genre.ListeningTime))
	})

	return sections(
		fmt.Sprintf("%d play(s), %s of listening, %d different song(s) by %d artist(s).",
			summary.Plays, duration(summary.ListeningTime), summary.SongCount, summary.ArtistCount),
		list("Top songs", songs),
		list("Top artists", artists),
		list("Top albums", albums),
		list("Top genres", genres),
	), nil
}

func top[T any](entries []T) []T { return entries[:min(len(entries), topEntries)] }

func (prompt *Prompt) describeTopSongs(ctx context.Context, ranked []values.RankedPlays) ([]string, error) {
	plays := make(map[string]int64)
	var ids []string
	for _, entry := range ranked {
		plays[entry.SongID] = entry.Plays
		ids = append(ids, entry.SongID)
	}

	songs, err := repositories.GetSongsInOrder(ctx, prompt.Viewer, ids)

	return describeEach(top(songs), func(song models.Song) string {
		return fmt.Sprintf("%s by %s (%d play(s))", song.Title(), support.ValueOf(song.ArtistName), plays[song.ID])
	}), err
}

func (prompt *Prompt) describeTopArtists(ctx context.Context, ranked []values.RankedListeningTime) ([]string, error) {
	ids, listeningTimes := splitRanks(ranked)
	artists, err := repositories.GetArtistsInOrder(ctx, prompt.Viewer, ids)

	return describeEach(top(artists), func(artist repositories.ArtistWithCover) string {
		return fmt.Sprintf("%s (%s)", artist.Name(), duration(listeningTimes[artist.ID]))
	}), err
}

func (prompt *Prompt) describeTopAlbums(ctx context.Context, ranked []values.RankedListeningTime) ([]string, error) {
	ids, listeningTimes := splitRanks(ranked)
	albums, err := repositories.GetAlbumsInOrder(ctx, prompt.Viewer, ids)

	return describeEach(top(albums), func(album models.Album) string {
		return fmt.Sprintf("%s by %s (%s)", album.Name(), support.ValueOf(album.ArtistName), duration(listeningTimes[album.ID]))
	}), err
}

func splitRanks(ranked []values.RankedListeningTime) ([]string, map[string]float64) {
	var ids []string
	listeningTimes := make(map[string]float64, len(ranked))
	for _, entry := range ranked {
		ids = append(ids, entry.ID)
		listeningTimes[entry.ID] = entry.ListeningTime
	}

	return ids, listeningTimes
}
