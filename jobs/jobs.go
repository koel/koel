// Package jobs holds the work Koel puts on the queue.
package jobs

var All = []any{
	PruneLibrary{},
	GenerateAlbumThumbnail{},
	GenerateAlbumSmallCover{},
	ScanMediaFolder{},
	TranscodeSong{},
	CreateSongPreview{},
}
