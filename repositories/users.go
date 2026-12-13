// Package repositories holds the queries that read models.
package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// FirstUser is the user who has been around the longest.
func FirstUser(ctx context.Context) (models.User, error) {
	return model.Query[models.User]().OrderBy("id").First(ctx)
}
