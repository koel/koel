package config

import (
	"slices"
	"strings"
	"testing"

	"go.laravel.com/config"
)

func TestPHPOnlySettingsSayWhatToChange(t *testing.T) {
	for vars, want := range map[[2]string]string{
		{"LOG_CHANNEL", "stack"}:    "LOG_CHANNEL",
		{"MAIL_MAILER", "postmark"}: "Postmark",
	} {
		err := PHPOnlySettings(config.NewEnv(map[string]string{vars[0]: vars[1]}))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s=%s: got %v", vars[0], vars[1], err)
		}
	}
}

func TestKoelsOwnSettingsStart(t *testing.T) {
	if err := PHPOnlySettings(config.NewEnv(map[string]string{"LOG_CHANNEL": "daily", "MAIL_MAILER": "smtp"})); err != nil {
		t.Error(err)
	}
}

func TestOutdatedSettingsListAFixForEach(t *testing.T) {
	for name, value := range map[string]string{
		"CLEAN_URLS_ENABLED": "false", "SCOUT_PREFIX": "koel_", "LARAVEL_STORAGE_PATH": "/srv/storage", "SES_KEY": "key",
	} {
		fixes := OutdatedSettings(config.NewEnv(map[string]string{name: value}))
		if len(fixes) != 1 || !strings.Contains(fixes[0], name) {
			t.Errorf("%s: got %v", name, fixes)
		}
	}
}

func TestSettingsWithoutEffectShareOneFix(t *testing.T) {
	fixes := OutdatedSettings(config.NewEnv(map[string]string{"MEMORY_LIMIT": "512", "PUSHER_APP_ID": "1", "CLEAN_URLS_ENABLED": "true"}))

	if !slices.Equal(fixes, []string{"Remove these, they have no effect: MEMORY_LIMIT, PUSHER_APP_ID"}) {
		t.Errorf("got %v", fixes)
	}
}
