package resources

import (
	"app/models"
	"app/policies"
)

type RadioStationResource struct {
	Type        string      `json:"type"`
	Name        string      `json:"name"`
	ID          string      `json:"id"`
	URL         string      `json:"url"`
	HomepageURL *string     `json:"homepage_url"`
	Logo        *string     `json:"logo"`
	Description *string     `json:"description"`
	IsPublic    bool        `json:"is_public"`
	CreatedAt   *string     `json:"created_at"`
	Favorite    bool        `json:"favorite"`
	Permissions Permissions `json:"permissions"`
}

// RadioStations needs stations a repository loaded for the viewer.
func RadioStations(stations []models.RadioStation, view View) ([]RadioStationResource, error) {
	managesRadioStations, err := view.managesRadioStations()
	if err != nil {
		return nil, err
	}

	return mapTo(stations, func(station models.RadioStation) RadioStationResource {
		canEdit := policies.CanEditAccessibleRadioStation(view.Viewer.User, station, managesRadioStations)

		return RadioStationResource{
			Type:        "radio-stations",
			Name:        station.Name,
			ID:          station.ID,
			URL:         station.URL,
			HomepageURL: station.HomepageURL,
			Logo:        view.imageURL(station.Logo),
			Description: station.Description,
			IsPublic:    station.IsPublic,
			CreatedAt:   formatDate(station.CreatedAt),
			Favorite:    station.IsFavorite(),
			Permissions: Permissions{Edit: canEdit, Delete: canEdit},
		}
	}), nil
}

// RadioStation is RadioStations for one station.
func RadioStation(station models.RadioStation, view View) (RadioStationResource, error) {
	stations, err := RadioStations([]models.RadioStation{station}, view)
	if err != nil {
		return RadioStationResource{}, err
	}

	return stations[0], nil
}
