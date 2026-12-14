package remotedisk

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/net/webdav"

	"app/config"
)

func localFile(t *testing.T, contents string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "local.mp3")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

func contentsOf(t *testing.T, disk Disk, path string) string {
	t.Helper()

	var contents bytes.Buffer
	if err := disk.Download(t.Context(), path, &contents); err != nil {
		t.Fatal(err)
	}

	return contents.String()
}

func testDisk(t *testing.T, disk Disk) {
	t.Helper()

	const path, backup = "1__2__Ännchen 100% #1 😀.mp3", "backup/1__2__Ännchen 100% #1 😀.mp3.bak"
	contents := strings.Repeat("koel ", 50_000)

	if err := disk.Upload(t.Context(), localFile(t, contents), path); err != nil {
		t.Fatal(err)
	}

	if size, err := disk.Size(t.Context(), path); err != nil || size != int64(len(contents)) {
		t.Fatalf("the size is %d, %v", size, err)
	}

	if err := disk.Copy(t.Context(), path, backup); err != nil {
		t.Fatal(err)
	}

	if err := disk.Delete(t.Context(), path); err != nil {
		t.Fatal(err)
	}

	if contentsOf(t, disk, backup) != contents {
		t.Fatal("the copy has other contents")
	}

	if err := disk.Delete(t.Context(), path); err != nil {
		t.Fatalf("deleting a missing file failed: %v", err)
	}

	if _, err := disk.Size(t.Context(), path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the size of a missing file failed with %v", err)
	}

	if err := disk.Download(t.Context(), path, io.Discard); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("downloading a missing file failed with %v", err)
	}
}

type pipe struct {
	io.Reader
	io.WriteCloser
}

func (pipe pipe) Close() error {
	return errors.Join(pipe.Reader.(io.Closer).Close(), pipe.WriteCloser.Close())
}

type sftpServer struct {
	handlers sftp.Handlers
	logins   int
	latest   io.Closer
}

func (server *sftpServer) dial(context.Context) (*sftp.Client, io.Closer, error) {
	server.logins++
	requests, requestWriter := io.Pipe()
	answers, answerWriter := io.Pipe()

	go func() {
		_ = sftp.NewRequestServer(pipe{requests, answerWriter}, server.handlers).Serve()
		_ = answerWriter.Close()
	}()

	server.latest = pipe{answers, requestWriter}
	client, err := sftp.NewClientPipe(answers, requestWriter, sftp.UseConcurrentWrites(true))

	return client, server.latest, err
}

func TestSFTPKeepsFiles(t *testing.T) {
	server := &sftpServer{handlers: sftp.InMemHandler()}

	testDisk(t, NewSFTPOver("/music/", server.dial))

	if server.logins != 1 {
		t.Fatalf("Koel logged in %d times", server.logins)
	}
}

func TestSFTPLogsInAgainAfterALostConnection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		server := &sftpServer{handlers: sftp.InMemHandler()}
		disk := NewSFTPOver("", server.dial)
		defer disk.connections.Close()
		if err := disk.Upload(t.Context(), localFile(t, "koel"), "/song.mp3"); err != nil {
			t.Fatal(err)
		}

		_ = server.latest.Close()
		synctest.Wait()

		if contentsOf(t, disk, "/song.mp3") != "koel" || server.logins != 2 {
			t.Fatalf("Koel logged in %d times", server.logins)
		}
	})
}

type meetingFiles struct {
	sftp.FileWriter
}

type meetingFile struct {
	io.WriterAt
	packets atomic.Int32
	met     chan struct{}
}

func (file *meetingFile) awaitSecondPacket() error {
	if file.packets.Add(1) == 2 {
		close(file.met)
	}

	select {
	case <-file.met:
		return nil
	case <-time.After(5 * time.Second):
		return errors.New("no second packet came")
	}
}

func (file *meetingFile) WriteAt(data []byte, offset int64) (int, error) {
	if err := file.awaitSecondPacket(); err != nil {
		return 0, err
	}

	return file.WriterAt.WriteAt(data, offset)
}

func (files meetingFiles) Filewrite(request *sftp.Request) (io.WriterAt, error) {
	file, err := files.FileWriter.Filewrite(request)

	return &meetingFile{WriterAt: file, met: make(chan struct{})}, err
}

func TestSFTPSendsManyPacketsAtATime(t *testing.T) {
	handlers := sftp.InMemHandler()
	handlers.FilePut = meetingFiles{handlers.FilePut}
	server := &sftpServer{handlers: handlers}
	disk := NewSFTPOver("", server.dial)
	contents := strings.Repeat("koel", 1<<17)

	if err := disk.Upload(t.Context(), localFile(t, contents), "/song.mp3"); err != nil {
		t.Fatal(err)
	}

	if contentsOf(t, disk, "/song.mp3") != contents {
		t.Fatal("the upload has other contents")
	}
}

func TestSFTPWithoutAHostConnectsNowhere(t *testing.T) {
	_, err := NewSFTP(config.SFTP{Port: 22, Password: "secret"}).Size(t.Context(), "song.mp3")

	if err == nil || !strings.Contains(err.Error(), "set SFTP_HOST") {
		t.Fatalf("the error is %v", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("the disk is gone") }

func TestAFailedSFTPUploadLeavesNothing(t *testing.T) {
	server := &sftpServer{handlers: sftp.InMemHandler()}
	client, _, err := server.dial(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if err := writeRemoteFile(client, "/song.mp3", sizedReader{Reader: failingReader{}}); err == nil {
		t.Fatal("the upload succeeded")
	}

	if _, err := client.Stat("/song.mp3"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the file is still there: %v", err)
	}
}

type roundTripper func(request *http.Request) (*http.Response, error)

func (respond roundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	return respond(request)
}

func transportTo(handler http.Handler) roundTripper {
	return func(request *http.Request) (*http.Response, error) {
		if request.Body == nil {
			request.Body = http.NoBody
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)

		return recorder.Result(), nil
	}
}

func TestWebDAVKeepsFilesBehindALogin(t *testing.T) {
	server := &webdav.Handler{Prefix: "/dav/an koel", FileSystem: webdav.NewMemFS(), LockSystem: webdav.NewMemLS()}
	if err := server.FileSystem.Mkdir(t.Context(), "/music", 0o755); err != nil {
		t.Fatal(err)
	}

	uploads := 0
	transport := transportTo(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			uploads++
		}

		if username, password, _ := r.BasicAuth(); username != "an" || password != "secret" {
			w.Header().Set("WWW-Authenticate", `Basic realm="koel"`)
			w.WriteHeader(http.StatusUnauthorized)

			return
		}
		server.ServeHTTP(w, r)
	}))

	testDisk(t, NewWebDAV(config.WebDAV{
		BaseURL: "https://dav.example.com/dav/an%20koel/", Username: "an", Password: "secret", PathPrefix: "music",
	}, transport))

	if uploads != 1 {
		t.Fatalf("the file was sent %d times", uploads)
	}
}

func TestAStalledTransferEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := time.Now()

		err := whileMoving(t.Context(), time.Minute, func(ctx context.Context, moved func()) error {
			time.Sleep(50 * time.Second)
			moved()
			<-ctx.Done()

			return ctx.Err()
		})

		if !errors.Is(err, errStalled) || time.Since(started) != 110*time.Second {
			t.Fatalf("the transfer ended after %s with %v", time.Since(started), err)
		}
	})
}
