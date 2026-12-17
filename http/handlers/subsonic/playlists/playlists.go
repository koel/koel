package playlists

import (
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/http/requests"
	"app/http/subsonicapi"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources/opensubsonic"
	"app/services/playlists"
	"app/services/subsonic"
	"app/services/viewers"
)

func Index(r *web.Request) *web.Response {
	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	found, err := repositories.GetPlaylistsOfViewer(r, viewer)
	if err != nil {
		return web.Fail(err)
	}

	totals, err := repositories.GetPlaylistTotals(r, viewer, found)
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.Answer(r, "playlists", map[string]any{
		"playlist": opensubsonic.MapTo(found, func(playlist models.Playlist) opensubsonic.Playlist {
			return opensubsonic.PlaylistOf(playlist, totals[playlist.ID])
		}),
	})
}

func Show(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicID](r)
	if err != nil {
		return web.Fail(err)
	}

	viewer, playlist, err := getPlaylist(r, input.ID, policies.CollaborateOnPlaylist)
	if err != nil {
		return web.Fail(err)
	}

	return answerWithSongs(r, viewer, playlist)
}

// Store creates a playlist, or replaces the songs of the one that the client names.
func Store(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.CreateSubsonicPlaylist](r)
	if err != nil {
		return web.Fail(err)
	}

	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	accessible, err := repositories.FilterAccessibleSongIDs(r, viewer, input.SongIDs)
	if err != nil {
		return web.Fail(err)
	}

	if len(accessible) < len(slices.Compact(slices.Sorted(slices.Values(input.SongIDs)))) {
		return web.Fail(subsonic.ErrMissingParameter)
	}

	if input.PlaylistID != nil {
		return replaceSongs(r, *input.PlaylistID, accessible)
	}

	created, err := playlists.Create(r, viewer.User, playlists.Details{Name: *input.Name}, playlists.Selection{}, accessible)
	if err != nil {
		return web.Fail(err)
	}

	playlist, err := repositories.GetPlaylistForUser(r, viewer.User, created.ID)
	if err != nil {
		return web.Fail(err)
	}

	return answerWithSongs(r, viewer, playlist)
}

func replaceSongs(r *web.Request, id string, songIDs []string) *web.Response {
	viewer, playlist, err := getPlaylist(r, id, policies.OwnPlaylist)
	if err != nil {
		return web.Fail(err)
	}

	if err := playlists.ReplaceSongs(r, playlist, viewer.User, songIDs, viewer.IsPlus); err != nil {
		return web.Fail(err)
	}

	return answerWithSongs(r, viewer, playlist)
}

// Update lets collaborators change the songs, and only the owner the name and the comment.
func Update(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.UpdateSubsonicPlaylist](r)
	if err != nil {
		return web.Fail(err)
	}

	if subsonicapi.IsBlank(r, "comment") {
		input.Comment = new("")
	}

	viewer, playlist, err := getPlaylist(r, input.PlaylistID, policies.CollaborateOnPlaylist)
	if err != nil {
		return web.Fail(err)
	}

	if playlist.IsSmart() && len(input.AddedSongIDs)+len(input.RemovedIndexes) > 0 {
		return web.Fail(playlists.ErrSmartPlaylist)
	}

	if input.Name != nil || input.Comment != nil {
		if err := auth.Authorize(r, policies.OwnPlaylist(&playlist)); err != nil {
			return web.Fail(err)
		}
	}

	removed, err := getSongIDsAt(r, viewer, playlist, input.RemovedIndexes)
	if err != nil {
		return web.Fail(err)
	}

	added, err := repositories.FilterAccessibleSongIDs(r, viewer, input.AddedSongIDs)
	if err != nil {
		return web.Fail(err)
	}

	err = playlists.Apply(r, &playlist, viewer.User, playlists.Edit{
		Name:           input.Name,
		Description:    input.Comment,
		RemovedSongIDs: removed,
		AddedSongIDs:   added,
	}, viewer.IsPlus)
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.OK(r)
}

// getSongIDsAt takes the places of songs in the list that Show gives the user.
func getSongIDsAt(r *web.Request, viewer repositories.Viewer, playlist models.Playlist, indexes []int) ([]string, error) {
	if len(indexes) == 0 {
		return nil, nil
	}

	songs, err := repositories.GetSongsOfStandardPlaylist(r, viewer, playlist)
	if err != nil {
		return nil, err
	}

	var ids []string
	for _, index := range indexes {
		if index < len(songs) {
			ids = append(ids, songs[index].Song.ID)
		}
	}

	return ids, nil
}

func Destroy(r *web.Request) *web.Response {
	input, err := subsonicapi.Input[requests.SubsonicID](r)
	if err != nil {
		return web.Fail(err)
	}

	_, playlist, err := getPlaylist(r, input.ID, policies.DeletePlaylist)
	if err != nil {
		return web.Fail(err)
	}

	if err := playlists.Delete(r, &playlist); err != nil {
		return web.Fail(err)
	}

	return subsonicapi.OK(r)
}

func getPlaylist(r *web.Request, id string, allow func(playlist *models.Playlist) auth.Ability[models.User]) (repositories.Viewer, models.Playlist, error) {
	viewer, err := viewers.Of(r, *r.User[models.User]())
	if err != nil {
		return viewer, models.Playlist{}, err
	}

	playlist, err := repositories.GetPlaylistForUser(r, viewer.User, id)
	if err != nil {
		return viewer, playlist, err
	}

	return viewer, playlist, auth.Authorize(r, allow(&playlist))
}

func answerWithSongs(r *web.Request, viewer repositories.Viewer, playlist models.Playlist) *web.Response {
	songs, err := getSongs(r, viewer, playlist)
	if err != nil {
		return web.Fail(err)
	}

	return subsonicapi.Answer(r, "playlist", opensubsonic.PlaylistWithSongsOf(playlist, songs))
}

func getSongs(r *web.Request, viewer repositories.Viewer, playlist models.Playlist) ([]models.Song, error) {
	if playlist.IsSmart() {
		return repositories.GetSongsOfSmartPlaylist(r, viewer, playlist)
	}

	entries, err := repositories.GetSongsOfStandardPlaylist(r, viewer, playlist)

	return opensubsonic.MapTo(entries, func(entry repositories.PlaylistSong) models.Song { return entry.Song }), err
}
