package podcasts

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/str"

	"app/models"
	"app/services"
	"app/support"
)

const (
	streamabilityTimeout = 10 * time.Second
	downloadTimeout      = 10 * time.Minute
	maxEpisodeSize       = 4 << 30

	browserUserAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36"
)

var errEpisodeTooLarge = errors.New("the episode's file is too large")

// FindStreamableURL is the episode's own address, or where it redirects, when its host lets any site play it, and ""
// otherwise. A host that refuses OPTIONS is asked with HEAD. Only the headers are read, as OPTIONS becomes GET when the
// address redirects, which answers with the whole episode.
func FindStreamableURL(ctx context.Context, episode models.Song) string {
	client := services.From(ctx).SafeHTTP.
		Timeout(streamabilityTimeout).
		UserAgent(browserUserAgent).
		Header("Origin", "*")

	for _, method := range []string{http.MethodOptions, http.MethodHead} {
		response, err := client.Stream(ctx, method, episode.Path)
		if err != nil {
			return ""
		}
		_ = response.Body.Close()

		if response.StatusCode >= 400 && response.StatusCode < 500 {
			continue
		}

		if slices.Contains(response.Header.Values("Access-Control-Allow-Origin"), "*") {
			return response.Request.URL.String()
		}

		return ""
	}

	return ""
}

// DownloadedFile is the episode's audio on this machine. One caller fetches it, once, while others for the same
// episode wait.
func DownloadedFile(ctx context.Context, episode models.Song) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()

	file := episodeFile(ctx, episode.ID)
	lock := cache.Lock(support.CacheKey("episode file", episode.ID), downloadTimeout)

	return file, lock.BlockRun(ctx, downloadTimeout, func(ctx context.Context) error {
		if _, err := os.Stat(file); err == nil || !os.IsNotExist(err) {
			return err
		}

		return download(ctx, episode.Path, file)
	})
}

func episodeFile(ctx context.Context, episodeID string) string {
	return services.From(ctx).Koel.ArtifactPath(fmt.Sprintf("episodes/%s.mp3", episodeID))
}

// download writes under another name first, so a broken download never looks complete.
func download(ctx context.Context, address, destination string) (err error) {
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}

	response, err := services.From(ctx).SafeHTTP.EnsureSuccessful().Stream(ctx, http.MethodGet, address)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	partial, err := os.OpenFile(destination+"."+str.UUID()+".part", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(partial.Name())
		}
	}()

	size, err := io.Copy(partial, io.LimitReader(response.Body, maxEpisodeSize+1))
	if closeErr := partial.Close(); err == nil {
		err = closeErr
	}
	if err == nil && size > maxEpisodeSize {
		err = errEpisodeTooLarge
	}
	if err != nil {
		return err
	}

	return os.Rename(partial.Name(), destination)
}
