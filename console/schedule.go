package console

import (
	"context"

	"go.laravel.com/schedule"

	"app/services/users"
)

func Schedule(_ context.Context, s *schedule.Schedule) {
	s.Call("prune-users", users.Prune).Daily()
}
