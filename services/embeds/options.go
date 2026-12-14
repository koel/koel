package embeds

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net/http"

	"github.com/elliotchance/phpserialize"
	"go.laravel.com/crypt"
	"go.laravel.com/web"

	"app/enums"
	"app/values"
)

func EncryptOptions(ctx context.Context, options values.EmbedOptions) (string, error) {
	return crypt.Encrypt(ctx, options.WithoutDefaults())
}

// ErrUnreadableOptions refuses a link whose options were tampered with, as the defaults would give up its preview mode.
var ErrUnreadableOptions = &web.Error{Status: http.StatusNotFound}

// DecryptOptions also reads the links that Koel made when it was written in PHP.
func DecryptOptions(ctx context.Context, encrypted string, isPlus bool) (values.EmbedOptions, error) {
	decrypted, err := crypt.DecryptString(ctx, encrypted)
	if errors.Is(err, crypt.ErrMissingKey) {
		return values.EmbedOptions{}, err
	}

	if err != nil {
		return values.EmbedOptions{}, ErrUnreadableOptions
	}

	options, ok := parseOptions([]byte(decrypted))
	if !ok {
		return values.EmbedOptions{}, ErrUnreadableOptions
	}

	return options.AllowedOn(isPlus).WithDefaults(), nil
}

// parseOptions takes no value it doesn't know.
func parseOptions(decrypted []byte) (values.EmbedOptions, bool) {
	stored, ok := readOptions(decrypted)
	if !ok {
		return values.EmbedOptions{}, false
	}

	var options values.EmbedOptions
	for name, value := range stored {
		var ok bool
		switch name {
		case "theme":
			options.Theme, ok = value.(string)
		case "layout":
			var layout string
			layout, ok = value.(string)
			options.Layout = enums.EmbedLayout(layout)
			ok = ok && (options.Layout == enums.FullEmbed || options.Layout == enums.CompactEmbed)
		case "preview":
			options.Preview, ok = value.(bool)
		}

		if !ok {
			return values.EmbedOptions{}, false
		}
	}

	return options, true
}

func readOptions(decrypted []byte) (map[any]any, bool) {
	var fromJSON map[string]any
	if json.Unmarshal(decrypted, &fromJSON) != nil {
		fromPHP, err := phpserialize.UnmarshalAssociativeArray(decrypted)

		return fromPHP, err == nil
	}

	stored := make(map[any]any, len(fromJSON))
	for name, value := range fromJSON {
		stored[name] = value
	}

	return stored, fromJSON != nil
}
