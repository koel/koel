package resources

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"time"

	"go.laravel.com/date"

	"app/models"
	"app/repositories"
	"app/services/library"
	"app/support"
)

// SongResource is a song or a podcast episode.
type SongResource struct {
	Type            string  `json:"type"`
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	TitleSort       string  `json:"title_sort"`
	Lyrics          string  `json:"lyrics"`
	AlbumID         *string `json:"album_id"`
	AlbumName       *string `json:"album_name"`
	ArtistID        *string `json:"artist_id"`
	ArtistName      *string `json:"artist_name"`
	AlbumArtistID   *string `json:"album_artist_id"`
	AlbumArtistName *string `json:"album_artist_name"`
	AlbumCover      *string `json:"album_cover"`
	AlbumSmallCover *string `json:"album_small_cover"`
	Length          float64 `json:"length"`
	Liked           bool    `json:"liked"`
	Favorite        bool    `json:"favorite"`
	Rating          int64   `json:"rating"`
	PlayCount       int64   `json:"play_count"`
	Track           *int64  `json:"track"`
	TrackLabel      *string `json:"track_label"`
	Disc            int64   `json:"disc"`
	Genre           string  `json:"genre"`
	Year            *int64  `json:"year"`
	IsPublic        bool    `json:"is_public"`
	CreatedAt       *string `json:"created_at"`

	*SongAttributes
	*EpisodeAttributes
	*MusicBrainzAttributes
	*PlusAttributes
}

type SongAttributes struct {
	OwnerID    *string `json:"owner_id"`
	FileSize   *int64  `json:"file_size"`
	IsExternal bool    `json:"is_external"`
}

type EpisodeAttributes struct {
	EpisodeDescription *string `json:"episode_description"`
	EpisodeLink        *string `json:"episode_link"`
	EpisodeImage       *string `json:"episode_image"`
	PodcastID          string  `json:"podcast_id"`
	PodcastTitle       string  `json:"podcast_title"`
	PodcastAuthor      *string `json:"podcast_author"`
}

// PlusAttributes show only on Koel Plus.
type PlusAttributes struct {
	Loudness *float64 `json:"loudness"`
	TruePeak *float64 `json:"true_peak"`
	Hidden   bool     `json:"hidden"`
}

// Song needs a song a repository loaded for the viewer.
func Song(song models.Song, view View) SongResource {
	resource := SongResource{
		Type:       "songs",
		ID:         song.ID,
		Title:      song.Title(),
		TitleSort:  song.TitleSort,
		Lyrics:     song.Lyrics(),
		AlbumID:    song.AlbumID,
		AlbumName:  song.AlbumName,
		ArtistID:   song.ArtistID,
		Length:     song.Length,
		Liked:      song.IsFavorite(),
		Favorite:   song.IsFavorite(),
		Rating:     song.Rating(),
		PlayCount:  song.PlayCount(),
		Track:      song.Track,
		TrackLabel: song.TrackLabel,
		Disc:       song.Disc,
		Genre:      song.Genre(),
		Year:       song.Year,
		IsPublic:   song.IsPublic,
		CreatedAt:  formatDate(song.CreatedAt),

		MusicBrainzAttributes: view.musicBrainzAttributes(song.MBID),
	}

	if song.IsEpisode() {
		resource.Type = "episodes"
	}

	if song.Artist != nil {
		resource.ArtistName = new(song.Artist.Name())
	}

	if album := song.Album; album != nil {
		resource.AlbumCover = view.imageURL(album.Cover)
		resource.AlbumSmallCover = cmp.Or(view.imageURL(album.SmallCover), resource.AlbumCover)

		if album.Artist != nil {
			resource.AlbumArtistID = &album.Artist.ID
			resource.AlbumArtistName = new(album.Artist.Name())
		}
	}

	if song.Podcast != nil {
		resource.EpisodeAttributes = episodeAttributes(song)
	} else {
		resource.SongAttributes = songAttributes(song, view)
	}

	if view.Viewer.IsPlus {
		resource.PlusAttributes = plusAttributes(song)
	}

	return resource
}

func songAttributes(song models.Song, view View) *SongAttributes {
	attributes := SongAttributes{
		FileSize:   song.FileSize,
		IsExternal: view.Viewer.IsPlus && !song.BelongsToUser(view.Viewer.User),
	}
	if song.Owner != nil {
		attributes.OwnerID = song.Owner.PublicID
	}

	return &attributes
}

func episodeAttributes(song models.Song) *EpisodeAttributes {
	metadata := song.Metadata()

	return &EpisodeAttributes{
		EpisodeDescription: metadata.Description,
		EpisodeLink:        support.NilIfZero(support.WebLinkOrEmpty(support.ValueOf(metadata.Link))),
		EpisodeImage:       cmp.Or(metadata.Image, &song.Podcast.Image),
		PodcastID:          song.Podcast.ID,
		PodcastTitle:       song.Podcast.Title,
		PodcastAuthor:      song.Podcast.Metadata().Author,
	}
}

func plusAttributes(song models.Song) *PlusAttributes {
	attributes := PlusAttributes{Hidden: song.IsHidden()}
	if song.Analysis != nil {
		attributes.Loudness = &song.Analysis.Loudness
		attributes.TruePeak = &song.Analysis.TruePeak
	}

	return &attributes
}

func Songs(songs []models.Song, view View) []SongResource {
	return mapTo(songs, func(song models.Song) SongResource { return Song(song, view) })
}

// PlaylistSongResource is a song in a playlist. Who added it and when shows only on Koel Plus.
type PlaylistSongResource struct {
	SongResource
	Collaboration *CollaborationResource `json:"collaboration,omitzero"`
}

type CollaborationResource struct {
	User             PlaylistCollaboratorResource `json:"user"`
	AddedAt          *string                      `json:"added_at"`
	FormattedAddedAt *string                      `json:"fmt_added_at"`
}

func PlaylistSongs(ctx context.Context, songs []repositories.PlaylistSong, view View) []PlaylistSongResource {
	return mapTo(songs, func(song repositories.PlaylistSong) PlaylistSongResource {
		resource := PlaylistSongResource{SongResource: Song(song.Song, view)}
		if view.Viewer.IsPlus {
			resource.Collaboration = collaboration(ctx, song.Entry, view)
		}

		return resource
	})
}

func collaboration(ctx context.Context, entry models.PlaylistEntry, view View) *CollaborationResource {
	resource := CollaborationResource{User: collaborator("playlist-collaborators", *entry.User, view)}
	if addedAt := entry.CreatedAt; addedAt != nil {
		resource.AddedAt = new(addedAt.UTC().Format(time.DateTime))
		resource.FormattedAddedAt = new(date.ForHumans(ctx, *addedAt))
	}

	return &resource
}

type WaveformResource struct {
	Waveform jsontext.Value `json:"waveform"`
}

// SongEditResource is what an edit changed about the library, for the app to update its lists with.
type SongEditResource struct {
	Songs   []SongResource     `json:"songs"`
	Albums  []AlbumResource    `json:"albums"`
	Artists []ArtistResource   `json:"artists"`
	Removed RemovedIDsResource `json:"removed"`
}

type RemovedIDsResource struct {
	ArtistIDs []string `json:"artist_ids"`
	AlbumIDs  []string `json:"album_ids"`
	GenreIDs  []string `json:"genre_ids"`
}

// SongEdit needs the albums and the artists the edited songs belong to now.
func SongEdit(
	result library.SongEditResult,
	albums []models.Album,
	artists []repositories.ArtistWithCover,
	view View,
) (SongEditResource, error) {
	albumResources, err := Albums(albums, view)
	if err != nil {
		return SongEditResource{}, err
	}

	artistResources, err := Artists(artists, view)
	if err != nil {
		return SongEditResource{}, err
	}

	return SongEditResource{
		Songs:   Songs(result.Songs, view),
		Albums:  albumResources,
		Artists: artistResources,
		Removed: RemovedIDsResource{
			ArtistIDs: mapTo(result.RemovedArtists, func(artist models.Artist) string { return artist.ID }),
			AlbumIDs:  mapTo(result.RemovedAlbums, func(album models.Album) string { return album.ID }),
			GenreIDs:  mapTo(result.RemovedGenres, func(genre models.Genre) string { return genre.PublicID }),
		},
	}, nil
}
