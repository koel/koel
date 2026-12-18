package library

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/model"

	"app/models"
	"app/repositories"
	"app/services/images"
	"app/support"
)

const (
	coverLockTime      = 30 * time.Second
	directoryCoverTime = 24 * time.Hour
	thumbnailWidth     = 48
	thumbnailBlur      = 10
	smallCoverWidth    = 144
)

var coverFileName = regexp.MustCompile(`(?i)(cov|fold)er\.(jpe?g|gif|png|webp|avif)$`)

// TrySetAlbumCoverFromSongFile gives the album the song file's embedded picture, else a cover or folder image beside
// the file.
func TrySetAlbumCoverFromSongFile(ctx context.Context, album *models.Album, embeddedCover []byte, songPath string) error {
	if len(embeddedCover) == 0 {
		return TrySetAlbumCoverFromDirectory(ctx, album, filepath.Dir(songPath))
	}

	if _, err := StoreAlbumCover(ctx, album, embeddedCover); err != nil {
		laravel.Report(ctx, err)
	}

	return nil
}

func TrySetAlbumCoverFromDirectory(ctx context.Context, album *models.Album, directory string) error {
	key := support.CacheKey(directory, "cover")

	cover, err := findCachedCoverInDirectory(ctx, key, directory)
	if err != nil {
		return err
	}

	if cover != "" && !isFile(cover) {
		if err := cache.Forget(ctx, key); err != nil {
			return err
		}

		if cover, err = findCachedCoverInDirectory(ctx, key, directory); err != nil {
			return err
		}
	}

	if cover == "" {
		return nil
	}

	image, err := os.ReadFile(cover)
	if err != nil {
		return err
	}

	if images.IsImage(image) {
		_, err = StoreAlbumCover(ctx, album, image)
	}

	return err
}

func findCachedCoverInDirectory(ctx context.Context, key, directory string) (string, error) {
	return cache.Remember(ctx, key, directoryCoverTime, func(context.Context) (string, error) {
		entries, err := os.ReadDir(directory)
		if err != nil {
			return "", nil
		}

		for _, entry := range entries {
			path := filepath.Join(directory, entry.Name())
			if coverFileName.MatchString(entry.Name()) && isFile(path) {
				return path, nil
			}
		}

		return "", nil
	})
}

func isFile(path string) bool {
	stat, err := os.Stat(path)

	return err == nil && stat.Mode().IsRegular()
}

func StoreAlbumCover(ctx context.Context, album *models.Album, image []byte) (string, error) {
	fileName, err := images.StoreBytes(ctx, image, images.DefaultWritingConfig, "")
	if err != nil {
		return "", err
	}

	return fileName, model.Update(ctx, album, map[string]any{"cover": fileName})
}

// StoreMissingAlbumCover keeps a cover the album got since it was loaded.
func StoreMissingAlbumCover(ctx context.Context, album *models.Album, imageURL string) error {
	fileName, err := images.StoreFromURL(ctx, imageURL, images.DefaultWritingConfig)
	if err != nil {
		return err
	}

	lock := cache.Lock("album:cover:"+album.ID, coverLockTime)
	isStored := false

	err = lock.BlockRun(ctx, coverLockTime, func(ctx context.Context) error {
		stored, err := repositories.FindAlbum(ctx, album.ID)
		if stored == nil || err != nil {
			return err
		}

		album.Cover, album.SmallCover = stored.Cover, stored.SmallCover
		if support.ValueOf(album.Cover) != "" {
			return nil
		}

		isStored = true

		return model.Update(ctx, album, map[string]any{"cover": fileName})
	})

	return deleteUnused(ctx, fileName, isStored, err)
}

// StoreMissingArtistImage keeps an image the artist got since it was loaded.
func StoreMissingArtistImage(ctx context.Context, artist *models.Artist, imageURL string) error {
	fileName, err := images.StoreFromURL(ctx, imageURL, images.DefaultWritingConfig)
	if err != nil {
		return err
	}

	stored, err := model.Query[models.Artist]().
		WhereEq("id", artist.ID).
		WhereGroup(func(artists *model.Builder[models.Artist]) *model.Builder[models.Artist] {
			return artists.WhereNull("image").OrWhere("image", "=", "")
		}).
		Update(ctx, map[string]any{"image": fileName})
	if stored > 0 {
		artist.Image = &fileName
	}

	return deleteUnused(ctx, fileName, stored > 0, err)
}

func deleteUnused(ctx context.Context, fileName string, isUsed bool, err error) error {
	if isUsed && err == nil {
		return nil
	}

	return errors.Join(err, images.Delete(context.WithoutCancel(ctx), fileName))
}

// setMissingAlbumCoverFromScan locks the album, so parallel scans of its songs store one cover.
func setMissingAlbumCoverFromScan(ctx context.Context, album *models.Album, info ScanInformation) error {
	hasCover, err := images.Exists(ctx, album.Cover)
	if hasCover || err != nil {
		return err
	}

	lock := cache.Lock("album:cover:"+album.ID, coverLockTime)

	return whileHolding(ctx, lock, coverLockTime, func(ctx context.Context) error {
		stored, err := repositories.FindAlbum(ctx, album.ID)
		if err != nil {
			return err
		}

		if stored != nil {
			album.Cover = stored.Cover
			album.SmallCover = stored.SmallCover
		}

		hasCover, err := images.Exists(ctx, album.Cover)
		if hasCover || err != nil {
			return err
		}

		return TrySetAlbumCoverFromSongFile(ctx, album, info.Cover, info.Path)
	})
}

func hasRasterCover(album models.Album) bool {
	return album.Cover != nil && *album.Cover != "" && !images.IsSVG(*album.Cover)
}

var ErrMissingCover = errors.New("the album's cover is missing from storage")

func GenerateAlbumThumbnail(ctx context.Context, album models.Album) error {
	if !hasRasterCover(album) {
		return nil
	}

	cover, err := storedCover(ctx, *album.Cover)
	if err != nil {
		return err
	}

	config := images.DefaultWritingConfig
	config.MaxWidth = thumbnailWidth
	config.Blur = thumbnailBlur
	_, err = images.StoreBytes(ctx, cover, config, images.ThumbnailFileName(*album.Cover))

	return err
}

// GenerateAlbumSmallCover keeps a small cover the album got since it was loaded, and drops its own when the cover was
// replaced meanwhile.
func GenerateAlbumSmallCover(ctx context.Context, album *models.Album) error {
	if !hasRasterCover(*album) {
		return nil
	}

	cover, err := storedCover(ctx, *album.Cover)
	if err != nil {
		return err
	}

	config := images.DefaultWritingConfig
	config.MaxWidth = smallCoverWidth
	smallCover, err := images.StoreBytes(ctx, cover, config, "")
	if err != nil {
		return err
	}

	stored, err := model.Query[models.Album]().
		WhereEq("id", album.ID).
		WhereEq("cover", *album.Cover).
		WhereNull("small_cover").
		Update(ctx, map[string]any{"small_cover": smallCover})
	if stored > 0 {
		album.SmallCover = &smallCover
	}

	return deleteUnused(ctx, smallCover, stored > 0, err)
}

func storedCover(ctx context.Context, fileName string) ([]byte, error) {
	cover, err := images.Get(ctx, fileName)
	if err != nil {
		return nil, err
	}

	if cover == nil {
		return nil, fmt.Errorf("%w: %s", ErrMissingCover, fileName)
	}

	return cover, nil
}
