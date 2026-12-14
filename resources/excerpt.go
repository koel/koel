package resources

import "app/services/searching"

type ExcerptResource struct {
	Songs         []SongResource         `json:"songs"`
	Artists       []ArtistResource       `json:"artists"`
	Albums        []AlbumResource        `json:"albums"`
	Podcasts      []PodcastResource      `json:"podcasts"`
	RadioStations []RadioStationResource `json:"radio_stations"`
	LyricsMatches []SongResource         `json:"lyrics_matches"`
}

func Excerpt(excerpt searching.Excerpt, view View) (ExcerptResource, error) {
	artists, err := Artists(excerpt.Artists, view)
	if err != nil {
		return ExcerptResource{}, err
	}

	albums, err := Albums(excerpt.Albums, view)
	if err != nil {
		return ExcerptResource{}, err
	}

	stations, err := RadioStations(excerpt.RadioStations, view)

	return ExcerptResource{
		Songs:         Songs(excerpt.Songs, view),
		Artists:       artists,
		Albums:        albums,
		Podcasts:      Podcasts(excerpt.Podcasts),
		RadioStations: stations,
		LyricsMatches: Songs(excerpt.LyricsMatches, view),
	}, err
}
