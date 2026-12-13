// Package streaming finds where a player gets a song's audio from.
package streaming

import (
	"context"
	"slices"

	"app/enums"
	"app/models"
	"app/services"
	"app/services/license"
	"app/services/songstorage"
	"app/services/transcoding"
	"app/values"
)

type Request struct {
	Transcodes            bool
	BitRate               int
	ClientLosslessFormats []enums.LosslessFormat
}

// SourceOf transcodes when the player asks for it, or when the song's format needs it and the player doesn't play
// that lossless format itself.
func SourceOf(ctx context.Context, song models.Song, request Request) (values.StreamSource, error) {
	supported, err := songstorage.IsSupported(ctx, song.StorageType())
	if err != nil {
		return values.StreamSource{}, err
	}

	if !supported {
		return values.StreamSource{}, license.ErrPlusRequired
	}

	if request.Transcodes || (!request.clientPlaysLossless(song.MimeType) && transcoding.IsNeeded(ctx, song)) {
		bitRate := request.BitRate
		if bitRate <= 0 {
			bitRate = services.From(ctx).Streaming.BitRate()
		}

		return transcoding.Location(ctx, song, bitRate, "")
	}

	storage, err := songstorage.For(song.StorageType())
	if err != nil {
		return values.StreamSource{}, err
	}

	return storage.PlayableSource(ctx, song.StorageType().PathOf(song.Path))
}

func (request Request) clientPlaysLossless(mimeType *string) bool {
	if mimeType == nil {
		return false
	}

	return slices.ContainsFunc(request.ClientLosslessFormats, func(format enums.LosslessFormat) bool {
		return slices.Contains(format.MimeTypes(), *mimeType)
	})
}
