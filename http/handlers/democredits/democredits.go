// Package democredits names who made the demo's music.
package democredits

import (
	"encoding/json/jsontext"
	"os"
	"path/filepath"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

// Index is empty without a file of credits, which only the demo has.
func Index(r *web.Request) *web.Response {
	credits, err := os.ReadFile(filepath.Join(config.From(r).App.BasePath, "resources", "demo-credits.json"))
	if err != nil || !jsontext.Value(credits).IsValid() {
		return web.JSON([]any{})
	}

	return web.JSON(jsontext.Value(credits))
}
