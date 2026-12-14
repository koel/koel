package remotedisk

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"app/config"
)

type dropboxServer struct {
	mutex    sync.Mutex
	files    map[string]string
	session  string
	requests map[string]int
}

func (server *dropboxServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	operation := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
	body, _ := io.ReadAll(r.Body)

	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.requests[operation]++

	w.Header().Set("Content-Type", "application/json")
	if operation == "token" {
		_, _ = io.WriteString(w, `{"access_token":"fresh","token_type":"bearer","expires_in":14400}`)

		return
	}

	if r.Header.Get("Authorization") != "Bearer fresh" {
		w.WriteHeader(http.StatusUnauthorized)

		return
	}

	header := r.Header.Get("Dropbox-API-Arg")
	if strings.ContainsFunc(header, func(character rune) bool { return character > 0x7e }) {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	var argument struct {
		Path     string
		FromPath string `json:"from_path"`
		ToPath   string `json:"to_path"`
		Commit   struct{ Path string }
	}
	if header == "" {
		header = string(body)
	}
	_ = json.Unmarshal([]byte(header), &argument)
	metadata := func(path string) string {
		return fmt.Sprintf(`{".tag":"file","name":"song","id":"id:1","size":%d}`, len(server.files[path]))
	}

	path := argument.Path
	if operation == "copy_v2" {
		path = argument.FromPath
	}

	switch operation {
	case "upload":
		server.files[path] = string(body)
		_, _ = io.WriteString(w, metadata(path))

		return
	case "start":
		server.session = string(body)
		_, _ = io.WriteString(w, `{"session_id":"1"}`)

		return
	case "append_v2":
		server.session += string(body)
		_, _ = io.WriteString(w, `null`)

		return
	case "finish":
		server.files[argument.Commit.Path] = server.session + string(body)
		_, _ = io.WriteString(w, metadata(argument.Commit.Path))

		return
	}

	contents, exists := server.files[path]
	if !exists {
		w.WriteHeader(http.StatusConflict)
		_, _ = io.WriteString(w, `{"error_summary":"path/not_found/..","error":{".tag":"path","path":{".tag":"not_found"}}}`)

		return
	}

	switch operation {
	case "download":
		w.Header().Set("Dropbox-API-Result", metadata(path))
		_, _ = io.WriteString(w, contents)
	case "copy_v2":
		server.files[argument.ToPath] = contents
		_, _ = fmt.Fprintf(w, `{"metadata":%s}`, metadata(path))
	case "delete_v2":
		delete(server.files, path)
		_, _ = io.WriteString(w, `{"metadata":{".tag":"file","name":"song","id":"id:1","size":1}}`)
	case "get_metadata":
		_, _ = io.WriteString(w, metadata(path))
	case "get_temporary_link":
		_, _ = io.WriteString(w, `{"metadata":{"name":"song","id":"id:1","size":1},"link":"https://dropbox.example.com`+path+`"}`)
	}
}

func fakeDropbox() (*dropboxServer, Dropbox) {
	server := &dropboxServer{files: map[string]string{}, requests: map[string]int{}}
	settings := config.Dropbox{AppKey: "key", AppSecret: "secret", RefreshToken: "refresh"}

	return server, NewDropbox(settings, transportTo(server))
}

func TestDropboxKeepsFiles(t *testing.T) {
	_, disk := fakeDropbox()

	testDisk(t, disk)
}

func TestLargeFilesGoToDropboxInParts(t *testing.T) {
	server, disk := fakeDropbox()
	path := filepath.Join(t.TempDir(), "long.flac")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.CopyN(file, rand.Reader, 2*dropboxPartSize+1); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	if err := disk.Upload(t.Context(), path, "long.flac"); err != nil {
		t.Fatal(err)
	}

	if want, _ := os.ReadFile(path); server.files["/long.flac"] != string(want) || server.requests["append_v2"] != 1 {
		t.Fatal("Dropbox has another file")
	}
}

func TestDropboxTokensAreRefreshedOnceForSimultaneousRequests(t *testing.T) {
	server, disk := fakeDropbox()
	server.files["/song.mp3"] = "koel"

	var requests sync.WaitGroup
	for range 10 {
		requests.Go(func() {
			if _, err := disk.TemporaryLink(t.Context(), "song.mp3"); err != nil {
				t.Error(err)
			}
		})
	}
	requests.Wait()

	if server.requests["token"] != 1 {
		t.Fatalf("the token was refreshed %d times", server.requests["token"])
	}
}
