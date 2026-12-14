package console

import (
	"context"

	"go.laravel.com/console"

	"app/services"
	"app/services/broadcasting"
)

type AnnounceUpdate struct{}

func (*AnnounceUpdate) Name() string { return "koel:announce-update" }

func (*AnnounceUpdate) Description() string {
	return "Let open Koel tabs know that a new version has been deployed."
}

func (*AnnounceUpdate) Run(ctx context.Context, c *console.Console) error {
	build, err := announceBuild(ctx)
	if err != nil {
		return err
	}

	if build == "" {
		c.Warn("No front-end build found, nothing to announce.")
	} else {
		c.Infof("Announced build %s.", build)
	}

	return nil
}

// announceBuild returns the build it announced, or nothing when there's no front-end build.
func announceBuild(ctx context.Context) (string, error) {
	build := services.From(ctx).Frontend.BuildID(ctx)
	if build == "" {
		return "", nil
	}

	return build, broadcasting.AnnounceBuild(ctx, build)
}
