package migrations

import (
	"context"
	"errors"

	"go.laravel.com/db"
)

// lastPHPMigration is the newest one in the schema dumps. The migrations here continue from it.
const lastPHPMigration = "2026_11_26_200441_add_title_sort_to_songs_table"

var errOutdatedDatabase = errors.New("the database is from a version of PHP Koel before v10.0.0 and stays as it is: " +
	"update PHP Koel to v10.0.0, run `php artisan migrate` there, then try again")

func requirePHPMigrations(migrate func(ctx context.Context) error) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		isCurrent, err := db.Table("migrations").Where("migration", "=", lastPHPMigration).Exists(ctx)
		if err != nil {
			return err
		}

		if !isCurrent {
			return errOutdatedDatabase
		}

		return migrate(ctx)
	}
}
