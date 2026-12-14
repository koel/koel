package resources

import (
	"cmp"
	"context"
	"time"

	"go.laravel.com/urls"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/embeds"
	"app/values"
)

// EmbedStreamRoute plays a song in an embed, through a signed link.
const EmbedStreamRoute = "embeds.stream"

const embedStreamLifetime = 24 * time.Hour

// EmbedResource is an embed as its owner sees it in Koel.
type EmbedResource struct {
	Type           string               `json:"type"`
	ID             string               `json:"id"`
	EmbeddableType enums.EmbeddableType `json:"embeddable_type"`
	EmbeddableID   *string              `json:"embeddable_id"`
	UserID         *string              `json:"user_id"`
	Embeddable     any                  `json:"embeddable"`
}

// Embed needs an embed of the viewer's.
func Embed(embed models.Embed, embeddable embeds.Embeddable, view View) (EmbedResource, error) {
	embedded, err := embeddableResource(embeddable, view)

	return EmbedResource{
		Type:           "embeds",
		ID:             embed.ID,
		EmbeddableType: embed.EmbeddableType,
		EmbeddableID:   embed.EmbeddableID,
		UserID:         view.Viewer.PublicID,
		Embeddable:     embedded,
	}, err
}

func embeddableResource(embeddable embeds.Embeddable, view View) (any, error) {
	switch embeddable.Type {
	case enums.EmbedPlayable:
		return Song(embeddable.Song, view), nil
	case enums.EmbedPlaylist:
		return Playlist(embeddable.Playlist, view), nil
	case enums.EmbedAlbum:
		return Album(embeddable.Album, view)
	case enums.EmbedArtist:
		return Artist(embeddable.Artist, view)
	default:
		return embeddedFavorites(view), nil
	}
}

// EmbedPayloadResource is what an embed's page needs to play it. Anyone may see it, so it holds nothing else.
type EmbedPayloadResource struct {
	Embed   EmbeddedResource     `json:"embed"`
	Options EmbedOptionsResource `json:"options"`
	Theme   *ThemeResource       `json:"theme"`
}

type EmbeddedResource struct {
	Type           string                 `json:"type"`
	ID             string                 `json:"id"`
	EmbeddableType enums.EmbeddableType   `json:"embeddable_type"`
	EmbeddableID   *string                `json:"embeddable_id"`
	Embeddable     any                    `json:"embeddable"`
	Playables      []EmbeddedSongResource `json:"playables"`
}

// EmbedLinks signs the links that an embed plays its songs through.
type EmbedLinks struct {
	EmbedID          string
	EncryptedOptions string
}

func (links EmbedLinks) streamURL(ctx context.Context, song models.Song) (string, error) {
	link, err := urls.TemporarySignedRoute(ctx, EmbedStreamRoute, embedStreamLifetime,
		"embed", links.EmbedID, "song", song.ID, "options", links.EncryptedOptions)

	return services.From(ctx).Koel.SecureURL(link), err
}

func Embedded(
	ctx context.Context, embed models.Embed, embeddable embeds.Embeddable, playables []models.Song, links EmbedLinks, view View,
) (EmbeddedResource, error) {
	resource := EmbeddedResource{
		Type:           "embeds",
		ID:             embed.ID,
		EmbeddableType: embed.EmbeddableType,
		EmbeddableID:   embed.EmbeddableID,
		Playables:      make([]EmbeddedSongResource, len(playables)),
	}

	var err error
	for i, playable := range playables {
		if resource.Playables[i], err = embeddedSong(ctx, playable, links, view); err != nil {
			return EmbeddedResource{}, err
		}
	}

	switch embeddable.Type {
	case enums.EmbedPlayable:
		resource.Embeddable, err = embeddedSong(ctx, embeddable.Song, links, view)
	case enums.EmbedPlaylist:
		resource.Embeddable = embeddedPlaylist(embeddable.Playlist, view)
	case enums.EmbedAlbum:
		resource.Embeddable = embeddedAlbum(embeddable.Album, view)
	case enums.EmbedArtist:
		resource.Embeddable = embeddedArtist(embeddable.Artist, view)
	default:
		resource.Embeddable = embeddedFavorites(view)
	}

	return resource, err
}

type EmbeddedSongResource struct {
	Type            string  `json:"type"`
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	TitleSort       string  `json:"title_sort"`
	AlbumName       *string `json:"album_name"`
	ArtistName      *string `json:"artist_name"`
	AlbumCover      *string `json:"album_cover"`
	AlbumSmallCover *string `json:"album_small_cover"`
	Length          float64 `json:"length"`
	Track           *int64  `json:"track"`
	TrackLabel      *string `json:"track_label"`
	EmbedStreamURL  string  `json:"embed_stream_url"`

	*EmbeddedEpisodeAttributes
	*EmbeddedPlusAttributes
}

type EmbeddedEpisodeAttributes struct {
	EpisodeLink   *string `json:"episode_link"`
	EpisodeImage  *string `json:"episode_image"`
	PodcastTitle  string  `json:"podcast_title"`
	PodcastAuthor *string `json:"podcast_author"`
}

// EmbeddedPlusAttributes show only on Koel Plus.
type EmbeddedPlusAttributes struct {
	Loudness *float64 `json:"loudness"`
	TruePeak *float64 `json:"true_peak"`
}

func embeddedSong(ctx context.Context, song models.Song, links EmbedLinks, view View) (EmbeddedSongResource, error) {
	streamURL, err := links.streamURL(ctx, song)
	if err != nil {
		return EmbeddedSongResource{}, err
	}

	full := Song(song, view)
	resource := EmbeddedSongResource{
		Type:            full.Type,
		ID:              full.ID,
		Title:           full.Title,
		TitleSort:       full.TitleSort,
		AlbumName:       full.AlbumName,
		ArtistName:      full.ArtistName,
		AlbumCover:      full.AlbumCover,
		AlbumSmallCover: full.AlbumSmallCover,
		Length:          full.Length,
		Track:           full.Track,
		TrackLabel:      full.TrackLabel,
		EmbedStreamURL:  streamURL,
	}

	if episode := full.EpisodeAttributes; episode != nil {
		resource.EmbeddedEpisodeAttributes = &EmbeddedEpisodeAttributes{
			EpisodeLink:   episode.EpisodeLink,
			EpisodeImage:  episode.EpisodeImage,
			PodcastTitle:  episode.PodcastTitle,
			PodcastAuthor: episode.PodcastAuthor,
		}
	}

	if plus := full.PlusAttributes; plus != nil {
		resource.EmbeddedPlusAttributes = &EmbeddedPlusAttributes{Loudness: plus.Loudness, TruePeak: plus.TruePeak}
	}

	return resource, nil
}

type EmbeddedAlbumResource struct {
	Type       string  `json:"type"`
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	ArtistID   string  `json:"artist_id"`
	ArtistName string  `json:"artist_name"`
	Cover      *string `json:"cover"`
	SmallCover *string `json:"small_cover"`
	Year       *int64  `json:"year"`
}

func embeddedAlbum(album models.Album, view View) EmbeddedAlbumResource {
	cover := view.imageURL(album.Cover)

	return EmbeddedAlbumResource{
		Type:       "albums",
		ID:         album.ID,
		Name:       album.Name(),
		ArtistID:   album.ArtistID,
		ArtistName: album.Artist.Name(),
		Cover:      cover,
		SmallCover: cmp.Or(view.imageURL(album.SmallCover), cover),
		Year:       album.Year,
	}
}

type EmbeddedArtistResource struct {
	Type       string  `json:"type"`
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Image      *string `json:"image"`
	AlbumCover *string `json:"album_cover"`
}

func embeddedArtist(artist repositories.ArtistWithCover, view View) EmbeddedArtistResource {
	return EmbeddedArtistResource{
		Type:       "artists",
		ID:         artist.ID,
		Name:       artist.Name(),
		Image:      view.imageURL(artist.Image),
		AlbumCover: view.imageURL(artist.AlbumCover),
	}
}

type EmbeddedPlaylistResource struct {
	Type        string  `json:"type"`
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Cover       *string `json:"cover"`
}

func embeddedPlaylist(playlist models.Playlist, view View) EmbeddedPlaylistResource {
	return EmbeddedPlaylistResource{
		Type:        "playlists",
		ID:          playlist.ID,
		Name:        playlist.Name,
		Description: playlist.Description,
		Cover:       view.imageURL(playlist.Cover),
	}
}

type EmbeddedFavoritesResource struct {
	Type      string `json:"type"`
	OwnerName string `json:"owner_name"`
}

func embeddedFavorites(view View) EmbeddedFavoritesResource {
	return EmbeddedFavoritesResource{Type: "favorites", OwnerName: view.Viewer.Name}
}

type EmbedOptionsResource struct {
	Type    string            `json:"type"`
	Theme   string            `json:"theme"`
	Layout  enums.EmbedLayout `json:"layout"`
	Preview bool              `json:"preview"`
}

func EmbedOptions(options values.EmbedOptions) EmbedOptionsResource {
	return EmbedOptionsResource{
		Type:    "embed-options",
		Theme:   options.Theme,
		Layout:  options.Layout,
		Preview: options.Preview,
	}
}

type EncryptedEmbedOptionsResource struct {
	Encrypted string `json:"encrypted"`
}
