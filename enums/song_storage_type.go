// Package enums holds the named values Koel stores and exchanges.
package enums

import (
	"fmt"
	"regexp"
	"strings"
)

// SongStorageType is where a song's file lives, as the songs.storage column names it.
type SongStorageType string

const (
	LocalStorage    SongStorageType = ""
	S3Storage       SongStorageType = "s3"
	S3LambdaStorage SongStorageType = "s3-lambda"
	DropboxStorage  SongStorageType = "dropbox"
	SFTPStorage     SongStorageType = "sftp"
	WebDAVStorage   SongStorageType = "webdav"
)

var s3Location = regexp.MustCompile(`^s3://[^/]+/(.+)`)

// ParseSongStorageType reads STORAGE_DRIVER.
func ParseSongStorageType(driver string) (SongStorageType, error) {
	switch driver = strings.TrimSpace(driver); driver {
	case "local":
		return LocalStorage, nil
	case "s3", "s3-lambda", "dropbox", "sftp", "webdav":
		return SongStorageType(driver), nil
	default:
		return LocalStorage, fmt.Errorf("isn't a storage driver: use local, s3, s3-lambda, dropbox, sftp or webdav")
	}
}

// StoredSongStorageType reads the songs.storage column, where a value Koel doesn't know is local.
func StoredSongStorageType(value string) SongStorageType {
	switch storage := SongStorageType(value); storage {
	case S3Storage, S3LambdaStorage, DropboxStorage, SFTPStorage, WebDAVStorage:
		return storage
	default:
		return LocalStorage
	}
}

// DriverName is how STORAGE_DRIVER names the type.
func (storage SongStorageType) DriverName() string {
	if storage == LocalStorage {
		return "local"
	}

	return string(storage)
}

// UploadStorage is where uploads go when STORAGE_DRIVER names the type. S3 Lambda keeps them local.
func (storage SongStorageType) UploadStorage() SongStorageType {
	if storage == S3LambdaStorage {
		return LocalStorage
	}

	return storage
}

func (storage SongStorageType) IsCloud() bool {
	return storage == S3Storage || storage == S3LambdaStorage || storage == DropboxStorage
}

// PathOf is where the file is within its storage. A location that doesn't have the storage's shape is a local path.
func (storage SongStorageType) PathOf(location string) string {
	switch storage {
	case S3Storage, S3LambdaStorage:
		if match := s3Location.FindStringSubmatch(location); match != nil {
			return match[1]
		}

		return location
	case DropboxStorage, SFTPStorage, WebDAVStorage:
		return strings.TrimPrefix(location, string(storage)+"://")
	default:
		return location
	}
}
