package enums

// SSOProvider is a provider users log in with through /auth/{provider}/….
type SSOProvider string

const (
	SSOGoogle        SSOProvider = "google"
	SSOOpenIDConnect SSOProvider = "oidc"
)

// Label is the name Koel stores as the user's sso_provider.
func (provider SSOProvider) Label() string {
	if provider == SSOGoogle {
		return "Google"
	}

	return "OpenID Connect"
}
