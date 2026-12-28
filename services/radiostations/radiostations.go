// Package radiostations keeps users' radio stations, and relays what they broadcast.
package radiostations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/models"
	"app/repositories"
	"app/services/images"
	"app/services/tags"
)

// Details are what a user says about a station.
type Details struct {
	URL         string
	Name        string
	Description string
	IsPublic    bool
	HomepageURL *string
	Logo        validation.Sometimes[*string]
}

func Create(ctx context.Context, owner models.User, details Details) (models.RadioStation, error) {
	station := models.RadioStation{
		UserID:      owner.ID,
		URL:         details.URL,
		Name:        details.Name,
		Description: &details.Description,
		IsPublic:    details.IsPublic,
		HomepageURL: details.HomepageURL,
	}
	if logo := images.StoreReplacement(ctx, details.Logo); logo.Value != "" {
		station.Logo = &logo.Value
	}

	return station, model.Create(ctx, &station)
}

func Update(ctx context.Context, station *models.RadioStation, details Details) error {
	return model.Update(ctx, station, db.Values{
		"url":          details.URL,
		"name":         details.Name,
		"description":  details.Description,
		"is_public":    details.IsPublic,
		"homepage_url": details.HomepageURL,
		"logo":         images.StoreReplacement(ctx, details.Logo),
	})
}

func Delete(ctx context.Context, station *models.RadioStation) error {
	if err := model.Delete(ctx, station); err != nil {
		return err
	}

	return tags.DeleteEmpty(ctx)
}

func DeleteOwnedBy(ctx context.Context, user models.User) error {
	stations, err := repositories.GetRadioStationsOwnedBy(ctx, user)
	if err != nil {
		return err
	}

	for _, station := range stations {
		if err := Delete(ctx, &station); err != nil {
			return err
		}
	}

	return nil
}
