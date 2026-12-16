package support

import "regexp"

var webScheme = regexp.MustCompile(`(?i)^https?://`)

// IsWebLink reports whether the address opens a website, and not a script or another app.
func IsWebLink(address string) bool {
	return webScheme.MatchString(address)
}

func WebLinkOrEmpty(address string) string {
	if !IsWebLink(address) {
		return ""
	}

	return address
}
