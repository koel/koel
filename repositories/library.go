package repositories

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
	"app/support"
)

// FindArtistByName finds the artist by its stored name, among the user's artists when userID is set.
func FindArtistByName(ctx context.Context, name string, userID *int64) (*models.Artist, error) {
	query := model.Query[models.Artist]().WhereEq("name", name)
	if userID != nil {
		query = query.WhereEq("user_id", *userID)
	}

	return optional(query.First(ctx))
}

func FindAlbumOfArtistByName(ctx context.Context, artist models.Artist, name string) (*models.Album, error) {
	return optional(model.Query[models.Album]().
		WhereEq("artist_id", artist.ID).
		WhereEq("artist_name", artist.Name()).
		WhereEq("user_id", artist.UserID).
		WhereEq("name", name).
		First(ctx))
}

func FindAlbum(ctx context.Context, id string) (*models.Album, error) {
	return optional(model.Query[models.Album]().Find(ctx, id))
}

func FindGenreByName(ctx context.Context, name string) (*models.Genre, error) {
	return optional(model.Query[models.Genre]().WhereEq("name", name).First(ctx))
}

// FindSongByPath finds the song with its artist, album, album artist and genres.
func FindSongByPath(ctx context.Context, path string) (*models.Song, error) {
	return optional(model.Query[models.Song]().
		WhereEq("path_hash", support.SimpleHash(path)).
		WhereEq("path", path).
		With("artist", "album.artist", "genres").
		First(ctx))
}

func FindSongMtimeByPath(ctx context.Context, path string) (*int64, error) {
	return optional(model.Query[models.Song]().
		WhereEq("path_hash", support.SimpleHash(path)).
		WhereEq("path", path).
		Value[int64](ctx, "mtime"))
}

// GetLabeledTracksOnDisc is the album's vinyl-style tracks ("A1", "B2") on the disc.
func GetLabeledTracksOnDisc(ctx context.Context, albumID string, disc int64) ([]models.Song, error) {
	return model.Query[models.Song]().
		WhereEq("album_id", albumID).
		WhereEq("disc", disc).
		WhereNotNull("track_label").
		Get(ctx)
}

// GetSongsUnderDirectory is the songs whose files are anywhere under the directory.
func GetSongsUnderDirectory(ctx context.Context, directory string) ([]models.Song, error) {
	prefix := directory + "/"
	candidates, err := model.Query[models.Song]().WhereLike("path", prefix+"%", true).Get(ctx)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(candidates, func(song models.Song) bool {
		return !strings.HasPrefix(song.Path, prefix)
	}), nil
}

func DuplicateUploadExistsAt(ctx context.Context, location string) (bool, error) {
	return model.Query[models.DuplicateUpload]().WhereEq("location", location).Exists(ctx)
}

func HasLocallyStoredSongs(ctx context.Context) (bool, error) {
	return localSongs().Exists(ctx)
}

// GetIDsOfLocalSongsMissingFromScan is the local songs whose files the scan didn't find. A scan that found nothing
// misses nothing, so an unreadable media folder never empties the library.
func GetIDsOfLocalSongsMissingFromScan(ctx context.Context, scanID string) ([]string, error) {
	validFilesOfScan := func() *db.Query {
		return db.Table("scanned_files").
			WhereEq("scanned_files.scan_id", scanID).
			WhereIn("scanned_files.type", []string{string(enums.ScanSuccess), string(enums.ScanSkipped)})
	}

	return localSongs().
		WhereExists(validFilesOfScan()).
		WhereNotExists(validFilesOfScan().WhereColumn("scanned_files.path_hash", "=", "songs.path_hash")).
		Pluck[string](ctx, "id")
}

func GetLocalSongsWithoutFolder(ctx context.Context) ([]models.Song, error) {
	return localSongs().WhereNull("folder_id").OrderBy("id").Get(ctx)
}

func localSongs() *model.Builder[models.Song] {
	return model.Query[models.Song]().
		WhereGroup(func(storage *model.Builder[models.Song]) *model.Builder[models.Song] {
			return storage.WhereNull("storage").OrWhereEq("storage", string(enums.LocalStorage))
		}).
		WhereNull("podcast_id")
}

func GetEmptyAlbums(ctx context.Context) ([]models.Album, error) {
	return model.Query[models.Album]().DoesntHave("songs").Get(ctx)
}

func GetEmptyArtists(ctx context.Context) ([]models.Artist, error) {
	return model.Query[models.Artist]().DoesntHave("songs").DoesntHave("albums").Get(ctx)
}

// GetEmptyAlbumsAmong is the albums among the IDs that no song is on.
func GetEmptyAlbumsAmong(ctx context.Context, ids []string) ([]models.Album, error) {
	return getByIDs(ctx, model.Query[models.Album]().DoesntHave("songs"), "id", ids)
}

// GetEmptyArtistsAmong is the artists among the IDs without any song or album.
func GetEmptyArtistsAmong(ctx context.Context, ids []string) ([]models.Artist, error) {
	return getByIDs(ctx, model.Query[models.Artist]().DoesntHave("songs").DoesntHave("albums"), "id", ids)
}

func GetEmptyGenres(ctx context.Context) ([]models.Genre, error) {
	return model.Query[models.Genre]().DoesntHave("songs").Get(ctx)
}

// GetScannedFiles is the scan's files in the order it met them, only those of the given type when one is set.
func GetScannedFiles(ctx context.Context, scanID string, resultType *enums.ScanResultType) ([]models.ScannedFile, error) {
	query := model.Query[models.ScannedFile]().WhereEq("scan_id", scanID)
	if resultType != nil {
		query = query.WhereEq("type", string(*resultType))
	}

	return query.OrderBy("id").Get(ctx)
}

func FindFolderByHash(ctx context.Context, hash string) (*models.Folder, error) {
	return optional(model.Query[models.Folder]().WhereEq("hash", hash).First(ctx))
}

func FindFirstAdminInOrganization(ctx context.Context, organizationID string) (*models.User, error) {
	return optional(adminsInOrganization(organizationID).OrderBy("created_at").OrderBy("id").First(ctx))
}

// LockHeirOfUser finds the admin who inherits what the user leaves behind: the longest-serving other one in the
// organization who accepted their invitation and isn't leaving too. The lock keeps them from leaving meanwhile.
func LockHeirOfUser(ctx context.Context, user models.User) (*models.User, error) {
	return optional(adminsInOrganization(user.OrganizationID).
		WhereNe("id", user.ID).
		WhereNull("deletion_requested_at").
		WhereNull("invitation_token").
		OrderBy("created_at").
		OrderBy("id").
		LockForUpdate().
		First(ctx))
}

func adminsInOrganization(organizationID string) *model.Builder[models.User] {
	return model.Query[models.User]().
		WhereEq("organization_id", organizationID).
		WhereHas("roles", func(roles *model.Builder[models.Role]) *model.Builder[models.Role] {
			return roles.WhereEq("name", string(enums.RoleAdmin))
		})
}

func FindInstallSetting(ctx context.Context, key string) (*models.Setting, error) {
	return optional(model.Query[models.Setting]().WhereEq("key", key).WhereNull("organization_id").First(ctx))
}

// GetIDsOfScansInactiveSince is the scans that recorded nothing since then, left behind by a crash.
func GetIDsOfScansInactiveSince(ctx context.Context, since time.Time) ([]string, error) {
	active, err := model.Query[models.ScannedFile]().WhereGe("created_at", since).Distinct().Pluck[string](ctx, "scan_id")
	if err != nil {
		return nil, err
	}

	return model.Query[models.ScannedFile]().WhereNotIn("scan_id", active).Distinct().Pluck[string](ctx, "scan_id")
}
