package settings

import (
	"cmp"
	"context"
	"strings"

	"go.laravel.com/config"

	"app/services"
	"app/services/images"
)

const brandingKey = "branding"

// Branding is the name and the images an organization shows, with the images as URLs.
type Branding struct {
	Name  string  `json:"name"`
	Logo  *string `json:"logo"`
	Cover *string `json:"cover"`
}

// BrandingOf is the app's name without any image outside Koel Plus.
func BrandingOf(ctx context.Context, organizationID string) (Branding, error) {
	appName := config.From(ctx).App.Name

	plus, err := services.IsPlus(ctx)
	if !plus || err != nil {
		return Branding{Name: appName}, err
	}

	var stored Branding
	if err := read(ctx, brandingKey, organizationID, &stored); err != nil {
		return Branding{}, err
	}

	return Branding{
		Name:  cmp.Or(stored.Name, appName),
		Logo:  brandImageURL(ctx, stored.Logo),
		Cover: brandImageURL(ctx, stored.Cover),
	}, nil
}

func brandImageURL(ctx context.Context, image *string) *string {
	if image == nil || *image == "" {
		return nil
	}

	for _, prefix := range []string{"http://", "https://", "//"} {
		if strings.HasPrefix(*image, prefix) {
			return image
		}
	}

	return new(services.From(ctx).Koel.ImageURL(config.From(ctx).App.URL, *image))
}

// UpdateBranding stores new images, keeps the ones shown now, and removes the ones left out.
func UpdateBranding(ctx context.Context, organizationID string, branding Branding) error {
	current, err := BrandingOf(ctx, organizationID)
	if err != nil {
		return err
	}

	if branding.Logo, err = keepOrStoreImage(ctx, branding.Logo, current.Logo); err != nil {
		return err
	}

	if branding.Cover, err = keepOrStoreImage(ctx, branding.Cover, current.Cover); err != nil {
		return err
	}

	return write(ctx, brandingKey, organizationID, branding)
}

func keepOrStoreImage(ctx context.Context, submitted, current *string) (*string, error) {
	if submitted == nil || *submitted == "" {
		return nil, nil
	}

	if current != nil && *current == *submitted {
		return current, nil
	}

	fileName, err := images.StoreBase64(ctx, *submitted, images.DefaultWritingConfig)
	if err != nil {
		return nil, err
	}

	return brandImageURL(ctx, &fileName), nil
}
