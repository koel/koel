// Package themes manages the looks Koel Plus users make.
package themes

import (
	"context"

	"go.laravel.com/model"

	"app/models"
	"app/services/images"
	"app/support"
	"app/values"
)

var (
	backgroundConfig = images.WritingConfig{Quality: images.DefaultWritingConfig.Quality, MaxWidth: 2560}
	thumbnailConfig  = images.WritingConfig{Quality: images.DefaultWritingConfig.Quality, MaxWidth: 640}
)

// Design is a theme as its maker describes it, with the background image as base64 data.
type Design struct {
	Name            string
	BackgroundImage string
	Properties      values.ThemeProperties
}

// Create strips the colors and the font of markup, as they end up in CSS, and keeps the background image large and as
// a thumbnail.
func Create(ctx context.Context, owner models.User, design Design) (models.Theme, error) {
	properties := design.Properties
	for _, text := range []*string{&properties.FgColor, &properties.BgColor, &properties.HighlightColor, &properties.FontFamily} {
		*text = support.StripMarkup(*text)
	}

	theme := models.Theme{UserID: owner.ID, Name: design.Name}

	if design.BackgroundImage != "" {
		background, err := images.StoreBase64(ctx, design.BackgroundImage, backgroundConfig)
		if err != nil {
			return models.Theme{}, err
		}
		properties.BgImage = background

		thumbnail, err := images.StoreBase64(ctx, design.BackgroundImage, thumbnailConfig)
		if err != nil {
			return models.Theme{}, err
		}
		theme.Thumbnail = &thumbnail
	}

	theme.Properties = values.Lenient[values.ThemeProperties]{V: properties}
	err := model.Create(ctx, &theme)

	return theme, err
}

func Delete(ctx context.Context, theme models.Theme) error {
	return model.Delete(ctx, &theme)
}
