package routes

import (
	"net/http"
	"time"

	"go.laravel.com/config"
	lmiddleware "go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/http/handlers/acceptedinvitations"
	"app/http/handlers/acceptedplaylistinvites"
	"app/http/handlers/aisettings"
	"app/http/handlers/albuminformation"
	"app/http/handlers/albumratings"
	"app/http/handlers/albums"
	"app/http/handlers/albumsearches"
	"app/http/handlers/albumsongs"
	"app/http/handlers/albumthumbnails"
	"app/http/handlers/artistalbums"
	"app/http/handlers/artistevents"
	"app/http/handlers/artistinformation"
	"app/http/handlers/artistratings"
	"app/http/handlers/artists"
	"app/http/handlers/artistsearches"
	"app/http/handlers/artistsongs"
	"app/http/handlers/assistantprompts"
	"app/http/handlers/brandingsettings"
	"app/http/handlers/democredits"
	"app/http/handlers/duplicateuploads"
	"app/http/handlers/emailchanges"
	"app/http/handlers/embedoptions"
	"app/http/handlers/embedresolutions"
	"app/http/handlers/embeds"
	"app/http/handlers/equalizerpresets"
	"app/http/handlers/eventstreams"
	"app/http/handlers/favoritemoves"
	"app/http/handlers/favorites"
	"app/http/handlers/favoritesongs"
	"app/http/handlers/favoritetoggles"
	"app/http/handlers/folders"
	"app/http/handlers/foldersongs"
	"app/http/handlers/genres"
	"app/http/handlers/genresongs"
	"app/http/handlers/hiddensongs"
	"app/http/handlers/initialdata"
	"app/http/handlers/invitations"
	"app/http/handlers/lastfmconnections"
	"app/http/handlers/librarystatistics"
	"app/http/handlers/licenses"
	"app/http/handlers/likes"
	"app/http/handlers/listenbrainztokens"
	"app/http/handlers/listeningsessionmembers"
	"app/http/handlers/listeningsessionplayback"
	"app/http/handlers/listeningsessions"
	"app/http/handlers/listeningsessionsongs"
	"app/http/handlers/listeningstatistics"
	"app/http/handlers/mediapathsettings"
	"app/http/handlers/nearbyevents"
	"app/http/handlers/onetimetokens"
	"app/http/handlers/othersessions"
	"app/http/handlers/overview"
	"app/http/handlers/passkeys"
	"app/http/handlers/passwordresetlinks"
	"app/http/handlers/passwordresets"
	"app/http/handlers/passwords"
	"app/http/handlers/ping"
	"app/http/handlers/playbackstatuses"
	"app/http/handlers/playlistcollaborators"
	"app/http/handlers/playlistfolderplaylists"
	"app/http/handlers/playlistfolders"
	"app/http/handlers/playlistinvites"
	"app/http/handlers/playlistradios"
	"app/http/handlers/playlists"
	"app/http/handlers/playlistsongs"
	"app/http/handlers/plays"
	"app/http/handlers/podcastepisodes"
	"app/http/handlers/podcastratings"
	"app/http/handlers/podcasts"
	"app/http/handlers/podcastsubscriptions"
	"app/http/handlers/preferences"
	"app/http/handlers/presigneduploadcompletions"
	"app/http/handlers/presigneduploads"
	"app/http/handlers/profile"
	"app/http/handlers/queuesongs"
	"app/http/handlers/queuestates"
	"app/http/handlers/radionowplaying"
	"app/http/handlers/radiostations"
	"app/http/handlers/radiostreamurls"
	"app/http/handlers/randomalbums"
	"app/http/handlers/randomartists"
	"app/http/handlers/recentlyplayedsongs"
	"app/http/handlers/remotecommands"
	"app/http/handlers/scrobbles"
	"app/http/handlers/searches"
	"app/http/handlers/sessions"
	"app/http/handlers/sharedtags"
	"app/http/handlers/songdownloadurls"
	"app/http/handlers/songlists"
	"app/http/handlers/songplayurls"
	"app/http/handlers/songratings"
	"app/http/handlers/songs"
	"app/http/handlers/songsearches"
	"app/http/handlers/songuploads"
	"app/http/handlers/songvisibility"
	"app/http/handlers/songwaveforms"
	"app/http/handlers/subsonicapikeys"
	"app/http/handlers/tagalbums"
	"app/http/handlers/tagartists"
	"app/http/handlers/tagassignments"
	"app/http/handlers/tagpodcasts"
	"app/http/handlers/tagradiostations"
	"app/http/handlers/tags"
	"app/http/handlers/tagsongs"
	"app/http/handlers/themes"
	"app/http/handlers/twofactor"
	"app/http/handlers/twofactorchallenges"
	"app/http/handlers/twofactorconfirmations"
	"app/http/handlers/users"
	"app/http/handlers/youtubesearches"
	"app/http/handlers/youtubesettings"
	"app/http/middleware"
	"app/services/assistant"
)

var throttledEmbeds = lmiddleware.ThrottlePerMinute(60).WithBucket("embeds")

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/ping", ping.Show)
	route.Get("/demo/credits", democredits.Index)

	route.Middleware(middleware.EmbeddingAllowed, throttledEmbeds).Group(func(route *routing.Router) {
		route.Get("/embeds/{embed}/{options}", embeds.Show)
	})

	route.Middleware(lmiddleware.ThrottlePerMinute(10).WithBucket("login")).Group(func(route *routing.Router) {
		route.Post("/me", sessions.Store)
		route.Post("/me/otp", onetimetokens.Store)
		route.Post("/me/two-factor-challenge", twofactorchallenges.Store)
		route.Get("/me/passkey-login-options", passkeys.LoginOptions)
		route.Post("/me/passkey-login", passkeys.Login)
		route.Delete("/me", sessions.Destroy)

		route.Get("/invitations", invitations.Show)
		route.Post("/invitations/accept", acceptedinvitations.Store)
		route.Post("/email-change/confirm/{user}", emailchanges.Confirm)

		route.Middleware(middleware.DisabledInDemoForGuests(http.StatusForbidden)).Group(func(route *routing.Router) {
			route.Post("/forgot-password", passwordresetlinks.Store)
			route.Post("/reset-password", passwordresets.Store)
		})
	})

	route.Middleware(middleware.APITokens).Group(func(route *routing.Router) {
		route.Get("/data", initialdata.Show)
		route.Get("/overview", overview.Index)

		route.Get("/me/library-statistics", librarystatistics.Index)
		route.Get("/me/listening-statistics", listeningstatistics.Index)

		songRoutes(route)
		albumAndArtistRoutes(route)
		playlistRoutes(route)
		podcastRoutes(route)
		radioRoutes(route)
		favoriteAndRatingRoutes(route)
		tagRoutes(route)
		playbackRoutes(route)
		scrobblingRoutes(route)
		userRoutes(route)
		assistantRoutes(route)
		settingsRoutes(route)
		uploadRoutes(route)
		route.Post("/embeds/resolve", embedresolutions.Store).Middleware(middleware.EmbeddingAllowed)
		route.Post("/embed-options", embedoptions.Store).Middleware(middleware.EmbeddingAllowed, throttledEmbeds)
		route.Get("/youtube/search/song/{song}", youtubesearches.Show)

		route.Get("/search", searches.Index)
		route.Get("/search/songs", songsearches.Index)
		route.Get("/search/albums", albumsearches.Index)
		route.Get("/search/artists", artistsearches.Index)

		route.Get("/me", profile.Show)
		route.Patch("/me/preferences", preferences.Update)
		route.Post("/me/equalizer-presets", equalizerpresets.Store)
		route.Delete("/me/equalizer-presets/{preset}", equalizerpresets.Destroy)
		route.Get("/me/passkeys", passkeys.Index)

		route.Middleware(middleware.SelfOnly).Group(accountRoutes)
	})
}

// songLists lifts the limit on fields for routes that take any number of song IDs. The limit on the body's size stays.
var songLists = web.Limits{Fields: web.NoLimit}

// images leaves room for a cover sent as base64 data, next to any number of song IDs.
var images = web.Limits{Body: 50 << 20, Fields: web.NoLimit}

// remoteCommands leaves room for what is playing, with its lyrics or description. Every server keeps the commands of
// the last minute in memory.
var remoteCommands = web.Limits{Body: 256 << 10}

func songRoutes(route *routing.Router) {
	route.Get("/songs", songs.Index).Name("songs.index")
	route.Put("/songs", songs.Update).Limits(songLists)
	route.Delete("/songs", songs.Destroy).Limits(songLists)
	route.Get("/songs/recently-played", recentlyplayedsongs.Index)
	route.Get("/songs/favorite", favoritesongs.Index)
	route.Get("/songs/favorites", favoritesongs.Index)
	route.Post("/songs/by-ids", songlists.ByIDs).Limits(songLists)
	route.Get("/songs/radio", playlistradios.Show(playlistradios.Library))
	route.Post("/songs/radio", playlistradios.Store(playlistradios.Library)).Middleware(middleware.DisabledInDemo(http.StatusForbidden))
	route.Delete("/songs/radio", playlistradios.Destroy(playlistradios.Library))

	route.Middleware(middleware.RequiresPlus(http.StatusNotFound)).Limits(songLists).Group(func(route *routing.Router) {
		route.Get("/songs/hidden", hiddensongs.Index)
		route.Post("/songs/hide", hiddensongs.Store)
		route.Post("/songs/unhide", hiddensongs.Destroy)
		route.Middleware(middleware.MediaBrowserEnabled).Group(func(route *routing.Router) {
			route.Post("/songs/by-folders", foldersongs.ByFolders)
			route.Get("/songs/in-folder", foldersongs.Index)
			route.Get("/browse/folders", folders.Index)
			route.Get("/browse/songs", foldersongs.Paginate)
		})
		route.Put("/songs/publicize", songvisibility.Publicize)
		route.Put("/songs/privatize", songvisibility.Privatize)
		route.Get("/songs/{song}/waveform", songwaveforms.Show).
			Middleware(lmiddleware.CacheHeaders{Private: true, NoCache: true, ETag: true})
	})

	route.Get("/songs/{song}", songs.Show)
	route.Get("/songs/{song}/play-url", songplayurls.Show)
	route.Get("/songs/{song}/download-url", songdownloadurls.Show).Middleware(middleware.DownloadsAllowed)

	route.Get("/genres", genres.Index)
	route.Get("/genres/{genre}", genres.Show)
	route.Get("/genres/{genre}/songs", genresongs.Index)
	route.Get("/genres/{genre}/songs/queue", genresongs.Queue)
	route.Get("/genres/{genre}/radio", playlistradios.Show(playlistradios.Genre))
	route.Post("/genres/{genre}/radio", playlistradios.Store(playlistradios.Genre)).Middleware(middleware.DisabledInDemo(http.StatusForbidden))
	route.Delete("/genres/{genre}/radio", playlistradios.Destroy(playlistradios.Genre))
}

func albumAndArtistRoutes(route *routing.Router) {
	route.Get("/albums/random", randomalbums.Index)
	route.Limits(images).Resource("albums", routing.Resource{
		Index:  albums.Index,
		Show:   albums.Show,
		Update: albums.Update,
	})
	route.Get("/albums/{album}/songs", albumsongs.Index)
	route.Get("/albums/{album}/thumbnail", albumthumbnails.Show)
	route.Get("/album/{album}/thumbnail", albumthumbnails.Show)
	route.Get("/albums/{album}/information", albuminformation.Show)

	route.Get("/artists/random", randomartists.Index)
	route.Limits(images).Resource("artists", routing.Resource{
		Index:  artists.Index,
		Show:   artists.Show,
		Update: artists.Update,
	})
	route.Get("/artists/{artist}/albums", artistalbums.Index).Name("artists.albums.index")
	route.Get("/artists/{artist}/songs", artistsongs.Index)
	route.Get("/artists/{artist}/radio", playlistradios.Show(playlistradios.Artist))
	route.Post("/artists/{artist}/radio", playlistradios.Store(playlistradios.Artist)).Middleware(middleware.DisabledInDemo(http.StatusForbidden))
	route.Delete("/artists/{artist}/radio", playlistradios.Destroy(playlistradios.Artist))
	route.Get("/artists/{artist}/information", artistinformation.Show)
	route.Get("/artists/{artist}/events", artistevents.Index).
		Middleware(middleware.TicketmasterEnabled, middleware.RequiresPlus(http.StatusNotFound))
	route.Get("/nearby-events", nearbyevents.Index).
		Middleware(middleware.TicketmasterEnabled, middleware.RequiresPlus(http.StatusNotFound))
}

func playlistRoutes(route *routing.Router) {
	route.Limits(images).Resource("playlists", routing.Resource{
		Index:   playlists.Index,
		Store:   playlists.Store,
		Update:  playlists.Update,
		Destroy: playlists.Destroy,
	})

	route.Limits(songLists).Group(func(route *routing.Router) {
		route.Get("/playlists/{playlist}/songs", playlistsongs.Index)
		route.Post("/playlists/{playlist}/songs", playlistsongs.Store)
		route.Delete("/playlists/{playlist}/songs", playlistsongs.Destroy)
		route.Post("/playlists/{playlist}/songs/move", playlistsongs.Move)
	})

	route.Get("/playlists/{playlist}/radio", playlistradios.Show(playlistradios.Playlist))
	route.Post("/playlists/{playlist}/radio", playlistradios.Store(playlistradios.Playlist)).Middleware(middleware.DisabledInDemo(http.StatusForbidden))
	route.Delete("/playlists/{playlist}/radio", playlistradios.Destroy(playlistradios.Playlist))

	route.Middleware(middleware.RequiresPlus(http.StatusNotFound)).Group(func(route *routing.Router) {
		route.Post("/playlists/collaborators/accept", acceptedplaylistinvites.Store)
		route.Post("/playlists/{playlist}/collaborators/invite", playlistinvites.Store)
		route.Get("/playlists/{playlist}/collaborators", playlistcollaborators.Index)
		route.Delete("/playlists/{playlist}/collaborators", playlistcollaborators.Destroy)
	})

	route.Resource("playlist-folders", routing.Resource{
		Index:   playlistfolders.Index,
		Store:   playlistfolders.Store,
		Update:  playlistfolders.Update,
		Destroy: playlistfolders.Destroy,
	})
	route.Post("/playlist-folders/{playlist_folder}/playlists", playlistfolderplaylists.Store)
	route.Delete("/playlist-folders/{playlist_folder}/playlists", playlistfolderplaylists.Destroy)
}

// feedTimeout leaves a large feed the time to download and to store its episodes.
const feedTimeout = 5 * time.Minute

func podcastRoutes(route *routing.Router) {
	route.Middleware(middleware.PodcastsEnabled).Group(func(route *routing.Router) {
		route.Get("/podcasts", podcasts.Index)
		route.Post("/podcasts", podcasts.Store).
			Middleware(middleware.DisabledInDemo(http.StatusForbidden)).
			Timeout(feedTimeout)
		route.Get("/podcasts/{podcast}", podcasts.Show)
		route.Get("/podcasts/{podcast}/episodes", podcastepisodes.Index).Timeout(feedTimeout)
		route.Delete("/podcasts/{podcast}/subscriptions", podcastsubscriptions.Destroy)
	})
}

// stationCheckTimeout leaves a slow station the time to answer each request that checks its URL.
const stationCheckTimeout = 2 * time.Minute

func radioRoutes(route *routing.Router) {
	route.Middleware(middleware.RadioEnabled).Group(func(route *routing.Router) {
		route.Get("/radio/stations", radiostations.Index)
		route.Get("/radio/stations/{radio_station}/now-playing", radionowplaying.Show)
		route.Get("/radio/stations/{radio_station}/stream-url", radiostreamurls.Show)

		route.Middleware(middleware.DisabledInDemo(http.StatusForbidden)).Limits(images).Group(func(route *routing.Router) {
			route.Post("/radio/stations", radiostations.Store).Timeout(stationCheckTimeout)
			route.Put("/radio/stations/{radio_station}", radiostations.Update).Timeout(stationCheckTimeout)
			route.Patch("/radio/stations/{radio_station}", radiostations.Update).Timeout(stationCheckTimeout)
			route.Delete("/radio/stations/{radio_station}", radiostations.Destroy)
		})
	})
}

func favoriteAndRatingRoutes(route *routing.Router) {
	route.Post("/favorites/toggle", favoritetoggles.Store)
	route.Post("/interaction/like", favoritetoggles.Like)

	route.Get("/favorites/radio", playlistradios.Show(playlistradios.Favorites))
	route.Post("/favorites/radio", playlistradios.Store(playlistradios.Favorites)).Middleware(middleware.DisabledInDemo(http.StatusForbidden))
	route.Delete("/favorites/radio", playlistradios.Destroy(playlistradios.Favorites))

	route.Limits(songLists).Group(func(route *routing.Router) {
		route.Post("/favorites", favorites.Store)
		route.Delete("/favorites", favorites.Destroy)
		route.Post("/favorites/move", favoritemoves.Store)
		route.Post("/interaction/batch/like", likes.Store)
		route.Post("/interaction/batch/unlike", likes.Destroy)
	})

	route.Put("/songs/{song}/rating", songratings.Update)
	route.Put("/albums/{album}/rating", albumratings.Update)
	route.Put("/artists/{artist}/rating", artistratings.Update)
	route.Put("/podcasts/{podcast}/rating", podcastratings.Update).Middleware(middleware.PodcastsEnabled)
}

func tagRoutes(route *routing.Router) {
	route.Limits(songLists).Group(func(route *routing.Router) {
		route.Post("/tags/shared", sharedtags.Index)
		route.Put("/tags/assignments", tagassignments.Update)
	})
	route.Get("/tags/{tag}/songs", tagsongs.Index)
	route.Get("/tags/{tag}/songs/queue", tagsongs.Queue)
	route.Get("/tags/{tag}/albums", tagalbums.Index)
	route.Get("/tags/{tag}/artists", tagartists.Index)
	route.Get("/tags/{tag}/podcasts", tagpodcasts.Index).Middleware(middleware.PodcastsEnabled)
	route.Get("/tags/{tag}/radio-stations", tagradiostations.Index).Middleware(middleware.RadioEnabled)
	route.Resource("tags", routing.Resource{
		Index:   tags.Index,
		Show:    tags.Show,
		Update:  tags.Update,
		Destroy: tags.Destroy,
	})
}

func playbackRoutes(route *routing.Router) {
	route.Get("/queue/fetch", queuesongs.Index)
	route.Get("/queue/state", queuestates.Show)
	route.Put("/queue/state", queuestates.Update).Limits(songLists)
	route.Put("/queue/playback-status", playbackstatuses.Update)
	route.Post("/interaction/play", plays.Store)
	route.Get("/events", eventstreams.Show)
	route.Post("/remote-commands", remotecommands.Store).Limits(remoteCommands)

	route.Middleware(middleware.RequiresPlus(http.StatusNotFound)).Limits(songLists).Group(func(route *routing.Router) {
		route.Post("/listening-sessions", listeningsessions.Store)
		route.Post("/listening-sessions/join", listeningsessionmembers.StoreWithCode).
			Middleware(lmiddleware.ThrottlePerMinute(10).WithBucket("listening-session-codes"))
		route.Get("/listening-sessions/{token}", listeningsessions.Show)
		route.Delete("/listening-sessions/{token}", listeningsessions.Destroy)
		route.Post("/listening-sessions/{token}/members", listeningsessionmembers.Store)
		route.Delete("/listening-sessions/{token}/members", listeningsessionmembers.Destroy)
		route.Put("/listening-sessions/{token}/playback", listeningsessionplayback.Update)
		route.Put("/listening-sessions/{token}/songs", listeningsessionsongs.Update)
		route.Post("/listening-sessions/{token}/song-ends", listeningsessionplayback.EndSong)
	})
}

func scrobblingRoutes(route *routing.Router) {
	route.Post("/songs/{song}/scrobble", scrobbles.Store)
}

func userRoutes(route *routing.Router) {
	route.Get("/user", users.Index)
	route.Get("/users", users.Index)
}

// accountRoutes change how the user signs in, the services their account is connected to, or other users.
func accountRoutes(route *routing.Router) {
	route.Get("/one-time-token", onetimetokens.Show)
	route.Post("/me/subsonic-api-key/regenerate", subsonicapikeys.Store)

	route.Delete("/me/two-factor", twofactor.Destroy)
	route.Get("/me/passkeys/confirmation-options", passkeys.ConfirmationOptions)
	route.Delete("/me/passkeys/{passkey}", passkeys.Destroy)

	route.Middleware(middleware.DisabledInDemo(http.StatusForbidden)).Group(func(route *routing.Router) {
		route.Post("/me/passkeys/registration-options", passkeys.RegistrationOptions)
		route.Post("/me/passkeys", passkeys.Store)
		route.Delete("/me/sessions/others", othersessions.Destroy)
		route.Post("/me/two-factor", twofactor.Store)
		route.Post("/me/two-factor/confirm", twofactorconfirmations.Store)
		route.Post("/me/two-factor/recovery-codes", twofactor.RegenerateRecoveryCodes)
	})

	route.Middleware(middleware.DisabledInDemo(http.StatusNoContent)).Group(func(route *routing.Router) {
		route.Put("/me/password", passwords.Update)
		route.Put("/me", profile.Update).Limits(images)
	})

	route.Get("/lastfm/authorization-url", lastfmconnections.Create)
	route.Post("/lastfm/session-key", lastfmconnections.Store)
	route.Delete("/lastfm/disconnect", lastfmconnections.Destroy)
	route.Post("/listenbrainz/token", listenbrainztokens.Store)
	route.Delete("/listenbrainz/token", listenbrainztokens.Destroy)

	route.Post("/invitations", invitations.Store)
	route.Delete("/invitations", invitations.Destroy)

	for _, path := range []string{"/user", "/users"} {
		route.Post(path, users.Store)
		route.Put(path+"/{user}", users.Update)
		route.Patch(path+"/{user}", users.Update)
		route.Delete(path+"/{user}", users.Destroy)
	}
}

// uploads are read before the handler runs and count toward the route's timeout, so a slow connection needs no limit.
var uploads = web.Limits{Uploads: 2 << 30, Files: 1}

func uploadRoutes(route *routing.Router) {
	route.Get("/duplicate-uploads", duplicateuploads.Index)

	route.Middleware(middleware.DisabledInDemo(http.StatusForbidden)).Timeout(0).Group(func(route *routing.Router) {
		route.Post("/upload", songuploads.Store).Middleware(middleware.MayUpload).Limits(uploads)
		route.Post("/upload/presign", presigneduploads.Store).Middleware(middleware.MayUpload)
		route.Post("/upload/complete", presigneduploadcompletions.Store).Middleware(middleware.MayUpload)
		route.Post("/duplicate-uploads", duplicateuploads.KeepAll)
		route.Delete("/duplicate-uploads", duplicateuploads.DestroyAll)
		route.Post("/duplicate-uploads/{duplicate_upload}", duplicateuploads.Keep)
		route.Delete("/duplicate-uploads/{duplicate_upload}", duplicateuploads.Destroy)
	})
}

func assistantRoutes(route *routing.Router) {
	route.Post("/ai/prompt", assistantprompts.Store).
		Middleware(
			middleware.AIEnabled,
			middleware.RequiresPlus(http.StatusNotFound),
			lmiddleware.ThrottlePerMinute(10).WithBucket("ai"),
		).
		Timeout(assistant.Timeout)
}

func settingsRoutes(route *routing.Router) {
	route.Put("/settings/media-path", mediapathsettings.Update)
	route.Put("/settings/youtube", youtubesettings.Update)
	route.Post("/licenses/activate", licenses.Activate)

	route.Middleware(middleware.RequiresPlus(http.StatusNotFound)).Group(func(route *routing.Router) {
		route.Put("/settings/ai", aisettings.Update).Middleware(middleware.AIEnabled)
		route.Put("/settings/branding", brandingsettings.Update).Limits(images)
		route.Get("/themes", themes.Index)
		route.Post("/themes", themes.Store).Limits(images)
		route.Delete("/themes/{theme}", themes.Destroy)
	})
}
