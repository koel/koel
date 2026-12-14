package presigneduploads

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/resources"
	"app/services/songstorage"
)

// Store gives the browser a link to send the file to, straight to cloud storage.
func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.PresignUpload]()
	if err != nil {
		return web.Fail(err)
	}

	upload, err := songstorage.PresignUpload(r, input.FileName, input.FileSize, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources.PresignedUpload(upload))
}
