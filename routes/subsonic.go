package routes

import (
	"net/http"
	"time"

	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/http/handlers/subsonic/albumlists"
	"app/http/handlers/subsonic/albums"
	"app/http/handlers/subsonic/artists"
	"app/http/handlers/subsonic/artwork"
	"app/http/handlers/subsonic/directories"
	"app/http/handlers/subsonic/genres"
	"app/http/handlers/subsonic/information"
	"app/http/handlers/subsonic/lyrics"
	"app/http/handlers/subsonic/media"
	"app/http/handlers/subsonic/playlists"
	"app/http/handlers/subsonic/playqueues"
	"app/http/handlers/subsonic/podcasts"
	"app/http/handlers/subsonic/radiostations"
	"app/http/handlers/subsonic/ratings"
	"app/http/handlers/subsonic/scrobbles"
	"app/http/handlers/subsonic/searches"
	"app/http/handlers/subsonic/songs"
	"app/http/handlers/subsonic/starred"
	"app/http/handlers/subsonic/stars"
	"app/http/handlers/subsonic/system"
	"app/http/handlers/subsonic/users"
	koelmiddleware "app/http/middleware"
	"app/http/subsonicapi"
)

var subsonicMethods = []string{http.MethodGet, http.MethodPost}

// subsonicRoutes take GET and POST, with and without the ".view" suffix. Clients sign in with every request, so there
// is no session.
func subsonicRoutes(route *routing.Router) {
	route.
		Prefix(subsonicapi.PathPrefix).
		Without(middleware.EncryptCookies{}, middleware.StartSession{}, middleware.ValidateCSRFToken{}).
		Middleware(subsonicapi.ReadBody, koelmiddleware.CompressedAnswers).
		Limits(songLists).
		Group(func(route *routing.Router) {
			subsonicEndpoint(route, "getOpenSubsonicExtensions", system.Extensions)

			route.Middleware(koelmiddleware.SubsonicClients).Group(func(route *routing.Router) {
				subsonicLibraryRoutes(route)
				subsonicUserRoutes(route)
				route.Middleware(koelmiddleware.PodcastsEnabled).Group(subsonicPodcastRoutes)
				route.Middleware(koelmiddleware.RadioEnabled).Group(subsonicRadioRoutes)
				route.Timeout(audioTimeout).Group(subsonicAudioRoutes)
			})
		})
}

func subsonicEndpoint(route *routing.Router, name string, handler web.Handler) {
	route.Match(subsonicMethods, "/"+name, handler)
	route.Match(subsonicMethods, "/"+name+".view", handler)
}

func subsonicLibraryRoutes(route *routing.Router) {
	subsonicEndpoint(route, "ping", system.Ping)
	subsonicEndpoint(route, "getLicense", system.License)
	subsonicEndpoint(route, "getMusicFolders", system.MusicFolders)
	subsonicEndpoint(route, "getNowPlaying", system.NowPlaying)

	subsonicEndpoint(route, "getArtists", artists.Index)
	subsonicEndpoint(route, "getIndexes", artists.FolderIndex)
	subsonicEndpoint(route, "getArtist", artists.Show)
	subsonicEndpoint(route, "getMusicDirectory", directories.Show)
	subsonicEndpoint(route, "getAlbum", albums.Show)
	subsonicEndpoint(route, "getAlbumList", albumlists.FolderIndex)
	subsonicEndpoint(route, "getAlbumList2", albumlists.Index)
	subsonicEndpoint(route, "getSong", songs.Show)
	subsonicEndpoint(route, "getRandomSongs", songs.Random)
	subsonicEndpoint(route, "getSongsByGenre", songs.InGenre)
	subsonicEndpoint(route, "getGenres", genres.Index)
	subsonicEndpoint(route, "search2", searches.FolderIndex)
	subsonicEndpoint(route, "search3", searches.Index)

	subsonicEndpoint(route, "getLyrics", lyrics.Index)
	subsonicEndpoint(route, "getLyricsBySongId", lyrics.Show)
	subsonicEndpoint(route, "getArtistInfo", information.FolderArtist)
	subsonicEndpoint(route, "getArtistInfo2", information.Artist)
	subsonicEndpoint(route, "getAlbumInfo", information.Album)
	subsonicEndpoint(route, "getAlbumInfo2", information.Album)
	subsonicEndpoint(route, "getCoverArt", artwork.Cover)
}

func subsonicUserRoutes(route *routing.Router) {
	subsonicEndpoint(route, "getUser", users.Show)
	subsonicEndpoint(route, "getAvatar", artwork.Avatar)

	subsonicEndpoint(route, "getStarred", starred.FolderIndex)
	subsonicEndpoint(route, "getStarred2", starred.Index)
	subsonicEndpoint(route, "star", stars.Store)
	subsonicEndpoint(route, "unstar", stars.Destroy)
	subsonicEndpoint(route, "setRating", ratings.Store)
	subsonicEndpoint(route, "scrobble", scrobbles.Store)

	subsonicEndpoint(route, "getPlayQueue", playqueues.Show)
	subsonicEndpoint(route, "savePlayQueue", playqueues.Update)

	subsonicEndpoint(route, "getPlaylists", playlists.Index)
	subsonicEndpoint(route, "getPlaylist", playlists.Show)
	subsonicEndpoint(route, "createPlaylist", playlists.Store)
	subsonicEndpoint(route, "updatePlaylist", playlists.Update)
	subsonicEndpoint(route, "deletePlaylist", playlists.Destroy)
}

// allFeedsTimeout leaves a user with many podcasts the time to download every feed, one after the other.
const allFeedsTimeout = 30 * time.Minute

func subsonicPodcastRoutes(route *routing.Router) {
	subsonicEndpoint(route, "getPodcasts", podcasts.Index)
	subsonicEndpoint(route, "getNewestPodcasts", podcasts.NewestEpisodes)
	subsonicEndpoint(route, "deletePodcastChannel", podcasts.Destroy)
	route.Timeout(feedTimeout).Group(func(route *routing.Router) {
		subsonicEndpoint(route, "createPodcastChannel", podcasts.Store)
	})
	route.Timeout(allFeedsTimeout).Group(func(route *routing.Router) {
		subsonicEndpoint(route, "refreshPodcasts", podcasts.Refresh)
	})
}

func subsonicRadioRoutes(route *routing.Router) {
	subsonicEndpoint(route, "getInternetRadioStations", radiostations.Index)
	subsonicEndpoint(route, "deleteInternetRadioStation", radiostations.Destroy)
	route.Timeout(stationCheckTimeout).Group(func(route *routing.Router) {
		subsonicEndpoint(route, "createInternetRadioStation", radiostations.Store)
		subsonicEndpoint(route, "updateInternetRadioStation", radiostations.Update)
	})
}

func subsonicAudioRoutes(route *routing.Router) {
	subsonicEndpoint(route, "stream", media.Stream)
	subsonicEndpoint(route, "download", media.Download)
}
