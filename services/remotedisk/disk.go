// Package remotedisk reaches the places off this server where Koel keeps song files.
package remotedisk

import (
	"context"
	"io"
	"net/http"

	"app/config"
)

// Disk holds files under paths relative to its root. A missing file fails with fs.ErrNotExist, except to Delete.
type Disk interface {
	Upload(ctx context.Context, localPath, path string) error
	Download(ctx context.Context, path string, destination io.Writer) error
	Size(ctx context.Context, path string) (int64, error)
	Copy(ctx context.Context, path, destination string) error
	Delete(ctx context.Context, path string) error
}

// LinkingDisk gives links that anyone can fetch a file from, for an hour or more.
type LinkingDisk interface {
	Disk
	TemporaryLink(ctx context.Context, path string) (string, error)
}

// Disks are the ones the environment sets up. Each connects on first use.
type Disks struct {
	S3      LinkingDisk
	Dropbox LinkingDisk
	SFTP    Disk
	WebDAV  Disk
}

func NewDisks(dropbox config.Dropbox, sftp config.SFTP, webdav config.WebDAV, transport http.RoundTripper) Disks {
	return Disks{
		S3:      ConfiguredS3(),
		Dropbox: NewDropbox(dropbox, transport),
		SFTP:    NewSFTP(sftp),
		WebDAV:  NewWebDAV(webdav, transport),
	}
}
