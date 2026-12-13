// Package events holds the events Koel dispatches.
package events

import "app/models"

// LibraryChanged says songs left the libraries of the organizations, so their albums, artists and open tabs may be
// stale.
type LibraryChanged struct {
	OrganizationIDs []string
}

type MediaScanCompleted struct {
	ScanID         string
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
