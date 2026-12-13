package console

import (
	"context"

	"go.laravel.com/schedule"

	"app/services"
	"app/services/users"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("prune-users", users.Prune).Daily()

	if services.From(ctx).Koel.UsesPodcasts {
		s.Command("koel:podcasts:sync").Daily()
	}
}
