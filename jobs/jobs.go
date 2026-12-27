// Package jobs holds the work Koel puts on the queue.
package jobs

var All = []any{
	PruneLibrary{},
	DeleteSongFiles{},
	PublicizePlaylistSongs{},
	GenerateAlbumThumbnail{},
	GenerateAlbumSmallCover{},
	ScanMediaFolder{},
	TranscodeSong{},
	CreateSongPreview{},
	AnalyzeSongAudio{},
	Scrobble{},
	UpdateNowPlaying{},
	SyncLovesToLastFM{},
	DeleteUser{},
	HandleSongUpload{},
	HandlePresignedUpload{},
	FetchAlbumInformation{},
	FetchArtistInformation{},
	DeleteUnsubscribedPodcast{},
	LookUpNearbyEvents{},
}
