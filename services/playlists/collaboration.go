package playlists

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/enums"
	"app/events"
	"app/models"
	"app/repositories"
	"app/services/broadcasting"
)

const contentChanged = "playlist.content_changed"

var (
	ErrInviteExpired   error = &Error{http.StatusNotFound, "The collaboration invite has expired."}
	ErrRemovingOwner   error = &Error{http.StatusForbidden, "You cannot remove yourself from your own playlist."}
	ErrNotCollaborator error = &Error{http.StatusNotFound, "This user is not a collaborator of this playlist."}
)

func CreateCollaborationToken(ctx context.Context, playlist models.Playlist) (models.PlaylistCollaborationToken, error) {
	token := models.PlaylistCollaborationToken{PlaylistID: playlist.ID}
	if playlist.IsSmart() {
		return token, ErrSmartPlaylist
	}

	return token, model.Create(ctx, &token)
}

// AcceptInvite makes the user a collaborator, unless the playlist is theirs, and gives the playlist.
func AcceptInvite(ctx context.Context, user models.User, plainToken string) (models.Playlist, error) {
	token, err := repositories.GetPlaylistCollaborationToken(ctx, plainToken)
	if err != nil {
		return models.Playlist{}, err
	}

	if token.IsExpired(date.Now(ctx)) {
		return models.Playlist{}, ErrInviteExpired
	}

	playlist, err := repositories.GetPlaylistForUser(ctx, user, token.PlaylistID)
	if err != nil || playlist.OwnedBy(user) {
		return playlist, err
	}

	if !playlist.HasCollaborator(user) {
		membership := map[int64]db.Values{user.ID: {"role": enums.PlaylistCollaborator}}
		if err := model.AttachWith(ctx, &playlist, membership, "users"); err != nil {
			return playlist, err
		}
	}

	return playlist, event.Dispatch(ctx, events.PlaylistCollaboratorJoined{PlaylistID: playlist.ID})
}

// RemoveCollaborator also takes the songs the collaborator added out of the playlist.
func RemoveCollaborator(ctx context.Context, playlist models.Playlist, collaborator models.User) error {
	if playlist.OwnedBy(collaborator) {
		return ErrRemovingOwner
	}

	if !playlist.HasCollaborator(collaborator) {
		return ErrNotCollaborator
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.DetachFrom(ctx, &playlist, "users", collaborator.ID); err != nil {
			return err
		}

		_, err := entriesOf(playlist).WhereEq("user_id", collaborator.ID).Delete(ctx)

		return err
	})
}

// announceContentChange lets the playlist's other members see its songs change while they have it open.
func announceContentChange(ctx context.Context, playlist models.Playlist, changer models.User) error {
	for _, member := range playlist.Members() {
		if member.ID == changer.ID {
			continue
		}

		payload := map[string]any{"playlist_id": playlist.ID}
		if err := broadcasting.SendToUser(ctx, member.User, contentChanged, payload); err != nil {
			return err
		}
	}

	return nil
}
