package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

// DefaultCover stands in for a missing image where a client can't be sent a link to one.
//
//go:embed images/default-cover.png
var DefaultCover []byte

// Views holds the HTML templates, mails among them.
var Views = viewFiles()

func viewFiles() fs.FS {
	views, err := fs.Sub(files, "views")
	if err != nil {
		panic(err)
	}

	return views
}
