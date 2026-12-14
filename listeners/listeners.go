// Package listeners holds what Koel does when events happen.
package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(DeleteNonExistingRecordsPostScan),
	laravel.Listen(WriteScanLog),
	laravel.ListenQueued(QueuePruneLibrary),
	laravel.ListenQueued(QueueDeletionOfSongFiles),
	laravel.Listen(MarkLibraryChanged),
	laravel.Listen(AnnounceLibraryChange),
	laravel.Listen(GenerateNewAlbumCoverCopies),
	laravel.Listen(DeleteReplacedAlbumImages),
	laravel.Listen(GenerateChangedAlbumCoverCopies),
	laravel.Listen(DeleteImagesOfDeletedAlbum),
	laravel.Listen(DeleteReplacedArtistImage),
	laravel.Listen(DeleteImageOfDeletedArtist),
	laravel.ListenAtDispatch(SyncRenamedAlbumToSongs),
	laravel.ListenAtDispatch(SyncRenamedArtistToSongsAndAlbums),
	laravel.Listen(DeleteReplacedPlaylistCover),
	laravel.Listen(DeleteCoverOfDeletedPlaylist),
	laravel.ListenQueued(QueuePublicizingOfPlaylistSongs),
	laravel.Listen(QueueAnalysisOfScannedSong),
	laravel.Listen(QueueTranscodesOfScannedSong),
	laravel.Listen(QueueNowPlayingUpdate),
	laravel.Listen(QueueSyncOfLovesToLastFM),
	laravel.ListenQueued(QueueDeletionOfUser),
	laravel.Listen(DeleteReplacedAvatar),
	laravel.Listen(DeleteAvatarOfDeletedUser),
	laravel.Listen(DeleteImagesOfDeletedTheme),
	laravel.ListenQueued(QueueDeletionOfUnsubscribedPodcast),
	laravel.Listen(DeleteReplacedRadioStationLogo),
	laravel.Listen(DeleteLogoOfDeletedRadioStation),
}
