package safehttp

import (
	"testing"
)

func TestInternalAddressesAreRefused(t *testing.T) {
	for address, isSafe := range map[string]bool{
		"https://example.com/feed":       true,
		"http://example.com:8000/stream": true,
		"http://93.184.216.34/":          true,
		"http://127.0.0.1/":              false,
		"http://10.0.0.1/admin":          false,
		"http://169.254.169.254/latest":  false,
		"http://100.64.0.1/":             false,
		"http://[::1]/":                  false,
		"http://[::ffff:127.0.0.1]/":     false,
		"http://[fd00::1]/":              false,
		"file:///etc/passwd":             false,
		"ftp://example.com/feed":         false,
		"example.com":                    false,
	} {
		if IsSafeURL(address) != isSafe {
			t.Errorf("%s should be safe: %t", address, isSafe)
		}
	}
}
