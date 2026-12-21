package resources

import (
	"context"
	"os"

	"app/config"
	"app/enums"
	"app/services"
	"app/services/license"
)

// InitialDataResource is what the app needs to start.
type InitialDataResource struct {
	Settings                 any                      `json:"settings"`
	Playlists                []PlaylistResource       `json:"playlists"`
	PlaylistFolders          []PlaylistFolderResource `json:"playlist_folders"`
	CurrentUser              UserResource             `json:"current_user"`
	AssignableRoles          []RoleResource           `json:"assignable_roles"`
	UsesMusicBrainz          bool                     `json:"uses_musicbrainz"`
	UsesLastFM               bool                     `json:"uses_last_fm"`
	UsesSpotify              bool                     `json:"uses_spotify"`
	UsesYouTube              bool                     `json:"uses_you_tube"`
	UsesITunes               bool                     `json:"uses_i_tunes"`
	UsesTicketmaster         bool                     `json:"uses_ticketmaster"`
	AllowsDownload           bool                     `json:"allows_download"`
	UsesMediaBrowser         bool                     `json:"uses_media_browser"`
	UsesAI                   bool                     `json:"uses_ai"`
	AllowsEmbedding          bool                     `json:"allows_embedding"`
	UsesPodcasts             bool                     `json:"uses_podcasts"`
	UsesRadio                bool                     `json:"uses_radio"`
	UsesListenTogether       bool                     `json:"uses_listen_together"`
	LyricsServices           []string                 `json:"lyrics_services"`
	SupportsBatchDownloading bool                     `json:"supports_batch_downloading"`
	MediaPathSet             bool                     `json:"media_path_set"`
	SupportsTranscoding      bool                     `json:"supports_transcoding"`
	CDNURL                   string                   `json:"cdn_url"`
	CurrentVersion           string                   `json:"current_version"`
	LatestVersion            string                   `json:"latest_version"`
	SongCount                int                      `json:"song_count"`
	SongLength               float64                  `json:"song_length"`
	QueueState               QueueStateResource       `json:"queue_state"`
	KoelPlus                 KoelPlusResource         `json:"koel_plus"`
	StorageDriver            string                   `json:"storage_driver"`
	SupportsPresignedUploads bool                     `json:"supports_presigned_uploads"`
	DirSeparator             string                   `json:"dir_separator"`
	CurrentTheme             *ThemeResource           `json:"current_theme"`

	// ExtraFields are written into the same JSON object, for the app running Koel to add its own.
	ExtraFields map[string]any `json:",embed"`
}

type KoelPlusResource struct {
	Active        bool    `json:"active"`
	ShortKey      *string `json:"short_key"`
	CustomerName  *string `json:"customer_name"`
	CustomerEmail *string `json:"customer_email"`
}

// KoelPlus shows the license even when it isn't active.
func KoelPlus(details license.Details, isActive bool) KoelPlusResource {
	return KoelPlusResource{
		Active:        isActive,
		ShortKey:      details.ShortKey,
		CustomerName:  details.CustomerName,
		CustomerEmail: details.CustomerEmail,
	}
}

// InitialData is the part that Koel's configuration decides. The handler fills in the viewer's.
func InitialData(ctx context.Context, view View) InitialDataResource {
	koel := view.koel
	isPlus := view.Viewer.IsPlus

	return InitialDataResource{
		Settings:                 []any{},
		AssignableRoles:          []RoleResource{},
		UsesMusicBrainz:          koel.UsesMusicBrainz,
		UsesLastFM:               koel.UsesLastFM(),
		UsesSpotify:              koel.UsesSpotify(),
		UsesITunes:               koel.UsesITunes,
		UsesTicketmaster:         isPlus && koel.TicketmasterAPIKey != "",
		AllowsDownload:           koel.AllowsDownload,
		UsesMediaBrowser:         isPlus && koel.MediaBrowserEnabled,
		AllowsEmbedding:          koel.AllowsEmbedding,
		UsesPodcasts:             koel.UsesPodcasts,
		UsesRadio:                koel.UsesRadio,
		UsesListenTogether:       isPlus && services.From(ctx).SendsLiveEvents,
		LyricsServices:           koel.LyricsServices(),
		SupportsBatchDownloading: true,
		SupportsTranscoding:      services.From(ctx).Streaming.FFmpegPath() != "",
		CDNURL:                   koel.StaticURL(view.origin, ""),
		CurrentVersion:           config.Version,
		LatestVersion:            config.Version,
		StorageDriver:            koel.StorageDriver.DriverName(),
		SupportsPresignedUploads: koel.StorageDriver == enums.S3Storage,
		DirSeparator:             string(os.PathSeparator),
		ExtraFields:              map[string]any{},
	}
}
