package scanning

import (
	"context"

	laravel "go.laravel.com"

	"app/enums"
	"app/repositories"
	"app/services/searchindex"
)

const pathsPerQuery = 500

// scannedSongIndexer puts the songs a scan stores into the search index in batches, along with their albums and
// artists, instead of one at a time.
type scannedSongIndexer struct {
	paths []string
}

func (indexer *scannedSongIndexer) add(ctx context.Context, result ScanResult) {
	if result.Type != enums.ScanSuccess {
		return
	}

	indexer.paths = append(indexer.paths, result.Path)
	if len(indexer.paths) == pathsPerQuery {
		indexer.flush(ctx)
	}
}

// flush goes on when the scan is canceled, since the next scan skips the files this one stored.
func (indexer *scannedSongIndexer) flush(ctx context.Context) {
	if len(indexer.paths) == 0 {
		return
	}

	ctx = context.WithoutCancel(ctx)
	songs, err := repositories.GetSongsByPaths(ctx, indexer.paths)
	if err == nil {
		err = searchindex.SyncSongsAfterCommit(ctx, songs)
	}
	if err != nil {
		laravel.Report(ctx, err)
	}

	indexer.paths = indexer.paths[:0]
}
