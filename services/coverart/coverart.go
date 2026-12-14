// Package coverart finds album covers in the Cover Art Archive, which MusicBrainz runs.
package coverart

import (
	"context"
	"strings"

	"go.laravel.com/httpclient"

	"app/services/lookups"
	"app/services/musicbrainz"
)

const endpoint = "https://coverartarchive.org"

type archive struct {
	Images []struct {
		IsFront    bool              `json:"front"`
		URL        string            `json:"image"`
		Thumbnails map[string]string `json:"thumbnails"`
	} `json:"images"`
}

// FindAlbumCover links to the front cover of the release, or else of any of its editions. It's empty without one.
func FindAlbumCover(ctx context.Context, releaseMBID string) (string, error) {
	cover, err := findFrontCover(ctx, "/release/{mbid}", releaseMBID)
	if cover != "" || err != nil {
		return cover, err
	}

	releaseGroupMBID, err := musicbrainz.FindReleaseGroupMBID(ctx, releaseMBID)
	if releaseGroupMBID == nil || err != nil {
		return "", err
	}

	return findFrontCover(ctx, "/release-group/{mbid}", *releaseGroupMBID)
}

func findFrontCover(ctx context.Context, route, mbid string) (string, error) {
	request := httpclient.URLParameters("mbid", mbid).UserAgent(musicbrainz.UserAgent(ctx))

	found, err := lookups.GetJSON[archive](ctx, request, endpoint+route)
	if err != nil {
		return "", err
	}

	for _, image := range found.Images {
		if !image.IsFront {
			continue
		}

		cover := image.Thumbnails["1200"]
		if cover == "" {
			cover = image.URL
		}

		if rest, isPlain := strings.CutPrefix(cover, "http://"); isPlain {
			return "https://" + rest, nil
		}

		return cover, nil
	}

	return "", nil
}
