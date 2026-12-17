// Package embeds lets users put a player for something of theirs on another site.
package embeds

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services/audiourls"
	"app/support"
)

const creationLockTime = 10 * time.Second

// Embeddable is what an embed plays, as the embed's owner sees it. Only the field of its type is set, and none for the
// owner's favorites.
type Embeddable struct {
	Type     enums.EmbeddableType
	Song     models.Song
	Playlist models.Playlist
	Album    models.Album
	Artist   repositories.ArtistWithCover
}

// Find fails with a 404 for what doesn't exist or the owner can't see.
func Find(ctx context.Context, owner repositories.Viewer, embeddableType enums.EmbeddableType, id string) (Embeddable, error) {
	embeddable := Embeddable{Type: embeddableType}

	var err error
	switch embeddableType {
	case enums.EmbedPlayable:
		embeddable.Song, err = repositories.GetSongForViewer(ctx, owner, id)
	case enums.EmbedPlaylist:
		embeddable.Playlist, err = repositories.GetPlaylistForUser(ctx, owner.User, id)
	case enums.EmbedAlbum:
		embeddable.Album, err = repositories.GetAlbumForViewer(ctx, owner, id)
	case enums.EmbedArtist:
		embeddable.Artist, err = repositories.GetArtistForViewer(ctx, owner, id)
	case enums.EmbedFavorites:
	default:
		err = fmt.Errorf("%q isn't something to embed", embeddableType)
	}

	return embeddable, err
}

// FindOf is what the embed plays. It fails with a 404 once its owner may no longer embed it, which mayEmbed decides.
func FindOf(
	ctx context.Context, embed models.Embed, owner repositories.Viewer, mayEmbed func(Embeddable) auth.Ability[models.User],
) (Embeddable, error) {
	var id string
	if embed.EmbeddableID != nil {
		id = *embed.EmbeddableID
	}

	embeddable, err := Find(ctx, owner, embed.EmbeddableType, id)
	if err != nil {
		return Embeddable{}, err
	}

	allowed, err := auth.Allows(ctx, &owner.User, mayEmbed(embeddable))
	if err == nil && !allowed {
		err = auth.DenyAsNotFound()
	}

	return embeddable, err
}

// ID is nil for favorites, which have none.
func (embeddable Embeddable) ID() *string {
	switch embeddable.Type {
	case enums.EmbedPlayable:
		return &embeddable.Song.ID
	case enums.EmbedPlaylist:
		return &embeddable.Playlist.ID
	case enums.EmbedAlbum:
		return &embeddable.Album.ID
	case enums.EmbedArtist:
		return &embeddable.Artist.ID
	default:
		return nil
	}
}

// PlayablesOf is the songs and episodes the embeddable plays, without the ones its owner can't access.
func PlayablesOf(ctx context.Context, embeddable Embeddable, owner repositories.Viewer) ([]models.Song, error) {
	switch embeddable.Type {
	case enums.EmbedPlayable:
		return []models.Song{embeddable.Song}, nil
	case enums.EmbedPlaylist:
		return playablesOfPlaylist(ctx, owner, embeddable.Playlist)
	case enums.EmbedAlbum:
		return repositories.GetSongsOnAlbum(ctx, owner, embeddable.Album)
	case enums.EmbedArtist:
		return repositories.GetSongsOfArtist(ctx, owner, embeddable.Artist.Artist)
	default:
		return repositories.GetFavoriteSongs(ctx, owner)
	}
}

func playablesOfPlaylist(ctx context.Context, owner repositories.Viewer, playlist models.Playlist) ([]models.Song, error) {
	if playlist.IsSmart() {
		return repositories.GetSongsOfSmartPlaylist(ctx, owner, playlist)
	}

	entries, err := repositories.GetSongsOfStandardPlaylist(ctx, owner, playlist)
	songs := make([]models.Song, len(entries))
	for i, entry := range entries {
		songs[i] = entry.Song
	}

	return songs, err
}

// StreamURLsOf signs the link each song of the embed plays through, by the song's ID.
func StreamURLsOf(
	ctx context.Context, embed models.Embed, embeddable Embeddable, playables []models.Song, encryptedOptions string,
) (map[string]string, error) {
	songs := playables
	if embeddable.Type == enums.EmbedPlayable {
		songs = append(slices.Clip(playables), embeddable.Song)
	}

	streamURLs := make(map[string]string, len(songs))
	for _, song := range songs {
		streamURL, err := audiourls.EmbedSongURL(ctx, song, embed.ID, encryptedOptions)
		if err != nil {
			return nil, err
		}

		streamURLs[song.ID] = streamURL
	}

	return streamURLs, nil
}

// FindOrCreate is the user's embed of the embeddable, which every later request gets too. It also reports
// whether the embed is new.
func FindOrCreate(ctx context.Context, user models.User, embeddable Embeddable) (models.Embed, bool, error) {
	var embed models.Embed
	var isNew bool
	lock := cache.Lock(support.CacheKey("create embed", strconv.FormatInt(user.ID, 10)), creationLockTime)

	err := lock.BlockRun(ctx, creationLockTime, func(ctx context.Context) error {
		existing, err := repositories.FindEmbedOfUser(ctx, user, embeddable.Type, embeddable.ID())
		if err != nil {
			return err
		}

		if existing != nil {
			embed = *existing

			return nil
		}

		embed = models.Embed{UserID: user.ID, EmbeddableType: embeddable.Type, EmbeddableID: embeddable.ID()}
		isNew = true

		return model.Create(ctx, &embed)
	})

	return embed, isNew, err
}
