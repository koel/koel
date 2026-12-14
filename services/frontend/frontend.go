// Package frontend holds Koel's web app: the files of public/, compiled into the binary.
package frontend

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"go.laravel.com/vite"
)

const (
	buildDirectory = "build"
	hashedAssets   = "build/assets/"
	manifestName   = "manifest.json"
)

var ErrNotBuilt = errors.New("the frontend isn't built: run `pnpm install && pnpm run build`, then build Koel again")

type Frontend struct {
	files fs.FS
	built func() (*vite.Vite, error)
	etags sync.Map
}

func New(files fs.FS) *Frontend {
	return &Frontend{files: files, built: sync.OnceValues(func() (*vite.Vite, error) {
		return loadManifest(files)
	})}
}

// loadManifest lends the framework, which reads the manifest from a folder, the one in the binary.
func loadManifest(files fs.FS) (*vite.Vite, error) {
	manifest, err := fs.ReadFile(files, path.Join(buildDirectory, manifestName))
	if err != nil {
		return nil, ErrNotBuilt
	}

	directory, err := os.MkdirTemp("", "koel-frontend-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(directory) }()

	if err := os.WriteFile(filepath.Join(directory, manifestName), manifest, 0o600); err != nil {
		return nil, err
	}

	assets := &vite.Vite{PublicDir: directory, Cache: true}
	if _, err := assets.ManifestHash(); err != nil {
		return nil, err
	}
	assets.BuildDir = buildDirectory

	return assets, nil
}

// Tags loads the entry points from Vite's dev server while it runs, and from the binary otherwise.
func (frontend *Frontend) Tags(ctx context.Context, entries ...string) (template.HTML, error) {
	assets := vite.From(ctx)
	if _, isDevServerRunning := assets.HotURL(); isDevServerRunning {
		return assets.Tags(ctx, entries...)
	}

	built, err := frontend.built()
	if err != nil {
		return "", err
	}

	return built.Tags(ctx, entries...)
}

// CheckBuild returns ErrNotBuilt when there are neither built assets nor a dev server to load them from.
func (frontend *Frontend) CheckBuild(ctx context.Context) error {
	if _, isDevServerRunning := vite.From(ctx).HotURL(); isDevServerRunning {
		return nil
	}

	_, err := frontend.built()

	return err
}

// BuildID tells open tabs which version the server has. It's empty without a build and while Vite's dev server runs.
func (frontend *Frontend) BuildID(ctx context.Context) string {
	if _, isDevServerRunning := vite.From(ctx).HotURL(); isDevServerRunning {
		return ""
	}

	id, err := fs.ReadFile(frontend.files, path.Join(buildDirectory, "build-id"))
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(id))
}

func (frontend *Frontend) HasFile(urlPath string) bool {
	info, err := fs.Stat(frontend.files, fileName(urlPath))

	return err == nil && info.Mode().IsRegular()
}

// ServeHTTP lets browsers keep files with a hash in their name, and makes them check the others on every use.
func (frontend *Frontend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := fileName(r.URL.Path)

	etag, err := frontend.etag(name)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)

		return
	}
	w.Header().Set("ETag", etag)

	if strings.HasPrefix(name, hashedAssets) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}

	http.ServeFileFS(w, r, frontend.files, name)
}

// etag is a weak one, as it's the same for the compressed file.
func (frontend *Frontend) etag(name string) (string, error) {
	if known, ok := frontend.etags.Load(name); ok {
		return known.(string), nil
	}

	contents, err := fs.ReadFile(frontend.files, name)
	if err != nil {
		return "", err
	}

	hash := fnv.New128a()
	_, _ = hash.Write(contents)
	etag := fmt.Sprintf(`W/"%x"`, hash.Sum(nil))
	frontend.etags.Store(name, etag)

	return etag, nil
}

func fileName(urlPath string) string {
	return strings.TrimPrefix(urlPath, "/")
}
