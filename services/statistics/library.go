package statistics

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	koelconfig "app/config"
	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/library"
	"app/support"
	"app/values"
)

// LibraryOf is the figures on the viewer's library page. Guests see none.
func LibraryOf(ctx context.Context, viewer repositories.Viewer) ([]values.LibraryStatistic, error) {
	role, err := repositories.GetUserRole(ctx, viewer.User)
	if role == enums.RoleGuest || err != nil {
		return []values.LibraryStatistic{}, err
	}

	var statistics []values.LibraryStatistic
	for _, figure := range *laravel.ServicesOf[*support.NamedList[LibraryFigure]](ctx) {
		statistic, err := figure.Value(ctx, viewer)
		if err != nil {
			return nil, err
		}

		if statistic != nil {
			statistics = append(statistics, *statistic)
		}
	}

	return statistics, nil
}

// LibraryFigure is one figure on the viewer's library page, or nil to show none.
type LibraryFigure func(ctx context.Context, viewer repositories.Viewer) (*values.LibraryStatistic, error)

// LibraryFigures are Koel's own: songs, albums, artists, podcasts, episodes, radio_stations and storage, in that
// order. Podcasts and episodes show only when Koel has podcasts, radio stations only when it has radio, and the
// storage used only to the organization's owner.
func LibraryFigures() support.NamedList[LibraryFigure] {
	return support.NamedList[LibraryFigure]{
		{Name: "songs", Value: counted("songs", "Songs", library.SongCount, always)},
		{Name: "albums", Value: counted("albums", "Albums", library.AlbumCount, always)},
		{Name: "artists", Value: counted("artists", "Artists", library.ArtistCount, always)},
		{Name: "podcasts", Value: counted("podcasts", "Podcasts", repositories.CountPodcastSubscriptionsOfViewer, usesPodcasts)},
		{Name: "episodes", Value: counted("episodes", "Episodes", repositories.CountEpisodesOfViewer, usesPodcasts)},
		{Name: "radio_stations", Value: counted("radio_stations", "Radio stations", repositories.CountRadioStationsOfViewer, usesRadio)},
		{Name: "storage", Value: storageUsed},
	}
}

func counted(
	key, label string,
	count func(ctx context.Context, viewer repositories.Viewer) (int, error),
	isShown func(koel koelconfig.Koel) bool,
) LibraryFigure {
	return func(ctx context.Context, viewer repositories.Viewer) (*values.LibraryStatistic, error) {
		if !isShown(services.From(ctx).Koel) {
			return nil, nil
		}

		counted, err := count(ctx, viewer)

		return &values.LibraryStatistic{Key: key, Label: label, Value: int64(counted), Unit: "count"}, err
	}
}

func always(koelconfig.Koel) bool { return true }

func usesPodcasts(koel koelconfig.Koel) bool { return koel.UsesPodcasts }

func usesRadio(koel koelconfig.Koel) bool { return koel.UsesRadio }

func storageUsed(ctx context.Context, viewer repositories.Viewer) (*values.LibraryStatistic, error) {
	organization, err := model.Find[models.Organization](ctx, viewer.OrganizationID)
	if err != nil || organization.OwnerID == nil || *organization.OwnerID != viewer.ID {
		return nil, err
	}

	size, err := library.SongFileSize(ctx, viewer)

	return &values.LibraryStatistic{Key: "storage", Label: "Storage used", Value: size, Unit: "bytes"}, err
}
