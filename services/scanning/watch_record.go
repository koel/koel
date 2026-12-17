package scanning

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/fsnotify/fsnotify"

	"app/models"
)

// WatchRecord is one change to the media folder, in inotifywait's "EVENTS path" form, such as
// "CLOSE_WRITE,CLOSE /var/www/media/new.mp3".
type WatchRecord struct {
	events []string
	Path   string
}

func ParseWatchRecord(input string) WatchRecord {
	events, path, _ := strings.Cut(input, " ")

	return WatchRecord{events: strings.Split(events, ","), Path: path}
}

func newOrModifiedFileRecord(path string) WatchRecord {
	return WatchRecord{events: []string{"CLOSE_WRITE"}, Path: path}
}

func deletedFileRecord(path string) WatchRecord {
	return WatchRecord{events: []string{"DELETE"}, Path: path}
}

func newDirectoryRecord(path string) WatchRecord {
	return WatchRecord{events: []string{"CREATE", "ISDIR"}, Path: path}
}

func deletedDirectoryRecord(path string) WatchRecord {
	return WatchRecord{events: []string{"DELETE", "ISDIR"}, Path: path}
}

func (record WatchRecord) IsDeleted() bool {
	return record.has("DELETE") || record.has("MOVED_FROM")
}

func (record WatchRecord) IsNewOrModified() bool {
	return record.has("CLOSE_WRITE") || record.has("CREATE") || record.has("MOVED_TO")
}

func (record WatchRecord) IsDirectory() bool {
	return record.has("ISDIR")
}

func (record WatchRecord) has(event string) bool {
	return slices.Contains(record.events, event)
}

// WatchEvent is what the operating system reported about a path. Rescan means it lost track of changes, under the
// path or, without one, anywhere.
type WatchEvent struct {
	Path   string
	Op     fsnotify.Op
	Rescan bool
}

// WatchRecords turns events into one record per changed path, read from what the path is now rather than from the
// event, since platforms report the same change differently. A folder is rescanned only when it appeared. Uploads
// are left out: Koel scans them itself, with the uploader as the owner.
//
// The events name paths under watchedPath, the media folder with its links resolved; the records name them under
// mediaPath again, as the library stores them.
func WatchRecords(events []WatchEvent, mediaPath, watchedPath string, ignoresDotFiles bool) []WatchRecord {
	var paths []string
	appearedByPath := map[string]bool{}
	mark := func(path string, appeared bool) {
		if _, seen := appearedByPath[path]; !seen {
			paths = append(paths, path)
		}

		appearedByPath[path] = appearedByPath[path] || appeared
	}

	for _, event := range events {
		if event.Rescan {
			if event.Path == "" {
				mark(mediaPath, true)
			} else {
				mark(inMediaPath(event.Path, mediaPath, watchedPath), true)
			}

			continue
		}

		if !isContentChange(event.Op) {
			continue
		}

		path := inMediaPath(event.Path, mediaPath, watchedPath)
		if isInUploadsFolder(path, mediaPath) || ignoresDotFiles && isUnderDotFile(path, mediaPath) {
			continue
		}

		mark(path, mayHaveAppeared(event.Op))
	}

	var records []WatchRecord
	for _, path := range paths {
		if record, ok := recordForPath(path, appearedByPath[path]); ok {
			records = append(records, record)
		}
	}

	return records
}

func inMediaPath(path, mediaPath, watchedPath string) string {
	relativePath, err := filepath.Rel(watchedPath, path)
	if err != nil || relativePath == ".." || strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) {
		return path
	}

	if relativePath == "." {
		return mediaPath
	}

	return filepath.Join(mediaPath, relativePath)
}

func recordForPath(path string, appeared bool) (WatchRecord, bool) {
	stat, err := os.Stat(path)

	switch {
	case err == nil && stat.IsDir():
		return newDirectoryRecord(path), appeared
	case err == nil && stat.Mode().IsRegular():
		return newOrModifiedFileRecord(path), HasAcceptedExtension(path)
	case HasAcceptedExtension(path):
		return deletedFileRecord(path), true
	default:
		return deletedDirectoryRecord(path), true
	}
}

func isContentChange(op fsnotify.Op) bool {
	return op.Has(fsnotify.Create) || op.Has(fsnotify.Write) || op.Has(fsnotify.Remove) || op.Has(fsnotify.Rename)
}

func mayHaveAppeared(op fsnotify.Op) bool {
	return op.Has(fsnotify.Create) || op.Has(fsnotify.Rename)
}

func relativeSegments(path, mediaPath string) []string {
	relativePath, err := filepath.Rel(mediaPath, path)
	if err != nil || relativePath == "." {
		return nil
	}

	return strings.Split(relativePath, string(filepath.Separator))
}

func isInUploadsFolder(path, mediaPath string) bool {
	segments := relativeSegments(path, mediaPath)

	return len(segments) > 0 && models.IsUploadsFolderName(segments[0])
}

func isUnderDotFile(path, mediaPath string) bool {
	for _, segment := range relativeSegments(path, mediaPath) {
		if segment != ".." && isDotFile(segment) {
			return true
		}
	}

	return false
}
