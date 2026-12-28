// Package tags keeps the labels users put on songs, albums, artists, podcasts and radio stations.
package tags

import (
	"context"
	"encoding/json/v2"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/values"
)

// UpdateAssignments puts the added tags on every item and takes the removed ones off, creating the user's missing
// tags along the way.
func UpdateAssignments(ctx context.Context, user models.User, taggableType enums.TaggableType, ids, added, removed []string) error {
	relation := taggableType.Relation()

	return db.Transaction(ctx, func(ctx context.Context) error {
		addedTags, err := findOrCreate(ctx, user, added)
		if err != nil {
			return err
		}

		for _, tag := range addedTags {
			if _, err := model.AttachMissingTo(ctx, &tag, relation, ids...); err != nil {
				return err
			}
		}

		removedTags, err := repositories.GetTagsOfUserByNamesIgnoringCase(ctx, user, removed)
		if err != nil {
			return err
		}

		for _, tag := range removedTags {
			if _, err := model.DetachFrom(ctx, &tag, relation, ids...); err != nil {
				return err
			}
		}

		return DeleteEmpty(ctx)
	})
}

// Rename renames the tag, or, when its owner has another tag by that name, moves its items there and gives that tag.
func Rename(ctx context.Context, tag models.Tag, name string) (models.Tag, error) {
	namesake, err := repositories.FindOtherTagOfUserIgnoringCase(ctx, tag, name)
	if err != nil {
		return tag, err
	}

	if namesake == nil {
		return tag, model.Update(ctx, &tag, db.Values{"name": name})
	}

	return *namesake, db.Transaction(ctx, func(ctx context.Context) error {
		if err := moveItems[models.Song](ctx, &tag, namesake, "songs"); err != nil {
			return err
		}

		if err := moveItems[models.Album](ctx, &tag, namesake, "albums"); err != nil {
			return err
		}

		if err := moveItems[models.Artist](ctx, &tag, namesake, "artists"); err != nil {
			return err
		}

		if err := moveItems[models.Podcast](ctx, &tag, namesake, "podcasts"); err != nil {
			return err
		}

		if err := moveItems[models.RadioStation](ctx, &tag, namesake, "radio_stations"); err != nil {
			return err
		}

		if err := pointSmartPlaylistRules(ctx, tag, *namesake); err != nil {
			return err
		}

		return model.Delete(ctx, &tag)
	})
}

func pointSmartPlaylistRules(ctx context.Context, from, to models.Tag) error {
	playlists, err := repositories.GetPlaylistsOwnedBy(ctx, models.User{ID: from.UserID})
	if err != nil {
		return err
	}

	for _, playlist := range playlists {
		groups, ok := playlist.RuleGroups()
		if !ok || !values.ReplaceTag(groups, from.ID, to.ID) {
			continue
		}

		rules, err := json.Marshal(groups)
		if err != nil {
			return err
		}

		if err := model.Update(ctx, &playlist, db.Values{"rules": string(rules)}); err != nil {
			return err
		}
	}

	return nil
}

func moveItems[R any](ctx context.Context, from, to *models.Tag, relation string) error {
	ids, err := model.Related[R](from, relation).Pluck[string](ctx, relation+".id")
	if err != nil {
		return err
	}

	_, err = model.AttachMissingTo(ctx, to, relation, ids...)

	return err
}

func Delete(ctx context.Context, tag models.Tag) error {
	return model.Delete(ctx, &tag)
}

// DeleteEmpty deletes the tags with nothing left on them.
func DeleteEmpty(ctx context.Context) error {
	_, err := model.Query[models.Tag]().
		DoesntHave("songs").
		DoesntHave("albums").
		DoesntHave("artists").
		DoesntHave("podcasts").
		DoesntHave("radio_stations").
		Delete(ctx)

	return err
}

// RemoveUserTagsFromPodcast takes the user's tags off the podcast, and deletes the ones left empty.
func RemoveUserTagsFromPodcast(ctx context.Context, user models.User, podcastID string) error {
	ids, err := repositories.GetIDsOfTagsOfUser(ctx, user)
	if err != nil {
		return err
	}

	if _, err := model.DetachFrom(ctx, &models.Podcast{ID: podcastID}, "tags", ids...); err != nil {
		return err
	}

	return DeleteEmpty(ctx)
}

// Transfer puts the source album's or artist's tags on the target too.
func Transfer[T any](ctx context.Context, source, target *T) error {
	ids, err := model.Related[models.Tag](source, "tags").Pluck[string](ctx, "tags.id")
	if err != nil {
		return err
	}

	_, err = model.AttachMissingTo(ctx, target, "tags", ids...)

	return err
}

func findOrCreate(ctx context.Context, user models.User, names []string) ([]models.Tag, error) {
	var tags []models.Tag
	for _, name := range distinctNames(names) {
		tag, err := repositories.FindTagOfUserIgnoringCase(ctx, user, name)
		if err != nil {
			return nil, err
		}

		if tag == nil {
			tag = &models.Tag{UserID: user.ID, Name: name}
			if err := model.Create(ctx, tag); err != nil {
				return nil, err
			}
		}

		tags = append(tags, *tag)
	}

	return tags, nil
}

// distinctNames trims the names and drops the empty ones and the ones that differ from another only in case.
func distinctNames(names []string) []string {
	seen := make(map[string]bool, len(names))
	var distinct []string
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || seen[strings.ToLower(name)] {
			continue
		}

		seen[strings.ToLower(name)] = true
		distinct = append(distinct, name)
	}

	return distinct
}
