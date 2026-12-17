package settings

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/enums"
	"app/http/requests"
	"app/jobs"
	"app/models"
	"app/policies"
	"app/services"
	"app/services/broadcasting"
	"app/services/library"
	"app/services/scanning"
)

// UpdateMediaPath saves the new media folder, then scans it on the queue when a worker can tell the browser how it
// went, or while the request waits otherwise.
func UpdateMediaPath(r *web.Request) *web.Response {
	input, err := r.Validate[requests.UpdateMediaPath]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateSettings()); err != nil {
		return web.Fail(err)
	}

	if services.From(r).Koel.StorageDriver != enums.LocalStorage {
		return web.Invalid("path", "Media path is not required for non-local storage.")
	}

	if input.Path == nil || !library.IsReadableDirectory(*input.Path) {
		return web.Invalid("path", "Media path is required for local storage.")
	}

	mediaPath, err := library.UpdateMediaPath(r, *input.Path)
	if err != nil {
		return web.Fail(err)
	}

	owner := *r.User[models.User]()
	if broadcasting.ReachesBrowsersFromQueue(r) {
		if _, err := queue.Dispatch(r, jobs.ScanMediaFolder{MediaPath: mediaPath, Owner: owner}); err != nil {
			return web.Fail(err)
		}

		return web.NoContent().WithStatus(http.StatusAccepted)
	}

	config := library.ScanConfiguration{Owner: owner, MakesPublic: true, ExtractsFolderStructure: true}
	if _, err := scanning.ScanMediaFolder(r, mediaPath, config, func(int, int) {}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
