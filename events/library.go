// Package events holds the events Koel dispatches.
package events

import (
	"time"

	"app/models"
	"app/values"
)

// LibraryChanged says songs left the libraries of the organizations, so their albums, artists and open tabs may be
// stale.
type LibraryChanged struct {
	OrganizationIDs []string
}

type MediaScanCompleted struct {
	ScanID         string
	ListedAt       time.Time
	SuccessCount   int
	SkippedCount   int
	ErrorCount     int
	OrganizationID string
}

func (event MediaScanCompleted) HasValidFiles() bool {
	return event.SuccessCount+event.SkippedCount > 0
}

// SongScanned says a scan read a song's file, which stays on this machine.
type SongScanned struct {
	Song models.Song
}

// SongsDeleted says the records of the songs are gone, with the files they and their transcodes leave behind.
type SongsDeleted struct {
	Files          []values.StoredFile
	TranscodeFiles []values.StoredFile
}

type PlaylistCollaboratorJoined struct {
	PlaylistID string
}

// UserDeletionRequested says the user is signed out and their records are to go.
type UserDeletionRequested struct {
	User models.User
}

type PodcastUnsubscribed struct {
	PodcastID string
}
