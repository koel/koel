// Package youtube searches YouTube for videos about songs.
package youtube

import (
	"context"
	"encoding/json"
	"net/url"

	"go.laravel.com/cache"
	"go.laravel.com/httpclient"

	"app/models"
	"app/services/lookups"
	"app/services/settings"
	"app/support"
)

const searchEndpoint = "https://www.googleapis.com/youtube/v3/search"

// FindVideos is YouTube's own answer, or nil when the organization can't search YouTube. It needs the song's artist
// loaded.
func FindVideos(ctx context.Context, song models.Song, organizationID, pageToken string) (json.RawMessage, error) {
	apiKey, err := settings.YouTubeAPIKeyOf(ctx, organizationID)
	if apiKey == "" || err != nil {
		return nil, err
	}

	keywords := song.Title()
	if song.Artist != nil && song.Artist.IsStandard() {
		keywords += " " + song.Artist.Name()
	}

	key := support.CacheKey("YouTube search query", keywords, pageToken)

	return cache.Remember(ctx, key, lookups.Week, func(ctx context.Context) (json.RawMessage, error) {
		return search(ctx, apiKey, keywords, "10", pageToken)
	})
}

// TrySearching fails when YouTube refuses the API key.
func TrySearching(ctx context.Context, apiKey string) error {
	_, err := search(ctx, apiKey, "Pink Floyd Comfortably Numb", "1", "")

	return err
}

func search(ctx context.Context, apiKey, keywords, limit, pageToken string) (json.RawMessage, error) {
	return httpclient.
		Query(url.Values{
			"part": {"snippet"}, "type": {"video"}, "maxResults": {limit}, "pageToken": {pageToken},
			"q": {keywords}, "key": {apiKey},
		}).
		RedactURL().
		Timeout(lookups.Timeout).
		GetJSON[json.RawMessage](ctx, searchEndpoint)
}
