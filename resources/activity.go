package resources

import "app/models"

type FavoriteResource struct {
	Type             string  `json:"type"`
	FavoriteableType string  `json:"favoriteable_type"`
	FavoriteableID   string  `json:"favoriteable_id"`
	UserID           int64   `json:"user_id"`
	CreatedAt        *string `json:"created_at"`
}

func Favorite(favorite models.Favorite) FavoriteResource {
	return FavoriteResource{
		Type:             "favorites",
		FavoriteableType: favorite.FavoriteableType,
		FavoriteableID:   favorite.FavoriteableID,
		UserID:           favorite.UserID,
		CreatedAt:        formatDate(&favorite.CreatedAt),
	}
}

// InteractionResource repeats its details under the camel-case keys older clients read.
type InteractionResource struct {
	Type           string `json:"type"`
	ID             int64  `json:"id"`
	SongIDCamel    string `json:"songId"`
	SongID         string `json:"song_id"`
	PlayCountCamel int64  `json:"playCount"`
	PlayCount      int64  `json:"play_count"`
}

func Interaction(interaction models.Interaction) InteractionResource {
	return InteractionResource{
		Type:           "interactions",
		ID:             interaction.ID,
		SongIDCamel:    interaction.SongID,
		SongID:         interaction.SongID,
		PlayCountCamel: interaction.PlayCount,
		PlayCount:      interaction.PlayCount,
	}
}
