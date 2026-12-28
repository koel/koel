package console

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"

	koelconfig "app/config"
	"app/services/images"
)

const placeholderURL = "https://your.koel.host"

// MigrateGo moves an installation of PHP Koel to this version, once.
type MigrateGo struct{}

func (*MigrateGo) Name() string        { return "koel:migrate-go" }
func (*MigrateGo) Description() string { return "Move from PHP Koel" }

func (*MigrateGo) Run(ctx context.Context, c *console.Console) error {
	clearCaches(ctx, c)

	if err := migrateDatabase(ctx, c); err != nil {
		return reportFailedInstallation(c, err)
	}

	replacePHPKoelSchedule(ctx, c)
	moveLegacyFiles(ctx, c)
	importSearchIndex(ctx, c)
	c.NewLine()

	return (&Doctor{}).Run(ctx, c)
}

func replacePHPKoelSchedule(ctx context.Context, c *console.Console) {
	err := errors.ErrUnsupported
	if runtime.GOOS != "windows" {
		err = swapSchedules(ctx, c)
	}

	if err != nil {
		c.Warnf("Remove PHP Koel's schedule:run line from the crontab, and add Koel's: %s/cli-commands#command-scheduling",
			docsURL)
	}
}

func swapSchedules(ctx context.Context, c *console.Console) error {
	isRemoved, err := removePHPKoelSchedule(ctx)
	if err != nil {
		return err
	}

	if isRemoved {
		c.Step("Removed PHP Koel's cron line")
	}

	isNew, err := installScheduler(ctx)
	if isNew && err == nil {
		c.Step("Added Koel's cron line")
	}

	return err
}

func importSearchIndex(ctx context.Context, c *console.Console) {
	if engine := config.From(ctx).Search.Engine; engine != koelconfig.Algolia && engine != "meilisearch" {
		return
	}

	_, err := c.Spin("Building the search index", func() (any, error) {
		if err := runKoel(ctx, nil, "search:index"); err != nil {
			return nil, err
		}

		return nil, runKoel(ctx, nil, "koel:search:import")
	})
	if err != nil {
		c.Warn("Could not build the search index. Run `./koel search:index` and `./koel koel:search:import`.")
	}
}

// moveLegacyFiles cleans up after old versions of Koel. What it can't move is no reason to stop the upgrade.
func moveLegacyFiles(ctx context.Context, c *console.Console) {
	count, err := images.MoveLegacyImages(ctx)
	if err != nil {
		c.Warnf("Some images in public/img/storage could not be moved and stay there: %s", err)
	} else if count > 0 {
		c.Stepf("Moved %d legacy image(s)", count)
	}

	if err := removeLegacyManifests(ctx); err != nil {
		c.Warnf("The old web app manifests could not be removed: %s", err)
	}
}

// removeLegacyManifests removes the files that old versions came with, unless someone edited them.
func removeLegacyManifests(ctx context.Context) error {
	for _, name := range []string{"manifest.json", "manifest-remote.json"} {
		path := filepath.Join(config.From(ctx).App.BasePath, "public", name)

		contents, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}

		if err != nil {
			return err
		}

		var manifest struct {
			StartURL string `json:"start_url"`
		}
		if json.Unmarshal(contents, &manifest) != nil || !strings.HasPrefix(manifest.StartURL, placeholderURL) {
			continue
		}

		if err := os.Remove(path); err != nil {
			return err
		}
	}

	return nil
}
