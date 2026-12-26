package library

import (
	"context"
	"log/slog"
	"strings"

	"go.laravel.com/model"

	"app/models"
	"app/repositories"
	"app/support"
)

// MaybeCreateFolderStructureForSong puts a song under the media path into the folder tree, creating the folders it
// needs.
func MaybeCreateFolderStructureForSong(ctx context.Context, song *models.Song) error {
	if song.FolderID != nil {
		return nil
	}

	mediaPath, err := MediaPath(ctx)
	if mediaPath == "" || err != nil {
		return err
	}

	relativePath, inside := strings.CutPrefix(song.Path, strings.TrimRight(mediaPath, "/")+"/")
	if !inside {
		slog.WarnContext(ctx, "Skipping the folder structure of a song outside the media path",
			"song", song.ID, "path", song.Path, "media_path", mediaPath)

		return nil
	}

	var parentID *string
	currentPath := ""
	segments := strings.Split(relativePath, "/")

	for _, segment := range segments[:len(segments)-1] {
		if segment == "" {
			continue
		}

		if currentPath == "" {
			currentPath = segment
		} else {
			currentPath += "/" + segment
		}

		folder, _, err := model.FirstOrCreate[models.Folder](ctx,
			map[string]any{"hash": support.SimpleHash(currentPath)},
			map[string]any{"parent_id": parentID, "path": currentPath},
		)
		if err != nil {
			return err
		}

		parentID = &folder.ID
	}

	if parentID == nil {
		return nil
	}

	return model.Update(ctx, song, map[string]any{"folder_id": *parentID})
}

// ExtractFolders puts the local songs that have no folder into the folder tree.
func ExtractFolders(ctx context.Context) error {
	songs, err := repositories.GetLocalSongsWithoutFolder(ctx)
	if err != nil {
		return err
	}

	for i := range songs {
		if err := MaybeCreateFolderStructureForSong(ctx, &songs[i]); err != nil {
			return err
		}
	}

	return nil
}

// DeleteEmptyFolders deletes the folders with no song and no subfolder, then the parents that end up empty.
func DeleteEmptyFolders(ctx context.Context) error {
	for {
		empty, err := repositories.GetEmptyFolders(ctx)
		if err != nil || len(empty) == 0 {
			return err
		}

		ids := make([]string, len(empty))
		for i, folder := range empty {
			ids[i] = folder.ID
		}

		deleted, err := deleteUnusedRows(ctx, ids, repositories.LockEmptyFolders)
		if err != nil || len(deleted) == 0 {
			return err
		}
	}
}
