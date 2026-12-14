package playqueues

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/http/rest"
	"app/models"
	"app/repositories"
	"app/resources/opensubsonic"
	"app/services/queues"
	"app/services/viewers"
)

// Show answers an empty queue without a play queue.
func Show(r *web.Request) *web.Response {
	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	state, err := repositories.GetQueueStateOfViewer(r, viewer)
	if err != nil {
		return web.Fail(err)
	}

	if len(state.Songs) == 0 && state.CurrentSong == nil {
		return rest.OK(r)
	}

	return rest.Answer(r, "playQueue", opensubsonic.PlayQueueOf(viewer.User, state))
}

func Update(r *web.Request) *web.Response {
	input, err := rest.Input[requests.SubsonicPlayQueue](r)
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	queue := queues.PlayQueue{
		SongIDs:    input.SongIDs,
		Position:   input.Position / 1000,
		ClientName: input.ClientName,
	}
	if input.CurrentID != nil {
		current, err := repositories.FilterAccessibleSongIDs(r, viewer, []string{*input.CurrentID})
		if err != nil {
			return web.Fail(err)
		}

		if len(current) > 0 {
			queue.CurrentSongID = &current[0]
		}
	}

	if err := queues.SavePlayQueue(r, viewer.User, queue); err != nil {
		return web.Fail(err)
	}

	return rest.OK(r)
}
