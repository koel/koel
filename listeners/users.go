package listeners

import (
	"context"
	"strings"

	"go.laravel.com/model"

	"app/events"
	"app/jobs"
	"app/models"
	"app/services/images"
)

func QueueDeletionOfUser(event events.UserDeletionRequested) jobs.DeleteUser {
	return jobs.DeleteUser{User: event.User}
}

func DeleteReplacedAvatar(ctx context.Context, event model.Updated[models.User]) error {
	if change, ok := event.Changed("avatar"); ok {
		return deleteAvatar(ctx, change.Old.(*string))
	}

	return nil
}

func DeleteAvatarOfDeletedUser(ctx context.Context, event model.Deleted[models.User]) error {
	return deleteAvatar(ctx, event.Model.AvatarFile)
}

func deleteAvatar(ctx context.Context, avatar *string) error {
	if avatar != nil && (strings.HasPrefix(*avatar, "http://") || strings.HasPrefix(*avatar, "https://")) {
		return nil
	}

	return images.DeleteReplaced(ctx, avatar, false)
}

func DeleteImagesOfDeletedTheme(ctx context.Context, event model.Deleted[models.Theme]) error {
	var thumbnail string
	if event.Model.Thumbnail != nil {
		thumbnail = *event.Model.Thumbnail
	}

	return images.Delete(ctx, event.Model.Properties.V.BgImage, thumbnail)
}
