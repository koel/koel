package requests

import (
	"context"
	"regexp"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

var (
	webScheme = regexp.MustCompile(`(?i)^https?://`)
	anyScheme = regexp.MustCompile(`(?i)^[a-z][a-z0-9+.-]*:`)
	hostPort  = regexp.MustCompile(`^[^/?#:]+:[0-9]+([/?#]|$)`)
)

// webLink refuses a scheme that a browser could run or open outside the web, such as "javascript:".
var webLink = rule.Func(func(_ context.Context, field validation.Field) error {
	address := field.String()
	if anyScheme.MatchString(address) && !webScheme.MatchString(address) && !hostPort.MatchString(address) {
		return field.Fail("The :attribute field must be a valid URL.")
	}

	return nil
})

// withWebScheme makes "example.com" and "//example.com" links. Whatever else the address holds, a browser then takes it for a website.
func withWebScheme(address *string) *string {
	if address == nil || webScheme.MatchString(*address) {
		return address
	}

	return new("http://" + strings.TrimLeft(*address, "/"))
}
