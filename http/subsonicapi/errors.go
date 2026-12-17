package subsonicapi

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/services/playlists"
	"app/services/subsonic"
)

// RenderError answers in the format the client asked for. Clients expect the status 200 with the codes they know, so
// only an error without a code of its own keeps its status. It's nil for other paths than the API's.
func RenderError(r *web.Request, err error) *web.Response {
	if !strings.HasPrefix(r.URL.Path, PathPrefix) {
		return nil
	}

	if known := knownErrorOf(err); known != nil {
		return render(r, failureOf(known))
	}

	response := render(r, failureOf(subsonic.Generic(web.PublicMessage(r, err)))).WithStatus(web.StatusOf(err))
	if withHeader, ok := errors.AsType[interface {
		error
		Header() http.Header
	}](err); ok {
		for name, values := range withHeader.Header() {
			response.Header[name] = values
		}
	}

	return response
}

func knownErrorOf(err error) *subsonic.Error {
	if known, ok := errors.AsType[*subsonic.Error](err); ok {
		return known
	}

	if errors.Is(err, playlists.ErrSmartPlaylist) {
		return subsonic.Generic(err.Error())
	}

	switch web.StatusOf(err) {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return subsonic.ErrMissingParameter
	case http.StatusForbidden:
		return subsonic.ErrNotAuthorized
	case http.StatusNotFound:
		return subsonic.ErrNotFound
	default:
		return nil
	}
}
