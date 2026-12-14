// Package pages prepares what Koel's web pages tell the frontend.
package pages

import (
	"context"
	"slices"

	"go.laravel.com/config"
	"go.laravel.com/web"

	koelconfig "app/config"
	"app/services"
	"app/services/settings"
	"app/services/users"
)

// Globals are the frontend's window.KOEL.
type Globals struct {
	BaseURL          string            `json:"base_url"`
	Build            *string           `json:"build"`
	CleanURLs        bool              `json:"clean_urls"`
	IsDemo           bool              `json:"is_demo"`
	Pusher           Pusher            `json:"pusher"`
	Reverb           *struct{}         `json:"reverb"`
	ServerSentEvents bool              `json:"server_sent_events"`
	Branding         settings.Branding `json:"branding"`
	Gravatar         Gravatar          `json:"gravatar"`
}

// Pusher is always empty: the frontend expects it, but Koel sends live updates itself.
type Pusher struct {
	AppKey     *string `json:"app_key"`
	AppCluster *string `json:"app_cluster"`
}

type Gravatar struct {
	URL     string `json:"url"`
	Default string `json:"default"`
}

// AppGlobals are the ones only the main app gets.
type AppGlobals struct {
	MailerConfigured        bool     `json:"mailer_configured"`
	SSOProviders            []string `json:"sso_providers"`
	SSOOIDCLabel            string   `json:"sso_oidc_label"`
	AcceptedAudioExtensions []string `json:"accepted_audio_extensions"`
}

// Shell is what every page that loads the frontend needs.
type Shell struct {
	Koel      Globals
	StaticURL string
}

func ShellOf(r *web.Request) (Shell, error) {
	branding, err := visitedBranding(r)
	if err != nil {
		return Shell{}, err
	}

	koel := services.From(r).Koel
	origin := services.OriginOf(r)

	var build *string
	if id := services.From(r).Frontend.BuildID(r); id != "" {
		build = &id
	}

	return Shell{
		StaticURL: koel.StaticURL(origin, ""),
		Koel: Globals{
			BaseURL:          origin + "/",
			Build:            build,
			CleanURLs:        koel.UsesCleanURLs,
			IsDemo:           koel.IsDemo,
			ServerSentEvents: services.From(r).SendsLiveEvents,
			Branding:         branding,
			Gravatar:         Gravatar{URL: koel.GravatarURL, Default: koel.GravatarDefault},
		},
	}, nil
}

func AppGlobalsOf(ctx context.Context) (AppGlobals, error) {
	plus, err := services.IsPlus(ctx)
	if err != nil {
		return AppGlobals{}, err
	}

	sso := services.From(ctx).SSO
	providers := []string{}
	if plus {
		providers = slices.Concat(providers, sso.Providers())
	}

	return AppGlobals{
		MailerConfigured:        sendsMail(config.From(ctx).Mail.Mailer),
		SSOProviders:            providers,
		SSOOIDCLabel:            sso.OIDCButtonLabel,
		AcceptedAudioExtensions: koelconfig.AcceptedAudioExtensions,
	}, nil
}

func sendsMail(mailer string) bool {
	return mailer != "" && mailer != "log"
}

func visitedBranding(ctx context.Context) (settings.Branding, error) {
	organization, err := users.VisitedOrganization(ctx)
	if err != nil {
		return settings.Branding{}, err
	}

	return settings.BrandingOf(ctx, organization.ID)
}
