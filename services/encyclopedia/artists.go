package encyclopedia

import (
	"cmp"
	"context"

	"app/models"
	"app/services"
	"app/services/lastfm"
	"app/services/library"
	"app/services/mbids"
	"app/services/musicbrainz"
	"app/services/spotify"
	"app/services/wikimedia"
	"app/support"
	"app/values"
)

func lookUpArtist(ctx context.Context, artist *models.Artist) (*values.ArtistInformation, error) {
	if !artist.IsStandard() {
		return nil, nil
	}

	busy := mbids.FillArtist(ctx, artist)

	if cached := recall[values.ArtistInformation](ctx, artistKey(*artist)); cached != nil {
		return cached, nil
	}

	information, err := findArtistInformation(ctx, *artist)
	busy = cmp.Or(busy, err)

	if information == nil {
		information = &values.ArtistInformation{}
	}

	if artist.Image == nil || *artist.Image == "" {
		busy = cmp.Or(busy, storeArtistImage(ctx, artist, information.Image))
	}

	if busy == nil {
		remember(ctx, artistKey(*artist), information, information.URL != nil)
	}

	return information, busy
}

func findArtistInformation(ctx context.Context, artist models.Artist) (*values.ArtistInformation, error) {
	if services.From(ctx).Koel.HasLastFMCredentials() {
		return lastfm.FindArtistInformation(ctx, artist.Name())
	}

	wikidataID, err := wikidataIDOfArtist(ctx, artist)
	if wikidataID == nil || err != nil {
		return nil, err
	}

	summary, err := wikimedia.FindSummary(ctx, *wikidataID)
	if summary == nil || err != nil {
		return nil, err
	}

	return &values.ArtistInformation{
		URL:   summary.ContentURLs.Desktop.Page,
		Image: summary.Thumbnail.Source,
		Bio:   values.NewInformationText(summary.Extract, summary.ExtractHTML),
	}, nil
}

// wikidataIDOfArtist is nil for an artist without an identifier, which mbids has looked up already.
func wikidataIDOfArtist(ctx context.Context, artist models.Artist) (*string, error) {
	if !musicbrainz.IsEnabled(ctx) || artist.MBID == nil || *artist.MBID == "" {
		return nil, nil
	}

	return musicbrainz.FindArtistWikidataID(ctx, *artist.MBID)
}

// storeArtistImage gives an error only when MusicBrainz is busy. Any other failure is reported.
func storeArtistImage(ctx context.Context, artist *models.Artist, encyclopediaImage *string) error {
	image, err := findArtistImage(ctx, *artist, encyclopediaImage)
	if image != "" && err == nil {
		err = library.StoreMissingArtistImage(ctx, artist, image)
	}

	return reportUnlessBusy(ctx, err)
}

func findArtistImage(ctx context.Context, artist models.Artist, encyclopediaImage *string) (string, error) {
	wikidataID, err := wikidataIDOfArtist(ctx, artist)
	if err != nil {
		return "", err
	}

	if wikidataID != nil {
		image, err := wikimedia.FindImage(ctx, *wikidataID)
		if image != nil || err != nil {
			return support.ValueOf(image), err
		}
	}

	if services.From(ctx).Koel.UsesSpotify() {
		return spotify.FindArtistImage(ctx, artist.Name())
	}

	return support.ValueOf(encyclopediaImage), nil
}
