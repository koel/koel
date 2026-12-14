package repositories

import (
	"context"
	"iter"

	"go.laravel.com/model"

	"app/models"
)

const rowsPerLazyPage = 500

func CountAlbumsWithoutSmallCover(ctx context.Context) (int, error) {
	return albumsWithoutSmallCover().Count(ctx)
}

func LazyGetAlbumsWithoutSmallCover(ctx context.Context) iter.Seq2[models.Album, error] {
	return albumsWithoutSmallCover().LazyByID(ctx, rowsPerLazyPage)
}

func albumsWithoutSmallCover() *model.Builder[models.Album] {
	return model.Query[models.Album]().WhereNe("cover", "").WhereNull("small_cover")
}

func CountSongsWithoutFileSize(ctx context.Context) (int, error) {
	return songsWithoutFileSize().Count(ctx)
}

func LazyGetSongsWithoutFileSize(ctx context.Context) iter.Seq2[models.Song, error] {
	return songsWithoutFileSize().LazyByID(ctx, rowsPerLazyPage)
}

func songsWithoutFileSize() *model.Builder[models.Song] {
	return model.Query[models.Song]().WhereNull("podcast_id").WhereNull("file_size")
}

// CountArtistsWithoutMBID leaves out the artists that MusicBrainz can't know.
func CountArtistsWithoutMBID(ctx context.Context) (int, error) {
	return artistsWithoutMBID().Count(ctx)
}

func LazyGetArtistsWithoutMBID(ctx context.Context) iter.Seq2[models.Artist, error] {
	return artistsWithoutMBID().LazyByID(ctx, rowsPerLazyPage)
}

func artistsWithoutMBID() *model.Builder[models.Artist] {
	return model.Query[models.Artist]().Scope(models.OnlyStandardArtists).WhereNull("mbid")
}

// CountAlbumsWithIncompleteMBIDs is the albums that lack an identifier, or have a song that lacks one.
func CountAlbumsWithIncompleteMBIDs(ctx context.Context) (int, error) {
	return albumsWithIncompleteMBIDs().Count(ctx)
}

// LazyGetAlbumsWithIncompleteMBIDs loads the albums' artists too.
func LazyGetAlbumsWithIncompleteMBIDs(ctx context.Context) iter.Seq2[models.Album, error] {
	return albumsWithIncompleteMBIDs().With("artist").LazyByID(ctx, rowsPerLazyPage)
}

func albumsWithIncompleteMBIDs() *model.Builder[models.Album] {
	return model.Query[models.Album]().
		WhereNe("name", models.UnknownAlbumName).
		WhereGroup(func(albums *model.Builder[models.Album]) *model.Builder[models.Album] {
			return albums.WhereNull("mbid").OrWhereHas("songs", func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
				return songs.WhereNull("mbid")
			})
		})
}

func LazyGetStandardArtistsWithoutImage(ctx context.Context) iter.Seq2[models.Artist, error] {
	return model.Query[models.Artist]().
		Scope(models.OnlyStandardArtists).
		WhereGroup(func(artists *model.Builder[models.Artist]) *model.Builder[models.Artist] {
			return artists.WhereNull("image").OrWhere("image", "=", "")
		}).
		LazyByID(ctx, rowsPerLazyPage)
}

// LazyGetIdentifiableAlbumsWithoutCover loads the albums' artists too.
func LazyGetIdentifiableAlbumsWithoutCover(ctx context.Context) iter.Seq2[models.Album, error] {
	return model.Query[models.Album]().
		WhereNe("name", models.UnknownAlbumName).
		WhereRelation("artist", "name", "!=", models.UnknownArtistName).
		WhereGroup(func(albums *model.Builder[models.Album]) *model.Builder[models.Album] {
			return albums.WhereNull("cover").OrWhere("cover", "=", "")
		}).
		With("artist").
		LazyByID(ctx, rowsPerLazyPage)
}
