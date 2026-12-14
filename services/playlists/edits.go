package playlists

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Edit is several changes to a playlist at once. A nil name or description stays as it is.
type Edit struct {
	Name           *string
	Description    *string
	RemovedSongIDs []string
	AddedSongIDs   []string
}

func (edit Edit) changesDetails() bool { return edit.Name != nil || edit.Description != nil }

// Apply removes songs before it adds the new ones, so a song can move to the end.
func Apply(ctx context.Context, playlist *models.Playlist, editor models.User, edit Edit, isPlus bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if edit.changesDetails() {
			if err := describe(ctx, playlist, edit.Name, edit.Description); err != nil {
				return err
			}
		}

		if len(edit.RemovedSongIDs) > 0 {
			if err := RemoveSongs(ctx, *playlist, editor, edit.RemovedSongIDs); err != nil {
				return err
			}
		}

		if len(edit.AddedSongIDs) == 0 {
			return nil
		}

		return AddSongs(ctx, *playlist, editor, edit.AddedSongIDs, isPlus)
	})
}

func describe(ctx context.Context, playlist *models.Playlist, name, description *string) error {
	changes := db.Values{}
	if name != nil {
		changes["name"] = *name
	}
	if description != nil {
		changes["description"] = *description
	}

	return model.Update(ctx, playlist, changes)
}
