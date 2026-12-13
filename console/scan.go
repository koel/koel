package console

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/repositories"
	"app/services/library"
)

type Scan struct{}

func (*Scan) Name() string        { return "scan" }
func (*Scan) Description() string { return "Scan a folder for songs and add them to the library" }

func (*Scan) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "path", Description: "The folder to scan", Required: true},
	}
}

func (*Scan) Run(ctx context.Context, c *console.Console) error {
	started := time.Now()

	owner, err := repositories.FirstUser(ctx)
	if err != nil {
		return err
	}

	result, err := library.NewScanner(owner).Scan(ctx, c.Args[0])
	if err != nil {
		return err
	}

	c.Successf(
		"Scanned in %s: %d added, %d updated, %d unchanged, %d failed.",
		time.Since(started).Round(time.Millisecond),
		result.Added,
		result.Updated,
		result.Unchanged,
		result.Failed,
	)

	return nil
}
