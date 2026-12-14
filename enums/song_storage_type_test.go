package enums

import (
	"testing"
)

func TestTheKeyOfASongInABucketKeepsItsFolders(t *testing.T) {
	for _, storage := range []SongStorageType{S3Storage, S3LambdaStorage} {
		if got := storage.PathOf("s3://my-bucket/path/to/nested/file.mp3"); got != "path/to/nested/file.mp3" {
			t.Errorf("%s: the key is %q", storage, got)
		}
	}
}
