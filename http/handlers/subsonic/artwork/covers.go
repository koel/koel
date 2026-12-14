package artwork

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/policies"
	"app/repositories"
	"app/services/subsonic"
)

// cover is a stored image, or the address of a podcast's one. Without either, Koel's default cover stands in.
type cover struct {
	FileName string
	URL      string
}

var errCoverNotFound = subsonic.NotFound("Cover art not found.")

func findCover(ctx context.Context, user models.User, id string) (cover, error) {
	viewer, err := repositories.ViewerOf(ctx, user)
	if err != nil {
		return cover{}, err
	}

	albums, err := repositories.GetAlbumsInOrder(ctx, viewer, []string{id})
	if err != nil {
		return cover{}, err
	}

	if len(albums) > 0 {
		return cover{FileName: textOrEmpty(albums[0].Cover)}, nil
	}

	artists, err := repositories.GetArtistsInOrder(ctx, viewer, []string{id})
	if err != nil {
		return cover{}, err
	}

	if len(artists) > 0 {
		if image := textOrEmpty(artists[0].Image); image != "" {
			return cover{FileName: image}, nil
		}

		return cover{FileName: textOrEmpty(artists[0].AlbumCover)}, nil
	}

	podcast, err := repositories.FindSubscribedPodcast(ctx, user, id)
	if err != nil {
		return cover{}, err
	}

	if podcast != nil {
		return cover{URL: podcast.Image}, nil
	}

	return findPlaylistCover(ctx, user, id)
}

func findPlaylistCover(ctx context.Context, user models.User, id string) (cover, error) {
	playlist, err := repositories.FindPlaylistForUser(ctx, user, id)
	if err != nil {
		return cover{}, err
	}

	if playlist == nil {
		return cover{}, errCoverNotFound
	}

	if err := auth.Authorize(ctx, policies.CollaborateOnPlaylist(playlist)); err != nil {
		return cover{}, err
	}

	return cover{FileName: textOrEmpty(playlist.Cover)}, nil
}

func textOrEmpty(text *string) string {
	if text == nil {
		return ""
	}

	return *text
}
