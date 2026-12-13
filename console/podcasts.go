package console

import (
	"context"
	"flag"
	"fmt"
	"sync"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/task"

	"app/models"
	"app/repositories"
	"app/services"
	"app/services/podcasts"
)

const defaultPodcastJobs = 4

type SyncPodcasts struct {
	jobs int
}

func (*SyncPodcasts) Name() string { return "koel:podcasts:sync" }

func (*SyncPodcasts) Description() string { return "Synchronize podcasts" }

func (command *SyncPodcasts) Flags(flags *flag.FlagSet) {
	flags.IntVar(&command.jobs, "jobs", defaultPodcastJobs, "Number of podcasts to sync at once")
	flags.IntVar(&command.jobs, "J", defaultPodcastJobs, "Shorthand for --jobs")
}

func (command *SyncPodcasts) Run(ctx context.Context, c *console.Console) error {
	if !services.From(ctx).Koel.UsesPodcasts {
		c.Info("Podcasts are disabled.")

		return nil
	}

	all, err := repositories.GetAllPodcasts(ctx)
	if err != nil {
		return err
	}

	if len(all) == 0 {
		c.Info("No podcasts to sync.")

		return nil
	}

	jobs := min(max(command.jobs, 1), len(all))
	c.Info(fmt.Sprintf("Syncing %d podcast(s) with %d parallel workers.", len(all), jobs))

	var printing sync.Mutex

	return task.Each(ctx, all, jobs, func(ctx context.Context, podcast models.Podcast) error {
		synced, err := podcasts.RefreshObsolete(ctx, podcast)

		printing.Lock()
		defer printing.Unlock()

		switch {
		case err != nil:
			c.Error(fmt.Sprintf(`Error syncing "%s": %s`, podcast.Title, err))
			laravel.Report(ctx, err)
		case synced:
			c.Info(fmt.Sprintf(`Synced "%s"`, podcast.Title))
		default:
			c.Warn(fmt.Sprintf(`Skipped "%s" (feed not updated recently)`, podcast.Title))
		}

		return ctx.Err()
	})
}
