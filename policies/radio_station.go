package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/enums"
	"app/models"
	"app/repositories"
)

func CreateRadioStation() auth.Ability[models.User] {
	return notGuest
}

// AccessRadioStation allows the user's own stations, and the public ones of their organization.
func AccessRadioStation(station *models.RadioStation) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if station.UserID == user.ID {
			return nil
		}

		if !station.IsPublic {
			return auth.Allow(false)
		}

		return denyUnless(repositories.IsRadioStationOwnerInOrganization(ctx, *station, user.OrganizationID))
	}
}

// EditRadioStation allows the owner, or anyone in the organization who manages radio stations, whatever the license.
func EditRadioStation(station *models.RadioStation) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if station.UserID == user.ID {
			return nil
		}

		manages, err := hasPermission(ctx, user, enums.ManageRadioStations)
		if !manages || err != nil {
			return denyUnless(manages, err)
		}

		return denyUnless(repositories.IsRadioStationOwnerInOrganization(ctx, *station, user.OrganizationID))
	}
}

func DeleteRadioStation(station *models.RadioStation) auth.Ability[models.User] {
	return EditRadioStation(station)
}

// CanEditAccessibleRadioStation is EditRadioStation for a station the user may access, which is always one of their
// organization.
func CanEditAccessibleRadioStation(user models.User, station models.RadioStation, managesRadioStations bool) bool {
	return station.UserID == user.ID || managesRadioStations
}
