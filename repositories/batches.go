package repositories

import (
	"context"
	"iter"
	"math/rand/v2"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
)

// idsPerQuery is how many IDs one lookup takes, which keeps every database under its parameter limit.
const idsPerQuery = 1000

// getByIDs reads the rows among the IDs, in no particular order.
func getByIDs[T any](ctx context.Context, rows *model.Builder[T], column string, ids []string) ([]T, error) {
	ids = slices.Clone(ids)
	slices.Sort(ids)

	var found []T
	for chunk := range slices.Chunk(slices.Compact(ids), idsPerQuery) {
		rows, err := rows.WhereIn(column, chunk).Get(ctx)
		if err != nil {
			return nil, err
		}
		found = append(found, rows...)
	}

	return found, nil
}

// getInOrder reads the rows in the order of the IDs. An ID named twice gives its row once.
func getInOrder[T any](ctx context.Context, rows *model.Builder[T], ids []string, idOf func(row T) string) ([]T, error) {
	found, err := getByIDs(ctx, rows, "id", ids)
	if err != nil {
		return nil, err
	}

	rowsByID := make(map[string]T, len(found))
	for _, row := range found {
		rowsByID[idOf(row)] = row
	}

	ordered := make([]T, 0, len(found))
	for _, id := range ids {
		if row, ok := rowsByID[id]; ok {
			ordered = append(ordered, row)
			delete(rowsByID, id)
		}
	}

	return ordered, nil
}

// filterIDs keeps the IDs that name one of the rows, each once, in the same order.
func filterIDs[T any](ctx context.Context, rows *model.Builder[T], ids []string) ([]string, error) {
	isFound := make(map[string]bool, len(ids))
	for chunk := range slices.Chunk(ids, idsPerQuery) {
		found, err := rows.WhereIn("id", chunk).Pluck[string](ctx, "id")
		if err != nil {
			return nil, err
		}

		for _, id := range found {
			isFound[id] = true
		}
	}

	var filtered []string
	for _, id := range ids {
		if isFound[id] {
			filtered = append(filtered, id)
			delete(isFound, id)
		}
	}

	return filtered, nil
}

// pluckFromRandomHash samples IDs from a random point of a hash column, wrapping around to its start, which is much
// faster than sorting every row at random.
func pluckFromRandomHash(ctx context.Context, rows *db.Query, hashColumn, idColumn string, limit int) ([]string, error) {
	randomHash := strings.ReplaceAll(str.UUID(), "-", "")
	rows = rows.OrderBy(hashColumn).Limit(limit)

	ids, err := rows.WhereGe(hashColumn, randomHash).Pluck[string](ctx, idColumn)
	if err != nil || len(ids) == limit {
		return ids, err
	}

	before, err := rows.WhereLt(hashColumn, randomHash).Pluck[string](ctx, idColumn)
	ids = append(ids, before...)

	return ids[:min(len(ids), limit)], err
}

// chunksOfIDs splits the rows' IDs into lists short enough for one query.
func chunksOfIDs[T any](rows []T, idOf func(row T) string) iter.Seq[[]string] {
	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = idOf(row)
	}

	return slices.Chunk(ids, idsPerQuery)
}

func shuffle[T any](items []T) {
	rand.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
}
