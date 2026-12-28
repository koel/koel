package requests

import (
	"cmp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/repositories"
)

// ListOptions are the query parameters of Koel's paginated lists. An unknown sort or order fails the request, where
// the framework's Query would drop it.
type ListOptions struct {
	Sort          string `json:"sort"`
	Order         string `json:"order"`
	FavoritesOnly bool   `json:"favorites_only"`
}

// ParseSort reads the sort, or the default one, with the repository's parser.
func (options ListOptions) ParseSort[S any](defaultSort string, parse func(name string) (S, bool)) (S, error) {
	sort, ok := parse(cmp.Or(options.Sort, defaultSort))
	if !ok {
		return sort, invalid("sort", "Invalid sort column.")
	}

	return sort, nil
}

func (options ListOptions) Direction() (db.Direction, error) {
	switch strings.ToLower(options.Order) {
	case "", "asc":
		return db.Asc, nil
	case "desc":
		return db.Desc, nil
	default:
		return db.Asc, invalid("order", "The selected order is invalid.")
	}
}

// PageRequestOf asks for pages by cursor when the client sends one, even an empty one, and by number otherwise.
func PageRequestOf(r *web.Request) repositories.PageRequest {
	return repositories.PageRequest{ByCursor: r.URL.Query().Has("cursor"), Page: r.Page(0)}
}

type QueueSongs struct {
	Order string `json:"order"`
	Limit int    `json:"limit"`
	Sort  string `json:"sort"`
}

func (options *QueueSongs) Rules() validation.Rules {
	return validation.For(options,
		rule.Field(&options.Order, rule.Required),
		rule.Field(&options.Limit, rule.Required),
	)
}

type QueueRandomly struct {
	Limit  int  `json:"limit"`
	Random bool `json:"random"`
}

func (options *QueueRandomly) Rules() validation.Rules {
	return validation.For(options, rule.Field(&options.Limit, rule.Required, rule.Min(0)))
}

func invalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}
