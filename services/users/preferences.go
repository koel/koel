package users

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
	"app/services"
	"app/values"
)

const preferenceUpdateAttempts = 3

func SavePreference(ctx context.Context, user models.User, key string, value any) error {
	custom := services.From(ctx).CustomPreferences

	return changePreferences(ctx, user, func(stored values.StoredPreferences, transcodeQuality int) (values.StoredPreferences, error) {
		return custom.Set(stored, key, value, transcodeQuality)
	})
}

// AddEqualizerPreset keeps the user's presets sorted by name.
func AddEqualizerPreset(ctx context.Context, user models.User, preset values.EqualizerPreset) (values.EqualizerPreset, error) {
	preset.ID = new(str.ULID())

	return preset, changeEqualizerPresets(ctx, user, func(presets []values.EqualizerPreset) []values.EqualizerPreset {
		presets = append(presets, preset)
		slices.SortStableFunc(presets, func(first, second values.EqualizerPreset) int {
			return cmp.Compare(strings.ToLower(*first.Name), strings.ToLower(*second.Name))
		})

		return presets
	})
}

func RemoveEqualizerPreset(ctx context.Context, user models.User, id string) error {
	return changeEqualizerPresets(ctx, user, func(presets []values.EqualizerPreset) []values.EqualizerPreset {
		return slices.DeleteFunc(presets, func(preset values.EqualizerPreset) bool { return *preset.ID == id })
	})
}

func changeEqualizerPresets(
	ctx context.Context,
	user models.User,
	change func(presets []values.EqualizerPreset) []values.EqualizerPreset,
) error {
	return changeParsedPreferences(ctx, user, func(preferences *values.UserPreferences) {
		preferences.EqualizerPresets = change(preferences.EqualizerPresets)
	})
}

func changeParsedPreferences(ctx context.Context, user models.User, change func(preferences *values.UserPreferences)) error {
	return changePreferences(ctx, user, func(stored values.StoredPreferences, transcodeQuality int) (values.StoredPreferences, error) {
		preferences := values.ParseUserPreferences(stored, transcodeQuality)
		change(&preferences)

		return preferences.StoredOver(stored)
	})
}

// changePreferences locks the user's row meanwhile, so two changes made at the same time both stick.
func changePreferences(
	ctx context.Context,
	user models.User,
	change func(stored values.StoredPreferences, defaultTranscodeQuality int) (values.StoredPreferences, error),
) error {
	transcodeQuality := services.From(ctx).Koel.DefaultTranscodeQuality()

	return db.TransactionWithAttempts(ctx, preferenceUpdateAttempts, func(ctx context.Context) error {
		locked, err := model.Query[models.User]().LockForUpdate().Find(ctx, user.ID)
		if err != nil {
			return err
		}

		var stored values.StoredPreferences
		if locked.StoredPreferences != nil {
			stored = locked.StoredPreferences.V
		}

		changed, err := change(stored, transcodeQuality)
		if err != nil {
			return err
		}

		return model.Update(ctx, &locked, db.Values{
			"preferences": &values.Lenient[values.StoredPreferences]{V: changed},
		})
	})
}
