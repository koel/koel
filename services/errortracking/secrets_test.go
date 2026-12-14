package errortracking

import (
	"strings"
	"testing"
)

func TestSecretsAreRemovedFromErrorMessages(t *testing.T) {
	t.Setenv("MEILISEARCH_KEY", "hunter22")
	t.Setenv("DATABASE_URL", "mysql://koel:s%2Fesame@localhost/koel")

	for message, want := range map[string]string{
		"the key hunter22 was refused":                          "the key [redacted] was refused",
		"access denied (using s/esame)":                         "access denied (using [redacted])",
		"Get \"https://feeds.example.com/private/abc\": EOF":    "Get \"https://feeds.example.com/[redacted]\": EOF",
		"dial redis://user:pa/ss@localhost: refused":            "dial redis://localhost: refused",
		"bad path /rest/ping.view?u=jane&p=enc:abc":             "bad path /rest/ping.view?[redacted]",
		`body starts: {"license_key":{"key":"AB-12`:             `body starts: {"license_key":{"key":"[redacted]`,
		`body "{\"access_token\":\"abc\",\"expires\":1}"`:       `body "{\"access_token\":\"[redacted]\",\"expires\":1}"`,
		"no row for " + strings.Repeat("a1", 20):                "no row for [redacted]",
		"duplicate entry 'jane@example.com'":                    "duplicate entry '[redacted]'",
		"song 0b9e8c1a-7f4e-4c57-9d6b-2f1f6a3c9e10 has no file": "song 0b9e8c1a-7f4e-4c57-9d6b-2f1f6a3c9e10 has no file",
		"migration 2026_12_06_000001_rebuild_cache_table":       "migration 2026_12_06_000001_rebuild_cache_table",
	} {
		if got := withoutSecrets(message); got != want {
			t.Errorf("withoutSecrets(%q) = %q, want %q", message, got, want)
		}
	}
}
