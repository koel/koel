package podcasts

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	ext "github.com/mmcdole/gofeed/extensions"
	"github.com/mmcdole/gofeed/rss"
	"go.laravel.com/str"

	"app/services"
	"app/support"
	"app/values"
)

const (
	feedTimeout = 2 * time.Minute
	maxFeedSize = 32 << 20

	maxTitleLength       = 4064
	maxTextLength        = 191
	maxDescriptionLength = 16_000
)

var (
	errFeedTooLarge = errors.New("the podcast feed is too large")
	errFeedEmpty    = errors.New("the podcast feed has no title and no episodes")
	integerPrefix   = regexp.MustCompile(`^\s*([+-]?\d+)`)
)

type feed struct {
	title       string
	description string
	link        string
	language    string
	image       string
	explicit    bool
	categories  []values.PodcastCategory
	metadata    values.PodcastMetadata
	episodes    []episode
	updatedAt   time.Time
}

type episode struct {
	title        string
	guid         string
	enclosureURL string
	publishedAt  *time.Time
	metadata     values.EpisodeMetadata
}

func fetchFeed(ctx context.Context, url string) (feed, error) {
	ctx, cancel := context.WithTimeout(ctx, feedTimeout)
	defer cancel()

	response, err := services.From(ctx).SafeHTTP.Stream(ctx, http.MethodGet, url)
	if err != nil {
		return feed{}, err
	}
	defer response.Body.Close()

	body := &io.LimitedReader{R: response.Body, N: maxFeedSize + 1}
	channel, err := (&rss.Parser{}).Parse(body)
	if body.N <= 0 {
		return feed{}, errFeedTooLarge
	}
	if err != nil {
		return feed{}, err
	}

	if channel.Title == "" && len(channel.Items) == 0 {
		return feed{}, errFeedEmpty
	}

	return feedOf(channel), nil
}

func feedOf(channel *rss.Feed) feed {
	itunes := channel.ITunesExt
	if itunes == nil {
		itunes = &ext.ITunesFeedExtension{}
	}

	parsed := feed{
		title:       channel.Title,
		description: str.Take(channel.Description, maxDescriptionLength),
		link:        str.Take(support.WebLinkOrEmpty(channel.Link), maxTextLength),
		language:    str.Take(channel.Language, maxTextLength),
		image:       itunes.Image,
		explicit:    itunes.Explicit == "yes",
		categories:  categoriesOf(itunes.Categories),
		metadata: values.PodcastMetadata{
			Locked:    textOf(channel.Extensions, "locked") == "yes",
			GUID:      support.NilIfZero(textOf(channel.Extensions, "guid")),
			Author:    support.NilIfZero(str.Take(itunes.Author, maxTextLength)),
			Copyright: support.NilIfZero(channel.Copyright),
			Txts:      []values.Txt{},
			Fundings:  []values.Funding{},
			Type:      oneOf(itunes.Type, "episodic", "serial"),
			Complete:  itunes.Complete == "yes",
		},
	}

	for _, txt := range podcastElements(channel.Extensions, "txt") {
		parsed.metadata.Txts = append(parsed.metadata.Txts, values.Txt{Content: txt.Value, Purpose: attribute(txt, "purpose")})
	}

	for _, funding := range podcastElements(channel.Extensions, "funding") {
		parsed.metadata.Fundings = append(parsed.metadata.Fundings, values.Funding{URL: funding.Attrs["url"], Text: funding.Value})
	}

	for _, date := range []*time.Time{channel.PubDateParsed, channel.LastBuildDateParsed} {
		if date != nil && date.After(parsed.updatedAt) {
			parsed.updatedAt = *date
		}
	}

	for _, item := range channel.Items {
		if episode, ok := episodeOf(item); ok {
			parsed.episodes = append(parsed.episodes, episode)
		}
	}

	return parsed
}

// episodeOf leaves out an item without a title, a usable GUID or an enclosure, or with an unreadable date or duration.
func episodeOf(item *rss.Item) (episode, bool) {
	isComplete := item.Title != "" && item.GUID != nil && item.GUID.Value != "" && item.Enclosure != nil
	if !isComplete || len([]rune(item.GUID.Value)) > maxTextLength {
		return episode{}, false
	}

	itunes := item.ITunesExt
	if itunes == nil {
		itunes = &ext.ITunesItemExtension{}
	}

	if item.PubDate != "" && !isStorable(item.PubDateParsed) {
		return episode{}, false
	}

	duration := parseDuration(itunes.Duration)
	if itunes.Duration != "" && duration == nil {
		return episode{}, false
	}

	parsed := episode{
		title:        str.Take(item.Title, maxTitleLength),
		guid:         item.GUID.Value,
		enclosureURL: item.Enclosure.URL,
		publishedAt:  item.PubDateParsed,
		metadata: values.EpisodeMetadata{
			Link:        support.NilIfZero(support.WebLinkOrEmpty(item.Link)),
			Description: support.NilIfZero(str.Take(item.Description, maxDescriptionLength)),
			Duration:    duration,
			Image:       support.NilIfZero(itunes.Image),
			Explicit:    new(itunes.Explicit == "true"),
			Transcripts: []values.Transcript{},
			Episode:     leadingInteger(itunes.Episode),
			Season:      leadingInteger(itunes.Season),
			Type:        oneOf(itunes.EpisodeType, "full", "trailer", "bonus"),
			Block:       new(itunes.Block == "yes"),
		},
	}
	if parsed.publishedAt != nil {
		parsed.metadata.PubDate = new(parsed.publishedAt.Format(time.RFC1123Z))
	}

	for _, transcript := range podcastElements(item.Extensions, "transcript") {
		parsed.metadata.Transcripts = append(parsed.metadata.Transcripts, values.Transcript{
			URL:      transcript.Attrs["url"],
			Type:     transcript.Attrs["type"],
			Language: attribute(transcript, "language"),
			Rel:      attribute(transcript, "rel"),
		})
	}

	return parsed, true
}

// isStorable keeps to the years a MySQL timestamp holds, as one date out of it would refuse the whole feed.
func isStorable(date *time.Time) bool {
	return date != nil && date.Unix() > 0 && date.Unix() < math.MaxInt32
}

func categoriesOf(categories []*ext.ITunesCategory) []values.PodcastCategory {
	found := make([]values.PodcastCategory, len(categories))
	for i, category := range categories {
		found[i].Text = category.Text
		if category.Subcategory != nil {
			found[i].SubCategory = &values.PodcastCategory{Text: category.Subcategory.Text}
		}
	}

	return found
}

func podcastElements(extensions ext.Extensions, name string) []ext.Extension {
	return extensions["podcast"][name]
}

func textOf(extensions ext.Extensions, name string) string {
	elements := podcastElements(extensions, name)
	if len(elements) == 0 {
		return ""
	}

	return elements[0].Value
}

func attribute(element ext.Extension, name string) *string {
	value, ok := element.Attrs[name]
	if !ok {
		return nil
	}

	return &value
}

func oneOf(text string, known ...string) *string {
	if !slices.Contains(known, text) {
		return nil
	}

	return &text
}

// parseDuration reads seconds, m:s or h:m:s.
func parseDuration(duration string) *int64 {
	var total int64
	for i, part := range strings.Split(duration, ":") {
		number, ok := parseIntegerPrefix(part)
		if i == 3 || !ok && i > 0 {
			break
		}
		if !ok {
			return nil
		}
		total = total*60 + number
	}

	return &total
}

func leadingInteger(text string) *int64 {
	if text == "" {
		return nil
	}

	number, _ := parseIntegerPrefix(text)

	return &number
}

func parseIntegerPrefix(text string) (int64, bool) {
	match := integerPrefix.FindStringSubmatch(text)
	if match == nil {
		return 0, false
	}

	number, err := strconv.ParseInt(match[1], 10, 32)

	return number, err == nil
}
