package remotedisk

import (
	"context"
	"io"
	"mime"
	"os"
	"time"

	"go.laravel.com/storage"
)

const linkLifetime = time.Hour

// S3 is a bucket on one of the framework's disks.
type S3 struct {
	disk *storage.Disk
}

// audioTypes are what the bucket tells players a file is. Without them it depends on the MIME table of the server Koel
// runs on, if there's one.
var audioTypes = map[string]string{
	".aac":  "audio/aac",
	".flac": "audio/flac",
	".m4a":  "audio/mp4",
	".mp3":  "audio/mpeg",
	".mp4":  "audio/mp4",
	".ogg":  "audio/ogg",
	".opus": "audio/ogg",
	".wav":  "audio/wav",
	".webm": "audio/webm",
}

func init() {
	for extension, audioType := range audioTypes {
		if err := mime.AddExtensionType(extension, audioType); err != nil {
			panic(err)
		}
	}
}

func ConfiguredS3() S3 {
	return S3{disk: storage.Use("s3")}
}

func NewS3(disk *storage.Disk) S3 {
	return S3{disk: disk}
}

func (s3 S3) Upload(ctx context.Context, localPath, path string) error {
	file, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer file.Close()

	return whileMoving(ctx, stallLimit, func(ctx context.Context, moved func()) error {
		return s3.disk.WriteStream(ctx, path, movingReader{Reader: file, moved: moved})
	})
}

func (s3 S3) Download(ctx context.Context, path string, destination io.Writer) error {
	return whileMoving(ctx, stallLimit, func(ctx context.Context, moved func()) error {
		file, err := s3.disk.ReadStream(ctx, path)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(movingWriter{Writer: destination, moved: moved}, file)

		return err
	})
}

func (s3 S3) Size(ctx context.Context, path string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	return s3.disk.Size(ctx, path)
}

func (s3 S3) Copy(ctx context.Context, path, destination string) error {
	ctx, cancel := context.WithTimeout(ctx, copyTimeout)
	defer cancel()

	return s3.disk.Copy(ctx, path, destination)
}

func (s3 S3) Delete(ctx context.Context, path string) error {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	return s3.disk.Delete(ctx, path)
}

func (s3 S3) TemporaryLink(ctx context.Context, path string) (string, error) {
	return s3.disk.TemporaryURL(ctx, path, linkLifetime)
}
