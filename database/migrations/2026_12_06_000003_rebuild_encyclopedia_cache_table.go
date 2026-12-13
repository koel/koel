package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func rebuildEncyclopediaCacheTable(ctx context.Context) error {
	return recreateCacheTable(ctx, "encyclopedia_cache", (*schema.Blueprint).Timestamp)
}
