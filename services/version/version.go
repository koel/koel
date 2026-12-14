// Package version tells which Koel release is the latest.
package version

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/cache"
	frameworkconfig "go.laravel.com/config"
	"go.laravel.com/httpclient"

	"app/config"
)

const (
	tagsURL        = "https://api.github.com/repos/koel/koel/tags"
	LatestCacheKey = "koel:latest-version"
)

// Latest is checked once a day, and is the current version when GitHub can't tell.
func Latest(ctx context.Context) (string, error) {
	return cache.Remember(ctx, LatestCacheKey, 24*time.Hour, func(ctx context.Context) (string, error) {
		response, err := httpclient.Timeout(5*time.Second).Get(context.WithoutCancel(ctx), tagsURL)
		if err != nil || response.Failed() {
			return config.Version, nil
		}

		tags, err := response.JSON[[]struct {
			Name string `json:"name"`
		}]()
		if len(tags) == 0 || err != nil {
			return config.Version, nil
		}

		return tags[0].Name, nil
	})
}

// UserAgent identifies this Koel to the services that ask who their clients are.
func UserAgent(ctx context.Context) string {
	app := frameworkconfig.From(ctx).App

	return fmt.Sprintf("%s/%s( %s )", app.Name, config.Version, app.URL)
}
