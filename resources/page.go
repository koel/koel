package resources

import (
	"go.laravel.com/web"

	"app/repositories"
	"app/services"
)

// PageResource is a page of a list, in the shape of Laravel's paginated resource collections.
type PageResource[T any] struct {
	Data  []T       `json:"data"`
	Links PageLinks `json:"links"`
	Meta  any       `json:"meta"`
}

// PageLinks point at the pages around this one. Cursor pages only go forward.
type PageLinks struct {
	First *string `json:"first"`
	Last  *string `json:"last"`
	Prev  *string `json:"prev"`
	Next  *string `json:"next"`
}

type CursorPageMeta struct {
	Path       string  `json:"path"`
	PerPage    int     `json:"per_page"`
	NextCursor *string `json:"next_cursor"`
	PrevCursor *string `json:"prev_cursor"`
}

type NumberedPageMeta struct {
	CurrentPage    int    `json:"current_page"`
	CurrentPageURL string `json:"current_page_url"`
	From           *int   `json:"from"`
	Path           string `json:"path"`
	PerPage        int    `json:"per_page"`
	To             *int   `json:"to"`
}

// Page needs data to hold the page's items as resources.
func Page[M, T any](r *web.Request, page repositories.Page[M], data []T) PageResource[T] {
	path := services.OriginOf(r) + r.URL.Path

	if page.Numbered == nil {
		return cursorPage(path, page, data)
	}

	numbered := page.Numbered.WithPath(path)
	meta := NumberedPageMeta{
		CurrentPage:    numbered.CurrentPage(),
		CurrentPageURL: numbered.URL(numbered.CurrentPage()),
		Path:           path,
		PerPage:        page.PerPage,
	}
	if len(data) > 0 {
		from := (numbered.CurrentPage()-1)*page.PerPage + 1
		meta.From = &from
		meta.To = new(from + len(data) - 1)
	}

	return PageResource[T]{
		Data: data,
		Links: PageLinks{
			First: new(numbered.URL(1)),
			Prev:  nilIfEmpty(numbered.PreviousPageURL()),
			Next:  nilIfEmpty(numbered.NextPageURL()),
		},
		Meta: meta,
	}
}

func cursorPage[M, T any](path string, page repositories.Page[M], data []T) PageResource[T] {
	resource := PageResource[T]{Data: data}
	meta := CursorPageMeta{Path: path, PerPage: page.PerPage, NextCursor: nilIfEmpty(page.NextCursor)}
	if meta.NextCursor != nil {
		resource.Links.Next = new(path + "?cursor=" + page.NextCursor)
	}
	resource.Meta = meta

	return resource
}

func nilIfEmpty(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}
