package feature_test

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/services"
	"app/services/library"
	"app/tests"
)

const (
	webDAVPasswordQuestion = "Enter your WebDAV password (leave blank to keep the current one)"
	dropboxSecretQuestion  = "Enter your Dropbox app secret"
)

type respondingTransport func(request *http.Request) (status int, body string)

func (respond respondingTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.Body != nil {
		_, _ = io.Copy(io.Discard, request.Body)
	}
	status, body := respond(request)

	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    request,
	}, nil
}

func (install *installation) connectDisksThrough(transport respondingTransport) {
	tests.Plus(install.client)
	services.From(install.client.Context()).DiskTransport = transport
}

func TestRemoteStorageNeedsKoelPlus(t *testing.T) {
	install := newInstallation(t, map[string]string{}, "")

	for _, command := range []string{"koel:storage:s3", "koel:storage:dropbox", "koel:storage:webdav"} {
		install.client.Command(command).
			AssertExitCode(1).
			AssertErrorOutputContains("as a storage driver is only available in Koel Plus.")
	}
}

func TestWebDAVIsSavedOnceItWorks(t *testing.T) {
	install := newInstallation(t, map[string]string{"WEBDAV_PASSWORD": "kept"}, "STORAGE_DRIVER=local\n")
	status := http.StatusForbidden
	install.connectDisksThrough(func(request *http.Request) (int, string) {
		switch request.Method {
		case http.MethodPut:
			return status, ""
		case http.MethodDelete:
			return http.StatusNoContent, ""
		default:
			return http.StatusCreated, ""
		}
	})
	setUp := func() *laraveltest.CommandResult {
		return install.client.Command("koel:storage:webdav",
			laraveltest.Answer("Enter your WebDAV base URL", "https://dav.example.com"),
			laraveltest.Answer("Enter your WebDAV username", "an"),
			laraveltest.Answer(webDAVPasswordQuestion, ""),
			laraveltest.Answer("Optional path prefix beneath the base URL (no leading or trailing slash)", "/music/"),
		)
	}

	setUp().AssertExitCode(1).AssertErrorOutputContains("Failed to upload a test file")
	if install.envFile(t) != "STORAGE_DRIVER=local\n" {
		t.Fatalf("broken settings were saved: %s", install.envFile(t))
	}

	status = http.StatusCreated
	setUp().AssertSuccessful()
	for _, line := range []string{
		"STORAGE_DRIVER=webdav", "https://dav.example.com/", "WEBDAV_USERNAME=an", "WEBDAV_PASSWORD=kept", "WEBDAV_PATH_PREFIX=music",
	} {
		if !strings.Contains(install.envFile(t), line) {
			t.Fatalf("%s is missing from %s", line, install.envFile(t))
		}
	}
}

func TestDropboxIsAskedForAgainUntilItLetsKoelIn(t *testing.T) {
	install := newInstallation(t, map[string]string{"APP_URL": "https://koel.example.com"}, "")
	codes := 0
	install.connectDisksThrough(func(request *http.Request) (int, string) {
		if !strings.HasSuffix(request.URL.Path, "/token") {
			return http.StatusOK, `{"metadata":{".tag":"file","name":"a","id":"id:1","size":1},"name":"a","id":"id:1","size":1}`
		}

		if codes++; codes == 1 {
			return http.StatusBadRequest, `{"error":"invalid_grant","error_description":"the code has expired"}`
		}

		return http.StatusOK, `{"access_token":"access","refresh_token":"refresh","token_type":"bearer","expires_in":14400}`
	})

	install.client.Command("koel:storage:dropbox",
		laraveltest.Answer("Enter your Dropbox app key", "key"),
		laraveltest.Answer(dropboxSecretQuestion, "secret"),
		laraveltest.Answer("Access code", "old"),
		laraveltest.Answer("Enter your Dropbox app key", "key"),
		laraveltest.Answer(dropboxSecretQuestion, "secret"),
		laraveltest.Answer("Access code", "new"),
	).
		AssertSuccessful().
		AssertErrorOutputContains("Failed to authorize with Dropbox. The server said: the code has expired.").
		AssertOutputContains("https://koel.example.com/dropbox/authorize/key")

	if env := install.envFile(t); !strings.Contains(env, "STORAGE_DRIVER=dropbox") || !strings.Contains(env, "DROPBOX_REFRESH_TOKEN=refresh") {
		t.Fatalf("the settings are %s", env)
	}
}

func TestWithoutKoelPlusOnlyLocalStorageIsSetUp(t *testing.T) {
	install := newInstallation(t, map[string]string{}, "STORAGE_DRIVER=s3\n")
	folder := tempFolder(t)

	install.client.Command("koel:storage",
		laraveltest.Answer("Enter the absolute path to your media files", folder),
		laraveltest.Answer("Would you want to initialize a scan now?", "no"),
	).AssertSuccessful().AssertErrorOutputContains("Storage has been set up.")

	mediaPath, err := library.MediaPath(install.client.Context())
	if err != nil || filepath.Clean(mediaPath) != filepath.Clean(folder) || install.envFile(t) != "STORAGE_DRIVER=local\n" {
		t.Fatalf("the media path is %s, %v, with %s", mediaPath, err, install.envFile(t))
	}
}
