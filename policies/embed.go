package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/enums"
	"app/models"
	"app/services/embeds"
)

// Embed lets anyone but guests put what they may access on another site.
func Embed(embeddable embeds.Embeddable) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if err := notGuest(ctx, user); err != nil {
			return err
		}

		return accessEmbeddable(embeddable)(ctx, user)
	}
}

func accessEmbeddable(embeddable embeds.Embeddable) auth.Ability[models.User] {
	switch embeddable.Type {
	case enums.EmbedPlayable:
		return AccessSong(&embeddable.Song)
	case enums.EmbedPlaylist:
		return CollaborateOnPlaylist(&embeddable.Playlist)
	case enums.EmbedAlbum:
		return AccessAlbum(&embeddable.Album)
	case enums.EmbedArtist:
		return AccessArtist(&embeddable.Artist.Artist)
	default:
		return func(context.Context, *models.User) error { return nil }
	}
}
