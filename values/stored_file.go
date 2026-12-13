package values

import "app/enums"

// StoredFile is a file to remove once its record is gone.
type StoredFile struct {
	Location string
	Storage  enums.SongStorageType
}
