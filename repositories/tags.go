package repositories

import (
	"context"
	"slices"

	"go.laravel.com/model"

	"app/enums"
	"app/models"
)

// GetTagsOfUser is the user's tags by name, with their items counted.
func GetTagsOfUser(ctx context.Context, user models.User) ([]models.Tag, error) {
	return tagsOf(user).WithCount("songs", "albums", "artists").OrderBy("name").Get(ctx)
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
	default:
		return filterIDs(ctx, model.Query[models.Song]().WhereNull("podcast_id"), ids)
	}
}

// GetSongsWithTag is the viewer's songs that carry the tag themselves, by title.
func GetSongsWithTag(ctx context.Context, viewer Viewer, tag models.Tag) ([]models.Song, error) {
	return songsWithDetails(viewer).WhereRelationEq("tags", "id", tag.ID).OrderBy("title_sort").Get(ctx)
}

func GetAlbumsWithTag(ctx context.Context, viewer Viewer, tag models.Tag) ([]models.Album, error) {
	return albumsWithDetails(viewer).WhereRelationEq("tags", "id", tag.ID).OrderBy("name").Get(ctx)
}

func GetArtistsWithTag(ctx context.Context, viewer Viewer, tag models.Tag) ([]ArtistWithCover, error) {
	artists, err := artistsWithDetails(viewer).WhereRelationEq("tags", "id", tag.ID).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	return withAlbumCovers(ctx, viewer, artists)
}

func tagsOf(user models.User) *model.Builder[models.Tag] {
	return model.Query[models.Tag]().WhereEq("user_id", user.ID)
}
