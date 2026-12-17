package requests

import (
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/enums"
	"app/models"
	"app/repositories"
)

var favoriteableType = rule.In(
	enums.FavoritePlayable,
	enums.FavoriteAlbum,
	enums.FavoriteArtist,
	enums.FavoritePodcast,
	enums.FavoriteRadioStation,
)

type ToggleFavorite struct {
	Type enums.FavoriteableType `json:"type"`
	ID   string                 `json:"id"`
}

func (input *ToggleFavorite) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Type, rule.Required, favoriteableType),
		rule.Field(&input.ID, rule.Required),
	)
}

type Favoriteables struct {
	Type enums.FavoriteableType `json:"type"`
	IDs  []string               `json:"ids"`
}

func (input *Favoriteables) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Type, rule.Required, favoriteableType),
		rule.Field(&input.IDs, rule.Required),
	)
}

type MoveFavorites struct {
	Songs     []string        `json:"songs"`
	Target    string          `json:"target"`
	Placement enums.Placement `json:"placement"`
}

func (input *MoveFavorites) Rules(r *web.Request) (validation.Rules, error) {
	favoriteIDs, err := repositories.GetFavoriteSongIDs(r, *r.User[models.User](), append(slices.Clone(input.Songs), input.Target))
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(input,
		rule.Field(&input.Songs, rule.Required, rule.Each(rule.In(favoriteIDs...))),
		rule.Field(&input.Target, rule.Bail, rule.Required, rule.In(favoriteIDs...), rule.NotIn(input.Songs...)),
		rule.Field(&input.Placement, rule.Required, rule.In(enums.PlaceBefore, enums.PlaceAfter)),
	), nil
}

type ExistingSong struct {
	Song string `json:"song"`
}

func (input *ExistingSong) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Song, rule.Required, rule.Exists("songs", "id")))
}

type Rate struct {
	Rating *int64 `json:"rating"`
}

func (input *Rate) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Rating, rule.Required, rule.Min(0), rule.Max(5)))
}

// AuthorizedRating is the rating the input gives the route's item, named by the parameter, when the user may access
// it.
func AuthorizedRating[T any](r *web.Request, parameter string, accessItem func(item *T) auth.Ability[models.User]) (int64, error) {
	item, err := model.FromRoute[T](r, parameter)
	if err != nil {
		return 0, err
	}

	input, err := r.Validate[Rate]()
	if err != nil {
		return 0, err
	}

	return *input.Rating, auth.Authorize(r, accessItem(&item))
}
