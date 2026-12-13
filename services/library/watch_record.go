package library

import (
	"slices"
	"strings"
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
