// Package musicbrainz looks up the identifiers, tracks and years MusicBrainz has for artists and albums.
package musicbrainz

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/httpclient"
	"go.laravel.com/rate"

	"app/services"
	"app/services/lookups"
	"app/services/version"
	"app/support"
)

const (
	endpoint            = "https://musicbrainz.org/ws/2"
	releasePageURL      = "https://musicbrainz.org/release/"
	recordingPageURL    = "https://musicbrainz.org/recording/"
	wikidataRelation    = "wikidata"
	releaseGroupDetails = "release-groups"
)

var releaseDate = regexp.MustCompile(`^(\d{4})(-\d{2}){0,2}$`)

// Track is a track of a release, trimmed to the fields Koel reads.
type Track struct {
	Title         string `json:"title"`
	Milliseconds  int64  `json:"milliseconds"`
	RecordingMBID string `json:"recording_mbid"`
}

// ReleaseMBIDs names a release and the group of its editions.
type ReleaseMBIDs struct {
	Release      string `json:"release"`
	ReleaseGroup string `json:"release_group"`
}

type entity struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Relations []struct {
		Type string `json:"type"`
		URL  struct {
			Resource string `json:"resource"`
		} `json:"url"`
	} `json:"relations"`
}

type release struct {
	ID           string `json:"id"`
	ReleaseGroup struct {
		ID               string `json:"id"`
		FirstReleaseDate string `json:"first-release-date"`
	} `json:"release-group"`
	ArtistCredit []struct {
		Artist entity `json:"artist"`
	} `json:"artist-credit"`
	Media []struct {
		Tracks []struct {
			Title     string `json:"title"`
			Length    int64  `json:"length"`
			Recording struct {
				ID string `json:"id"`
			} `json:"recording"`
		} `json:"tracks"`
	} `json:"media"`
}

func IsEnabled(ctx context.Context) bool {
	return services.From(ctx).Koel.UsesMusicBrainz
}

// UserAgent identifies Koel, as MusicBrainz asks of every client.
func UserAgent(ctx context.Context) string {
	return cmp.Or(services.From(ctx).Koel.MusicBrainzUserAgent, version.UserAgent(ctx))
}

func ReleasePage(mbid string) string { return releasePageURL + mbid }

func RecordingPage(mbid string) string { return recordingPageURL + mbid }

func FindArtistMBID(ctx context.Context, name string) (*string, error) {
	return lookups.Remember(ctx, artistMBIDKey(name), support.Forever, func(ctx context.Context) (*string, error) {
		found, err := get[struct {
			Artists []entity `json:"artists"`
		}](ctx, httpclient.QueryParam("query", "artist:"+phrase(name)).QueryParam("limit", "1"), "/artist")
		if len(found.Artists) == 0 || err != nil {
			return nil, err
		}

		return filled(found.Artists[0].ID), nil
	})
}

func FindArtistWikidataID(ctx context.Context, mbid string) (*string, error) {
	return findWikidataID(ctx, support.CacheKey("artist wikidata id from mbid", mbid), "/artist/{mbid}", mbid)
}

func FindAlbumWikidataID(ctx context.Context, releaseGroupMBID string) (*string, error) {
	key := support.CacheKey("album wikidata id from release group mbid", releaseGroupMBID)

	return findWikidataID(ctx, key, "/release-group/{mbid}", releaseGroupMBID)
}

func findWikidataID(ctx context.Context, key, route, mbid string) (*string, error) {
	return lookups.Remember(ctx, key, support.Forever, func(ctx context.Context) (*string, error) {
		found, err := get[entity](ctx, httpclient.URLParameters("mbid", mbid).QueryParam("inc", "url-rels"), route)
		if err != nil {
			return nil, err
		}

		for _, relation := range found.Relations {
			if relation.Type == wikidataRelation && relation.URL.Resource != "" {
				return new(path.Base(relation.URL.Resource)), nil
			}
		}

		return nil, nil
	})
}

func FindTracks(ctx context.Context, releaseMBID string) ([]Track, error) {
	key := support.CacheKey("album tracks", releaseMBID)

	tracks, err := lookups.Remember(ctx, key, support.Forever, func(ctx context.Context) (*[]Track, error) {
		found, err := getRelease(ctx, releaseMBID, "recordings")
		if err != nil {
			return nil, err
		}

		var tracks []Track
		for _, medium := range found.Media {
			for _, track := range medium.Tracks {
				tracks = append(tracks, Track{track.Title, track.Length, track.Recording.ID})
			}
		}

		if len(tracks) == 0 {
			return nil, nil
		}

		return &tracks, nil
	})
	if tracks == nil || err != nil {
		return nil, err
	}

	return *tracks, nil
}

// FindReleaseMBIDs also remembers the artists credited on the release.
func FindReleaseMBIDs(ctx context.Context, albumName, artistName string) (*ReleaseMBIDs, error) {
	key := support.CacheKey("release and release group mbids", albumName, artistName)

	return lookups.Remember(ctx, key, support.Forever, func(ctx context.Context) (*ReleaseMBIDs, error) {
		query := fmt.Sprintf("release:%s AND artist:%s", phrase(albumName), phrase(artistName))

		found, err := get[struct {
			Releases []release `json:"releases"`
		}](ctx, httpclient.QueryParam("query", query).QueryParam("limit", "1"), "/release")
		if len(found.Releases) == 0 || found.Releases[0].ID == "" || err != nil {
			return nil, err
		}

		release := found.Releases[0]
		for _, credit := range release.ArtistCredit {
			if credit.Artist.ID != "" {
				lookups.Keep(ctx, artistMBIDKey(credit.Artist.Name), &credit.Artist.ID, support.Forever)
			}
		}

		return &ReleaseMBIDs{Release: release.ID, ReleaseGroup: release.ReleaseGroup.ID}, nil
	})
}

func FindReleaseGroupMBID(ctx context.Context, releaseMBID string) (*string, error) {
	key := support.CacheKey("release group mbid from release mbid", releaseMBID)

	return lookups.Remember(ctx, key, support.Forever, func(ctx context.Context) (*string, error) {
		found, err := getRelease(ctx, releaseMBID, releaseGroupDetails)

		return filled(found.ReleaseGroup.ID), err
	})
}

// FindAlbumYear is the year any edition of the release first came out.
func FindAlbumYear(ctx context.Context, releaseMBID string) (*int64, error) {
	key := support.CacheKey("album year from release mbid", releaseMBID)

	return lookups.Remember(ctx, key, support.Forever, func(ctx context.Context) (*int64, error) {
		found, err := getRelease(ctx, releaseMBID, releaseGroupDetails)
		if err != nil {
			return nil, err
		}

		matched := releaseDate.FindStringSubmatch(found.ReleaseGroup.FirstReleaseDate)
		if matched == nil {
			return nil, nil
		}

		year, err := strconv.ParseInt(matched[1], 10, 64)

		return &year, err
	})
}

func getRelease(ctx context.Context, mbid, details string) (release, error) {
	return get[release](ctx, httpclient.URLParameters("mbid", mbid).QueryParam("inc", details), "/release/{mbid}")
}

func get[T any](ctx context.Context, request *httpclient.Client, route string) (T, error) {
	if err := waitForTurn(ctx); err != nil {
		var nothing T

		return nothing, err
	}

	request = request.UserAgent(UserAgent(ctx)).AfterResponse(func(response *httpclient.Response) {
		if response.Status == http.StatusServiceUnavailable || response.Status == http.StatusTooManyRequests {
			_ = rate.Hit(ctx, backOffKey, backOff)
		}
	})

	return lookups.GetJSON[T](ctx, request, endpoint+route)
}

func artistMBIDKey(name string) string {
	return support.CacheKey("artist mbid", name)
}

// phrase quotes text for MusicBrainz's Lucene search.
func phrase(text string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(text) + `"`
}

func filled(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}
