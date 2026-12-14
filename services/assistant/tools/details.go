package tools

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/auth"

	"app/policies"
	"app/repositories"
	"app/services/assistant/actions"
	"app/services/library"
)

type albumDetailsInput struct {
	Query      string  `json:"query" description:"The current, full name of the album to update"`
	Name       *string `json:"name,omitempty" description:"The new name for the album. Omit to keep the current name."`
	Year       *int64  `json:"year,omitempty" description:"The release year of the album. Omit to keep the current value."`
	RemoveYear bool    `json:"remove_year,omitempty" description:"If true, remove the release year of the album. Default false."`
}

func (prompt *Prompt) updateAlbum(ctx context.Context, input albumDetailsInput) (string, error) {
	album, err := repositories.FindAlbumOfUserByName(ctx, prompt.Viewer.User, input.Query)
	if err != nil {
		return "", err
	}

	if album == nil {
		return fmt.Sprintf(`No album matching "%s" found in your library.`, input.Query), nil
	}

	mayUpdate, err := auth.Can(ctx, policies.UpdateAlbum(album))
	if err != nil {
		return "", err
	}

	if !mayUpdate {
		return fmt.Sprintf(`You don't have permission to update "%s".`, album.Name()), nil
	}

	edit := library.AlbumEdit{Name: album.Name(), Year: album.Year}
	var changes []string
	if input.Name != nil {
		if strings.TrimSpace(*input.Name) == "" {
			return "An album needs a name.", nil
		}
		edit.Name = *input.Name
		changes = append(changes, fmt.Sprintf(`name to "%s"`, edit.Name))
	}

	switch {
	case input.RemoveYear:
		edit.Year = nil
		changes = append(changes, "removed the release year")
	case input.Year != nil:
		edit.Year = input.Year
		changes = append(changes, fmt.Sprintf("year to %d", *input.Year))
	}

	if len(changes) == 0 {
		return fmt.Sprintf(`No changes were made to "%s".`, album.Name()), nil
	}

	namesake, err := library.EditAlbum(ctx, album, edit)
	if err != nil {
		return "", err
	}

	if namesake != nil {
		return "An album with the same name already exists for this artist.", nil
	}

	updated, err := repositories.GetAlbumForViewer(ctx, prompt.Viewer, album.ID)
	if err != nil {
		return "", err
	}
	prompt.Action = actions.UpdateAlbum{Album: updated}

	return fmt.Sprintf(`Updated "%s": %s.`, album.Name(), strings.Join(changes, ", ")), nil
}

type artistNamesInput struct {
	CurrentName string `json:"current_name" description:"The current, full name of the artist to update"`
	NewName     string `json:"new_name" description:"The new name for the artist"`
}

func (prompt *Prompt) renameArtist(ctx context.Context, input artistNamesInput) (string, error) {
	artist, err := repositories.FindArtistByName(ctx, input.CurrentName, &prompt.Viewer.ID)
	if err != nil {
		return "", err
	}

	if artist == nil {
		return fmt.Sprintf(`No artist matching "%s" found in your library.`, input.CurrentName), nil
	}

	mayUpdate, err := auth.Can(ctx, policies.UpdateArtist(artist))
	if err != nil {
		return "", err
	}

	if !mayUpdate {
		return fmt.Sprintf(`You don't have permission to update "%s".`, artist.Name()), nil
	}

	if strings.TrimSpace(input.NewName) == "" {
		return "An artist needs a name.", nil
	}

	oldName := artist.Name()
	namesake, err := library.EditArtist(ctx, artist, library.ArtistEdit{Name: input.NewName})
	if err != nil {
		return "", err
	}

	if namesake != nil {
		return "An artist with the same name already exists.", nil
	}

	updated, err := repositories.GetArtistForViewer(ctx, prompt.Viewer, artist.ID)
	if err != nil {
		return "", err
	}
	prompt.Action = actions.UpdateArtist{Artist: updated}

	return fmt.Sprintf(`Renamed "%s" to "%s".`, oldName, input.NewName), nil
}
