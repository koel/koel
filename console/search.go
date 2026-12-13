package console

import (
	"context"

	"go.laravel.com/console"

	"app/services/searchindex"
)

type ImportSearch struct{}

func (*ImportSearch) Name() string { return "koel:search:import" }
func (*ImportSearch) Description() string {
	return "Fill the search index with every song, album, artist, podcast and radio station"
}

func (*ImportSearch) Run(ctx context.Context, c *console.Console) error {
	err := searchindex.ImportAll(ctx, func() {
		c.Info("Waiting for another process that is building the search index.")
	})
	if err != nil {
		return err
	}
	c.Success("The search index is up to date.")

	return nil
}
