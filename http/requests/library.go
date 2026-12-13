package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/services/library"
)

const longestDescription = 16_000

type UpdateAlbum struct {
	Name        string                        `json:"name"`
	Year        *int64                        `json:"year"`
	Cover       validation.Sometimes[*string] `json:"cover"`
	Description validation.Sometimes[*string] `json:"description"`
	Merge       bool                          `json:"merge"`
}

func (input *UpdateAlbum) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Name, rule.Required),
		rule.Field(&input.Cover, imageData),
		rule.Field(&input.Description, rule.Max(longestDescription)),
	)
}

func (input *UpdateAlbum) Edit() library.AlbumEdit {
	edit := library.AlbumEdit{Name: input.Name, Cover: input.Cover, Description: input.Description}
	if input.Year != nil && *input.Year != 0 {
		edit.Year = input.Year
	}

	return edit
}

type UpdateArtist struct {
	Name        string                        `json:"name"`
	Image       validation.Sometimes[*string] `json:"image"`
	Description validation.Sometimes[*string] `json:"description"`
	Merge       bool                          `json:"merge"`
}

func (input *UpdateArtist) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Name, rule.Required),
		rule.Field(&input.Image, imageData),
		rule.Field(&input.Description, rule.Max(longestDescription)),
	)
}

func (input *UpdateArtist) Edit() library.ArtistEdit {
	return library.ArtistEdit{Name: input.Name, Image: input.Image, Description: input.Description}
}
