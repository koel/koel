// Package initialdata answers with what the app needs to start.
package initialdata

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/enums"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services"
	"app/services/library"
	"app/services/license"
	"app/services/settings"
	"app/services/version"
	"app/support"
	"app/values"
)

func Show(r *web.Request) *web.Response {
	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	data := resources.InitialData(r, view)
	for _, step := range *laravel.ServicesOf[*support.NamedList[Step]](r) {
		if err := step.Value(r, view, &data); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(data)
}

// Step fills in part of the initial data, and may change what earlier steps filled in.
type Step func(ctx context.Context, view resources.View, data *resources.InitialDataResource) error

// Steps are Koel's own: settings, playlists, user, library-summary, queue-state, license and theme, in that order.
func Steps() support.NamedList[Step] {
	return support.NamedList[Step]{
		{Name: "settings", Value: fillSettings},
		{Name: "playlists", Value: fillPlaylists},
		{Name: "user", Value: fillUser},
		{Name: "library-summary", Value: fillLibrarySummary},
		{Name: "queue-state", Value: fillQueueState},
		{Name: "license", Value: fillLicense},
		{Name: "theme", Value: fillTheme},
	}
}

// fillSettings shows the settings, and the latest release, to whoever manages them.
func fillSettings(ctx context.Context, view resources.View, data *resources.InitialDataResource) error {
	stored, err := repositories.GetInstallSettings(ctx)
	if err != nil {
		return err
	}

	shown := make(map[string]any, len(stored)+1)
	for _, setting := range stored {
		shown[setting.Key] = setting.Value.V
		if setting.Key == "media_path" {
			data.MediaPathSet = values.IsTruthyJSON(setting.Value.V)
		}
	}

	youTube, err := settings.YouTubeOf(ctx, view.Viewer.OrganizationID)
	if err != nil {
		return err
	}
	data.UsesYouTube = youTube.Enabled
	shown["youtube"] = map[string]bool{"has_api_key": youTube.HasAPIKey}

	if view.Viewer.IsPlus && services.From(ctx).Koel.UsesAI {
		ai, err := settings.AIOf(ctx, view.Viewer.OrganizationID)
		if err != nil {
			return err
		}
		data.UsesAI = ai.IsUsable()
		shown["ai"] = resources.AISettings(ai)
	}

	managesSettings, err := auth.Can(ctx, policies.UpdateSettings())
	if !managesSettings || err != nil {
		return err
	}
	data.Settings = shown
	data.LatestVersion, err = version.Latest(ctx)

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
	if data.CurrentUser, err = resources.CurrentUser(ctx, view.Viewer.User, view); err != nil {
		return err
	}

	managesUsers, err := repositories.UserHasPermission(ctx, view.Viewer.User, enums.ManageUsers)
	if managesUsers {
		data.AssignableRoles = resources.AssignableRoles(data.CurrentUser.Role, view.Viewer.IsPlus)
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
	status, err := services.From(ctx).License.Status(ctx)
	if err != nil {
		return err
	}

	var details license.Details
	if status.License != nil {
		details = license.DetailsOf(ctx, *status.License)
	}
	data.KoelPlus = resources.KoelPlus(details, view.Viewer.IsPlus)

	return nil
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
