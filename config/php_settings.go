package config

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/config"
)

var phpLogChannels = []string{"stack", "single", "slack", "papertrail", "syslog", "errorlog", "null", "emergency"}

var phpMailers = map[string]string{"mailgun": "Mailgun", "postmark": "Postmark"}

var unusedSettings = []string{
	"APP_MAX_SCAN_TIME", "MEMORY_LIMIT", "IMAGE_DRIVER", "STREAMING_METHOD",
	"DB_CHARSET", "DB_COLLATION", "DB_QUEUE_RETRY_AFTER",
	"REDIS_QUEUE_RETRY_AFTER", "REDIS_PREFIX", "REDIS_CLUSTER", "REDIS_TIMEOUT",
	"SCOUT_QUEUE", "SCOUT_IDENTIFY", "TNTSEARCH_BOOLEAN", "TNTSEARCH_FUZZINESS",
	"MAIL_LOG_CHANNEL", "LOG_SLACK_WEBHOOK_URL", "AUDITING_ENABLED",
	"PUSHER_APP_ID", "PUSHER_APP_KEY", "PUSHER_APP_SECRET", "PUSHER_APP_CLUSTER",
	"PUSHER_HOST", "PUSHER_PORT", "PUSHER_SCHEME",
	"REVERB_APP_ID", "REVERB_APP_KEY", "REVERB_APP_SECRET", "REVERB_HOST", "REVERB_PORT", "REVERB_SCHEME",
	"REVERB_SERVER_HOST", "REVERB_SERVER_PORT",
}

// PHPOnlySettings tells what to change for the values of PHP Koel's .env that keep Koel from starting.
func PHPOnlySettings(env *config.Env) error {
	var errs []error

	if channel, _ := env.Lookup("LOG_CHANNEL"); slices.Contains(phpLogChannels, channel) {
		errs = append(errs, errors.New("remove LOG_CHANNEL to log to storage/logs"))
	}

	if service, ok := phpMailers[env.String("MAIL_MAILER")]; ok {
		errs = append(errs, fmt.Errorf("set MAIL_MAILER=smtp, with the SMTP login that %s gives you", service))
	}

	return errors.Join(errs...)
}

// OutdatedSettings are what to change in a .env that PHP Koel wrote, one line each.
func OutdatedSettings(env *config.Env) []string {
	var fixes []string
	add := func(isOutdated bool, fix string) {
		if isOutdated {
			fixes = append(fixes, fix)
		}
	}

	add(isSet(env, "CLEAN_URLS_ENABLED") && !env.Bool("CLEAN_URLS_ENABLED", true),
		"Remove CLEAN_URLS_ENABLED=false for /albums in place of /#/albums")
	add(isSet(env, "SCOUT_PREFIX"), "Rename SCOUT_PREFIX to SEARCH_PREFIX, then run koel:search:import")
	add(isSet(env, "LARAVEL_STORAGE_PATH"), "Move the LARAVEL_STORAGE_PATH folder to storage/, then remove the variable")
	add(isSet(env, "SES_KEY") || isSet(env, "SES_SECRET"),
		"Set AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY and AWS_DEFAULT_REGION in place of SES_KEY and SES_SECRET")

	var unused []string
	for _, name := range unusedSettings {
		if isSet(env, name) {
			unused = append(unused, name)
		}
	}
	add(len(unused) > 0, fmt.Sprintf("Remove these, they have no effect: %s", strings.Join(unused, ", ")))

	return fixes
}
