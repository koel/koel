// Package listeners holds what Koel does when events happen.
package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(DeleteNonExistingRecordsPostScan),
	laravel.Listen(WriteScanLog),
	laravel.ListenQueued(QueuePruneLibrary),
	laravel.Listen(AnnounceLibraryChange),
	laravel.Listen(GenerateNewAlbumCoverCopies),
	laravel.Listen(DeleteReplacedAlbumImages),
	laravel.Listen(GenerateChangedAlbumCoverCopies),
	laravel.Listen(DeleteImagesOfDeletedAlbum),
	laravel.Listen(DeleteReplacedArtistImage),
	laravel.Listen(DeleteImageOfDeletedArtist),
	laravel.Listen(QueueTranscodesOfScannedSong),
}
