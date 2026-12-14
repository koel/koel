package remotedisk

import (
	"context"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"sync"

	"github.com/studio-b12/gowebdav"

	"app/config"
)

// WebDAV is a server such as Nextcloud.
type WebDAV struct {
	baseURL   string
	root      string
	login     gowebdav.Authorizer
	transport http.RoundTripper
}

func NewWebDAV(settings config.WebDAV, transport http.RoundTripper) *WebDAV {
	baseURL := strings.TrimSpace(settings.BaseURL)

	// The client escapes the whole URL, so one that is escaped already would be escaped twice.
	if unescaped, err := url.PathUnescape(baseURL); err == nil {
		baseURL = unescaped
	}

	return &WebDAV{
		baseURL:   baseURL,
		root:      strings.Trim(settings.PathPrefix, "/"),
		login:     gowebdav.NewAutoAuth(settings.Username, settings.Password),
		transport: transport,
	}
}

func (webdav *WebDAV) Upload(ctx context.Context, localPath, path string) error {
	file, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer file.Close()

	return whileMoving(ctx, stallLimit, func(ctx context.Context, moved func()) error {
		client := webdav.client(ctx, moved)

		// A server asks for the login at the first request, and the file would be sent twice if that were the upload.
		_, _ = client.Stat(webdav.root)

		return client.WriteStream(webdav.fullPath(path), file, 0)
	})
}

func (webdav *WebDAV) Download(ctx context.Context, path string, destination io.Writer) error {
	return whileMoving(ctx, stallLimit, func(ctx context.Context, moved func()) error {
		contents, err := webdav.client(ctx, moved).ReadStream(webdav.fullPath(path))
		if err != nil {
			return webDAVError(err)
		}
		defer contents.Close()

		_, err = io.Copy(movingWriter{Writer: destination, moved: moved}, contents)

		return err
	})
}

func (webdav *WebDAV) Size(ctx context.Context, path string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	info, err := webdav.client(ctx, func() {}).Stat(webdav.fullPath(path))
	if err != nil {
		return 0, webDAVError(err)
	}

	if file, ok := info.(*gowebdav.File); !ok || file == nil {
		return 0, fs.ErrNotExist
	}

	return info.Size(), nil
}

func (webdav *WebDAV) Copy(ctx context.Context, path, destination string) error {
	ctx, cancel := context.WithTimeout(ctx, copyTimeout)
	defer cancel()

	return webdav.client(ctx, func() {}).Copy(webdav.fullPath(path), webdav.fullPath(destination), true)
}

func (webdav *WebDAV) Delete(ctx context.Context, path string) error {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	return webdav.client(ctx, func() {}).Remove(webdav.fullPath(path))
}

func (webdav *WebDAV) fullPath(name string) string {
	return path.Join(webdav.root, name)
}

func webDAVError(err error) error {
	if gowebdav.IsErrNotFound(err) {
		return fs.ErrNotExist
	}

	return err
}

// client is for one operation, as the library's clients take no context. They share connections and the login.
func (webdav *WebDAV) client(ctx context.Context, moved func()) *gowebdav.Client {
	client := gowebdav.NewAuthClient(webdav.baseURL, webdav.login)
	client.SetTransport(operationTransport{ctx: ctx, moved: moved, transport: webdav.transport})

	return client
}

type operationTransport struct {
	ctx       context.Context
	moved     func()
	transport http.RoundTripper
}

// RoundTrip stops reading the file once the server has answered. The client sends the file again after a request to log
// in, and Go may still be reading it for the first attempt then.
func (operation operationTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	request = request.WithContext(operation.ctx)

	if request.Body != nil && request.Body != http.NoBody {
		body := &stoppableBody{ReadCloser: request.Body, moved: operation.moved}
		defer body.stop()
		request.Body = body
	}

	return operation.transport.RoundTrip(request)
}

type stoppableBody struct {
	io.ReadCloser
	moved   func()
	mutex   sync.Mutex
	stopped bool
}

func (body *stoppableBody) Read(data []byte) (int, error) {
	body.mutex.Lock()
	defer body.mutex.Unlock()

	if body.stopped {
		return 0, os.ErrClosed
	}
	body.moved()

	return body.ReadCloser.Read(data)
}

func (body *stoppableBody) stop() {
	body.mutex.Lock()
	defer body.mutex.Unlock()

	body.stopped = true
}
