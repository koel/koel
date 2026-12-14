package values

import "app/support"

// InformationText is a summary and the full text, both sanitized.
type InformationText struct {
	Summary string `json:"summary"`
	Full    string `json:"full"`
}

func NewInformationText(summary, full string) InformationText {
	return InformationText{Summary: sanitizedText(summary), Full: sanitizedText(full)}
}

func sanitizedText(html string) string {
	if sanitized := support.SanitizeRichText(html); sanitized != nil {
		return *sanitized
	}

	return ""
}

type AlbumTrack struct {
	Title *string `json:"title"`
	// Length is in seconds.
	Length float64 `json:"length"`
	URL    *string `json:"url"`
}

// AlbumInformation is what an encyclopedia knows about an album.
type AlbumInformation struct {
	URL    *string         `json:"url"`
	Cover  *string         `json:"cover"`
	Wiki   InformationText `json:"wiki"`
	Tracks []AlbumTrack    `json:"tracks"`
}

// ArtistInformation is what an encyclopedia knows about an artist.
type ArtistInformation struct {
	URL   *string         `json:"url"`
	Image *string         `json:"image"`
	Bio   InformationText `json:"bio"`
}
