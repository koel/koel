package resources

import "embed"

// Views holds the HTML templates, mails among them.
//
//go:embed views
var Views embed.FS
