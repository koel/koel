// Package pages prepares what Koel's web pages tell the frontend.
package pages

import (
	"context"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/web"

	koelconfig "app/config"
	"app/services"
	"app/services/settings"
	"app/services/users"
	"app/support"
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

	// ExtraFields are written into the same JSON object, for the app running Koel to add its own.
	ExtraFields map[string]any `json:",embed"`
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
	var shell Shell
	for _, step := range *laravel.ServicesOf[*support.NamedList[ShellStep]](r) {
		if err := step.Value(r, &shell); err != nil {
			return Shell{}, err
		}
	}

	return shell, nil
}

// ShellStep fills in part of the shell, and may change what earlier steps filled in.
type ShellStep func(r *web.Request, shell *Shell) error

// ShellSteps are Koel's own: globals and branding, in that order.
func ShellSteps() support.NamedList[ShellStep] {
	return support.NamedList[ShellStep]{
		{Name: "globals", Value: fillGlobals},
		{Name: "branding", Value: fillBranding},
	}
}

func fillGlobals(r *web.Request, shell *Shell) error {
	koel := services.From(r).Koel
	origin := services.OriginOf(r)

	var build *string
	if id := services.From(r).Frontend.BuildID(r); id != "" {
		build = &id
	}

	shell.StaticURL = koel.StaticURL(origin, "")
	shell.Koel.BaseURL = origin + "/"
	shell.Koel.Build = build
	shell.Koel.CleanURLs = koel.UsesCleanURLs
	shell.Koel.IsDemo = koel.IsDemo
	shell.Koel.ServerSentEvents = services.From(r).SendsLiveEvents
	shell.Koel.Gravatar = Gravatar{URL: koel.GravatarURL, Default: koel.GravatarDefault}
	shell.Koel.ExtraFields = map[string]any{}

	return nil
}

func fillBranding(r *web.Request, shell *Shell) error {
	var err error
	shell.Koel.Branding, err = visitedBranding(r)

	return err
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
