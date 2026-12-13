package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// The playlist abilities need the playlist's owners loaded, and CollaborateOnPlaylist its collaborators too.

func OwnPlaylist(playlist *models.Playlist) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(playlist.OwnedBy(*user))
	}
}

func CollaborateOnPlaylist(playlist *models.Playlist) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(playlist.OwnedBy(*user) || playlist.HasCollaborator(*user))
	}
}

func EditPlaylist(playlist *models.Playlist) auth.Ability[models.User] {
	return OwnPlaylist(playlist)
}

func DeletePlaylist(playlist *models.Playlist) auth.Ability[models.User] {
	return OwnPlaylist(playlist)
}

// InvitePlaylistCollaborators leaves Koel Plus to the routes that use it.
func InvitePlaylistCollaborators(playlist *models.Playlist) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(playlist.OwnedBy(*user) && !playlist.IsSmart())
	}
}
