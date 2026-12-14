package presigneduploadcompletions

import (
	"context"
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/http/handlers/songuploads"
	"app/http/requests"
	"app/jobs"
	"app/models"
	"app/services/broadcasting"
	"app/services/uploads"
)

// Store turns the file the browser sent to cloud storage into a song, the way songuploads.Store does with other files.
func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.CompletePresignedUpload]()
	if err != nil {
		return web.Fail(err)
	}

	uploader := *r.User[models.User]()
	location, err := uploads.CompletePresigned(r, input.Key, uploader)
	if err != nil {
		return web.Fail(err)
	}

	if broadcasting.ReachesBrowsersFromQueue(r) {
		return queueUpload(r, jobs.HandlePresignedUpload{Location: location, UploadKey: input.Key, Uploader: uploader})
	}

	song, err := uploads.HandlePresigned(r, location, uploader)

	return songuploads.Answer(r, song, err)
}

func queueUpload(r *web.Request, job jobs.HandlePresignedUpload) *web.Response {
	if _, err := queue.Dispatch(r, job); err != nil {
		laravel.Report(r, uploads.DiscardUnusedFile(context.WithoutCancel(r), job.Location))

		return web.Fail(err)
	}

	return web.NoContent().WithStatus(http.StatusAccepted)
}
