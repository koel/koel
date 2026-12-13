package library

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.senan.xyz/taglib"

	"app/models"
)

var audioExtensions = []string{".mp3", ".flac", ".ogg", ".opus", ".m4a", ".aac", ".wav", ".aif", ".aiff"}

type ScanResult struct {
	Added     int
	Updated   int
	Unchanged int
	Failed    int
}

type scannedFile struct {
	info      SongInfo
	unchanged bool
	err       error
}

type knownSong struct {
	Path  string
	Mtime int64
}

type albumKey struct {
	artistName string
	name       string
}

// Scanner keeps the artists and albums it has seen during one scan, so each is looked up once.
type Scanner struct {
	owner   models.User
	artists map[string]models.Artist
	albums  map[albumKey]models.Album
}

func NewScanner(owner models.User) *Scanner {
	return &Scanner{owner: owner, artists: map[string]models.Artist{}, albums: map[albumKey]models.Album{}}
}

func (s *Scanner) Scan(ctx context.Context, root string) (ScanResult, error) {
	var result ScanResult

	root, err := filepath.Abs(root)
	if err != nil {
		return result, err
	}

	known, err := db.Table("songs").Select("path", "mtime").Get[knownSong](ctx)
	if err != nil {
		return result, err
	}

	knownMtimes := make(map[string]int64, len(known))
	for _, song := range known {
		knownMtimes[song.Path] = song.Mtime
	}

	for scanned := range readFiles(root, knownMtimes) {
		if scanned.err != nil {
			result.Failed++

			continue
		}

		if scanned.unchanged {
			result.Unchanged++

			continue
		}

		created, err := s.saveSong(ctx, scanned.info)
		if err != nil {
			return result, err
		}

		if created {
			result.Added++
		} else {
			result.Updated++
		}
	}

	return result, nil
}

func readFiles(root string, knownMtimes map[string]int64) <-chan scannedFile {
	paths := make(chan string)
	scanned := make(chan scannedFile)

	go func() {
		defer close(paths)

		_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}

			if strings.HasPrefix(entry.Name(), ".") && path != root {
				if entry.IsDir() {
					return filepath.SkipDir
				}

				return nil
			}

			if !entry.IsDir() && slices.Contains(audioExtensions, strings.ToLower(filepath.Ext(path))) {
				paths <- path
			}

			return nil
		})
	}()

	var workers sync.WaitGroup

	for range runtime.NumCPU() {
		workers.Go(func() {
			for path := range paths {
				file, err := os.Stat(path)
				if err != nil {
					scanned <- scannedFile{err: err}

					continue
				}

				if mtime, seen := knownMtimes[path]; seen && mtime == file.ModTime().Unix() {
					scanned <- scannedFile{unchanged: true}

					continue
				}

				info, err := ReadSongInfo(path, file)
				scanned <- scannedFile{info: info, err: err}
			}
		})
	}

	go func() {
		workers.Wait()
		close(scanned)
	}()

	return scanned
}

func (s *Scanner) saveSong(ctx context.Context, info SongInfo) (bool, error) {
	artist, err := s.resolveArtist(ctx, info.ArtistName)
	if err != nil {
		return false, err
	}

	album, err := s.resolveAlbum(ctx, info)
	if err != nil {
		return false, err
	}

	_, created, err := model.UpdateOrCreate[models.Song](ctx, db.Values{"path": info.Path}, db.Values{
		"owner_id":    s.owner.ID,
		"album_id":    album.ID,
		"album_name":  album.Name(),
		"artist_id":   artist.ID,
		"artist_name": artist.Name(),
		"title":       info.Title,
		"length":      info.Length,
		"track":       info.Track,
		"disc":        info.Disc,
		"year":        info.Year,
		"lyrics":      info.Lyrics,
		"mtime":       info.Mtime,
		"mime_type":   info.MimeType,
		"file_size":   info.FileSize,
	})

	return created, err
}

func (s *Scanner) resolveArtist(ctx context.Context, name string) (models.Artist, error) {
	name = models.NormalizeArtistName(name)
	if artist, seen := s.artists[name]; seen {
		return artist, nil
	}

	artist, _, err := model.FirstOrCreate[models.Artist](ctx, db.Values{"name": name}, db.Values{"user_id": s.owner.ID})
	if err != nil {
		return artist, err
	}

	s.artists[name] = artist

	return artist, nil
}

func (s *Scanner) resolveAlbum(ctx context.Context, info SongInfo) (models.Album, error) {
	key := albumKey{artistName: info.AlbumArtistName, name: info.AlbumName}
	if album, seen := s.albums[key]; seen {
		return album, nil
	}

	albumArtist, err := s.resolveArtist(ctx, info.AlbumArtistName)
	if err != nil {
		return models.Album{}, err
	}

	album, _, err := model.FirstOrCreate[models.Album](
		ctx,
		db.Values{"artist_id": albumArtist.ID, "artist_name": albumArtist.Name(), "user_id": albumArtist.UserID, "name": info.AlbumName},
		db.Values{"year": info.Year},
	)
	if err != nil {
		return album, err
	}

	if (album.Cover == nil || *album.Cover == "") && info.HasCover {
		if err := storeCover(ctx, &album, info.Path); err != nil {
			return album, err
		}
	}

	s.albums[key] = album

	return album, nil
}

func storeCover(ctx context.Context, album *models.Album, songPath string) error {
	image, err := taglib.ReadImage(songPath)
	if err != nil || len(image) == 0 {
		return err
	}

	extension := ".jpg"
	if strings.HasPrefix(string(image), "\x89PNG") {
		extension = ".png"
	}

	cover := "images/" + album.ID + extension
	if err := storage.Put(ctx, cover, image); err != nil {
		return err
	}

	return model.Update(ctx, album, db.Values{"cover": cover})
}
