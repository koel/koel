package passkeys

import (
	"cmp"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/services"
)

const ceremonyTimeout = time.Minute

// RelyingParty is the WebAuthn relying party a request talks to: PASSKEYS_DOMAIN, or the host of APP_URL. A request to
// that host or a subdomain of it may also complete passkey ceremonies from its own origin.
type RelyingParty struct {
	ID      string
	Origins []string
}

func RelyingPartyOf(r *web.Request) RelyingParty {
	appURL := config.From(r).App.URL
	parsed, err := url.Parse(appURL)
	if err != nil {
		return RelyingParty{}
	}

	party := RelyingParty{
		ID:      cmp.Or(services.From(r).Passkeys.Domain, parsed.Hostname()),
		Origins: []string{originOf(parsed)},
	}

	if host := r.Hostname(); host == party.ID || strings.HasSuffix(host, "."+party.ID) {
		if requestURL, err := url.Parse(services.OriginOf(r)); err == nil {
			party.Origins = append(party.Origins, originOf(requestURL))
		}
	}

	return party
}

func (party RelyingParty) AllowsOrigin(origin string) bool {
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return false
	}

	return slices.Contains(party.Origins, originOf(parsed))
}

func (party RelyingParty) webAuthn() (*webauthn.WebAuthn, error) {
	if protocol.ValidateRPID(party.ID) != nil {
		return nil, invalid(addressRejectedMessage)
	}

	return webauthn.New(&webauthn.Config{
		RPID:          party.ID,
		RPDisplayName: party.ID,
		RPOrigins:     party.Origins,
		Timeouts: webauthn.TimeoutsConfig{
			Login:        webauthn.TimeoutConfig{Enforce: true, Timeout: ceremonyTimeout},
			Registration: webauthn.TimeoutConfig{Enforce: true, Timeout: ceremonyTimeout},
		},
	})
}

// originOf is scheme://host[:port], with the scheme's default port left out.
func originOf(parsed *url.URL) string {
	host := strings.ToLower(parsed.Hostname())
	port := parsed.Port()

	if port != "" && !(parsed.Scheme == "https" && port == "443" || parsed.Scheme == "http" && port == "80") {
		host += ":" + port
	}

	return strings.ToLower(parsed.Scheme) + "://" + host
}
