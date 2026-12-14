// Package geolocation tells which country a visitor's IP address is in.
package geolocation

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/httpclient"

	"app/services"
	"app/services/lookups"
	"app/support"
)

const endpoint = "https://api.ipinfo.io/lite/{ip}"

// CountryCodeOf is empty when IPinfo isn't set up or doesn't know the address.
func CountryCodeOf(ctx context.Context, ip string) (string, error) {
	token := services.From(ctx).Koel.IPinfoToken
	if token == "" {
		return "", nil
	}

	key := support.CacheKey("IP to country code", ip)

	return cache.Remember(ctx, key, support.Forever, func(ctx context.Context) (string, error) {
		found, err := httpclient.URLParameters("ip", ip).
			QueryParam("token", token).
			RedactURL().
			Timeout(lookups.Timeout).
			GetJSON[struct {
			CountryCode string `json:"country_code"`
		}](ctx, endpoint)

		return found.CountryCode, err
	})
}
