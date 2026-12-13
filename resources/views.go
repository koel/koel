package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

// Views holds the HTML templates, mails among them.
var Views = viewFiles()

func viewFiles() fs.FS {
	views, err := fs.Sub(files, "views")
	if err != nil {
		panic(err)
	}

	return views
}
