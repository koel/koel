package library

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/maruel/natural"
	"go.laravel.com/cache"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/support"
)

var errSongCreatedMeanwhile = errors.New("another scan created the song")

// CreateOrUpdateSongFromScan writes what the file says to its song. An existing song keeps the tags the scan
// ignores, its owner and its visibility.
func CreateOrUpdateSongFromScan(ctx context.Context, info ScanInformation, config ScanConfiguration) (models.Song, error) {
	song, err := createOrUpdateSong(ctx, info, config)
	if errors.Is(err, errSongCreatedMeanwhile) {
		return createOrUpdateSong(ctx, info, config)
	}

	return song, err
}

func createOrUpdateSong(ctx context.Context, info ScanInformation, config ScanConfiguration) (models.Song, error) {
	existing, err := repositories.FindSongByPath(ctx, info.Path)
	if err != nil {
		return models.Song{}, err
	}

	if existing != nil && existing.Mtime == info.Mtime && !config.Force {
		return *existing, nil
	}

	keeps := func(tag enums.ScanTag) bool { return existing != nil && config.IgnoresTag(tag) }

	var song models.Song
	var album models.Album
	err = retryConflicts(ctx, func() error {
		var err error
		song, album, err = writeScannedSongOnAlbum(ctx, existing, info, config, keeps)

		return err
	})
	if err != nil {
		return models.Song{}, err
	}

	// Storing a cover takes long, and a new album without songs may be pruned meanwhile.
	if !config.IgnoresTag(enums.TagCover) {
		if err := setMissingAlbumCoverFromScan(ctx, &album, info); err != nil {
			return models.Song{}, err
		}
	}

	if !keeps(enums.TagGenre) && genresChanged(existing, info.Genre) {
		if err := writeGenres(ctx, &song, info.Genre); err != nil {
			return models.Song{}, err
		}
	}

	if song.TrackLabel != nil && !keeps(enums.TagTrack) {
		if err := numberLabeledTracksInLabelOrder(ctx, album.ID, song.Disc); err != nil {
			return models.Song{}, err
		}
	}

	if err := setAlbumYearIfMissing(ctx, album, song.Year); err != nil {
		return models.Song{}, err
	}

	if config.ExtractsFolderStructure {
		if err := MaybeCreateFolderStructureForSong(ctx, &song); err != nil {
			return models.Song{}, err
		}
	}

	return song, nil
}

func writeScannedSongOnAlbum(
	ctx context.Context,
	existing *models.Song,
	info ScanInformation,
	config ScanConfiguration,
	keeps func(enums.ScanTag) bool,
) (models.Song, models.Album, error) {
	artist, album, err := writeScannedArtistAndAlbum(ctx, existing, info, config, keeps)
	if err != nil {
		return models.Song{}, models.Album{}, err
	}

	values := scannedSongValues(info, keeps, existing)
	values["album_id"] = album.ID
	values["artist_id"] = artist.ID
	values["album_name"] = album.Name()
	values["artist_name"] = artist.Name()

	song, err := writeScannedSong(ctx, existing, values, info, config)

	return song, album, err
}

func writeScannedArtistAndAlbum(
	ctx context.Context,
	existing *models.Song,
	info ScanInformation,
	config ScanConfiguration,
	keeps func(enums.ScanTag) bool,
) (models.Artist, models.Album, error) {
	ownerID := libraryOwnerID(existing, config)
	artistName, albumArtistName, albumName := resolveArtistAndAlbumNames(info, keeps, existing)

	artist, err := GetOrCreateArtist(ctx, ownerID, strings.TrimSpace(artistName))
	if err != nil {
		return models.Artist{}, models.Album{}, err
	}

	albumArtist := artist
	if albumArtistName != "" {
		if albumArtist, err = GetOrCreateArtist(ctx, ownerID, strings.TrimSpace(albumArtistName)); err != nil {
			return models.Artist{}, models.Album{}, err
		}
	}

	album, err := GetOrCreateAlbum(ctx, albumArtist, albumName)
	if err != nil {
		return models.Artist{}, models.Album{}, err
	}

	if err := fillMBIDs(ctx, info, keeps, &artist, &albumArtist, &album); err != nil {
		return models.Artist{}, models.Album{}, err
	}

	return artist, album, nil
}

func libraryOwnerID(existing *models.Song, config ScanConfiguration) int64 {
	if existing != nil && existing.OwnerID != nil {
		return *existing.OwnerID
	}

	return config.Owner.ID
}

func resolveArtistAndAlbumNames(
	info ScanInformation,
	keeps func(enums.ScanTag) bool,
	existing *models.Song,
) (artistName, albumArtistName, albumName string) {
	artistName, albumArtistName, albumName = info.ArtistName, info.AlbumArtistName, info.AlbumName
	if keeps(enums.TagArtist) {
		artistName = artistNameOf(existing.Artist)
	}

	if keeps(enums.TagAlbumArtist) {
		albumArtistName = ""
		if existing.Album != nil {
			albumArtistName = artistNameOf(existing.Album.Artist)
		}
	}

	if keeps(enums.TagAlbum) {
		albumName = ""
		if existing.Album != nil {
			albumName = existing.Album.Name()
		}
	}

	return artistName, albumArtistName, albumName
}

func artistNameOf(artist *models.Artist) string {
	if artist == nil {
		return ""
	}

	return artist.Name()
}

func fillMBIDs(
	ctx context.Context,
	info ScanInformation,
	keeps func(enums.ScanTag) bool,
	artist, albumArtist *models.Artist,
	album *models.Album,
) error {
	if !keeps(enums.TagArtist) {
		if err := setArtistMBIDIfMissing(ctx, artist, info.ArtistMBID); err != nil {
			return err
		}
	}

	if !keeps(enums.TagAlbumArtist) {
		if err := setArtistMBIDIfMissing(ctx, albumArtist, info.AlbumArtistMBID); err != nil {
			return err
		}
	}

	if keeps(enums.TagAlbum) {
		return nil
	}

	return setAlbumMBIDIfMissing(ctx, album, info.AlbumMBID)
}

func scannedSongValues(info ScanInformation, keeps func(enums.ScanTag) bool, existing *models.Song) map[string]any {
	titleForSort := info.Title
	if keeps(enums.TagTitle) {
		titleForSort = existing.Title()
	}

	titleSort := support.SortTitle(titleForSort)
	if info.TitleSort != nil {
		titleSort = *info.TitleSort
	}

	all := []struct {
		tag    enums.ScanTag
		column string
		value  any
	}{
		{enums.TagTitle, "title", info.Title},
		{enums.TagTitleSort, "title_sort", titleSort},
		{enums.TagMBID, "mbid", info.MBID},
		{enums.TagTrack, "track", info.Track},
		{enums.TagDisc, "disc", info.Disc},
		{enums.TagYear, "year", info.Year},
		{enums.TagLyrics, "lyrics", info.Lyrics},
		{enums.TagLength, "length", info.Length},
		{enums.TagPath, "path", info.Path},
		{enums.TagMtime, "mtime", info.Mtime},
		{enums.TagMimeType, "mime_type", info.MimeType},
		{enums.TagFileSize, "file_size", info.FileSize},
	}

	values := map[string]any{}
	for _, field := range all {
		if !keeps(field.tag) {
			values[field.column] = field.value
		}
	}

	if !keeps(enums.TagHash) && (info.Hash != nil || fileChanged(existing, info)) {
		values["hash"] = info.Hash
	}

	if !keeps(enums.TagTrack) && !keeps(enums.TagTrackLabel) {
		values["track_label"] = info.TrackLabel
	}

	return values
}

func fileChanged(existing *models.Song, info ScanInformation) bool {
	return existing == nil ||
		existing.Mtime != info.Mtime ||
		(existing.FileSize != nil && *existing.FileSize != info.FileSize)
}

// StoreMissingHash hashes the file of a song that a scan added.
func StoreMissingHash(ctx context.Context, song *models.Song) error {
	hash, err := hashFile(song.Path)
	if err != nil {
		return err
	}

	song.Hash = &hash
	_, err = model.Query[models.Song]().WhereEq("id", song.ID).Update(ctx, map[string]any{"hash": hash})

	return err
}

func writeScannedSong(
	ctx context.Context,
	existing *models.Song,
	values map[string]any,
	info ScanInformation,
	config ScanConfiguration,
) (models.Song, error) {
	if existing != nil {
		song := *existing

		return song, model.Update(ctx, &song, values)
	}

	song := models.Song{
		StoredTitle:  info.Title,
		TitleSort:    values["title_sort"].(string),
		StoredLyrics: info.Lyrics,
		Length:       info.Length,
		Path:         info.Path,
		Mtime:        info.Mtime,
		MimeType:     &info.MimeType,
		OwnerID:      &config.Owner.ID,
		IsPublic:     config.MakesPublic,
		Track:        &info.Track,
		TrackLabel:   info.TrackLabel,
		Disc:         info.Disc,
		Year:         info.Year,
		MBID:         info.MBID,
		FileSize:     &info.FileSize,
		Hash:         info.Hash,
		ArtistID:     new(values["artist_id"].(string)),
		ArtistName:   new(values["artist_name"].(string)),
		AlbumID:      new(values["album_id"].(string)),
		AlbumName:    new(values["album_name"].(string)),
	}
	if info.Storage != enums.LocalStorage {
		song.Storage = &info.Storage
	}

	return song, createSongOnce(ctx, &song)
}

// createSongOnce looks again under the lock, so scans that find a new file at the same moment make one song.
func createSongOnce(ctx context.Context, song *models.Song) error {
	lock := cache.Lock("song:create:"+support.SimpleHash(song.Path), creationLockTime)

	return whileHolding(ctx, lock, creationLockTime, func(ctx context.Context) error {
		existing, err := repositories.FindSongByPath(ctx, song.Path)
		if err != nil {
			return err
		}

		if existing != nil {
			return errSongCreatedMeanwhile
		}

		return model.Create(ctx, song)
	})
}

func genresChanged(existing *models.Song, genres string) bool {
	if existing == nil {
		return strings.TrimSpace(genres) != ""
	}

	return !existing.GenreEqualsTo(genres)
}

// setAlbumYearIfMissing saves no more than the year, since the album may have got its small cover since it was loaded.
func setAlbumYearIfMissing(ctx context.Context, album models.Album, year *int64) error {
	if album.Year != nil || year == nil {
		return nil
	}

	_, err := model.Query[models.Album]().WhereEq("id", album.ID).WhereNull("year").Update(ctx, map[string]any{"year": *year})

	return err
}

// numberLabeledTracksInLabelOrder makes "A1", "A2", "B1" tracks 1, 2 and 3.
func numberLabeledTracksInLabelOrder(ctx context.Context, albumID string, disc int64) error {
	tracks, err := repositories.GetLabeledTracksOnDisc(ctx, albumID, disc)
	if err != nil {
		return err
	}

	slices.SortStableFunc(tracks, func(first, second models.Song) int {
		return natural.Compare(strings.ToLower(*first.TrackLabel), strings.ToLower(*second.TrackLabel))
	})

	for i := range tracks {
		if err := model.Update(ctx, &tracks[i], map[string]any{"track": int64(i + 1)}); err != nil {
			return err
		}
	}

	return nil
}
