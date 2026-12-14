// Package mbids gives artists, albums and songs the MusicBrainz identifiers and years they lack. Every lookup is best
// effort: a failure is reported and leaves the record as it was. Only a MusicBrainz that is too busy gives an error.
package mbids

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/models"
	"app/repositories"
	"app/services/library"
	"app/services/lookups"
	"app/services/musicbrainz"
)

func FillArtist(ctx context.Context, artist *models.Artist) error {
	if !musicbrainz.IsEnabled(ctx) || !artist.IsStandard() || isFilled(artist.MBID) {
		return nil
	}

	return reportUnlessBusy(ctx, fillArtist(ctx, artist))
}

func fillArtist(ctx context.Context, artist *models.Artist) error {
	mbid, err := musicbrainz.FindArtistMBID(ctx, artist.Name())
	if err != nil {
		return err
	}

	stored, err := library.SetMBIDIfMissing[models.Artist](ctx, artist.ID, artist.MBID, mbid)
	if stored {
		artist.MBID = mbid
	}

	return err
}

// FillAlbum gives the album its identifier and year, and its songs those of their recordings. It needs the album's
// artist loaded.
func FillAlbum(ctx context.Context, album *models.Album) error {
	if !musicbrainz.IsEnabled(ctx) || !album.IsIdentifiable() {
		return nil
	}

	if err := reportUnlessBusy(ctx, fillAlbumAndSongs(ctx, album)); err != nil {
		return err
	}

	return reportUnlessBusy(ctx, fillYear(ctx, album))
}

func reportUnlessBusy(ctx context.Context, err error) error {
	if err == nil || lookups.IsBusy(err) {
		return err
	}

	laravel.Report(ctx, err)

	return nil
}

func fillAlbumAndSongs(ctx context.Context, album *models.Album) error {
	if !isFilled(album.MBID) {
		found, err := musicbrainz.FindReleaseMBIDs(ctx, album.Name(), album.Artist.Name())
		if found == nil || err != nil {
			return err
		}

		stored, err := library.SetMBIDIfMissing[models.Album](ctx, album.ID, album.MBID, &found.Release)
		if err != nil {
			return err
		}

		if !stored {
			return nil
		}

		album.MBID = &found.Release
	}

	tracks, err := musicbrainz.FindTracks(ctx, *album.MBID)
	if err != nil {
		return err
	}

	return fillSongs(ctx, album, tracks)
}

// fillSongs matches a song with a track only when no other song and no other track has the same title.
func fillSongs(ctx context.Context, album *models.Album, tracks []musicbrainz.Track) error {
	recordings := make(map[string][]string)
	for _, track := range tracks {
		if title := normalizeTitle(track.Title); title != "" && track.RecordingMBID != "" {
			recordings[title] = append(recordings[title], track.RecordingMBID)
		}
	}

	if len(recordings) == 0 {
		return nil
	}

	songs, err := repositories.GetAllSongsOnAlbum(ctx, *album)
	if err != nil {
		return err
	}

	namesakes := make(map[string]int)
	for _, song := range songs {
		namesakes[normalizeTitle(song.Title())]++
	}

	for _, song := range songs {
		title := normalizeTitle(song.Title())
		if namesakes[title] != 1 || len(recordings[title]) != 1 {
			continue
		}

		if _, err := library.SetMBIDIfMissing[models.Song](ctx, song.ID, song.MBID, &recordings[title][0]); err != nil {
			return err
		}
	}

	return nil
}

func normalizeTitle(title string) string {
	return strings.ToLower(strings.TrimSpace(title))
}

func fillYear(ctx context.Context, album *models.Album) error {
	if !isFilled(album.MBID) || album.Year != nil && *album.Year != 0 {
		return nil
	}

	year, err := musicbrainz.FindAlbumYear(ctx, *album.MBID)
	if year == nil || *year == 0 || err != nil {
		return err
	}

	stored, err := model.Query[models.Album]().
		WhereEq("id", album.ID).
		WhereNull("year").
		Update(ctx, map[string]any{"year": *year})
	if stored > 0 {
		album.Year = year
	}

	return err
}

func isFilled(mbid *string) bool {
	return mbid != nil && *mbid != ""
}
