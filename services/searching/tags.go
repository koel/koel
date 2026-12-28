package searching

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"app/models"
	"app/repositories"
)

const matchedTagLimit = 3

// addTaggedItems puts the items carrying the user's tags that best match the terms before the ones found already, up to
// the excerpt's limit of each kind.
func addTaggedItems(ctx context.Context, viewer repositories.Viewer, terms string, excerpt *Excerpt) error {
	tags, err := repositories.GetTagsOfUserMatching(ctx, viewer.User, terms)
	if err != nil || len(tags) == 0 {
		return err
	}

	tagIDs := bestMatchingTagIDs(tags, terms)

	songs, err := repositories.GetSongsWithAnyTag(ctx, viewer, tagIDs, excerptLimit)
	if err != nil {
		return err
	}
	excerpt.Songs = concatUnique(songs, excerpt.Songs, func(song models.Song) string { return song.ID })

	albums, err := repositories.GetAlbumsWithAnyTag(ctx, viewer, tagIDs, excerptLimit)
	if err != nil {
		return err
	}
	excerpt.Albums = concatUnique(albums, excerpt.Albums, func(album models.Album) string { return album.ID })

	artists, err := repositories.GetArtistsWithAnyTag(ctx, viewer, tagIDs, excerptLimit)
	if err != nil {
		return err
	}
	excerpt.Artists = concatUnique(artists, excerpt.Artists, func(artist repositories.ArtistWithCover) string { return artist.ID })

	podcasts, err := repositories.GetPodcastsWithAnyTag(ctx, viewer, tagIDs, excerptLimit)
	if err != nil {
		return err
	}
	excerpt.Podcasts = concatUnique(podcasts, excerpt.Podcasts, func(subscription models.PodcastSubscription) string { return subscription.PodcastID })

	stations, err := repositories.GetRadioStationsWithAnyTag(ctx, viewer, tagIDs, excerptLimit)
	if err != nil {
		return err
	}
	excerpt.RadioStations = concatUnique(stations, excerpt.RadioStations, func(station models.RadioStation) string { return station.ID })

	return nil
}

// bestMatchingTagIDs ranks a tag named exactly the terms first, then one whose name starts with them, then the rest.
func bestMatchingTagIDs(tags []models.Tag, terms string) []string {
	terms = strings.ToLower(terms)
	rank := func(tag models.Tag) int {
		name := strings.ToLower(tag.Name)
		switch {
		case name == terms:
			return 0
		case strings.HasPrefix(name, terms):
			return 1
		default:
			return 2
		}
	}

	slices.SortStableFunc(tags, func(tag, other models.Tag) int {
		return cmp.Or(cmp.Compare(rank(tag), rank(other)), strings.Compare(strings.ToLower(tag.Name), strings.ToLower(other.Name)))
	})

	ids := make([]string, 0, matchedTagLimit)
	for _, tag := range tags[:min(len(tags), matchedTagLimit)] {
		ids = append(ids, tag.ID)
	}

	return ids
}

func concatUnique[T any](first, then []T, idOf func(T) string) []T {
	for _, item := range then {
		if len(first) >= excerptLimit {
			break
		}

		if !slices.ContainsFunc(first, func(other T) bool { return idOf(other) == idOf(item) }) {
			first = append(first, item)
		}
	}

	return first
}
