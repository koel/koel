package duplicateuploads

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/services/uploads"
)

func Index(r *web.Request) *web.Response {
	waiting, err := repositories.GetDuplicateUploadsOfUser(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.DuplicateUploads(waiting))
}

// Keep turns the upload into a song after all.
func Keep(r *web.Request) *web.Response {
	upload, err := ownUpload(r)
	if err != nil {
		return web.Fail(err)
	}

	kept, err := keep(r, []models.DuplicateUpload{upload})
	if err != nil {
		return web.Fail(err)
	}

	if len(kept) == 0 {
		return web.Abort(http.StatusNotFound)
	}

	return web.JSON(kept[0])
}

func KeepAll(r *web.Request) *web.Response {
	waiting, err := repositories.GetDuplicateUploadsOfUser(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	kept, err := keep(r, waiting)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(kept)
}

func Destroy(r *web.Request) *web.Response {
	upload, err := ownUpload(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := uploads.DiscardDuplicates(r, []models.DuplicateUpload{upload}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func DestroyAll(r *web.Request) *web.Response {
	waiting, err := repositories.GetDuplicateUploadsOfUser(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	if err := uploads.DiscardDuplicates(r, waiting); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func ownUpload(r *web.Request) (models.DuplicateUpload, error) {
	upload, err := model.FromRoute[models.DuplicateUpload](r, "duplicate_upload")
	if err != nil {
		return upload, err
	}

	return upload, auth.Authorize(r, policies.OwnDuplicateUpload(&upload))
}

func keep(r *web.Request, waiting []models.DuplicateUpload) ([]resources.SongUploadResource, error) {
	songs, err := uploads.KeepDuplicates(r, waiting)
	if err != nil {
		return nil, err
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return nil, err
	}

	kept := make([]resources.SongUploadResource, 0, len(songs))
	for _, song := range songs {
		resource, err := resources.SongUpload(r, song, view)
		if err != nil {
			return nil, err
		}
		kept = append(kept, resource)
	}

	return kept, nil
}
