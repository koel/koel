package resources

import (
	"context"
	"sync"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/web"

	koelconfig "app/config"
	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/viewers"
)

const dateLayout = "2006-01-02T15:04:05.000000Z"

// View is who resources are shown to, and what else they depend on.
type View struct {
	Viewer repositories.Viewer
	koel   koelconfig.Koel
	origin string

	// managesSongs reports whether the viewer may edit every album and artist, which only the community edition allows.
	managesSongs func() (bool, error)
	// managesRadioStations reports whether the viewer may edit every radio station of their organization.
	managesRadioStations func() (bool, error)
}

func ViewOf(r *web.Request) (View, error) {
	return viewFrom(r, *r.User[models.User](), services.OriginOf(r))
}

// ViewFor shows resources to the user outside a request, with links to the app's own URL.
func ViewFor(ctx context.Context, user models.User) (View, error) {
	return viewFrom(ctx, user, config.From(ctx).App.URL)
}

func viewFrom(ctx context.Context, user models.User, origin string) (View, error) {
	viewer, err := viewers.Of(ctx, user)

	return View{
		Viewer: viewer,
		koel:   services.From(ctx).Koel,
		origin: origin,
		managesSongs: sync.OnceValues(func() (bool, error) {
			if viewer.IsPlus {
				return false, nil
			}

			return repositories.UserHasPermission(ctx, viewer.User, enums.ManageSongs)
		}),
		managesRadioStations: sync.OnceValues(func() (bool, error) {
			return repositories.UserHasPermission(ctx, viewer.User, enums.ManageRadioStations)
		}),
	}, err
}

// ViewOfOwner shows a visitor what its owner put on another site, as the owner sees it.
func ViewOfOwner(r *web.Request, owner models.User) (View, error) {
	return viewFrom(r, owner, services.OriginOf(r))
}

// GuestView shows what doesn't depend on a viewer to someone who isn't logged in.
func GuestView(r *web.Request) View {
	return View{koel: services.From(r).Koel, origin: services.OriginOf(r)}
}

func (view View) imageURL(fileName *string) *string {
	if fileName == nil || *fileName == "" {
		return nil
	}

	return new(view.koel.ImageURL(view.origin, *fileName))
}

func formatDate(date *time.Time) *string {
	if date == nil {
		return nil
	}

	return new(date.UTC().Format(dateLayout))
}

// EditPermission is what the viewer may do with an album or an artist.
type EditPermission struct {
	Edit bool `json:"edit"`
}

type Permissions struct {
	Edit   bool `json:"edit"`
	Delete bool `json:"delete"`
}

// MusicBrainzAttributes show only when Koel uses MusicBrainz.
type MusicBrainzAttributes struct {
	MBID *string `json:"mbid"`
}

func (view View) musicBrainzAttributes(mbid *string) *MusicBrainzAttributes {
	if !view.koel.UsesMusicBrainz {
		return nil
	}

	return &MusicBrainzAttributes{MBID: mbid}
}

func mapTo[T, R any](items []T, resource func(item T) R) []R {
	mapped := make([]R, len(items))
	for i, item := range items {
		mapped[i] = resource(item)
	}

	return mapped
}
