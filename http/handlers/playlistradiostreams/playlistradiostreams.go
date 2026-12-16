package playlistradiostreams

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services/icy"
	"app/services/playlistradios"
	"app/services/radio"
)

const (
	favoritesStationName = "Favorites"
	libraryStationName   = "All Songs"
	titleInterval        = 16_000
)

// Show plays the station live. Anyone with the link may listen, as radio apps can't log in. A player that asks for
// titles gets them in the audio, the way internet radio stations send them.
func Show(r *web.Request) *web.Response {
	station, err := repositories.FindPlaylistRadio(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	if station == nil {
		return web.Abort(http.StatusNotFound)
	}

	wantsTitles := strings.TrimSpace(r.Header.Get("Icy-MetaData")) == "1"

	response := web.Stream(func(listener io.Writer) error {
		ctx, stop := radio.UntilShutdown(r)
		defer stop()

		withTitles := icy.NewWriter(listener, titleInterval)
		for segment := range playlistradios.TuneIn(ctx, *station) {
			var err error
			if wantsTitles {
				err = withTitles.WriteAudio(segment.Audio, segment.Title)
			} else {
				_, err = listener.Write(segment.Audio)
			}

			if err != nil {
				return err
			}
		}

		return nil
	}).
		WithHeader("Content-Type", "audio/mpeg").
		WithHeader("Cache-Control", "no-cache, no-store").
		WithHeader("Icy-Name", nameOf(*station))

	if wantsTitles {
		response.WithHeader("Icy-Metaint", strconv.Itoa(titleInterval))
	}

	return response
}

func nameOf(station models.PlaylistRadio) string {
	switch {
	case station.Playlist != nil:
		return station.Playlist.Name
	case station.Genre != nil:
		return station.Genre.Name
	case station.Artist != nil:
		return station.Artist.Name()
	case station.LibraryOwnerID != nil:
		return libraryStationName
	default:
		return favoritesStationName
	}
}
