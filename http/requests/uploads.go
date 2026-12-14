package requests

import (
	"context"
	"io"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/services/library"
)

type UploadSong struct {
	File *web.Upload `json:"file"`
}

func (input *UploadSong) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.File, rule.Required, supportedAudioFile))
}

// supportedAudioFile looks at the contents, not at the name or the type the browser gave.
var supportedAudioFile = rule.Func(func(_ context.Context, field validation.Field) error {
	content, err := field.Value.(validation.File).Open()
	if err != nil {
		return err
	}
	defer content.Close()

	isAudio, err := library.IsAudio(content.(io.ReadSeeker))
	if err != nil {
		return err
	}

	if !isAudio {
		return field.Fail("Unsupported audio file")
	}

	return nil
})
