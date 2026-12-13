package repositories

import (
	"context"
	"maps"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
)

// PageRequest asks for the page after the cursor in Page, or for the page with its number.
type PageRequest struct {
	ByCursor bool
	Page     pagination.Page
}

// Page is a page of rows. Numbered is nil on a cursor page.
type Page[T any] struct {
	Items      []T
	PerPage    int
	NextCursor string
	Numbered   *pagination.SimplePaginator[T]
}

// operand is a column, a scalar subquery when sub is set, or raw SQL when expression is.
type operand struct {
	column     string
	sub        *db.Query
	expression string
}

func (operand operand) where[T any](rows *model.Builder[T], operator string, value any) *model.Builder[T] {
	switch {
	case operand.sub != nil:
		return rows.WhereSub(operand.sub, operator, value)
	case operand.expression != "":
		return rows.WhereRaw(operand.expression+" "+operator+" ?", value)
	default:
		return rows.Where(operand.column, operator, value)
	}
}

func (operand operand) orWhere[T any](rows *model.Builder[T], operator string, value any) *model.Builder[T] {
	return rows.OrWhereGroup(func(rows *model.Builder[T]) *model.Builder[T] {
		return operand.where(rows, operator, value)
	})
}

// sortKey is what a page is sorted by, with the value a row has for it: nil for NULL. load reads what value needs,
// when the rows don't have it already.
type sortKey[T any] struct {
	operand
	name      string
	direction db.Direction
	nullable  bool
	load      func(rows *model.Builder[T]) *model.Builder[T]
	value     func(row T) any
}

func sortByColumn[T any](column string, direction db.Direction, value func(row T) any) sortKey[T] {
	return sortKey[T]{operand: operand{column: column}, name: column, direction: direction, value: value}
}

func sortByNullableColumn[T any](column string, direction db.Direction, value func(row T) any) sortKey[T] {
	key := sortByColumn(column, direction, value)
	key.nullable = true

	return key
}

func sortBySub[T any](name string, sub *db.Query, direction db.Direction, value func(row T) any) sortKey[T] {
	return sortKey[T]{operand: operand{sub: sub}, name: name, direction: direction, value: value}
}

func (key sortKey[T]) order(rows *model.Builder[T]) *model.Builder[T] {
	if key.load != nil {
		rows = key.load(rows)
	}

	switch {
	case key.sub == nil:
		return rows.OrderByDirection(key.column, key.direction)
	case key.direction == db.Desc:
		return rows.OrderBySubDesc(key.sub)
	default:
		return rows.OrderBySub(key.sub)
	}
}

func orderByKeys[T any](rows *model.Builder[T], keys []sortKey[T]) *model.Builder[T] {
	for _, key := range keys {
		rows = key.order(rows)
	}

	return rows
}

// paginate reads a page sorted by the keys and then by the ID. Its cursors go over keys that may be NULL or
// computed, which the framework's CursorPaginate refuses.
func paginate[T any](ctx context.Context, rows *model.Builder[T], keys []sortKey[T], idOf func(row T) any, request PageRequest, perPage int) (Page[T], error) {
	if !request.ByCursor {
		page := request.Page
		page.Size = perPage
		numbered, err := orderByKeys(rows, keys).OrderBy("id").SimplePaginate(ctx, page)
		if err != nil {
			return Page[T]{}, err
		}

		return Page[T]{Items: numbered.Items(), PerPage: perPage, Numbered: numbered}, nil
	}

	keys = append(keys[:len(keys):len(keys)], sortByColumn("id", keys[0].direction, idOf))
	if cursor := request.Page.Cursor.Values; fitsKeys(cursor, keys) {
		rows = rows.Scope(afterCursor(keys, cursor, db.From(ctx).Dialect() != db.Postgres))
	}

	items, err := orderByKeys(rows, keys).Limit(perPage + 1).Get(ctx)
	if err != nil {
		return Page[T]{}, err
	}

	page := Page[T]{Items: items, PerPage: perPage}
	if len(items) > perPage {
		page.Items = items[:perPage]
		page.NextCursor = cursorAt(keys, items[perPage-1]).String()
	}

	return page, nil
}

// cursorAt holds the row's value for each key, leaving out the NULL ones.
func cursorAt[T any](keys []sortKey[T], row T) pagination.Cursor {
	values := make(map[string]any, len(keys))
	for _, key := range keys {
		if value := key.value(row); value != nil {
			values[key.name] = value
		}
	}

	return pagination.Cursor{Values: values}
}

// fitsKeys reports whether the cursor comes from a page with the same sort keys.
func fitsKeys[T any](cursor map[string]any, keys []sortKey[T]) bool {
	unknown := maps.Clone(cursor)
	for _, key := range keys {
		if cursor[key.name] == nil && !key.nullable {
			return false
		}
		delete(unknown, key.name)
	}

	return len(unknown) == 0
}

// afterCursor keeps the rows past the cursor: past it in one key and equal in the keys before. The bound on the
// leading key alone lets the database use its index.
func afterCursor[T any](keys []sortKey[T], cursor map[string]any, nullsSortLowest bool) func(*model.Builder[T]) *model.Builder[T] {
	return func(rows *model.Builder[T]) *model.Builder[T] {
		leading := keys[0]
		if value := cursor[leading.name]; value != nil && !leading.nullsComeLast(nullsSortLowest) {
			rows = leading.where(rows, leading.pastOperator()+"=", value)
		}

		return rows.WhereGroup(func(rows *model.Builder[T]) *model.Builder[T] {
			for i, key := range keys {
				value, nullsComeLast := cursor[key.name], key.nullsComeLast(nullsSortLowest)
				if value == nil && nullsComeLast {
					continue
				}

				rows = rows.OrWhereGroup(func(rows *model.Builder[T]) *model.Builder[T] {
					for _, equal := range keys[:i] {
						rows = equal.where(rows, "=", cursor[equal.name])
					}

					return rows.WhereGroup(key.past(value, nullsComeLast))
				})
			}

			return rows
		})
	}
}

func (key sortKey[T]) past(value any, nullsComeLast bool) func(*model.Builder[T]) *model.Builder[T] {
	return func(rows *model.Builder[T]) *model.Builder[T] {
		if value == nil {
			return key.where(rows, "!=", nil)
		}

		rows = key.where(rows, key.pastOperator(), value)
		if nullsComeLast {
			rows = key.orWhere(rows, "=", nil)
		}

		return rows
	}
}

func (key sortKey[T]) pastOperator() string {
	if key.direction == db.Desc {
		return "<"
	}

	return ">"
}

func (key sortKey[T]) nullsComeLast(nullsSortLowest bool) bool {
	return key.nullable && (key.direction == db.Desc) == nullsSortLowest
}
