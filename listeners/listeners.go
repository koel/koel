// Package listeners holds what Koel does when events happen.
package listeners

import (
	laravel "go.laravel.com"

	"app/support"
)

// All are Koel's own listeners, each named after its function in kebab case, such as
// queue-transcodes-of-scanned-song.
func All() support.NamedList[laravel.Listener] {
	return support.NamedList[laravel.Listener]{
		{Name: "delete-non-existing-records-post-scan", Value: laravel.Listen(DeleteNonExistingRecordsPostScan)},
		{Name: "write-scan-log", Value: laravel.Listen(WriteScanLog)},
		{Name: "queue-prune-library", Value: laravel.ListenQueued(QueuePruneLibrary)},
		{Name: "queue-deletion-of-song-files", Value: laravel.ListenQueued(QueueDeletionOfSongFiles)},
		{Name: "mark-library-changed", Value: laravel.Listen(MarkLibraryChanged)},
		{Name: "announce-library-change", Value: laravel.Listen(AnnounceLibraryChange)},
		{Name: "generate-new-album-cover-copies", Value: laravel.Listen(GenerateNewAlbumCoverCopies)},
		{Name: "delete-replaced-album-images", Value: laravel.Listen(DeleteReplacedAlbumImages)},
		{Name: "generate-changed-album-cover-copies", Value: laravel.Listen(GenerateChangedAlbumCoverCopies)},
		{Name: "delete-images-of-deleted-album", Value: laravel.Listen(DeleteImagesOfDeletedAlbum)},
		{Name: "delete-replaced-artist-image", Value: laravel.Listen(DeleteReplacedArtistImage)},
		{Name: "delete-image-of-deleted-artist", Value: laravel.Listen(DeleteImageOfDeletedArtist)},
		{Name: "sync-renamed-album-to-songs", Value: laravel.ListenAtDispatch(SyncRenamedAlbumToSongs)},
		{Name: "sync-renamed-artist-to-songs-and-albums", Value: laravel.ListenAtDispatch(SyncRenamedArtistToSongsAndAlbums)},
		{Name: "delete-replaced-playlist-cover", Value: laravel.Listen(DeleteReplacedPlaylistCover)},
		{Name: "delete-cover-of-deleted-playlist", Value: laravel.Listen(DeleteCoverOfDeletedPlaylist)},
		{Name: "queue-publicizing-of-playlist-songs", Value: laravel.ListenQueued(QueuePublicizingOfPlaylistSongs)},
		{Name: "queue-analysis-of-scanned-song", Value: laravel.Listen(QueueAnalysisOfScannedSong)},
		{Name: "queue-transcodes-of-scanned-song", Value: laravel.Listen(QueueTranscodesOfScannedSong)},
		{Name: "queue-now-playing-update", Value: laravel.Listen(QueueNowPlayingUpdate)},
		{Name: "queue-sync-of-loves-to-last-fm", Value: laravel.Listen(QueueSyncOfLovesToLastFM)},
		{Name: "queue-deletion-of-user", Value: laravel.ListenQueued(QueueDeletionOfUser)},
		{Name: "delete-replaced-avatar", Value: laravel.Listen(DeleteReplacedAvatar)},
		{Name: "delete-avatar-of-deleted-user", Value: laravel.Listen(DeleteAvatarOfDeletedUser)},
		{Name: "delete-images-of-deleted-theme", Value: laravel.Listen(DeleteImagesOfDeletedTheme)},
		{Name: "queue-deletion-of-unsubscribed-podcast", Value: laravel.ListenQueued(QueueDeletionOfUnsubscribedPodcast)},
		{Name: "delete-replaced-radio-station-logo", Value: laravel.Listen(DeleteReplacedRadioStationLogo)},
		{Name: "delete-logo-of-deleted-radio-station", Value: laravel.Listen(DeleteLogoOfDeletedRadioStation)},
	}
}
