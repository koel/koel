package playlists

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/models"
	"app/repositories"
)

var ErrFolderCycle error = &Error{
	http.StatusUnprocessableEntity,
	"A playlist folder cannot be moved into itself or one of its descendants.",
}

func CreateFolder(ctx context.Context, owner models.User, name string, parentID *string) (models.PlaylistFolder, error) {
	folder := models.PlaylistFolder{Name: name, ParentID: parentID}

	return folder, model.CreateRelated(ctx, &owner, &folder, "playlist_folders")
}

// UpdateFolder keeps the name or the parent the request leaves out.
func UpdateFolder(ctx context.Context, folder *models.PlaylistFolder, name validation.Sometimes[string], parentID validation.Sometimes[*string]) error {
	if parentID.Value != nil {
		createsCycle, err := isInFolder(ctx, *parentID.Value, *folder)
		if err != nil {
			return err
		}

		if createsCycle {
			return ErrFolderCycle
		}
	}

	return model.Update(ctx, folder, db.Values{"name": name, "parent_id": parentID})
}

// isInFolder reports whether the ID is the folder's own, or of a folder somewhere inside it.
func isInFolder(ctx context.Context, id string, folder models.PlaylistFolder) (bool, error) {
	folders, err := repositories.GetPlaylistFoldersOfUser(ctx, folder.UserID)
	if err != nil {
		return false, err
	}

	parents := make(map[string]string, len(folders))
	for _, folder := range folders {
		if folder.ParentID != nil {
			parents[folder.ID] = *folder.ParentID
		}
	}

	for range folders {
		if id == folder.ID {
			return true, nil
		}

		id = parents[id]
	}

	return false, nil
}

// AddPlaylistsToFolder takes the playlists out of the owner's other folders.
func AddPlaylistsToFolder(ctx context.Context, folder models.PlaylistFolder, playlistIDs []string) error {
	slices.Sort(playlistIDs)

	return db.Transaction(ctx, func(ctx context.Context) error {
		return moveToFolder(ctx, folder.UserID, slices.Compact(playlistIDs), &folder.ID)
	})
}

func MovePlaylistsToRoot(ctx context.Context, folder models.PlaylistFolder, playlistIDs []string) error {
	_, err := model.DetachFrom(ctx, &folder, "playlists", playlistIDs...)

	return err
}

func DeleteFolder(ctx context.Context, folder *models.PlaylistFolder) error {
	return model.Delete(ctx, folder)
}
