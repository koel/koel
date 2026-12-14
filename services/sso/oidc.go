package sso

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"go.laravel.com/auth/social"
	"go.laravel.com/urls"
	"go.laravel.com/web"
	"golang.org/x/oauth2"

	"app/services"
)

const (
	OpenIDConnectProvider = "oidc"

	openIDConnectSessionKey = "_sso.oidc"
	discoveryTimeout        = 10 * time.Second
)

type pendingOpenIDConnectLogin struct {
	State    string `json:"state"`
	Verifier string `json:"verifier"`
}

// OpenIDConnectAuthorizationURL starts a login at the OpenID Connect server, whose endpoints come from its discovery
// document, read on the first login that reads it successfully.
func OpenIDConnectAuthorizationURL(r *web.Request) (string, error) {
	client, _, err := openIDConnectClient(r)
	if err != nil {
		return "", err
	}

	login := pendingOpenIDConnectLogin{State: rand.Text(), Verifier: oauth2.GenerateVerifier()}
	r.Session().Put(openIDConnectSessionKey, login)

	return client.AuthCodeURL(login.State, oauth2.S256ChallengeOption(login.Verifier)), nil
}

// OpenIDConnectProfile finishes the login the session started and reads the user's profile from the server's user
// info endpoint.
func OpenIDConnectProfile(r *web.Request) (*social.Profile, error) {
	client, provider, err := openIDConnectClient(r)
	if err != nil {
		return nil, err
	}

	code, verifier, err := openIDConnectCallback(r)
	if err != nil {
		return nil, err
	}

	token, err := client.Exchange(r, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, &social.ProviderError{Provider: OpenIDConnectProvider, Reason: err.Error()}
	}

	profile, err := social.UserInfo(provider.UserInfoEndpoint())(r, social.Token{Access: token.AccessToken})
	if err != nil {
		return nil, &social.ProviderError{Provider: OpenIDConnectProvider, Reason: err.Error()}
	}

	profile.Provider = OpenIDConnectProvider
	profile.Name = firstFilledClaim(profile.Raw, "name", "preferred_username", "email", "sub")

	return profile, nil
}

func openIDConnectClient(r *web.Request) (*oauth2.Config, *oidc.Provider, error) {
	config := services.From(r).SSO
	if !config.HasOpenIDConnect() {
		return nil, nil, social.ErrNotConfigured
	}

	provider, err := discover(r, config.OIDCIssuer)
	if err != nil {
		return nil, nil, err
	}

	return &oauth2.Config{
		ClientID:     config.OIDCClientID,
		ClientSecret: config.OIDCClientSecret,
		Endpoint:     provider.Endpoint(),
		RedirectURL:  services.From(r).Koel.SecureURL(urls.To(r, "/auth/"+OpenIDConnectProvider+"/callback")),
		Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
	}, provider, nil
}

func discover(ctx context.Context, issuer string) (*oidc.Provider, error) {
	discovered := &services.From(ctx).OpenIDConnectProvider
	if provider := discovered.Load(); provider != nil {
		return provider, nil
	}

	ctx = oidc.ClientContext(ctx, &http.Client{Timeout: discoveryTimeout})
	provider, err := oidc.NewProvider(oidc.InsecureIssuerURLContext(ctx, issuer), issuer)
	if err != nil {
		return nil, err
	}

	discovered.Store(provider)

	return provider, nil
}

func openIDConnectCallback(r *web.Request) (code, verifier string, err error) {
	login, found := r.Session().Pull[pendingOpenIDConnectLogin](openIDConnectSessionKey)
	query := r.URL.Query()

	if !found || subtle.ConstantTimeCompare([]byte(query.Get("state")), []byte(login.State)) != 1 {
		return "", "", social.ErrInvalidState
	}

	if query.Get("error") == "access_denied" {
		return "", "", social.ErrDenied
	}

	code = query.Get("code")
	if code == "" {
		return "", "", social.ErrInvalidState
	}

	return code, login.Verifier, nil
}

func firstFilledClaim(claims map[string]any, names ...string) string {
	for _, name := range names {
		if value, ok := claims[name].(string); ok && strings.TrimSpace(value) != "" {
			return value
		}
	}

	return ""
}
