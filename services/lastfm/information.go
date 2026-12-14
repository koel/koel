package lastfm

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/httpclient"

	"app/services"
	"app/services/lookups"
	"app/support"
	"app/values"
)

var (
	lineBreak = regexp.MustCompile(`\r\n|\n\r|\n|\r`)

	textFooters = strings.NewReplacer(
		"Read more on Last.fm.", "",
		"Read more on Last.fm", "",
		"User-contributed text is available under the Creative Commons By-SA License; additional terms may apply.", "",
	)
)

type description struct {
	Summary string `json:"summary"`
	Content string `json:"content"`
}

func (text description) information() values.InformationText {
	return values.NewInformationText(formatText(text.Summary), formatText(text.Content))
}

// formatText keeps the lines of Last.fm's text, without its links and footer.
func formatText(text string) string {
	text = support.StripMarkup(html.UnescapeString(text))

	return strings.TrimSpace(textFooters.Replace(lineBreak.ReplaceAllString(text, "<br />$0")))
}

type track struct {
	Name     *string     `json:"name"`
	URL      *string     `json:"url"`
	Duration json.Number `json:"duration"`
}

// trackList is an object rather than a list when the album has one track.
type trackList []track

func (tracks *trackList) UnmarshalJSON(data []byte) error {
	if strings.HasPrefix(string(data), "[") {
		return json.Unmarshal(data, (*[]track)(tracks))
	}

	var only track
	if err := json.Unmarshal(data, &only); err != nil {
		return err
	}

	*tracks = trackList{only}

	return nil
}

// FindArtistInformation is nil when Last.fm doesn't know the artist.
func FindArtistInformation(ctx context.Context, name string) (*values.ArtistInformation, error) {
	key := support.CacheKey("lastfm artist information", name)

	return lookups.Remember(ctx, key, lookups.Month, func(ctx context.Context) (*values.ArtistInformation, error) {
		found, err := getInformation[struct {
			Artist *struct {
				URL *string     `json:"url"`
				Bio description `json:"bio"`
			} `json:"artist"`
		}](ctx, url.Values{"method": {"artist.getInfo"}, "artist": {name}})
		if found.Artist == nil || err != nil {
			return nil, err
		}

		return &values.ArtistInformation{URL: found.Artist.URL, Bio: found.Artist.Bio.information()}, nil
	})
}

// FindAlbumInformation is nil when Last.fm doesn't know the album.
func FindAlbumInformation(ctx context.Context, name, artistName string) (*values.AlbumInformation, error) {
	key := support.CacheKey("lastfm album information", name, artistName)

	return lookups.Remember(ctx, key, lookups.Month, func(ctx context.Context) (*values.AlbumInformation, error) {
		found, err := getInformation[struct {
			Album *struct {
				URL    *string `json:"url"`
				Images []struct {
					URL *string `json:"#text"`
				} `json:"image"`
				Wiki   description `json:"wiki"`
				Tracks struct {
					Track trackList `json:"track"`
				} `json:"tracks"`
			} `json:"album"`
		}](ctx, url.Values{"method": {"album.getInfo"}, "artist": {artistName}, "album": {name}})
		if found.Album == nil || err != nil {
			return nil, err
		}

		information := values.AlbumInformation{URL: found.Album.URL, Wiki: found.Album.Wiki.information()}
		if len(found.Album.Images) > 0 {
			information.Cover = found.Album.Images[0].URL
		}

		for _, track := range found.Album.Tracks.Track {
			seconds, _ := strconv.ParseFloat(track.Duration.String(), 64)
			information.Tracks = append(information.Tracks, values.AlbumTrack{
				Title: track.Name, Length: float64(int64(seconds)), URL: track.URL,
			})
		}

		return &information, nil
	})
}

// TryLookup fails when Last.fm doesn't answer with an artist everyone knows.
func TryLookup(ctx context.Context) error {
	found, err := getInformation[struct {
		Artist *struct{} `json:"artist"`
	}](ctx, url.Values{"method": {"artist.getInfo"}, "artist": {"Pink Floyd"}})
	if found.Artist == nil && err == nil {
		return errors.New("no data returned")
	}

	return err
}

func getInformation[T any](ctx context.Context, params url.Values) (T, error) {
	params.Set("autocorrect", "1")
	params.Set("format", "json")
	params.Set("api_key", services.From(ctx).Koel.LastFMAPIKey)

	return lookups.GetJSON[T](ctx, httpclient.Query(params).RedactURL(), endpoint)
}
