// Package console holds Koel's console commands.
package console

import (
	"time"

	laravel "go.laravel.com"
)

var All = []laravel.Command{
	&Scan{},
	&Watch{QuietPeriod: 2 * time.Second, MediaPathCheckInterval: 30 * time.Second},
	&CollectTags{},
	&ExtractFolders{},
	&CreateSongPreviews{},
	&ImportSearch{},
	&SyncPodcasts{},
	&Init{},
	&MigrateGo{},
	&InstallScheduler{},
	&InstallServices{UnitFolder: "/etc/systemd/system", SystemdFolder: "/run/systemd/system"},
	&AnnounceUpdate{},
	&Release{},
	&SetUpStorage{},
	&SetUpLocalStorage{},
	&SetUpS3Storage{},
	&SetUpDropboxStorage{},
	&SetUpWebDAVStorage{},
	&Doctor{},
	&ActivateLicense{},
	&DeactivateLicense{},
	&CheckLicenseStatus{},
	&SetUserRole{},
	&ChangePassword{},
	&ShowSubsonicAPIKey{},
	&Tidy{},
	&Prune{},
	&CleanUpTempFiles{},
	&CleanUpDuplicateUploads{},
	&GenerateSmallCovers{},
	&FillFileSizes{},
	&FetchMBIDs{},
	&FetchArtwork{},
}
