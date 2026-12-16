package resources

import (
	"testing"

	"app/models"
	"app/values"
)

func TestStoredLinksThatAreNotWebLinksAreLeftOut(t *testing.T) {
	podcast := models.Podcast{Link: "javascript:alert(1)"}
	episode := models.Song{
		Podcast:         &podcast,
		EpisodeMetadata: &values.Lenient[values.EpisodeMetadata]{V: values.EpisodeMetadata{Link: new("javascript:alert(1)")}},
	}

	if link := Podcast(models.PodcastSubscription{Podcast: &podcast}).Link; link != "" {
		t.Errorf("got the podcast link %q", link)
	}
	if link := episodeAttributes(episode).EpisodeLink; link != nil {
		t.Errorf("got the episode link %q", *link)
	}
}
