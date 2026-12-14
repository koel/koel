package repositories

import (
	"context"

	"go.laravel.com/model"

	"app/enums"
	"app/models"
)

func GetEmbedWithOwner(ctx context.Context, id string) (models.Embed, error) {
	return model.Query[models.Embed]().With("user").Find(ctx, id)
}

// FindEmbedOfUser takes no ID for the user's favorites.
func FindEmbedOfUser(ctx context.Context, user models.User, embeddableType enums.EmbeddableType, embeddableID *string) (*models.Embed, error) {
	embeds := model.Query[models.Embed]().WhereEq("user_id", user.ID).WhereEq("embeddable_type", embeddableType)
	if embeddableID == nil {
		embeds = embeds.WhereNull("embeddable_id")
	} else {
		embeds = embeds.WhereEq("embeddable_id", *embeddableID)
	}

	return optional(embeds.OrderBy("id").First(ctx))
}
