package requests

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/config"
	"app/services"
)

type PresignUpload struct {
	FileName string `json:"file_name"`
	FileSize int64  `json:"file_size"`
}

func (input *PresignUpload) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.FileName, rule.Required, rule.Max(255), supportedAudioFileName),
		rule.Field(&input.FileSize, rule.Required, rule.Min(1), withinPresignedUploadLimit),
	)
}

var supportedAudioFileName = rule.Func(func(_ context.Context, field validation.Field) error {
	extension := strings.ToLower(strings.TrimPrefix(filepath.Ext(field.String()), "."))
	if !slices.Contains(config.AcceptedAudioExtensions, extension) {
		return field.Fail("Unsupported audio file")
	}

	return nil
})

var withinPresignedUploadLimit = rule.Func(func(ctx context.Context, field validation.Field) error {
	limit := services.From(ctx).Koel.PresignedUploadMaxBytes()
	if size, ok := field.Value.(int64); ok && size > limit {
		return field.Fail(fmt.Sprintf("The file size field must not be greater than %d.", limit))
	}

	return nil
})

type CompletePresignedUpload struct {
	Key string `json:"key"`
}

func (input *CompletePresignedUpload) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Key, rule.Required))
}
