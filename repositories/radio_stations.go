package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

func CountRadioStationsOfViewer(ctx context.Context, viewer Viewer) (int, error) {
	return model.Query[models.RadioStation]().Scope(viewer.accessibleRadioStations).Count(ctx)
}

// accessibleRadioStations is the viewer's own stations, and the public ones of their organization, whatever the
// license.
func (viewer Viewer) accessibleRadioStations(stations *model.Builder[models.RadioStation]) *model.Builder[models.RadioStation] {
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
