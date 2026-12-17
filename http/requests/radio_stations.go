package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/radiostations"
	"app/support"
)

const longestStationName = 191

type SaveRadioStation struct {
	URL         string                        `json:"url"`
	Name        string                        `json:"name"`
	Logo        validation.Sometimes[*string] `json:"logo"`
	Description *string                       `json:"description"`
	IsPublic    *bool                         `json:"is_public"`
	HomepageURL *string                       `json:"homepage_url"`
}

// Rules let a user add each URL once. The station the route names may keep its own.
func (input *SaveRadioStation) Rules(r *web.Request) (validation.Rules, error) {
	unused := unusedStationURL(r, r.PathValue("radio_station"))

	return validation.For(input,
		rule.Field(&input.URL, rule.Bail, rule.Required, rule.URL, unused, publicURL, audioStream),
		rule.Field(&input.Name, rule.Required, rule.Max(longestStationName)),
		rule.Field(&input.Logo, imageData),
		rule.Field(&input.HomepageURL, rule.URL),
	), nil
}

// unusedStationURL lets the station with the ID, if any, keep its URL.
func unusedStationURL(r *web.Request, id string) validation.Rule {
	unused := rule.Unique("radio_stations", "url").Where("user_id", r.User[models.User]().ID)
	if id != "" {
		unused = unused.Ignore(id)
	}

	return unused
}

func (input *SaveRadioStation) Details() radiostations.Details {
	return radiostations.Details{
		URL:         input.URL,
		Name:        input.Name,
		Description: support.ValueOf(input.Description),
		IsPublic:    input.IsPublic != nil && *input.IsPublic,
		HomepageURL: input.HomepageURL,
		Logo:        input.Logo,
	}
}
