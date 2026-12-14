package config

import (
	"cmp"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/config"

	"app/enums"
)

// Koel holds Koel's own settings, read from the same environment variables as PHP Koel.
type Koel struct {
	CDNURL                         string
	ImageStorageDir                string
	ImageStorageDriver             string
	ImageStorageURL                string
	TrustedHosts                   []string
	TrustedProxies                 []string
	ForcesHTTPS                    bool
	MediaPath                      string
	StorageDriver                  enums.SongStorageType
	AWSBucket                      string
	PresignedUploadMaxMegabytes    int
	ArtifactsDir                   string
	ScanJobs                       int
	AnalyzesAudioOnScan            bool
	AudioAnalysisQueue             string
	IgnoresDotFiles                bool
	SyncLogLevel                   string
	ScanLogMaxFiles                int
	BacksUpOnDelete                bool
	UsesMusicBrainz                bool
	TicketmasterAPIKey             string
	TicketmasterDefaultCountryCode string
	IPinfoToken                    string
	MusicBrainzUserAgent           string
	LastFMAPIKey                   string
	LastFMAPISecret                string
	ListenBrainzEndpoint           string
	SpotifyClientID                string
	SpotifyClientSecret            string
	UsesITunes                     bool
	YouTubeAPIKey                  string
	AllowsDownload                 bool
	AllowsEmbedding                bool
	UsesPodcasts                   bool
	UsesRadio                      bool
	LyricsServiceList              string
	FFmpegPath                     string
	TranscodeBitRate               string
	OutputBitRate                  string
	GravatarURL                    string
	GravatarDefault                string
	IsDemo                         bool
	MediaBrowserEnabled            bool
	UsesCleanURLs                  bool
}

func KoelFromEnv(env *config.Env) Koel {
	return Koel{
		CDNURL:                         env.String("CDN_URL", ""),
		ImageStorageDir:                env.String("IMAGE_STORAGE_DIR", ""),
		ImageStorageDriver:             env.String("IMAGE_STORAGE_DRIVER", "local"),
		ImageStorageURL:                env.String("IMAGE_STORAGE_URL", ""),
		TrustedHosts:                   env.List("TRUSTED_HOSTS"),
		TrustedProxies:                 trustedProxies(env),
		ForcesHTTPS:                    env.Bool("FORCE_HTTPS", false),
		MediaPath:                      env.String("MEDIA_PATH", ""),
		StorageDriver:                  env.Value("STORAGE_DRIVER", enums.LocalStorage, enums.ParseSongStorageType),
		AWSBucket:                      env.String("AWS_BUCKET", ""),
		PresignedUploadMaxMegabytes:    env.Int("PRESIGNED_UPLOAD_MAX_SIZE", 2048),
		ArtifactsDir:                   env.String("ARTIFACTS_PATH", ""),
		ScanJobs:                       env.Int("SCAN_JOBS", 4),
		AnalyzesAudioOnScan:            env.Bool("ANALYZE_AUDIO_ON_SCAN", false),
		AudioAnalysisQueue:             env.String("AUDIO_ANALYSIS_QUEUE", ""),
		IgnoresDotFiles:                env.Bool("IGNORE_DOT_FILES", true),
		SyncLogLevel:                   env.String("SYNC_LOG_LEVEL", "error"),
		ScanLogMaxFiles:                env.Int("SCAN_LOG_MAX_FILES", 30),
		BacksUpOnDelete:                env.Bool("BACKUP_ON_DELETE", true),
		UsesMusicBrainz:                env.Bool("USE_MUSICBRAINZ", true),
		TicketmasterAPIKey:             env.String("TICKETMASTER_API_KEY", ""),
		TicketmasterDefaultCountryCode: env.String("TICKETMASTER_DEFAULT_COUNTRY_CODE", "US"),
		IPinfoToken:                    env.String("IPINFO_TOKEN", ""),
		MusicBrainzUserAgent:           env.String("MUSICBRAINZ_USER_AGENT", ""),
		LastFMAPIKey:                   env.String("LASTFM_API_KEY", ""),
		LastFMAPISecret:                env.String("LASTFM_API_SECRET", ""),
		ListenBrainzEndpoint:           env.String("LISTENBRAINZ_API_ENDPOINT", "https://api.listenbrainz.org"),
		SpotifyClientID:                env.String("SPOTIFY_CLIENT_ID", ""),
		SpotifyClientSecret:            env.String("SPOTIFY_CLIENT_SECRET", ""),
		UsesITunes:                     env.Bool("USE_ITUNES", true),
		YouTubeAPIKey:                  env.String("YOUTUBE_API_KEY", ""),
		AllowsDownload:                 env.Bool("ALLOW_DOWNLOAD", true),
		AllowsEmbedding:                env.Bool("EMBED_ENABLED", true),
		UsesPodcasts:                   env.Bool("PODCASTS_ENABLED", true),
		UsesRadio:                      env.Bool("RADIO_ENABLED", true),
		LyricsServiceList:              env.String("LYRICS_SERVICES", "genius,azlyrics,musixmatch,lrclib"),
		FFmpegPath:                     env.String("FFMPEG_PATH", ""),
		TranscodeBitRate:               env.String("TRANSCODE_BIT_RATE", ""),
		OutputBitRate:                  env.String("OUTPUT_BIT_RATE", ""),
		GravatarURL:                    env.String("GRAVATAR_URL", "https://www.gravatar.com/avatar"),
		GravatarDefault:                env.String("GRAVATAR_DEFAULT", "robohash"),
		IsDemo:                         env.Bool("KOEL_DEMO", false),
		MediaBrowserEnabled:            env.Bool("MEDIA_BROWSER_ENABLED", false),
		UsesCleanURLs:                  env.Bool("CLEAN_URLS_ENABLED", true),
	}
}

// ArtifactPath is where Koel keeps files it makes or fetches, such as remote copies and episodes.
func (koel Koel) ArtifactPath(subPath string) string {
	root := koel.ArtifactsDir
	if root == "" {
		root = filepath.Join(os.TempDir(), "koel")
	}

	return filepath.Join(root, strings.TrimLeft(subPath, string(filepath.Separator)))
}

// SecureURL turns the link into an https one when FORCE_HTTPS says that Koel is behind HTTPS without seeing it.
func (koel Koel) SecureURL(link string) string {
	if address, isPlain := strings.CutPrefix(link, "http://"); isPlain && koel.ForcesHTTPS {
		return "https://" + address
	}

	return link
}

func (koel Koel) StaticURL(origin, name string) string {
	name = strings.TrimSpace(strings.TrimLeft(name, "/"))
	if koel.CDNURL != "" {
		return strings.Trim(koel.CDNURL, "/ ") + "/" + name
	}

	return strings.TrimRight(origin, "/") + "/" + name
}

// ImageURL links to an image file, which lives under the storage directory on a cloud disk.
func (koel Koel) ImageURL(origin, fileName string) string {
	if fileName == "" {
		return ""
	}

	if koel.ImageStorageURL == "" {
		return koel.StaticURL(origin, koel.ImageDirectory()+"/"+fileName)
	}

	path := fileName
	if directory := koel.ImageDirectory(); !koel.StoresImagesLocally() && directory != "" {
		path = directory + "/" + fileName
	}

	return strings.TrimRight(koel.ImageStorageURL, "/") + "/" + strings.TrimLeft(path, "/")
}

func (koel Koel) ClientURL(appURL, path string) string {
	path = strings.TrimLeft(path, "/")
	if !koel.UsesCleanURLs {
		path = "#/" + path
	}

	return strings.TrimRight(appURL, "/") + "/" + path
}

// ImageDirectory is the path local images are served under, or their folder in the bucket on a cloud disk.
func (koel Koel) ImageDirectory() string {
	switch {
	case koel.ImageStorageDir != "" && koel.StoresImagesLocally():
		return koel.ImageStorageDir
	case koel.ImageStorageDir != "":
		return strings.Trim(koel.ImageStorageDir, "/")
	case koel.StoresImagesLocally():
		return defaultImageMount
	default:
		return ""
	}
}

func (koel Koel) StoresImagesLocally() bool {
	return koel.ImageStorageDriver == "local"
}

func (koel Koel) PresignedUploadMaxBytes() int64 {
	megabytes := koel.PresignedUploadMaxMegabytes
	if megabytes <= 0 {
		megabytes = 2048
	}

	return int64(megabytes) * 1024 * 1024
}

func (koel Koel) UsesLastFM() bool {
	return koel.LastFMAPIKey != ""
}

// HasLastFMCredentials reports whether both the API key and its secret are set, so Koel can act for users.
func (koel Koel) HasLastFMCredentials() bool {
	return koel.LastFMAPIKey != "" && koel.LastFMAPISecret != ""
}

func (koel Koel) UsesSpotify() bool {
	return koel.SpotifyClientID != "" && koel.SpotifyClientSecret != ""
}

func (koel Koel) LyricsServices() []string {
	services := strings.Split(strings.ReplaceAll(strings.ToLower(koel.LyricsServiceList), " ", ""), ",")

	return slices.DeleteFunc(services, func(service string) bool { return service == "" })
}

func (koel Koel) DefaultTranscodeQuality() int {
	if quality, err := strconv.Atoi(cmp.Or(koel.TranscodeBitRate, koel.OutputBitRate)); err == nil {
		return quality
	}

	return 128
}

func (koel Koel) SupportsTranscoding() bool {
	_, err := exec.LookPath(cmp.Or(koel.FFmpegPath, "ffmpeg"))

	return err == nil
}

func trustedProxies(env *config.Env) []string {
	if !isSet(env, "TRUSTED_PROXIES") {
		return privateSubnets
	}

	var proxies []string
	for _, proxy := range env.List("TRUSTED_PROXIES") {
		if proxy == "PRIVATE_SUBNETS" {
			proxies = append(proxies, privateSubnets...)
		} else {
			proxies = append(proxies, proxy)
		}
	}

	return proxies
}

var privateSubnets = []string{
	"127.0.0.0/8",
	"10.0.0.0/8",
	"192.168.0.0/16",
	"192.0.2.0/24",
	"198.51.100.0/24",
	"203.0.113.0/24",
	"172.16.0.0/12",
	"169.254.0.0/16",
	"198.18.0.0/15",
	"0.0.0.0/8",
	"240.0.0.0/4",
	"100.64.0.0/10",
	"::1/128",
	"fc00::/7",
	"fe80::/10",
	"::ffff:0:0/96",
	"::/128",
	"::/96",
	"2002::/16",
	"2001::/32",
	"2001:db8::/32",
	"2001:2::/48",
	"64:ff9b::/96",
	"64:ff9b:1::/48",
}
