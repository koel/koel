// Package encyclopedia tells what Last.fm, or else MusicBrainz and Wikipedia, know about an album or artist. On the
// way it stores the cover or image Koel lacks.
package encyclopedia

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"

	"app/models"
	"app/services/lookups"
	"app/support"
	"app/values"
)

// missLifetime is how long Koel takes an encyclopedia's silence for an answer.
const missLifetime = 24 * time.Hour

// OfAlbum is nil for an album no one can look up. It needs the album's artist loaded. The error says that MusicBrainz
// is too busy: the information is then what could be found without it.
func OfAlbum(ctx context.Context, album *models.Album) (*values.AlbumInformation, error) {
	information, err := lookUpAlbum(ctx, album)

	if album.Description != nil && *album.Description != "" {
		if information == nil {
			information = &values.AlbumInformation{}
		}

		information.Wiki = values.NewInformationText(*album.Description, *album.Description)
	}

	if information != nil && information.Tracks == nil {
		information.Tracks = []values.AlbumTrack{}
	}

	return information, err
}

// OfArtist is nil for an artist no one can look up. The error says the same as OfAlbum's.
func OfArtist(ctx context.Context, artist *models.Artist) (*values.ArtistInformation, error) {
	information, err := lookUpArtist(ctx, artist)

	if artist.Description != nil && *artist.Description != "" {
		if information == nil {
			information = &values.ArtistInformation{}
		}

		information.Bio = values.NewInformationText(*artist.Description, *artist.Description)
	}

	return information, err
}

func ForgetAlbum(ctx context.Context, album models.Album) error {
	return cache.Forget(ctx, albumKey(album))
}

func ForgetArtist(ctx context.Context, artist models.Artist) error {
	return cache.Forget(ctx, artistKey(artist))
}

func albumKey(album models.Album) string {
	return support.CacheKey("album information", album.Name(), album.Artist.Name())
}

func artistKey(artist models.Artist) string {
	return support.CacheKey("artist information", artist.Name())
}

func recall[T any](ctx context.Context, key string) *T {
	cached, isCached, err := cache.Get[T](ctx, key)
	if err != nil {
		laravel.Report(ctx, err)
	}

	if !isCached {
		return nil
	}

	return &cached
}

func remember(ctx context.Context, key string, information any, isFound bool) {
	lifetime := missLifetime
	if isFound {
		lifetime = lookups.Week
	}

	if err := cache.Put(ctx, key, information, lifetime); err != nil {
		laravel.Report(ctx, err)
	}
}
