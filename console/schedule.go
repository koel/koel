package console

import (
	"context"
	"time"

	"go.laravel.com/schedule"

	"app/enums"
	"app/services"
	"app/services/listeningsessions"
	"app/services/users"
)

// longestDailyRun ends before the next day's run is due, which a run that crashed would otherwise keep from starting.
const longestDailyRun = 23 * time.Hour

// Schedule may run on every server: each task runs on one of them, and not while its last run is still going.
func Schedule(ctx context.Context, s *schedule.Schedule) {
	koel := services.From(ctx).Koel

	tasks := []*schedule.Task{
		s.Command("koel:prune"),
		s.Command("koel:clean-up-temp-files"),
		s.Command("koel:clean-up-duplicate-uploads"),
		s.Call("prune-users", users.Prune),
	}
	if koel.StorageDriver == enums.LocalStorage {
		tasks = append(tasks, s.Command("koel:scan"))
	}
	if koel.UsesPodcasts {
		tasks = append(tasks, s.Command("koel:podcasts:sync"))
	}

	for _, task := range tasks {
		task.Daily().OnOneRunner().WithoutOverlappingFor(longestDailyRun)
	}

	s.Call("end-idle-listening-sessions", listeningsessions.EndIdle).
		EveryFiveMinutes().
		OnOneRunner().
		WithoutOverlappingFor(5 * time.Minute)
}
