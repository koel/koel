package remotedisk

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"unicode/utf16"

	"github.com/dropbox/dropbox-sdk-go-unofficial/v6/dropbox"
	"github.com/dropbox/dropbox-sdk-go-unofficial/v6/dropbox/files"
	"github.com/dropbox/dropbox-sdk-go-unofficial/v6/dropbox/retry"
	"golang.org/x/oauth2"

	"app/config"
)

const (
	// dropboxPartSize is how much goes in one request. Dropbox takes 150 MB at most, in multiples of 4 MiB.
	dropboxPartSize = 64 << 20

	dropboxRetries = 5
)

type Dropbox struct {
	files files.ContextClient
}

func NewDropbox(settings config.Dropbox, transport http.RoundTripper) Dropbox {
	// The token source refreshes an expired token once, however many requests wait for it.
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Transport: transport, Timeout: requestTimeout})
	tokens := DropboxLogin(settings).TokenSource(ctx, &oauth2.Token{RefreshToken: settings.RefreshToken})

	return Dropbox{files: files.NewContext(dropbox.Config{
		Client:      &http.Client{Transport: &oauth2.Transport{Source: tokens, Base: asciiArguments{transport}}},
		RetryPolicy: &retry.Policy{MaxRetries: dropboxRetries},
	})}
}

// DropboxLogin is how Koel's Dropbox app gets its tokens.
func DropboxLogin(settings config.Dropbox) *oauth2.Config {
	endpoint := dropbox.OAuthEndpoint("")
	endpoint.AuthStyle = oauth2.AuthStyleInHeader

	return &oauth2.Config{ClientID: settings.AppKey, ClientSecret: settings.AppSecret, Endpoint: endpoint}
}

func (disk Dropbox) Upload(ctx context.Context, localPath, path string) error {
	file, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return err
	}

	return whileMoving(ctx, stallLimit, func(ctx context.Context, moved func()) error {
		part := func(offset int64) io.ReadSeeker {
			length := min(dropboxPartSize, info.Size()-offset)

			return movingSection{SectionReader: io.NewSectionReader(file, offset, length), moved: moved}
		}

		if info.Size() <= dropboxPartSize {
			_, err := disk.files.UploadContext(ctx, files.NewUploadArg(dropboxPath(path)), part(0))

			return err
		}

		return disk.uploadInParts(ctx, path, info.Size(), part)
	})
}

func (disk Dropbox) uploadInParts(ctx context.Context, path string, size int64, part func(offset int64) io.ReadSeeker) error {
	session, err := disk.files.UploadSessionStartContext(ctx, files.NewUploadSessionStartArg(), part(0))
	if err != nil {
		return err
	}

	offset := int64(dropboxPartSize)
	cursor := func() *files.UploadSessionCursor {
		return files.NewUploadSessionCursor(session.SessionId, uint64(offset))
	}

	for ; size-offset > dropboxPartSize; offset += dropboxPartSize {
		if err := disk.files.UploadSessionAppendV2Context(ctx, files.NewUploadSessionAppendArg(cursor()), part(offset)); err != nil {
			return err
		}
	}

	commit := files.NewCommitInfo(dropboxPath(path))
	_, err = disk.files.UploadSessionFinishContext(ctx, files.NewUploadSessionFinishArg(cursor(), commit), part(offset))

	return err
}

func (disk Dropbox) Download(ctx context.Context, path string, destination io.Writer) error {
	return whileMoving(ctx, stallLimit, func(ctx context.Context, moved func()) error {
		_, contents, err := disk.files.DownloadContext(ctx, files.NewDownloadArg(dropboxPath(path)))
		if err != nil {
			return dropboxError(err)
		}
		defer contents.Close()

		_, err = io.Copy(movingWriter{Writer: destination, moved: moved}, contents)

		return err
	})
}

func (disk Dropbox) Size(ctx context.Context, path string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	metadata, err := disk.files.GetMetadataContext(ctx, files.NewGetMetadataArg(dropboxPath(path)))
	if err != nil {
		return 0, dropboxError(err)
	}

	file, isFile := metadata.(*files.FileMetadata)
	if !isFile {
		return 0, fs.ErrNotExist
	}

	return int64(file.Size), nil
}

func (disk Dropbox) Copy(ctx context.Context, path, destination string) error {
	ctx, cancel := context.WithTimeout(ctx, copyTimeout)
	defer cancel()

	_, err := disk.files.CopyV2Context(ctx, files.NewRelocationArg(dropboxPath(path), dropboxPath(destination)))

	return dropboxError(err)
}

func (disk Dropbox) Delete(ctx context.Context, path string) error {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	_, err := disk.files.DeleteV2Context(ctx, files.NewDeleteArg(dropboxPath(path)))
	if err = dropboxError(err); err == fs.ErrNotExist {
		return nil
	}

	return err
}

// TemporaryLink works for four hours.
func (disk Dropbox) TemporaryLink(ctx context.Context, path string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	link, err := disk.files.GetTemporaryLinkContext(ctx, files.NewGetTemporaryLinkArg(dropboxPath(path)))
	if err != nil {
		return "", dropboxError(err)
	}

	return link.Link, nil
}

func dropboxPath(path string) string {
	return "/" + strings.TrimLeft(path, "/")
}

// dropboxError reads the summary all errors have, such as "path/not_found/..", as each operation has an error type of
// its own.
func dropboxError(err error) error {
	if err != nil && strings.Contains(err.Error(), "/not_found/") {
		return fs.ErrNotExist
	}

	return err
}

type movingSection struct {
	*io.SectionReader
	moved func()
}

func (section movingSection) Read(data []byte) (int, error) {
	section.moved()

	return section.SectionReader.Read(data)
}

// asciiArguments escapes what isn't ASCII in the arguments of a request, which the SDK sends as it is and Dropbox
// refuses.
type asciiArguments struct {
	transport http.RoundTripper
}

func (arguments asciiArguments) RoundTrip(request *http.Request) (*http.Response, error) {
	const header = "Dropbox-API-Arg"

	if argument := request.Header.Get(header); argument != "" {
		request = request.Clone(request.Context())
		request.Header.Set(header, escapeJSON(argument))
	}

	return arguments.transport.RoundTrip(request)
}

func escapeJSON(json string) string {
	var escaped strings.Builder
	for _, character := range json {
		if character < 0x7f {
			escaped.WriteRune(character)

			continue
		}

		for _, unit := range utf16.Encode([]rune{character}) {
			fmt.Fprintf(&escaped, `\u%04x`, unit)
		}
	}

	return escaped.String()
}
