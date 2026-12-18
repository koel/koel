package images

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/validation"
)

var ErrNotBase64 = errors.New("the image isn't base64 data")

// DecodeBase64 reads base64 data with or without its data URI prefix.
func DecodeBase64(source string) ([]byte, error) {
	if _, encoded, ok := strings.Cut(source, "base64,"); ok {
		source = encoded
	}

	image, err := base64.StdEncoding.DecodeString(source)
	if err != nil {
		return nil, err
	}

	if len(image) == 0 {
		return nil, ErrNotBase64
	}

	return image, nil
}

// StoreReplacement stores the image a request may send as base64 data, and gives the column's new value: empty when
// the request clears the image, and nothing when it leaves the image out or sends one that can't be stored.
func StoreReplacement(ctx context.Context, source validation.Sometimes[*string]) validation.Sometimes[string] {
	if !source.Present {
		return validation.Sometimes[string]{}
	}

	if source.Value == nil || *source.Value == "" {
		return validation.Sometimes[string]{Present: true}
	}

	fileName, err := StoreBase64(ctx, *source.Value, DefaultWritingConfig)
	if err != nil {
		laravel.Report(ctx, err)

		return validation.Sometimes[string]{}
	}

	return validation.Sometimes[string]{Value: fileName, Present: true}
}

func StoreBase64(ctx context.Context, source string, config WritingConfig) (string, error) {
	image, err := DecodeBase64(source)
	if err != nil {
		return "", err
	}

	if strings.HasPrefix(source, svgDataURLPrefix) {
		return storeSVG(ctx, image)
	}

	return StoreBytes(ctx, image, config, "")
}
