// Package requests holds the typed inputs of Koel's requests.
package requests

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// NewPassword is what Koel asks of a new password: in production, ten characters with letters, numbers and symbols
// that no data leak has exposed, and six characters elsewhere.
var NewPassword validation.Rule = newPassword{}

type newPassword struct{}

func (newPassword) Validate(ctx context.Context, field validation.Field) error {
	if config.From(ctx).App.Env != config.Production {
		return rule.Password.Min(6).Validate(ctx, field)
	}

	if err := rule.Password.Min(10).Letters().Numbers().Symbols().Validate(ctx, field); err != nil {
		return err
	}

	password, _ := field.Value.(string)
	if password != "" && isPwned(ctx, password) {
		return field.Fail("The given " + field.Label() + " has appeared in a data leak. Please choose a different " + field.Label() + ".")
	}

	return nil
}

// isPwned asks Have I Been Pwned with only the first five characters of the password's hash. A password passes when
// the service can't answer.
func isPwned(ctx context.Context, password string) bool {
	sum := sha1.Sum([]byte(password))
	hash := strings.ToUpper(hex.EncodeToString(sum[:]))
	prefix, suffix := hash[:5], hash[5:]

	response, err := httpclient.Header("Add-Padding", "true").Get(ctx, "https://api.pwnedpasswords.com/range/"+prefix)
	if err != nil {
		laravel.Report(ctx, err)

		return false
	}

	if !response.Successful() {
		return false
	}

	lines := bufio.NewScanner(strings.NewReader(response.Text()))
	for lines.Scan() {
		listedSuffix, count, found := strings.Cut(strings.TrimSpace(lines.Text()), ":")
		if !found || listedSuffix != suffix {
			continue
		}

		if occurrences, err := strconv.ParseUint(strings.TrimSpace(count), 10, 64); err == nil && occurrences > 0 {
			return true
		}
	}

	return false
}
