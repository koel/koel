// Package streamsources finds where a player gets a song's audio from, and where a song downloads from.
package streamsources

import (
	"context"
	"slices"

	"app/enums"
	"app/models"
	"app/services"
	"app/services/license"
	"app/services/podcasts"
	"app/services/songstorage"
	"app/services/transcoding"
	"app/values"
)

type Request struct {
	Transcodes            bool
	BitRate               int
	ClientLosslessFormats []enums.LosslessFormat

	// StreamsFile asks for the file as it is, never transcoded, and for Koel's own copy of an episode instead of the
	// address its feed names.
	StreamsFile bool
}

// Of transcodes when the player asks for it, or when the song's format needs it and the player doesn't play
// that lossless format itself.
func Of(ctx context.Context, song models.Song, request Request) (values.AudioSource, error) {
	supported, err := songstorage.IsSupported(ctx, song.StorageType())
	if err != nil {
		return values.AudioSource{}, err
	}

	if !supported {
		return values.AudioSource{}, license.ErrPlusRequired
	}

	if song.IsEpisode() {
		return sourceOfEpisode(ctx, song, request)
	}

	if request.Transcodes || (!request.StreamsFile && !request.clientPlaysLossless(song.MimeType) && transcoding.IsNeeded(ctx, song)) {
		bitRate := request.BitRate
		if bitRate <= 0 {
			bitRate = services.From(ctx).Streaming.BitRate()
		}

		return transcoding.Location(ctx, song, bitRate, "")
	}

	storage := song.StorageType()

	return songstorage.For(ctx, storage).PlayableSource(ctx, storage.PathOf(song.Path))
}

func sourceOfEpisode(ctx context.Context, episode models.Song, request Request) (values.AudioSource, error) {
	if !request.StreamsFile {
		if url := podcasts.FindStreamableURL(ctx, episode); url != "" {
			return values.RedirectSource(url), nil
		}
	}

	file, err := podcasts.DownloadedFile(ctx, episode)

	return values.FileSource(file), err
}

func (request Request) clientPlaysLossless(mimeType *string) bool {
	if mimeType == nil {
		return false
	}

	return slices.ContainsFunc(request.ClientLosslessFormats, func(format enums.LosslessFormat) bool {
		return slices.Contains(format.MimeTypes(), *mimeType)
	})
}
