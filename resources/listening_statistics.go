package resources

import (
	"app/models"
	"app/repositories"
	"app/services/statistics"
	"app/values"
)

type ListeningStatisticsResource struct {
	Summary         values.ListeningSummary     `json:"summary"`
	TopSongs        []TopSong                   `json:"top_songs"`
	TopArtists      []TopArtist                 `json:"top_artists"`
	TopAlbums       []TopAlbum                  `json:"top_albums"`
	TopGenres       []values.GenreListeningTime `json:"top_genres"`
	HourlyListening []values.HourListening      `json:"hourly_listening"`
	PreviousSummary *values.ListeningSummary    `json:"previous_summary"`
	Discoveries     *values.Discoveries         `json:"discoveries"`
	Streak          values.ListeningStreak      `json:"streak"`
}

type TopSong struct {
	Plays int64        `json:"plays"`
	Song  SongResource `json:"song"`
}

type TopArtist struct {
	ListeningTime float64        `json:"listening_time"`
	Artist        ArtistResource `json:"artist"`
	AlbumCover    *string        `json:"album_cover"`
}

type TopAlbum struct {
	ListeningTime float64       `json:"listening_time"`
	Album         AlbumResource `json:"album"`
}

// TopItems is the songs, artists and albums the statistics name, as far as the viewer still sees them.
type TopItems struct {
	Songs   []models.Song
	Artists []repositories.ArtistWithCover
	Albums  []models.Album
}

func ListeningStatistics(
	listening statistics.Listening,
	items TopItems,
	streak values.ListeningStreak,
	view View,
) (ListeningStatisticsResource, error) {
	artists, err := Artists(items.Artists, view)
	if err != nil {
		return ListeningStatisticsResource{}, err
	}

	albums, err := Albums(items.Albums, view)
	if err != nil {
		return ListeningStatisticsResource{}, err
	}

	plays := make(map[string]int64, len(listening.Songs))
	for _, ranked := range listening.Songs {
		plays[ranked.SongID] = ranked.Plays
	}
	artistTimes, albumTimes := timesByID(listening.Artists), timesByID(listening.Albums)

	return ListeningStatisticsResource{
		Summary: listening.Summary,
		TopSongs: mapTo(items.Songs, func(song models.Song) TopSong {
			return TopSong{Plays: plays[song.ID], Song: Song(song, view)}
		}),
		TopArtists: mapTo(artists, func(artist ArtistResource) TopArtist {
			return TopArtist{
				ListeningTime: artistTimes[artist.ID],
				Artist:        artist,
				AlbumCover:    view.imageURL(new(listening.AlbumCovers[artist.ID])),
			}
		}),
		TopAlbums: mapTo(albums, func(album AlbumResource) TopAlbum {
			return TopAlbum{ListeningTime: albumTimes[album.ID], Album: album}
		}),
		TopGenres:       listening.Genres,
		HourlyListening: listening.Hours,
		PreviousSummary: listening.PreviousSummary,
		Discoveries:     listening.Discoveries,
		Streak:          streak,
	}, nil
}

func timesByID(ranked []values.RankedListeningTime) map[string]float64 {
	times := make(map[string]float64, len(ranked))
	for _, item := range ranked {
		times[item.ID] = item.ListeningTime
	}

	return times
}
