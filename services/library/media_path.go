package library

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/model"

	"app/models"
	"app/repositories"
	"app/values"
)

const mediaPathKey = "media_path"

// MediaPath is the configured media path, or empty when there is none.
func MediaPath(ctx context.Context) (string, error) {
	setting, err := repositories.FindInstallSetting(ctx, mediaPathKey)
	if setting == nil || err != nil {
		return "", err
	}

	var path string
	if json.Unmarshal(setting.Value.V, &path) != nil {
		return "", nil
	}

	return path, nil
}

// UpdateMediaPath saves the path as the system spells it, without repeated or trailing separators.
func UpdateMediaPath(ctx context.Context, path string) (string, error) {
	path = canonicalizeMediaPath(path)

	value, err := json.Marshal(path)
	if err != nil {
		return "", err
	}

	setting, err := repositories.FindInstallSetting(ctx, mediaPathKey)
	if err != nil {
		return "", err
	}

	if setting != nil {
		return path, model.Update(ctx, setting, map[string]any{"value": values.Lenient[jsontext.Value]{V: value}})
	}

	return path, model.Create(ctx, &models.Setting{Key: mediaPathKey, Value: values.Lenient[jsontext.Value]{V: value}})
}

func canonicalizeMediaPath(path string) string {
	separator := string(filepath.Separator)
	unified := strings.NewReplacer("/", separator, "\\", separator).Replace(path)

	for strings.Contains(unified, separator+separator) {
		unified = strings.ReplaceAll(unified, separator+separator, separator)
	}

	if unified == separator {
		return unified
	}

	trimmed := strings.TrimRight(unified, separator)
	if real, err := filepath.EvalSymlinks(trimmed); err == nil {
		if absolute, err := filepath.Abs(real); err == nil {
			return absolute
		}
	}

	return trimmed
}

// IsReadableDirectory reports whether the path is a directory Koel can list.
func IsReadableDirectory(path string) bool {
	_, err := os.ReadDir(path)

	return err == nil
}
