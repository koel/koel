package models

import (
	"strconv"
	"strings"
	"time"

	"go.laravel.com/str"

	"app/enums"
)

const (
	uploadsFolderPrefix = "__KOEL_UPLOADS_$"
	uploadsFolderSuffix = "__"
)

// Folder is a folder of the media library, which mirrors its path on disk.
type Folder struct {
	ID       string  `json:"id" db:",uuid"`
	ParentID *string `json:"parent_id"`
	Path     string  `json:"path"`
	Hash     *string `json:"hash"`

	Songs      []Song   `json:"songs,omitzero" model:"has_many"`
	Subfolders []Folder `json:"subfolders,omitzero" model:"has_many,foreign_key=parent_id"`
}

// Name is the last segment of the path.
func (folder Folder) Name() string {
	return str.AfterLast(folder.Path, "/")
}

// UploaderID is the ID of the user whose uploads folder this is. An uploads folder sits at the root and is named
// __KOEL_UPLOADS_$<user id>__.
func (folder Folder) UploaderID() (int64, bool) {
	if folder.ParentID != nil {
		return 0, false
	}

	return uploaderIDOfName(folder.Name())
}

// UploadsFolderNameOf is the folder under the media path that holds the user's uploads.
func UploadsFolderNameOf(user User) string {
	return uploadsFolderPrefix + strconv.FormatInt(user.ID, 10) + uploadsFolderSuffix
}

func IsUploadsFolderName(name string) bool {
	_, ok := uploaderIDOfName(name)

	return ok
}

func uploaderIDOfName(name string) (int64, bool) {
	digits, hasPrefix := strings.CutPrefix(name, uploadsFolderPrefix)
	digits, hasSuffix := strings.CutSuffix(digits, uploadsFolderSuffix)
	if !hasPrefix || !hasSuffix || digits == "" || strings.Trim(digits, "0123456789") != "" {
		return 0, false
	}

	id, err := strconv.ParseInt(digits, 10, 64)

	return id, err == nil
}

func (folder Folder) IsUploadsFolder() bool {
	_, ok := folder.UploaderID()

	return ok
}

// IsBrowsableBy reports whether the user may browse the folder: someone else's uploads folder, with everything in it,
// is off limits.
func (folder Folder) IsBrowsableBy(user User) bool {
	topFolder, _, _ := strings.Cut(folder.Path, "/")
	uploaderID, isUploads := uploaderIDOfName(topFolder)

	return !isUploads || uploaderID == user.ID
}

// NoGenrePublicID and NoGenreName stand for the songs without a genre.
const (
	NoGenrePublicID = "no-genre"
	NoGenreName     = ""
)

type Genre struct {
	ID       int64  `json:"id"`
	PublicID string `json:"public_id"`
	Name     string `json:"name"`

	Songs []Song `json:"songs,omitzero" model:"belongs_to_many"`
}

// SongAnalysis is the loudness Koel Plus measures for each song, without its waveform.
type SongAnalysis struct {
	ID       string  `json:"song_id" db:"song_id"`
	Loudness float64 `json:"loudness"`
	TruePeak float64 `json:"true_peak"`

	Song *Song `json:"song,omitzero" model:"belongs_to,foreign_key=song_id"`
}

func (SongAnalysis) TableName() string { return "song_analyses" }

// Transcode is a song's file converted to a lower bit rate, kept for streaming.
type Transcode struct {
	ID        string     `json:"id" db:",uuid"`
	SongID    string     `json:"song_id"`
	BitRate   int64      `json:"bit_rate"`
	Location  string     `json:"location"`
	Hash      string     `json:"hash"`
	FileSize  *int64     `json:"file_size"`
	IsPreview bool       `json:"is_preview" db:",default"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`

	Song *Song `json:"song,omitzero" model:"belongs_to"`
}

// DuplicateUpload is an upload whose file the user already has, waiting for them to keep or discard it.
type DuplicateUpload struct {
	ID             string                `json:"id" db:",uuid"`
	UserID         int64                 `json:"user_id"`
	ExistingSongID *string               `json:"existing_song_id"`
	Location       string                `json:"location"`
	Storage        enums.SongStorageType `json:"storage"`
	FileName       *string               `json:"file_name"`
	CreatedAt      *time.Time            `json:"created_at"`
	UpdatedAt      *time.Time            `json:"updated_at"`

	User         *User `json:"user,omitzero" model:"belongs_to"`
	ExistingSong *Song `json:"existing_song,omitzero" model:"belongs_to,foreign_key=existing_song_id"`
}

// ScannedFile is one file a scan looked at, kept until the scan is done.
type ScannedFile struct {
	ID        int64      `json:"id"`
	ScanID    string     `json:"scan_id"`
	Path      string     `json:"path"`
	PathHash  string     `json:"path_hash"`
	Type      string     `json:"type"`
	Error     *string    `json:"error"`
	CreatedAt *time.Time `json:"created_at"`
}

func (file ScannedFile) ResultType() enums.ScanResultType {
	return enums.StoredScanResultType(file.Type)
}
