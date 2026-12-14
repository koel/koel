// Package console holds Koel's console commands.
package console

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Scan{},
	&Watch{},
	&CollectTags{},
	&ExtractFolders{},
	&CreateSongPreviews{},
	&ImportSearch{},
	&SyncPodcasts{},
	&Init{},
	&InstallScheduler{},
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
