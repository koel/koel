package statistics

import (
	"context"

	"go.laravel.com/model"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/library"
	"app/values"
)

// LibraryOf is the figures on the viewer's library page. Guests see none, and only the organization's owner sees the
// storage used.
func LibraryOf(ctx context.Context, viewer repositories.Viewer) ([]values.LibraryStatistic, error) {
	role, err := repositories.GetUserRole(ctx, viewer.User)
	if role == enums.RoleGuest || err != nil {
		return []values.LibraryStatistic{}, err
	}

	var statistics []values.LibraryStatistic
	for _, figure := range countedFigures(ctx) {
		count, err := figure.count(ctx, viewer)
		if err != nil {
			return nil, err
		}

		statistics = append(statistics, values.LibraryStatistic{
			Key: figure.key, Label: figure.label, Value: int64(count), Unit: "count",
		})
	}

	organization, err := model.Find[models.Organization](ctx, viewer.OrganizationID)
	if err != nil || organization.OwnerID == nil || *organization.OwnerID != viewer.ID {
		return statistics, err
	}

	size, err := library.SongFileSize(ctx, viewer)

	return append(statistics, values.LibraryStatistic{
		Key: "storage", Label: "Storage used", Value: size, Unit: "bytes",
	}), err
}

type countedFigure struct {
	key, label string
	count      func(ctx context.Context, viewer repositories.Viewer) (int, error)
}

func countedFigures(ctx context.Context) []countedFigure {
	koel := services.From(ctx).Koel
	figures := []countedFigure{
		{"songs", "Songs", library.SongCount},
		{"albums", "Albums", library.AlbumCount},
		{"artists", "Artists", library.ArtistCount},
	}

	if koel.UsesPodcasts {
		figures = append(figures,
			countedFigure{"podcasts", "Podcasts", repositories.CountPodcastSubscriptionsOfViewer},
			countedFigure{"episodes", "Episodes", repositories.CountEpisodesOfViewer},
		)
	}

	if koel.UsesRadio {
		figures = append(figures, countedFigure{"radio_stations", "Radio stations", repositories.CountRadioStationsOfViewer})
	}

	return figures
}
