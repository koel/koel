package songs

import (
	"go.laravel.com/web"

	"app/http/requests"
	"app/http/rest"
	"app/models"
	"app/repositories"
	"app/resources/opensubsonic"
	"app/services/subsonic"
)

func Show(r *web.Request) *web.Response {
	input, err := rest.Input[requests.SubsonicID](r)
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := repositories.ViewerOf(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	song, err := repositories.GetSongForViewer(r, viewer, input.ID)
	if err != nil {
		return web.Fail(err)
	}

	return rest.Answer(r, "song", opensubsonic.SongOf(song))
}

// Random answers an unknown genre with no songs.
func Random(r *web.Request) *web.Response {
	input, err := rest.Input[requests.SubsonicRandomSongs](r)
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := repositories.ViewerOf(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	filter := repositories.SongFilter{FromYear: input.FromYear, ToYear: input.ToYear}
	if input.Genre != nil {
		filter.Genre, err = repositories.FindGenreByName(r, *input.Genre)
		if err != nil {
			return web.Fail(err)
		}

		if filter.Genre == nil {
			return answerWithSongs(r, "randomSongs", nil)
		}
	}

	songs, err := repositories.GetRandomSongsMatching(r, viewer, filter, limitOf(input.Size))
	if err != nil {
		return web.Fail(err)
	}

	return answerWithSongs(r, "randomSongs", songs)
}

func InGenre(r *web.Request) *web.Response {
	input, err := rest.Input[requests.SubsonicGenreSongs](r)
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := repositories.ViewerOf(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	genre, err := repositories.FindGenreMatching(r, input.Genre)
	if err != nil {
		return web.Fail(err)
	}

	if genre == nil {
		return web.Fail(subsonic.ErrNotFound)
	}

	window := repositories.Window{Limit: limitOf(input.Count), Offset: input.Offset}
	songs, err := repositories.GetSongsInGenreInWindow(r, viewer, *genre, window)
	if err != nil {
		return web.Fail(err)
	}

	return answerWithSongs(r, "songsByGenre", songs)
}

func limitOf(requested *int) int {
	if requested == nil {
		return 10
	}

	return *requested
}

func answerWithSongs(r *web.Request, name string, songs []models.Song) *web.Response {
	return rest.Answer(r, name, map[string]any{"song": opensubsonic.MapTo(songs, opensubsonic.SongOf)})
}
