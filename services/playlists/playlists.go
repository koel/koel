// Package playlists manages playlists, their songs, their folders and their collaborators.
package playlists

import (
	"context"
	"encoding/json/v2"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services/images"
	"app/values"
)

var ErrSmartPlaylist error = &Error{http.StatusInternalServerError, "Operation is not applicable to smart playlists."}

// Error refuses a change to a playlist or a folder, with the status to answer it with.
type Error struct {
	status  int
	message string
}

func (err *Error) Error() string { return err.message }

func (err *Error) StatusCode() int { return err.status }

// Selection is how many songs a smart playlist keeps, and in which order.
type Selection struct {
	Limit *values.SmartPlaylistLimit
	Order *enums.SmartPlaylistOrder
}

func (selection Selection) columns() db.Values {
	columns := db.Values{"smart_limit": nil, "smart_limit_unit": nil, "smart_order": selection.Order}
	if selection.Limit != nil {
		columns["smart_limit"] = selection.Limit.Value
		columns["smart_limit_unit"] = selection.Limit.Unit
	}

	return columns
}

// Details are what a user says about a playlist. Without rule groups the playlist is a standard one. FolderName
// files it in a new folder.
type Details struct {
	Name        string
	Description string
	RuleGroups  []values.SmartPlaylistRuleGroup
	FolderID    *string
	FolderName  *string
	Cover       validation.Sometimes[*string]
}

func (details Details) storedRules() (*string, error) {
	if len(details.RuleGroups) == 0 {
		return nil, nil
	}

	rules, err := json.Marshal(details.RuleGroups)
	if err != nil {
		return nil, err
	}

	return new(string(rules)), nil
}

func Create(ctx context.Context, owner models.User, details Details, selection Selection, songIDs []string) (models.Playlist, error) {
	rules, err := details.storedRules()
	if err != nil {
		return models.Playlist{}, err
	}

	playlist := models.Playlist{
		Name:        details.Name,
		Description: details.Description,
		StoredRules: rules,
	}
	if cover := images.StoreReplacement(ctx, details.Cover); cover.Value != "" {
		playlist.Cover = &cover.Value
	}
	if rules != nil {
		playlist.SmartOrder = selection.Order
		if selection.Limit != nil {
			playlist.SmartLimit = &selection.Limit.Value
			playlist.SmartLimitUnit = &selection.Limit.Unit
		}
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &playlist); err != nil {
			return err
		}

		membership := map[int64]db.Values{owner.ID: {"role": enums.PlaylistOwner}}
		if err := model.AttachWith(ctx, &playlist, membership, "users"); err != nil {
			return err
		}

		folderID, err := folderFor(ctx, owner, details)
		if err != nil {
			return err
		}

		if folderID != nil {
			if err := model.AttachTo(ctx, &playlist, "folders", *folderID); err != nil {
				return err
			}
		}

		if rules != nil {
			return nil
		}

		return appendSongs(ctx, playlist, owner, songIDs)
	})

	return playlist, err
}

// Update keeps the limit and order when selection is nil, and files the playlist in the owner's root level when the
// details name no folder.
func Update(ctx context.Context, playlist *models.Playlist, owner models.User, details Details, selection *Selection) error {
	rules, err := details.storedRules()
	if err != nil {
		return err
	}

	changes := db.Values{
		"name":        details.Name,
		"description": details.Description,
		"rules":       rules,
		"cover":       images.StoreReplacement(ctx, details.Cover),
	}

	if rules == nil {
		selection = &Selection{}
	}
	if selection != nil {
		for column, value := range selection.columns() {
			changes[column] = value
		}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, playlist, changes); err != nil {
			return err
		}

		folderID, err := folderFor(ctx, owner, details)
		if err != nil {
			return err
		}

		return moveToFolder(ctx, owner.ID, []string{playlist.ID}, folderID)
	})
}

func Delete(ctx context.Context, playlist *models.Playlist) error {
	return model.Delete(ctx, playlist)
}

// DeleteOwnedBy leaves the playlists the user only collaborates on.
func DeleteOwnedBy(ctx context.Context, user models.User) error {
	owned, err := repositories.GetPlaylistsOwnedBy(ctx, user)
	if err != nil {
		return err
	}

	for i := range owned {
		if err := Delete(ctx, &owned[i]); err != nil {
			return err
		}
	}

	return nil
}

func folderFor(ctx context.Context, owner models.User, details Details) (*string, error) {
	if details.FolderID != nil || details.FolderName == nil {
		return details.FolderID, nil
	}

	folder, err := CreateFolder(ctx, owner, *details.FolderName, nil)

	return &folder.ID, err
}

// moveToFolder takes the playlists out of the user's folders, then puts them in the one given, if any.
func moveToFolder(ctx context.Context, userID int64, playlistIDs []string, folderID *string) error {
	holding, err := repositories.GetIDsOfFoldersHoldingPlaylists(ctx, userID, playlistIDs)
	if err != nil {
		return err
	}

	_, err = db.Table("playlist_playlist_folder").
		WhereIn("folder_id", holding).
		WhereIn("playlist_id", playlistIDs).
		Delete(ctx)
	if folderID == nil || err != nil {
		return err
	}

	return model.AttachTo(ctx, &models.PlaylistFolder{ID: *folderID}, "playlists", playlistIDs...)
}
