package requests

import (
	"cmp"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/radiostations"
	"app/support"
)

// The inputs of the Subsonic API have its own parameter names. subsonicapi.Input reads them.

const largestSubsonicList = 500

type SubsonicID struct {
	ID string `json:"id"`
}

func (input *SubsonicID) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.ID, rule.Required))
}

type SubsonicUsername struct {
	Username string `json:"username"`
}

func (input *SubsonicUsername) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Username, rule.Required))
}

type SubsonicSearch struct {
	Query        string `json:"query"`
	ArtistCount  *int   `json:"artistCount"`
	ArtistOffset int    `json:"artistOffset"`
	AlbumCount   *int   `json:"albumCount"`
	AlbumOffset  int    `json:"albumOffset"`
	SongCount    *int   `json:"songCount"`
	SongOffset   int    `json:"songOffset"`
}

func (input *SubsonicSearch) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.ArtistCount, rule.Between(0, largestSubsonicList)),
		rule.Field(&input.ArtistOffset, rule.Min(0)),
		rule.Field(&input.AlbumCount, rule.Between(0, largestSubsonicList)),
		rule.Field(&input.AlbumOffset, rule.Min(0)),
		rule.Field(&input.SongCount, rule.Between(0, largestSubsonicList)),
		rule.Field(&input.SongOffset, rule.Min(0)),
	)
}

type SubsonicAlbumListType string

const (
	SubsonicNewestAlbums       SubsonicAlbumListType = "newest"
	SubsonicFrequentAlbums     SubsonicAlbumListType = "frequent"
	SubsonicRandomAlbums       SubsonicAlbumListType = "random"
	SubsonicStarredAlbums      SubsonicAlbumListType = "starred"
	SubsonicRecentAlbums       SubsonicAlbumListType = "recent"
	SubsonicHighestAlbums      SubsonicAlbumListType = "highest"
	SubsonicAlbumsByYear       SubsonicAlbumListType = "byYear"
	SubsonicAlbumsByGenre      SubsonicAlbumListType = "byGenre"
	SubsonicAlbumsByName       SubsonicAlbumListType = "alphabeticalByName"
	SubsonicAlbumsByArtistName SubsonicAlbumListType = "alphabeticalByArtist"
)

type SubsonicAlbumList struct {
	Type     SubsonicAlbumListType `json:"type"`
	Size     *int                  `json:"size"`
	Offset   int                   `json:"offset"`
	FromYear *int64                `json:"fromYear"`
	ToYear   *int64                `json:"toYear"`
	Genre    *string               `json:"genre"`
}

func (input *SubsonicAlbumList) Rules() validation.Rules {
	isByYear, isByGenre := input.Type == SubsonicAlbumsByYear, input.Type == SubsonicAlbumsByGenre

	return validation.For(input,
		rule.Field(&input.Type, rule.Required, rule.In(
			SubsonicNewestAlbums, SubsonicFrequentAlbums, SubsonicRandomAlbums, SubsonicStarredAlbums, SubsonicRecentAlbums,
			SubsonicHighestAlbums, SubsonicAlbumsByYear, SubsonicAlbumsByGenre, SubsonicAlbumsByName, SubsonicAlbumsByArtistName,
		)),
		rule.Field(&input.Size, rule.Between(1, largestSubsonicList)),
		rule.Field(&input.Offset, rule.Min(0)),
		rule.Field(&input.FromYear, rule.When(isByYear, rule.Required)),
		rule.Field(&input.ToYear, rule.When(isByYear, rule.Required)),
		rule.Field(&input.Genre, rule.When(isByGenre, rule.Required)),
	)
}

type SubsonicRandomSongs struct {
	Size     *int    `json:"size"`
	Genre    *string `json:"genre"`
	FromYear *int64  `json:"fromYear"`
	ToYear   *int64  `json:"toYear"`
}

func (input *SubsonicRandomSongs) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Size, rule.Between(1, largestSubsonicList)))
}

type SubsonicGenreSongs struct {
	Genre  string `json:"genre"`
	Count  *int   `json:"count"`
	Offset int    `json:"offset"`
}

func (input *SubsonicGenreSongs) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Genre, rule.Required),
		rule.Field(&input.Count, rule.Between(1, largestSubsonicList)),
		rule.Field(&input.Offset, rule.Min(0)),
	)
}

type SubsonicLyrics struct {
	Artist string `json:"artist"`
	Title  string `json:"title"`
}

type SubsonicStars struct {
	SongIDs   []string `json:"id"`
	AlbumIDs  []string `json:"albumId"`
	ArtistIDs []string `json:"artistId"`
}

type SubsonicRating struct {
	ID     string `json:"id"`
	Rating *int64 `json:"rating"`
}

func (input *SubsonicRating) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.ID, rule.Required),
		rule.Field(&input.Rating, rule.Required, rule.Between(0, 5)),
	)
}

// SubsonicScrobble has the milliseconds at which each song was played, in the order of the songs.
type SubsonicScrobble struct {
	SongIDs    []string `json:"id"`
	Times      []int64  `json:"time"`
	Submission *string  `json:"submission"`
}

func (input *SubsonicScrobble) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.SongIDs, rule.Required))
}

// IsSubmission is false when the client only says which songs it starts playing.
func (input *SubsonicScrobble) IsSubmission() bool {
	return input.Submission == nil || isTruthy(*input.Submission)
}

type SubsonicPlayQueue struct {
	SongIDs    []string `json:"id"`
	CurrentID  *string  `json:"current"`
	Position   int64    `json:"position"`
	ClientName *string  `json:"c"`
}

func (input *SubsonicPlayQueue) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Position, rule.Min(0)),
		rule.Field(&input.ClientName, rule.Max(255)),
	)
}

type SubsonicStream struct {
	ID         string  `json:"id"`
	MaxBitRate int     `json:"maxBitRate"`
	TimeOffset float64 `json:"timeOffset"`
	Format     string  `json:"format"`
}

// Rules check the time offset, though Koel always streams from the start. The specification has it for videos.
func (input *SubsonicStream) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.ID, rule.Required),
		rule.Field(&input.MaxBitRate, rule.Min(0)),
		rule.Field(&input.TimeOffset, rule.Min(0)),
	)
}

type CreateSubsonicPlaylist struct {
	PlaylistID *string  `json:"playlistId"`
	Name       *string  `json:"name"`
	SongIDs    []string `json:"songId"`
}

func (input *CreateSubsonicPlaylist) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Name, rule.When(input.PlaylistID == nil, rule.Required)))
}

type UpdateSubsonicPlaylist struct {
	PlaylistID     string   `json:"playlistId"`
	Name           *string  `json:"name"`
	Comment        *string  `json:"comment"`
	AddedSongIDs   []string `json:"songIdToAdd"`
	RemovedIndexes []int    `json:"songIndexToRemove"`
}

func (input *UpdateSubsonicPlaylist) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.PlaylistID, rule.Required),
		rule.Field(&input.RemovedIndexes, rule.Each(rule.Min(0))),
	)
}

type SubsonicPodcasts struct {
	ID              *string `json:"id"`
	IncludeEpisodes *string `json:"includeEpisodes"`
}

func (input *SubsonicPodcasts) IncludesEpisodes() bool {
	return input.IncludeEpisodes == nil || isTruthy(*input.IncludeEpisodes)
}

type SubsonicNewestEpisodes struct {
	Count *int `json:"count"`
}

func (input *SubsonicNewestEpisodes) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Count, rule.Min(1)))
}

type CreateSubsonicRadioStation struct {
	StreamURL   string  `json:"streamUrl"`
	Name        string  `json:"name"`
	HomepageURL *string `json:"homepageUrl"`
}

func (input *CreateSubsonicRadioStation) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(input,
		rule.Field(&input.StreamURL, rule.Bail, rule.Required, rule.URL, unusedStationURL(r, ""), publicURL, audioStream),
		rule.Field(&input.Name, rule.Required, rule.Max(longestStationName)),
		rule.Field(&input.HomepageURL, webLink),
	), nil
}

func (input *CreateSubsonicRadioStation) Details() radiostations.Details {
	return radiostations.Details{URL: input.StreamURL, Name: input.Name, HomepageURL: withWebScheme(input.HomepageURL)}
}

type UpdateSubsonicRadioStation struct {
	ID          string  `json:"id"`
	StreamURL   string  `json:"streamUrl"`
	Name        string  `json:"name"`
	HomepageURL *string `json:"homepageUrl"`
}

func (input *UpdateSubsonicRadioStation) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(input,
		rule.Field(&input.ID, rule.Required),
		rule.Field(&input.StreamURL, rule.Bail, rule.Required, rule.URL, unusedStationURL(r, input.ID), publicURL, audioStream),
		rule.Field(&input.Name, rule.Required, rule.Max(longestStationName)),
		rule.Field(&input.HomepageURL, webLink),
	), nil
}

// DetailsOf keeps what Subsonic has no parameter for, and the homepage when the client names none.
func (input *UpdateSubsonicRadioStation) DetailsOf(station models.RadioStation) radiostations.Details {
	return radiostations.Details{
		URL:         input.StreamURL,
		Name:        input.Name,
		Description: support.ValueOf(station.Description),
		IsPublic:    station.IsPublic,
		HomepageURL: cmp.Or(withWebScheme(input.HomepageURL), station.HomepageURL),
	}
}

func isTruthy(text string) bool {
	switch strings.ToLower(text) {
	case "1", "true", "on", "yes":
		return true
	default:
		return false
	}
}
