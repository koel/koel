// Package initialdata answers with what the app needs to start.
package initialdata

import (
	"context"
	"encoding/json/jsontext"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/enums"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/library"
	"app/services/license"
	"app/values"
)

func Show(r *web.Request) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	data := resources.InitialData(view)
	for _, fill := range []func(context.Context, resources.View, *resources.InitialDataResource) error{
		fillSettings,
		fillPlaylists,
		fillUser,
		fillLibrarySummary,
		fillQueueState,
		fillLicense,
		fillTheme,
	} {
		if err := fill(r, view, &data); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(data)
}

// fillSettings shows the settings to whoever manages them.
func fillSettings(ctx context.Context, _ resources.View, data *resources.InitialDataResource) error {
	stored, err := repositories.GetInstallSettings(ctx)
	if err != nil {
		return err
	}

	settings := make(map[string]jsontext.Value, len(stored))
	for _, setting := range stored {
		settings[setting.Key] = setting.Value.V
	}
	data.MediaPathSet = values.IsTruthyJSON(settings["media_path"])

	managesSettings, err := auth.Can(ctx, policies.UpdateSettings())
	if managesSettings {
		data.Settings = settings
	}

	return err
}

func fillPlaylists(ctx context.Context, view resources.View, data *resources.InitialDataResource) error {
	playlists, err := repositories.GetPlaylistsOfViewer(ctx, view.Viewer)
	if err != nil {
		return err
	}

	folders, err := repositories.GetPlaylistFoldersOfUser(ctx, view.Viewer.ID)
	data.Playlists = resources.Playlists(playlists, view)
	data.PlaylistFolders = resources.PlaylistFolders(folders)

	return err
}

func fillUser(ctx context.Context, view resources.View, data *resources.InitialDataResource) error {
	var err error
	if data.CurrentUser, err = resources.CurrentUser(ctx, view); err != nil {
		return err
	}

	managesUsers, err := repositories.UserHasPermission(ctx, view.Viewer.User, enums.ManageUsers)
	if managesUsers {
		data.AssignableRoles = resources.Roles(data.CurrentUser.Role.Assignable(false))
	}

	return err
}

func fillLibrarySummary(ctx context.Context, view resources.View, data *resources.InitialDataResource) error {
	var err error
	if data.SongCount, err = library.SongCount(ctx, view.Viewer); err != nil {
		return err
	}

	data.SongLength, err = library.SongLength(ctx, view.Viewer)

	return err
}

func fillQueueState(ctx context.Context, view resources.View, data *resources.InitialDataResource) error {
	state, err := repositories.GetQueueStateOfViewer(ctx, view.Viewer)
	data.QueueState = resources.QueueState(state, view)

	return err
}

func fillLicense(ctx context.Context, view resources.View, data *resources.InitialDataResource) error {
	details, err := license.StoredDetails(ctx)
	data.KoelPlus = resources.KoelPlus(details, view.Viewer.IsPlus)

	return err
}

// fillTheme looks up a theme of the user's own. The name of a built-in one finds nothing.
func fillTheme(ctx context.Context, view resources.View, data *resources.InitialDataResource) error {
	id, isText := data.CurrentUser.Preferences.Theme.(string)
	if !isText || !view.Viewer.IsPlus {
		return nil
	}

	theme, err := repositories.FindThemeOfUser(ctx, view.Viewer.User, id)
	if theme != nil {
		data.CurrentTheme = new(resources.Theme(*theme, view))
	}

	return err
}
