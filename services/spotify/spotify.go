// Package spotify finds the images Spotify has for artists and albums.
package spotify

import (
	"context"
	"errors"
	"net/url"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/httpclient"

	"app/services"
	"app/services/lookups"
)

const (
	tokenEndpoint  = "https://accounts.spotify.com/api/token"
	searchEndpoint = "https://api.spotify.com/v1/search"
	accessTokenKey = "spotify.access_token"

	// accessTokenLifetime is a minute less than Spotify's hour.
	accessTokenLifetime = 59 * time.Minute
)

type results struct {
	Items []struct {
		Images []struct {
			URL string `json:"url"`
		} `json:"images"`
	} `json:"items"`
}

func (found results) firstImage() string {
	if len(found.Items) == 0 || len(found.Items[0].Images) == 0 {
		return ""
	}

	return found.Items[0].Images[0].URL
}

// FindArtistImage is empty when Spotify has none.
func FindArtistImage(ctx context.Context, name string) (string, error) {
	found, err := search(ctx, name, "artist")

	return found.Artists.firstImage(), err
}

// FindAlbumCover is empty when Spotify has none.
func FindAlbumCover(ctx context.Context, name, artistName string) (string, error) {
	found, err := search(ctx, name+" artist:"+artistName, "album")

	return found.Albums.firstImage(), err
}

// TryLookup fails when Spotify grants no new token, or doesn't find an artist everyone knows.
func TryLookup(ctx context.Context) error {
	if err := cache.Forget(ctx, accessTokenKey); err != nil {
		return err
	}

	image, err := FindArtistImage(ctx, "Pink Floyd")
	if image == "" && err == nil {
		return errors.New("no result returned")
	}

	return err
}

type searchResults struct {
	Artists results `json:"artists"`
	Albums  results `json:"albums"`
}

func search(ctx context.Context, query, kind string) (searchResults, error) {
	accessToken, err := accessToken(ctx)
	if err != nil {
		return searchResults{}, err
	}

	return httpclient.Token(accessToken).
		Query(url.Values{"q": {query}, "type": {kind}, "limit": {"1"}}).
		Timeout(lookups.Timeout).
		GetJSON[searchResults](ctx, searchEndpoint)
}

func accessToken(ctx context.Context) (string, error) {
	return cache.Remember(ctx, accessTokenKey, accessTokenLifetime, func(ctx context.Context) (string, error) {
		koel := services.From(ctx).Koel

		granted, err := httpclient.BasicAuth(koel.SpotifyClientID, koel.SpotifyClientSecret).
			Form(url.Values{"grant_type": {"client_credentials"}}).
			Timeout(lookups.Timeout).
			PostJSON[struct {
			AccessToken string `json:"access_token"`
		}](ctx, tokenEndpoint)

		return granted.AccessToken, err
	})
}
