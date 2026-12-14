// Package wikimedia reads Wikipedia's summaries and Wikimedia Commons' images through Wikidata.
package wikimedia

import (
	"context"
	"encoding/json"
	"net/url"

	"go.laravel.com/httpclient"

	"app/services/lookups"
	"app/services/version"
	"app/support"
)

const (
	entityEndpoint  = "https://www.wikidata.org/wiki/Special:EntityData/{id}"
	summaryEndpoint = "https://en.wikipedia.org/api/rest_v1/page/summary/{title}"
	commonsFileURL  = "https://commons.wikimedia.org/wiki/Special:FilePath/"
	imageQuery      = "?width=640"
	imageProperty   = "P18"
)

// Summary is the beginning of a Wikipedia page.
type Summary struct {
	Extract     string `json:"extract"`
	ExtractHTML string `json:"extract_html"`
	ContentURLs struct {
		Desktop struct {
			Page *string `json:"page"`
		} `json:"desktop"`
	} `json:"content_urls"`
	Thumbnail struct {
		Source *string `json:"source"`
	} `json:"thumbnail"`
}

type statement struct {
	Rank     string `json:"rank"`
	MainSnak struct {
		SnakType  string `json:"snaktype"`
		DataValue struct {
			Value json.RawMessage `json:"value"`
		} `json:"datavalue"`
	} `json:"mainsnak"`
}

type item struct {
	SiteLinks map[string]struct {
		Title string `json:"title"`
	} `json:"sitelinks"`
	Claims map[string][]statement `json:"claims"`
}

// FindSummary reads the English Wikipedia page a Wikidata item links to.
func FindSummary(ctx context.Context, wikidataID string) (*Summary, error) {
	title, err := findPageTitle(ctx, wikidataID)
	if title == nil || err != nil {
		return nil, err
	}

	key := support.CacheKey("wikipedia page summary from page title", *title)

	return lookups.Remember(ctx, key, lookups.Month, func(ctx context.Context) (*Summary, error) {
		summary, err := get[Summary](ctx, httpclient.URLParameters("title", *title), summaryEndpoint)
		if summary.Extract == "" && summary.ExtractHTML == "" && summary.ContentURLs.Desktop.Page == nil || err != nil {
			return nil, err
		}

		return &summary, nil
	})
}

func findPageTitle(ctx context.Context, wikidataID string) (*string, error) {
	key := support.CacheKey("wikipedia page title from wikidata id", wikidataID)

	return lookups.Remember(ctx, key, support.Forever, func(ctx context.Context) (*string, error) {
		found, err := getItem(ctx, wikidataID)

		page, hasPage := found.SiteLinks["enwiki"]
		if !hasPage || err != nil {
			return nil, err
		}

		return &page.Title, nil
	})
}

// FindImage links to the item's preferred image on Wikimedia Commons, or else its first.
func FindImage(ctx context.Context, wikidataID string) (*string, error) {
	key := support.CacheKey("artist image from wikidata id", wikidataID)

	return lookups.Remember(ctx, key, support.Forever, func(ctx context.Context) (*string, error) {
		found, err := getItem(ctx, wikidataID)

		image := pickStatement(found.Claims[imageProperty])
		if image == nil || err != nil {
			return nil, err
		}

		var fileName string
		if err := json.Unmarshal(image.MainSnak.DataValue.Value, &fileName); err != nil {
			return nil, err
		}

		return new(commonsFileURL + url.PathEscape(fileName) + imageQuery), nil
	})
}

func pickStatement(statements []statement) *statement {
	var first *statement
	for _, candidate := range statements {
		if candidate.MainSnak.SnakType != "value" || candidate.Rank == "deprecated" {
			continue
		}

		if candidate.Rank == "preferred" {
			return &candidate
		}

		if first == nil {
			first = &candidate
		}
	}

	return first
}

func getItem(ctx context.Context, wikidataID string) (item, error) {
	found, err := get[struct {
		Entities map[string]item `json:"entities"`
	}](ctx, httpclient.URLParameters("id", wikidataID), entityEndpoint)

	return found.Entities[wikidataID], err
}

func get[T any](ctx context.Context, request *httpclient.Client, url string) (T, error) {
	return lookups.GetJSON[T](ctx, request.UserAgent(version.UserAgent(ctx)), url)
}
