package console

import (
	"context"

	"go.laravel.com/schedule"

	"app/enums"
	"app/services"
	"app/services/users"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	koel := services.From(ctx).Koel

	if koel.StorageDriver == enums.LocalStorage {
		s.Command("koel:scan").Daily()
	}

	if koel.UsesPodcasts {
		s.Command("koel:podcasts:sync").Daily()
	}

	s.Command("koel:prune").Daily()
	s.Command("koel:clean-up-temp-files").Daily()
	s.Command("koel:clean-up-duplicate-uploads").Daily()
	s.Call("prune-users", users.Prune).Daily()
}
