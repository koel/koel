// Package itunes finds songs in the iTunes Store.
package itunes

import (
	"context"
	"net/url"

	"go.laravel.com/cache"
	"go.laravel.com/httpclient"

	"app/models"
	"app/services/lookups"
	"app/support"
)

const (
	searchEndpoint = "https://itunes.apple.com/search"
	affiliateID    = "1000lsGu"
)

// FindTrackURL links to the song's page with Koel's affiliate ID, and is empty when the store doesn't have the song.
// It needs the album's artist loaded.
func FindTrackURL(ctx context.Context, title string, album models.Album) (string, error) {
	term := title
	if album.IsStandard() {
		term += " " + album.Name()
	}

	if album.Artist != nil && album.Artist.IsStandard() {
		term += " " + album.Artist.Name()
	}

	key := support.CacheKey("iTunes track URL", term)

	return cache.Remember(ctx, key, lookups.Week, func(ctx context.Context) (string, error) {
		return searchTrackURL(ctx, term)
	})
}

func searchTrackURL(ctx context.Context, term string) (string, error) {
	found, err := httpclient.
		Query(url.Values{"term": {term}, "media": {"music"}, "entity": {"song"}, "limit": {"1"}}).
		Timeout(lookups.Timeout).
		GetJSON[struct {
		Results []struct {
			TrackViewURL string `json:"trackViewUrl"`
		} `json:"results"`
	}](ctx, searchEndpoint)
	if len(found.Results) == 0 || found.Results[0].TrackViewURL == "" || err != nil {
		return "", err
	}

	page, err := url.Parse(found.Results[0].TrackViewURL)
	if err != nil {
		return "", err
	}

	query := page.Query()
	query.Set("at", affiliateID)
	page.RawQuery = query.Encode()

	return page.String(), nil
}
