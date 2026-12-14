package errortracking

import (
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/config"
)

const (
	redacted = "[redacted]"

	shortestSecret = 4
)

var (
	secretVariable = regexp.MustCompile(`(KEY|KEYS|KEY_ID|SECRET|PASSWORD|PASSPHRASE|TOKEN|DSN)$`)

	address     = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://)([^\s"'<>\\]+)`)
	queryString = regexp.MustCompile(`\?[^\s"'<>?]*=[^\s"'<>]*`)
	jsonField   = regexp.MustCompile(`(?i)(\\?"[\w-]*(?:token|secret|password|passphrase|key|signature)[\w-]*\\?"\s*:\s*\\?")[^"\\]*`)
	longToken   = regexp.MustCompile(`\b[A-Za-z0-9]{32,}\b`)
	email       = regexp.MustCompile(`[^\s@/:;,<>"'()=]+@[^\s@/:;,<>"'()]+\.[a-zA-Z]{2,}`)
)

// withoutSecrets also takes out email addresses, and all of a web address but its host: podcast feeds, radio stations
// and signed links can hold a secret anywhere in it.
func withoutSecrets(text string) string {
	for _, secret := range configuredSecrets() {
		text = strings.ReplaceAll(text, secret, redacted)
	}

	text = address.ReplaceAllStringFunc(text, withoutPath)
	text = queryString.ReplaceAllString(text, "?"+redacted)
	text = jsonField.ReplaceAllString(text, "${1}"+redacted)
	text = longToken.ReplaceAllStringFunc(text, func(word string) string {
		if strings.ContainsAny(word, "0123456789") {
			return redacted
		}

		return word
	})

	return email.ReplaceAllString(text, redacted)
}

func withoutPath(link string) string {
	scheme, rest, _ := strings.Cut(link, "://")
	host := rest[strings.LastIndex(rest, "@")+1:]
	end := strings.IndexAny(host, "/?#")
	if end < 0 {
		return scheme + "://" + host
	}

	return scheme + "://" + host[:end] + "/" + redacted
}

// configuredSecrets are the values of the environment, which holds .env too, with the longest first, as one can be part
// of another.
func configuredSecrets() []string {
	variables := map[string]string{}
	for _, variable := range os.Environ() {
		name, value, _ := strings.Cut(variable, "=")
		variables[name] = value
	}
	env := config.NewEnv(variables)

	var secrets []string
	for name := range variables {
		value := env.String(name, "")

		if secretVariable.MatchString(name) {
			secrets = append(secrets, value)
		}

		if link, err := url.Parse(value); err == nil && link.User != nil {
			password, _ := link.User.Password()
			secrets = append(secrets, password)
		}
	}

	secrets = slices.DeleteFunc(secrets, func(secret string) bool { return len(secret) < shortestSecret })
	slices.SortFunc(secrets, func(a, b string) int { return len(b) - len(a) })

	return secrets
}
