package opensubsonic

import "app/values"

type AlbumInfo struct {
	Notes string `json:"notes,omitzero"`
	infoLinks
}

type ArtistInfo struct {
	Biography string `json:"biography,omitzero"`
	infoLinks
}

// infoLinks has the same image for every size. Its first link may lead to another encyclopedia than Last.fm.
type infoLinks struct {
	LastFMURL      string `json:"lastFmUrl,omitzero"`
	SmallImageURL  string `json:"smallImageUrl,omitzero"`
	MediumImageURL string `json:"mediumImageUrl,omitzero"`
	LargeImageURL  string `json:"largeImageUrl,omitzero"`
}

func AlbumInfoOf(information values.AlbumInformation) AlbumInfo {
	return AlbumInfo{information.Wiki.Summary, infoLinksOf(information.URL, information.Cover)}
}

func ArtistInfoOf(information values.ArtistInformation) ArtistInfo {
	return ArtistInfo{information.Bio.Summary, infoLinksOf(information.URL, information.Image)}
}

func infoLinksOf(url, imageURL *string) infoLinks {
	var links infoLinks
	if url != nil {
		links.LastFMURL = *url
	}
	if imageURL != nil {
		links.SmallImageURL, links.MediumImageURL, links.LargeImageURL = *imageURL, *imageURL, *imageURL
	}

	return links
}
