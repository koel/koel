package resources

import (
	"sync"
	"time"

	"go.laravel.com/web"

	"app/config"
	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
)

const dateLayout = "2006-01-02T15:04:05.000000Z"

// View is who resources are shown to, and what else they depend on.
type View struct {
	Viewer repositories.Viewer
	koel   config.Koel
	origin string

	// managesSongs reports whether the viewer may edit every album and artist, which only the community edition allows.
	managesSongs func() (bool, error)
	// managesRadioStations reports whether the viewer may edit every radio station of their organization.
	managesRadioStations func() (bool, error)
}

func ViewOf(r *web.Request) (View, error) {
	viewer, err := repositories.ViewerOf(r, *r.User[models.User]())

	return View{
		Viewer: viewer,
		koel:   services.From(r).Koel,
		origin: r.Root(),
		managesSongs: sync.OnceValues(func() (bool, error) {
			if viewer.IsPlus {
				return false, nil
			}

			return repositories.UserHasPermission(r, viewer.User, enums.ManageSongs)
		}),
		managesRadioStations: sync.OnceValues(func() (bool, error) {
			return repositories.UserHasPermission(r, viewer.User, enums.ManageRadioStations)
		}),
	}, err
}

// GuestView shows what doesn't depend on a viewer to someone who isn't logged in.
func GuestView(r *web.Request) View {
	return View{koel: services.From(r).Koel, origin: r.Root()}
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
