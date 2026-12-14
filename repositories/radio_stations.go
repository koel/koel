package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

func CountRadioStationsOfViewer(ctx context.Context, viewer Viewer) (int, error) {
	return model.Query[models.RadioStation]().Scope(accessibleRadioStations(viewer)).Count(ctx)
}

// accessibleRadioStations is the viewer's own stations, and the public ones of their organization, whatever the
// license.
func accessibleRadioStations(viewer Viewer) func(*model.Builder[models.RadioStation]) *model.Builder[models.RadioStation] {
	return func(stations *model.Builder[models.RadioStation]) *model.Builder[models.RadioStation] {
		return stations.WhereGroup(func(stations *model.Builder[models.RadioStation]) *model.Builder[models.RadioStation] {
			stations = stations.WhereEq("user_id", viewer.ID)
			if !viewer.IncludesPublicMedia {
				return stations
			}

			return stations.OrWhereGroup(func(stations *model.Builder[models.RadioStation]) *model.Builder[models.RadioStation] {
				return stations.WhereEq("is_public", true).
					WhereHas("user", func(users *model.Builder[models.User]) *model.Builder[models.User] {
						return users.WhereEq("organization_id", viewer.OrganizationID)
					})
			})
		})
	}
}

func FindRadioStation(ctx context.Context, id string) (models.RadioStation, error) {
	return model.Find[models.RadioStation](ctx, id)
}

// GetRadioStation is the station as the viewer sees it.
func GetRadioStation(ctx context.Context, viewer Viewer, id string) (models.RadioStation, error) {
	return radioStationsWithDetails(viewer).Find(ctx, id)
}

// FindRadioStationForViewer is nil for a station the viewer may not access.
func FindRadioStationForViewer(ctx context.Context, viewer Viewer, id string) (*models.RadioStation, error) {
	return optional(GetRadioStation(ctx, viewer, id))
}

func GetRadioStations(ctx context.Context, viewer Viewer) ([]models.RadioStation, error) {
	return radioStationsWithDetails(viewer).OrderBy("id").Get(ctx)
}

func GetRecentRadioStations(ctx context.Context, viewer Viewer, limit int) ([]models.RadioStation, error) {
	return radioStationsWithDetails(viewer).OrderByDesc("created_at").OrderByDesc("id").Limit(limit).Get(ctx)
}

func GetRadioStationsOwnedBy(ctx context.Context, user models.User) ([]models.RadioStation, error) {
	return model.Query[models.RadioStation]().WhereEq("user_id", user.ID).Get(ctx)
}

func radioStationsWithDetails(viewer Viewer) *model.Builder[models.RadioStation] {
	return model.Query[models.RadioStation]().
		Scope(accessibleRadioStations(viewer)).
		WithQuery("favorites", ofUser[models.Favorite](viewer.User))
}

func FindPlaylistRadio(ctx context.Context, token string) (*models.PlaylistRadio, error) {
	return optional(model.Query[models.PlaylistRadio]().With("playlist").WhereEq("token", token).First(ctx))
}

func FindRadioOfPlaylist(ctx context.Context, playlistID string) (*models.PlaylistRadio, error) {
	return optional(model.Query[models.PlaylistRadio]().WhereEq("playlist_id", playlistID).First(ctx))
}

func FindFavoritesRadio(ctx context.Context, user models.User) (*models.PlaylistRadio, error) {
	return optional(model.Query[models.PlaylistRadio]().WhereEq("user_id", user.ID).First(ctx))
}
