package songuploads

import (
	"errors"
	"net/http"

	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/http/requests"
	"app/jobs"
	"app/models"
	"app/resources"
	"app/services/broadcasting"
	"app/services/uploads"
)

// Store turns the file into a song on the queue when a worker can tell the browser how it went, or while the request
// waits otherwise.
func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.UploadSong]()
	if err != nil {
		return web.Fail(err)
	}

	uploader := *r.User[models.User]()
	if broadcasting.ReachesBrowsersFromQueue(r) {
		return queueUpload(r, input, uploader)
	}

	song, err := uploads.Handle(r, input.File.Path(), input.File.Name, uploader)

	return Answer(r, song, err)
}

// Answer tells the browser what became of its upload.
func Answer(r *web.Request, song models.Song, err error) *web.Response {
	if duplicate, ok := errors.AsType[*uploads.DuplicateError](err); ok {
		return web.JSON(resources.DuplicateUpload(duplicate.Upload)).WithStatus(http.StatusConflict)
	}

	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	resource, err := resources.SongUpload(r, song, view)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resource)
}

func queueUpload(r *web.Request, input requests.UploadSong, uploader models.User) *web.Response {
	if err := uploads.RequireMediaFolder(r); err != nil {
		return web.Fail(err)
	}

	staged, err := uploads.Stage(r, input.File.Path())
	if err != nil {
		return web.Fail(err)
	}

	job := jobs.HandleSongUpload{Path: staged, FileName: input.File.Name, Uploader: uploader}
	if _, err := queue.Dispatch(r, job); err != nil {
		uploads.Unstage(r, staged)

		return web.Fail(err)
	}

	return web.NoContent().WithStatus(http.StatusAccepted)
}
