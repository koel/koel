package pages

import (
	"go.laravel.com/web"

	"app/services"
)

const backgroundColor = "#111111"

// Manifest lets a browser install Koel as an app.
type Manifest struct {
	Name            string `json:"name"`
	StartURL        string `json:"start_url"`
	Display         string `json:"display"`
	Orientation     string `json:"orientation"`
	Icons           []Icon `json:"icons"`
	BackgroundColor string `json:"background_color"`
	Description     string `json:"description"`
	ThemeColor      string `json:"theme_color"`
}

type Icon struct {
	Source string `json:"src"`
	Sizes  string `json:"sizes"`
	Type   string `json:"type"`
}

func AppManifestOf(r *web.Request) (Manifest, error) {
	return manifestOf(r, "", "/")
}

func RemoteManifestOf(r *web.Request) (Manifest, error) {
	return manifestOf(r, " Remote Controller", "/remote")
}

func manifestOf(r *web.Request, nameSuffix, startPath string) (Manifest, error) {
	branding, err := visitedBranding(r)
	if err != nil {
		return Manifest{}, err
	}

	origin := services.OriginOf(r)

	return Manifest{
		Name:        branding.Name + nameSuffix,
		StartURL:    origin + startPath,
		Display:     "standalone",
		Orientation: "portrait",
		Icons: []Icon{{
			Source: services.From(r).Koel.StaticURL(origin, "img/icon.png"),
			Sizes:  "192x192",
			Type:   "image/png",
		}},
		BackgroundColor: backgroundColor,
		Description:     "Personal audio streaming service that works.",
		ThemeColor:      backgroundColor,
	}, nil
}
