package listeners

import (
	"context"

	"go.laravel.com/model"

	"app/models"
	"app/services/images"
)

func DeleteReplacedRadioStationLogo(ctx context.Context, event model.Updated[models.RadioStation]) error {
	if change, ok := event.Changed("logo"); ok {
		return images.DeleteReplaced(ctx, change.Old.(*string), false)
	}

	return nil
}

func DeleteLogoOfDeletedRadioStation(ctx context.Context, event model.Deleted[models.RadioStation]) error {
	return images.DeleteReplaced(ctx, event.Model.Logo, false)
}
