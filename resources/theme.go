package resources

import (
	"fmt"

	"app/models"
)

type ThemeResource struct {
	Type           string                  `json:"type"`
	ID             string                  `json:"id"`
	Name           string                  `json:"name"`
	ThumbnailColor string                  `json:"thumbnail_color"`
	ThumbnailImage string                  `json:"thumbnail_image"`
	Properties     ThemePropertiesResource `json:"properties"`
	IsCustom       bool                    `json:"is_custom"`
}

// ThemePropertiesResource holds the values of the theme's CSS variables.
type ThemePropertiesResource struct {
	FgColor        string `json:"--color-fg"`
	BgColor        string `json:"--color-bg"`
	BgImage        string `json:"--bg-image"`
	HighlightColor string `json:"--color-highlight"`
	FontFamily     string `json:"--font-family"`
	FontSize       string `json:"--font-size"`
}

func Theme(theme models.Theme, view View) ThemeResource {
	properties := theme.Properties.V

	resource := ThemeResource{
		Type:           "themes",
		ID:             theme.ID,
		Name:           theme.Name,
		ThumbnailColor: properties.BgColor,
		Properties: ThemePropertiesResource{
			FgColor:        properties.FgColor,
			BgColor:        properties.BgColor,
			HighlightColor: properties.HighlightColor,
			FontFamily:     properties.FontFamily,
			FontSize:       properties.FontSizeCSS(),
		},
		IsCustom: true,
	}
	if url := view.imageURL(theme.Thumbnail); url != nil {
		resource.ThumbnailImage = *url
	}
	if url := view.imageURL(&properties.BgImage); url != nil {
		resource.Properties.BgImage = fmt.Sprintf(`url("%s")`, *url)
	}

	return resource
}

func Themes(themes []models.Theme, view View) []ThemeResource {
	return mapTo(themes, func(theme models.Theme) ThemeResource { return Theme(theme, view) })
}
