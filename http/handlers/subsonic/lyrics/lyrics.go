package lyrics

import (
	"strings"

	"go.laravel.com/web"

	"app/http/requests"
	"app/http/subsonicapi"
	"app/models"
	"app/repositories"
	"app/resources/opensubsonic"
	"app/services/viewers"
)

// Index answers with empty lyrics when no song by that artist and title has any.
func Index(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicLyrics](r)
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	song, err := repositories.FindSongByArtistAndTitle(r, viewer, input.Artist, input.Title)
	if err != nil {
		return web.Fail(err)
	}

	if song == nil || strings.TrimSpace(song.Lyrics()) == "" {
		return subsonicapi.Answer(r, "lyrics", map[string]any{})
	}

	return subsonicapi.Answer(r, "lyrics", opensubsonic.Lyrics{
		Artist: song.ArtistName,
		Title:  song.Title(),
		Text:   strings.TrimSpace(song.Lyrics()),
	})
}

func Show(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicID](r)
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	song, err := repositories.GetSongForViewer(r, viewer, input.ID)
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.Answer(r, "lyricsList", map[string]any{"structuredLyrics": opensubsonic.StructuredLyricsOf(song)})
}
