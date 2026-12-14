package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/enums"
	"app/models"
	"app/services/settings"
	"app/services/themes"
	"app/support"
	"app/values"
)

type UpdateMediaPath struct {
	Path *string `json:"path"`
}

type ActivateLicense struct {
	Key string `json:"key"`
}

func (input *ActivateLicense) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Key, rule.Required))
}

type UpdateBranding struct {
	Name  string  `json:"name"`
	Logo  *string `json:"logo"`
	Cover *string `json:"cover"`
}

// Rules check an image only when it isn't the one shown now.
func (input *UpdateBranding) Rules(r *web.Request) (validation.Rules, error) {
	current, err := settings.BrandingOf(r, r.User[models.User]().OrganizationID)

	return validation.For(input,
		rule.Field(&input.Name, rule.Required),
		rule.Field(&input.Logo, rule.When(!isSameText(input.Logo, current.Logo), imageData)),
		rule.Field(&input.Cover, rule.When(!isSameText(input.Cover, current.Cover), imageData)),
	), err
}

func (input *UpdateBranding) Branding() settings.Branding {
	return settings.Branding{Name: input.Name, Logo: input.Logo, Cover: input.Cover}
}

func isSameText(first, second *string) bool {
	return first != nil && second != nil && *first == *second
}

type UpdateYouTubeSettings struct {
	APIKey *string `json:"api_key"`
}

func (input *UpdateYouTubeSettings) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.APIKey, rule.Max(500)))
}

type UpdateAISettings struct {
	Enabled  *bool            `json:"enabled"`
	Provider enums.AIProvider `json:"provider"`
	APIKey   *string          `json:"api_key"`
}

func (input *UpdateAISettings) Rules(r *web.Request) (validation.Rules, error) {
	current, err := settings.AIOf(r, r.User[models.User]().OrganizationID)
	needsKey := input.Enabled != nil && *input.Enabled && current.KeyFor(input.Provider) == ""

	return validation.For(input,
		rule.Field(&input.Enabled, rule.Required),
		rule.Field(&input.Provider, rule.Required, rule.In(enums.AIProviders...)),
		rule.Field(&input.APIKey, rule.When(needsKey, rule.Required), rule.Max(500)),
	), err
}

type StoreTheme struct {
	Name            string   `json:"name"`
	FgColor         *string  `json:"fg_color"`
	BgColor         *string  `json:"bg_color"`
	BackgroundImage *string  `json:"bg_image"`
	HighlightColor  *string  `json:"highlight_color"`
	FontFamily      *string  `json:"font_family"`
	FontSize        *float64 `json:"font_size"`
}

func (input *StoreTheme) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Name, rule.Required, rule.Max(191)),
		rule.Field(&input.BackgroundImage, imageData),
	)
}

func (input *StoreTheme) Design() themes.Design {
	design := themes.Design{
		Name:            input.Name,
		BackgroundImage: support.ValueOf(input.BackgroundImage),
		Properties: values.ThemeProperties{
			FgColor:        support.ValueOf(input.FgColor),
			BgColor:        support.ValueOf(input.BgColor),
			HighlightColor: support.ValueOf(input.HighlightColor),
			FontFamily:     support.ValueOf(input.FontFamily),
		},
	}
	if input.FontSize != nil {
		design.Properties.FontSize = *input.FontSize
	}

	return design
}
