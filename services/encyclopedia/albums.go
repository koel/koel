package encyclopedia

import (
	"cmp"
	"context"

	laravel "go.laravel.com"

	"app/models"
	"app/services"
	"app/services/coverart"
	"app/services/lastfm"
	"app/services/library"
	"app/services/lookups"
	"app/services/mbids"
	"app/services/musicbrainz"
	"app/services/spotify"
	"app/services/wikimedia"
	"app/values"
)

func lookUpAlbum(ctx context.Context, album *models.Album) (*values.AlbumInformation, error) {
	if !album.IsIdentifiable() {
		return nil, nil
	}

	busy := mbids.FillAlbum(ctx, album)

	if cached := recall[values.AlbumInformation](ctx, albumKey(*album)); cached != nil {
		return cached, nil
	}

	information, err := findAlbumInformation(ctx, *album)
	busy = cmp.Or(busy, err)

	if information == nil {
		information = &values.AlbumInformation{}
	}

	if album.Cover == nil || *album.Cover == "" {
		busy = cmp.Or(busy, storeAlbumCover(ctx, album, information.Cover))
	}

	if busy == nil {
		remember(ctx, albumKey(*album), information, information.URL != nil)
	}

	return information, busy
}

func findAlbumInformation(ctx context.Context, album models.Album) (*values.AlbumInformation, error) {
	if services.From(ctx).Koel.HasLastFMCredentials() {
		return lastfm.FindAlbumInformation(ctx, album.Name(), album.Artist.Name())
	}

	if !musicbrainz.IsEnabled(ctx) {
		return nil, nil
	}

	release, err := releaseOfAlbum(ctx, album)
	if release == nil || release.ReleaseGroup == "" || err != nil {
		return nil, err
	}

	tracks, err := musicbrainz.FindTracks(ctx, release.Release)
	if err != nil {
		return nil, err
	}

	summary, err := summaryOfReleaseGroup(ctx, release.ReleaseGroup)
	if err != nil {
		return nil, err
	}

	information := values.AlbumInformation{URL: new(musicbrainz.ReleasePage(release.Release)), Tracks: albumTracks(tracks)}
	if summary != nil {
		information.URL = summary.ContentURLs.Desktop.Page
		information.Cover = summary.Thumbnail.Source
		information.Wiki = values.NewInformationText(summary.Extract, summary.ExtractHTML)
	}

	return &information, nil
}

func releaseOfAlbum(ctx context.Context, album models.Album) (*musicbrainz.ReleaseMBIDs, error) {
	if album.MBID == nil || *album.MBID == "" {
		return musicbrainz.FindReleaseMBIDs(ctx, album.Name(), album.Artist.Name())
	}

	releaseGroup, err := musicbrainz.FindReleaseGroupMBID(ctx, *album.MBID)
	if releaseGroup == nil || err != nil {
		return nil, err
	}

	return &musicbrainz.ReleaseMBIDs{Release: *album.MBID, ReleaseGroup: *releaseGroup}, nil
}

func summaryOfReleaseGroup(ctx context.Context, releaseGroupMBID string) (*wikimedia.Summary, error) {
	wikidataID, err := musicbrainz.FindAlbumWikidataID(ctx, releaseGroupMBID)
	if wikidataID == nil || err != nil {
		return nil, err
	}

	return wikimedia.FindSummary(ctx, *wikidataID)
}

func albumTracks(tracks []musicbrainz.Track) []values.AlbumTrack {
	listed := make([]values.AlbumTrack, len(tracks))
	for i, track := range tracks {
		listed[i] = values.AlbumTrack{Title: new(track.Title), Length: float64(track.Milliseconds) / 1000}
		if track.RecordingMBID != "" {
			listed[i].URL = new(musicbrainz.RecordingPage(track.RecordingMBID))
		}
	}

	return listed
}

// storeAlbumCover gives an error only when MusicBrainz is busy. Any other failure is reported.
func storeAlbumCover(ctx context.Context, album *models.Album, encyclopediaCover *string) error {
	cover, err := findAlbumCover(ctx, *album, encyclopediaCover)
	if cover != "" && err == nil {
		err = library.StoreMissingAlbumCover(ctx, album, cover)
	}

	return reportUnlessBusy(ctx, err)
}

func findAlbumCover(ctx context.Context, album models.Album, encyclopediaCover *string) (string, error) {
	if musicbrainz.IsEnabled(ctx) && album.MBID != nil && *album.MBID != "" {
		if cover, err := coverart.FindAlbumCover(ctx, *album.MBID); cover != "" || err != nil {
			return cover, err
		}
	}

	if services.From(ctx).Koel.UsesSpotify() {
		return spotify.FindAlbumCover(ctx, album.Name(), album.Artist.Name())
	}

	return orEmpty(encyclopediaCover), nil
}

func orEmpty(text *string) string {
	if text == nil {
		return ""
	}

	return *text
}

func reportUnlessBusy(ctx context.Context, err error) error {
	if err == nil || lookups.IsBusy(err) {
		return err
	}

	laravel.Report(ctx, err)

	return nil
}
