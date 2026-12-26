package listeners

import (
	"context"
	"log/slog"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/events"
	"app/jobs"
	"app/models"
	"app/repositories"
	"app/services/broadcasting"
	"app/services/images"
	"app/services/library"
	"app/services/scanning"
)

// DeleteNonExistingRecordsPostScan removes the songs whose files the scan didn't find. A scan that found nothing while
// the library still has songs is more likely a missing drive than an emptied library, so nothing is removed then.
func DeleteNonExistingRecordsPostScan(ctx context.Context, event events.MediaScanCompleted) error {
	if !event.HasValidFiles() {
		hasSongs, err := repositories.HasLocallyStoredSongs(ctx)
		if err != nil {
			return err
		}

		if hasSongs {
			slog.WarnContext(ctx, "Scan reported no valid files while the library still holds songs. Refusing to "+
				"delete them, because a media directory that has become empty, for example a bind mount whose "+
				"backing filesystem went away, is indistinguishable from a library that was emptied on purpose. If "+
				"it really was emptied, the rows will be removed by the next scan that finds any file.")

			return nil
		}
	}

	deleted, err := scanning.DeleteLocalSongsMissingFromScan(ctx, event.ScanID, event.ListedAt)
	if err != nil {
		return err
	}

	if deleted > 0 {
		slog.InfoContext(ctx, "Removed songs no longer found in the media directory.", "count", deleted)
	}

	if _, err := library.Prune(ctx, false); err != nil {
		return err
	}

	if err := library.DeleteEmptyFolders(ctx); err != nil {
		return err
	}

	if err := library.MarkChanged(ctx); err != nil {
		return err
	}

	return broadcasting.AnnounceLibraryChange(ctx, event.OrganizationID)
}

func WriteScanLog(ctx context.Context, event events.MediaScanCompleted) error {
	if err := scanning.WriteScanLog(ctx, event.ScanID); err != nil {
		slog.WarnContext(ctx, "Could not write the scan log", "error", err)
	}

	return nil
}

func QueuePruneLibrary(events.LibraryChanged) jobs.PruneLibrary {
	return jobs.PruneLibrary{}
}

func QueueDeletionOfSongFiles(event events.SongsDeleted) jobs.DeleteSongFiles {
	return jobs.DeleteSongFiles{Files: event.Files, TranscodeFiles: event.TranscodeFiles}
}

func MarkLibraryChanged(ctx context.Context, _ events.LibraryChanged) error {
	return library.MarkChanged(ctx)
}

func AnnounceLibraryChange(ctx context.Context, event events.LibraryChanged) error {
	for _, organizationID := range event.OrganizationIDs {
		if err := broadcasting.AnnounceLibraryChange(ctx, organizationID); err != nil {
			return err
		}
	}

	return nil
}

func GenerateNewAlbumCoverCopies(ctx context.Context, event model.Created[models.Album]) error {
	return generateMissingAlbumCoverCopies(ctx, event.Model)
}

func GenerateChangedAlbumCoverCopies(ctx context.Context, event model.Updated[models.Album]) error {
	return generateMissingAlbumCoverCopies(ctx, event.Model)
}

func generateMissingAlbumCoverCopies(ctx context.Context, album models.Album) error {
	if album.Cover == nil || *album.Cover == "" {
		return nil
	}

	hasThumbnail, err := images.Exists(ctx, new(images.ThumbnailFileName(*album.Cover)))
	if err != nil {
		return err
	}

	if !hasThumbnail {
		if _, err := queue.Dispatch(ctx, jobs.GenerateAlbumThumbnail{Album: album}); err != nil {
			return err
		}
	}

	if album.SmallCover != nil && *album.SmallCover != "" {
		return nil
	}

	_, err = queue.Dispatch(ctx, jobs.GenerateAlbumSmallCover{Album: album})

	return err
}

// DeleteReplacedAlbumImages removes a replaced cover with its thumbnail, and a replaced small cover.
func DeleteReplacedAlbumImages(ctx context.Context, event model.Updated[models.Album]) error {
	if change, ok := event.Changed("cover"); ok {
		if err := images.DeleteReplaced(ctx, change.Old.(*string), true); err != nil {
			return err
		}
	}

	if change, ok := event.Changed("small_cover"); ok {
		return images.DeleteReplaced(ctx, change.Old.(*string), false)
	}

	return nil
}

func DeleteImagesOfDeletedAlbum(ctx context.Context, event model.Deleted[models.Album]) error {
	if err := images.DeleteReplaced(ctx, event.Model.Cover, true); err != nil {
		return err
	}

	return images.DeleteReplaced(ctx, event.Model.SmallCover, false)
}

func DeleteReplacedArtistImage(ctx context.Context, event model.Updated[models.Artist]) error {
	if change, ok := event.Changed("image"); ok {
		return images.DeleteReplaced(ctx, change.Old.(*string), false)
	}

	return nil
}

func DeleteImageOfDeletedArtist(ctx context.Context, event model.Deleted[models.Artist]) error {
	return images.DeleteReplaced(ctx, event.Model.Image, false)
}

func SyncRenamedAlbumToSongs(ctx context.Context, event model.Updated[models.Album]) error {
	if _, renamed := event.Changed("name"); !renamed {
		return nil
	}

	return library.CopyAlbumNameToSongs(ctx, event.Model)
}

func SyncRenamedArtistToSongsAndAlbums(ctx context.Context, event model.Updated[models.Artist]) error {
	if _, renamed := event.Changed("name"); !renamed {
		return nil
	}

	return library.CopyArtistNameToSongsAndAlbums(ctx, event.Model)
}
