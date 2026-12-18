package requests

import (
	"context"
	"slices"
	"strings"
	"unicode"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services/images"
	"app/services/viewers"
)

var (
	songsExist                = idsCounted(repositories.CountSongsAndEpisodes)
	songsExistWithoutEpisodes = idsCounted(repositories.CountSongs)
)

// userName refuses control characters other than tab, which mail can't carry in a recipient's name.
var userName = rule.Func(func(_ context.Context, field validation.Field) error {
	name, _ := field.Value.(string)
	if strings.ContainsFunc(name, func(char rune) bool { return unicode.IsControl(char) && char != '\t' }) {
		return field.Fail("The :attribute must not contain control characters.")
	}

	return nil
})

// idsCounted accepts IDs when count finds every one of them.
func idsCounted(count func(ctx context.Context, ids []string) (int, error)) validation.Rule {
	return rule.Func(func(ctx context.Context, field validation.Field) error {
		ids := distinctIDs(field)
		found, err := count(ctx, ids)
		if err != nil {
			return err
		}

		if found < len(ids) {
			return field.Fail("The selected :attribute is invalid.")
		}

		return nil
	})
}

func songsAccessibleTo(viewer repositories.Viewer) validation.Rule {
	return rule.Func(func(ctx context.Context, field validation.Field) error {
		ids := distinctIDs(field)
		accessible, err := repositories.CountAccessibleSongs(ctx, viewer, ids)
		if err != nil {
			return err
		}

		if accessible != len(ids) {
			return field.Fail("Not all songs or episodes exist in the database or are accessible by the user.")
		}

		return nil
	})
}

func playlistsAccessibleTo(viewer repositories.Viewer) validation.Rule {
	return rule.Func(func(ctx context.Context, field validation.Field) error {
		ids := distinctIDs(field)
		accessible, err := repositories.CountAccessiblePlaylists(ctx, viewer, ids)
		if accessible == len(ids) || err != nil {
			return err
		}

		if viewer.IsPlus {
			return field.Fail("Not all playlists are accessible by the user")
		}

		return field.Fail("Not all playlists belong to the user")
	})
}

func distinctIDs(field validation.Field) []string {
	ids, _ := field.Value.([]string)
	ids = slices.Clone(ids)
	slices.Sort(ids)

	return slices.Compact(ids)
}

func playlistFolderOwnedBy(user *models.User) validation.Rule {
	return rule.Exists("playlist_folders", "id").Where("user_id", user.ID)
}

// imageData accepts base64 data, with or without a data URI prefix, whether or not the data is an image.
var imageData = rule.Func(func(_ context.Context, field validation.Field) error {
	if _, err := images.DecodeBase64(field.String()); err != nil {
		return field.Fail("Invalid image for :attribute")
	}

	return nil
})

// prohibitedAlongside refuses the field when the other one, by the name given, is filled in.
func prohibitedAlongside(other *string, name string) validation.Rule {
	isFilled := other != nil && strings.TrimSpace(*other) != ""

	return rule.When(isFilled, rule.Prohibited.Message("The :attribute field prohibits "+name+" from being present."))
}

func viewerOf(r *web.Request) (repositories.Viewer, error) {
	return viewers.Of(r, *r.User[models.User]())
}
