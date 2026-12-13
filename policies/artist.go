package policies

import (
	"context"
	"strings"

	"go.laravel.com/auth"

	"app/models"
	"app/repositories"
)

func AccessArtist(artist *models.Artist) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		plus, err := isPlus(ctx)
		if !plus || err != nil {
			return err
		}

		publicMedia, err := includesPublicMedia(ctx, user)
		if err != nil {
			return err
		}

		accessible, err := repositories.IsArtistAccessibleBy(ctx, *artist, *user, publicMedia)
		if err != nil {
			return err
		}

		return auth.Allow(accessible)
	}
}

func UpdateArtist(artist *models.Artist) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		plus, manages, err := updateRights(ctx, user)
		if err != nil {
			return err
		}

		return auth.Allow(CanUpdateArtist(*user, *artist, plus, manages))
	}
}

// CanUpdateArtist decides for many artists with the license and the user's permission read once: only a standard
// artist, by its owner on Koel Plus, or by anyone who manages songs in the community edition.
func CanUpdateArtist(user models.User, artist models.Artist, isPlus, managesSongs bool) bool {
	if !artist.IsStandard() {
		return false
	}

	if isPlus {
		return artist.BelongsToUser(user)
	}

	return managesSongs
}

// MergeArtists also needs the user to own, on Koel Plus, every album the merge moves and every album of the target
// it merges into.
func MergeArtists(source, target *models.Artist) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		plus, manages, err := updateRights(ctx, user)
		if err != nil {
			return err
		}

		if !CanUpdateArtist(*user, *source, plus, manages) || !CanUpdateArtist(*user, *target, plus, manages) {
			return auth.Allow(false)
		}

		if !plus {
			return nil
		}

		owned, err := ownsMergedAlbums(ctx, user, source, target)
		if err != nil {
			return err
		}

		return auth.Allow(owned)
	}
}

func ownsMergedAlbums(ctx context.Context, user *models.User, source, target *models.Artist) (bool, error) {
	moved, err := repositories.GetAlbumsOfArtistID(ctx, source.ID)
	if err != nil {
		return false, err
	}

	existing, err := repositories.GetAlbumsOfArtistID(ctx, target.ID)
	if err != nil {
		return false, err
	}

	for _, album := range moved {
		if !album.BelongsToUser(*user) {
			return false, nil
		}

		for _, namesake := range existing {
			if strings.EqualFold(namesake.StoredName, album.StoredName) && !namesake.BelongsToUser(*user) {
				return false, nil
			}
		}
	}

	return true, nil
}
