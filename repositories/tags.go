package repositories

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
)

// GetTagsOfUser is the user's tags by name, with their items counted.
func GetTagsOfUser(ctx context.Context, user models.User) ([]models.Tag, error) {
	return tagsOf(user).WithCount("songs", "albums", "artists", "podcasts", "radio_stations").OrderBy("name").Get(ctx)
}

func GetTagsOfUserByNamesIgnoringCase(ctx context.Context, user models.User, names []string) ([]models.Tag, error) {
	if len(names) == 0 {
		return nil, nil
	}

	return tagsOf(user).WhereGroup(func(tags *model.Builder[models.Tag]) *model.Builder[models.Tag] {
		for _, name := range names {
			tags = tags.OrWhereRaw("LOWER(name) = LOWER(?)", name)
		}

		return tags
	}).Get(ctx)
}

// FindTagOfUserIgnoringCase finds the user's tag by that name, as the database compares names.
func FindTagOfUserIgnoringCase(ctx context.Context, user models.User, name string) (*models.Tag, error) {
	return optional(tagsOf(user).WhereRaw("LOWER(name) = LOWER(?)", name).First(ctx))
}

// FindOtherTagOfUserIgnoringCase finds another tag of the tag's owner by that name.
func FindOtherTagOfUserIgnoringCase(ctx context.Context, tag models.Tag, name string) (*models.Tag, error) {
	return optional(model.Query[models.Tag]().
		WhereEq("user_id", tag.UserID).
		WhereNe("id", tag.ID).
		WhereRaw("LOWER(name) = LOWER(?)", name).
		First(ctx))
}

// GetTagsSharedByTaggables is the user's tags that every one of the items has.
func GetTagsSharedByTaggables(ctx context.Context, user models.User, taggableType enums.TaggableType, ids []string) ([]models.Tag, error) {
	ids = slices.Clone(ids)
	slices.Sort(ids)
	ids = slices.Compact(ids)

	tags := tagsOf(user)
	switch taggableType {
	case enums.TaggableAlbum:
		tags = withEvery[models.Album](tags, "albums", ids)
	case enums.TaggableArtist:
		tags = withEvery[models.Artist](tags, "artists", ids)
	case enums.TaggablePodcast:
		tags = withEvery[models.Podcast](tags, "podcasts", ids)
	case enums.TaggableRadioStation:
		tags = withEvery[models.RadioStation](tags, "radio_stations", ids)
	default:
		tags = withEvery[models.Song](tags, "songs", ids)
	}

	return tags.OrderBy("name").Get(ctx)
}

func withEvery[R any](tags *model.Builder[models.Tag], relation string, ids []string) *model.Builder[models.Tag] {
	return tags.HasCountWhere(relation, "=", len(ids), func(items *model.Builder[R]) *model.Builder[R] {
		return items.WhereIn(relation+".id", ids)
	})
}

// GetIDsOfTaggables is the IDs among the given ones that name an item of the type, leaving out episodes.
func GetIDsOfTaggables(ctx context.Context, taggableType enums.TaggableType, ids []string) ([]string, error) {
	switch taggableType {
	case enums.TaggableAlbum:
		return filterIDs(ctx, model.Query[models.Album](), ids)
	case enums.TaggableArtist:
		return filterIDs(ctx, model.Query[models.Artist](), ids)
	case enums.TaggablePodcast:
		return filterIDs(ctx, model.Query[models.Podcast](), ids)
	case enums.TaggableRadioStation:
		return filterIDs(ctx, model.Query[models.RadioStation](), ids)
	default:
		return filterIDs(ctx, model.Query[models.Song]().WhereNull("podcast_id"), ids)
	}
}

// PaginateSongsWithTag is a page of the viewer's songs that carry the tag themselves.
func PaginateSongsWithTag(ctx context.Context, viewer Viewer, tag models.Tag, sorts []SongSort, direction db.Direction, request PageRequest) (Page[models.Song], error) {
	return paginateSongs(ctx, viewer, viewerSongs(viewer).WhereRelationEq("tags", "id", tag.ID), sorts, direction, request)
}

// TaggedSongsSummary is how many of the viewer's songs carry a tag, and how long they last.
type TaggedSongsSummary struct {
	SongCount int
	Length    float64
}

func GetTaggedSongsSummary(ctx context.Context, viewer Viewer, tag models.Tag) (TaggedSongsSummary, error) {
	count, err := viewerSongs(viewer).WhereRelationEq("tags", "id", tag.ID).Count(ctx)
	if err != nil {
		return TaggedSongsSummary{}, err
	}

	length, err := viewerSongs(viewer).WhereRelationEq("tags", "id", tag.ID).Sum[*float64](ctx, "length")
	if err != nil || length == nil {
		return TaggedSongsSummary{SongCount: count}, err
	}

	return TaggedSongsSummary{SongCount: count, Length: *length}, nil
}

// GetSongsWithTagToQueue is the first of the viewer's songs carrying the tag by title, or a random pick of them,
// leaving out the ones the viewer hid.
func GetSongsWithTagToQueue(ctx context.Context, viewer Viewer, tag models.Tag, limit int, random bool) ([]models.Song, error) {
	if !random {
		return unhiddenSongs(viewer).Scope(withSongDetails(viewer)).WhereRelationEq("tags", "id", tag.ID).OrderBy("title_sort").OrderBy("id").Limit(limit).Get(ctx)
	}

	ids, err := unhiddenSongs(viewer).WhereRelationEq("tags", "id", tag.ID).InRandomOrder().Limit(limit).Pluck[string](ctx, "id")
	if err != nil {
		return nil, err
	}

	return GetSongsInOrder(ctx, viewer, ids)
}

// PaginateAlbumsWithTag is a page of the viewer's albums that carry the tag, by name.
func PaginateAlbumsWithTag(ctx context.Context, viewer Viewer, tag models.Tag, request PageRequest) (Page[models.Album], error) {
	albums := albumsWithDetails(viewer).WhereRelationEq("tags", "id", tag.ID)

	return paginate(ctx, albums, albumSortKeys(viewer, SortAlbumsByName, db.Asc), func(album models.Album) any { return album.ID }, request, albumsPerPage)
}

// PaginateArtistsWithTag is a page of the viewer's artists that carry the tag, by name.
func PaginateArtistsWithTag(ctx context.Context, viewer Viewer, tag models.Tag, request PageRequest) (Page[ArtistWithCover], error) {
	artists := artistsWithDetails(viewer).WhereRelationEq("tags", "id", tag.ID)

	return paginateArtists(ctx, viewer, artists, artistSortKeys(viewer, SortArtistsByName, db.Asc), request)
}

// PaginatePodcastsWithTag is a page of the viewer's subscriptions to podcasts that carry the tag, by title.
func PaginatePodcastsWithTag(ctx context.Context, viewer Viewer, tag models.Tag, request PageRequest) (Page[models.PodcastSubscription], error) {
	podcasts := model.Query[models.Podcast]().WhereExists(subscriptionToPodcast(viewer.User)).WhereRelationEq("tags", "id", tag.ID)
	byTitle := sortByColumn("title", db.Asc, func(podcast models.Podcast) any { return podcast.Title })

	page, err := paginate(ctx, podcasts, []sortKey[models.Podcast]{byTitle}, func(podcast models.Podcast) any { return podcast.ID }, request, podcastsPerPage)
	if err != nil {
		return Page[models.PodcastSubscription]{}, err
	}

	subscriptions, err := subscriptionsInOrder(ctx, viewer, page.Items)
	subscribed := Page[models.PodcastSubscription]{Items: subscriptions, PerPage: page.PerPage, NextCursor: page.NextCursor}
	if page.Numbered != nil {
		subscribed.Numbered = page.Numbered.Map(func(podcast models.Podcast) models.PodcastSubscription {
			return models.PodcastSubscription{PodcastID: podcast.ID, Podcast: &podcast}
		})
	}

	return subscribed, err
}

// PaginateRadioStationsWithTag is a page of the viewer's radio stations that carry the tag, by name.
func PaginateRadioStationsWithTag(ctx context.Context, viewer Viewer, tag models.Tag, request PageRequest) (Page[models.RadioStation], error) {
	stations := radioStationsWithDetails(viewer).WhereRelationEq("tags", "id", tag.ID)
	byName := sortByColumn("name", db.Asc, func(station models.RadioStation) any { return station.Name })

	return paginate(ctx, stations, []sortKey[models.RadioStation]{byName}, func(station models.RadioStation) any { return station.ID }, request, radioStationsPerPage)
}

func GetIDsOfTagsOfUser(ctx context.Context, user models.User) ([]string, error) {
	return tagsOf(user).Pluck[string](ctx, "id")
}

func tagsOf(user models.User) *model.Builder[models.Tag] {
	return model.Query[models.Tag]().WhereEq("user_id", user.ID)
}

// GetTagsOfUserMatching is the user's tags whose names hold the keywords, ignoring case.
func GetTagsOfUserMatching(ctx context.Context, user models.User, keywords string) ([]models.Tag, error) {
	return tagsOf(user).WhereLike("name", "%"+keywords+"%", false).Get(ctx)
}

// GetSongsWithAnyTag is the first of the viewer's songs, by title, that carry one of the tags themselves.
func GetSongsWithAnyTag(ctx context.Context, viewer Viewer, tagIDs []string, limit int) ([]models.Song, error) {
	return songsWithDetails(viewer).Scope(withAnyTag[models.Song](tagIDs)).OrderBy("title_sort").Limit(limit).Get(ctx)
}

func GetAlbumsWithAnyTag(ctx context.Context, viewer Viewer, tagIDs []string, limit int) ([]models.Album, error) {
	return albumsWithDetails(viewer).Scope(withAnyTag[models.Album](tagIDs)).OrderBy("name").Limit(limit).Get(ctx)
}

func GetArtistsWithAnyTag(ctx context.Context, viewer Viewer, tagIDs []string, limit int) ([]ArtistWithCover, error) {
	artists, err := artistsWithDetails(viewer).Scope(withAnyTag[models.Artist](tagIDs)).OrderBy("name").Limit(limit).Get(ctx)
	if err != nil {
		return nil, err
	}

	return withAlbumCovers(ctx, viewer, artists)
}

func withAnyTag[M any](tagIDs []string) func(*model.Builder[M]) *model.Builder[M] {
	return func(items *model.Builder[M]) *model.Builder[M] {
		return items.HasWhere[models.Tag]("tags", func(tags *model.Builder[models.Tag]) *model.Builder[models.Tag] {
			return tags.WhereIn("tags.id", tagIDs)
		})
	}
}

func GetPodcastsWithAnyTag(ctx context.Context, viewer Viewer, tagIDs []string, limit int) ([]models.PodcastSubscription, error) {
	podcasts, err := model.Query[models.Podcast]().
		WhereExists(subscriptionToPodcast(viewer.User)).
		Scope(withAnyTag[models.Podcast](tagIDs)).
		OrderBy("title").
		Limit(limit).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	return subscriptionsInOrder(ctx, viewer, podcasts)
}

func GetRadioStationsWithAnyTag(ctx context.Context, viewer Viewer, tagIDs []string, limit int) ([]models.RadioStation, error) {
	return radioStationsWithDetails(viewer).Scope(withAnyTag[models.RadioStation](tagIDs)).OrderBy("name").Limit(limit).Get(ctx)
}

// subscriptionsInOrder is the viewer's subscriptions to the podcasts, with the podcasts as the viewer sees them, in the
// podcasts' order.
func subscriptionsInOrder(ctx context.Context, viewer Viewer, podcasts []models.Podcast) ([]models.PodcastSubscription, error) {
	ids := make([]string, len(podcasts))
	for i, podcast := range podcasts {
		ids[i] = podcast.ID
	}

	subscriptions, err := getByIDs(ctx, subscriptionsWithDetails(viewer), "podcast_id", ids)
	slices.SortFunc(subscriptions, func(a, b models.PodcastSubscription) int {
		return slices.Index(ids, a.PodcastID) - slices.Index(ids, b.PodcastID)
	})

	return subscriptions, err
}
