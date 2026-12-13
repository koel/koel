package resources

// OverviewResource is everything the home screen shows.
type OverviewResource struct {
	MostPlayedAlbums           []AlbumResource        `json:"most_played_albums"`
	MostPlayedArtists          []ArtistResource       `json:"most_played_artists"`
	MostPlayedSongs            []SongResource         `json:"most_played_songs"`
	RandomAlbums               []AlbumResource        `json:"random_albums"`
	RandomArtists              []ArtistResource       `json:"random_artists"`
	RecentlyAddedAlbums        []AlbumResource        `json:"recently_added_albums"`
	RecentlyAddedArtists       []ArtistResource       `json:"recently_added_artists"`
	RecentlyAddedSongs         []SongResource         `json:"recently_added_songs"`
	RecentlyAddedEpisodes      []SongResource         `json:"recently_added_episodes"`
	RecentlySubscribedPodcasts []PodcastResource      `json:"recently_subscribed_podcasts"`
	RecentlyAddedRadioStations []RadioStationResource `json:"recently_added_radio_stations"`
	RecentlyPlayedSongs        []SongResource         `json:"recently_played_songs"`
	LeastPlayedSongs           []SongResource         `json:"least_played_songs"`
	RandomSongs                []SongResource         `json:"random_songs"`
	SimilarSongs               []SongResource         `json:"similar_songs"`
}
