package repositories

import (
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// SongSort is what song lists can be sorted by.
type SongSort int

const (
	SortSongsByTitle SongSort = iota
	SortSongsByTrack
	SortSongsByLength
	SortSongsByYear
	SortSongsByCreatedAt
	SortSongsByArtistName
	SortSongsByAlbumName
	SortSongsByPodcastTitle
	SortSongsByPodcastAuthor
	SortSongsByGenre
	SortSongsByRating
	SortSongsByFavorite
)

var songSorts = map[string]SongSort{
	"title":               SortSongsByTitle,
	"songs.title":         SortSongsByTitle,
	"songs.title_sort":    SortSongsByTitle,
	"track":               SortSongsByTrack,
	"songs.track":         SortSongsByTrack,
	"length":              SortSongsByLength,
	"songs.length":        SortSongsByLength,
	"year":                SortSongsByYear,
	"songs.year":          SortSongsByYear,
	"created_at":          SortSongsByCreatedAt,
	"songs.created_at":    SortSongsByCreatedAt,
	"artist_name":         SortSongsByArtistName,
	"songs.artist_name":   SortSongsByArtistName,
	"album_name":          SortSongsByAlbumName,
	"songs.album_name":    SortSongsByAlbumName,
	"podcast_title":       SortSongsByPodcastTitle,
	"podcasts.title":      SortSongsByPodcastTitle,
	"podcast_author":      SortSongsByPodcastAuthor,
	"podcasts.author":     SortSongsByPodcastAuthor,
	"genre":               SortSongsByGenre,
	"genres.name":         SortSongsByGenre,
	"rating":              SortSongsByRating,
	"user_ratings.rating": SortSongsByRating,
	"favorite":            SortSongsByFavorite,
}

// ParseSongSorts reads sorts separated by commas, or reports false when one is unknown.
func ParseSongSorts(names string) ([]SongSort, bool) {
	var sorts []SongSort
	for name := range strings.SplitSeq(names, ",") {
		sort, ok := songSorts[name]
		if !ok {
			return nil, false
		}
		sorts = append(sorts, sort)
	}

	return sorts, true
}

func (viewer Viewer) songSortKeys(sorts []SongSort, direction db.Direction) []sortKey[models.Song] {
	var keys []sortKey[models.Song]
	for _, sort := range sorts {
		keys = append(keys, viewer.keysOfSongSort(sort, direction)...)
	}

	return keys
}

// keysOfSongSort is the sort's own key, then what breaks its ties.
func (viewer Viewer) keysOfSongSort(sort SongSort, direction db.Direction) []sortKey[models.Song] {
	byTitle := songKeyTitle(db.Asc)
	byPlaceOnAlbum := []sortKey[models.Song]{songKeyDisc(db.Asc), songKeyTrack(db.Asc), byTitle}

	switch sort {
	case SortSongsByTrack:
		return []sortKey[models.Song]{songKeyDisc(direction), songKeyTrack(direction), byTitle}
	case SortSongsByLength:
		return []sortKey[models.Song]{sortByColumn("length", direction, func(song models.Song) any { return song.Length })}
	case SortSongsByYear:
		return []sortKey[models.Song]{sortByNullableColumn("year", direction, func(song models.Song) any { return valueOrNil(song.Year) })}
	case SortSongsByCreatedAt:
		return []sortKey[models.Song]{sortByNullableColumn("created_at", direction, func(song models.Song) any { return valueOrNil(song.CreatedAt) })}
	case SortSongsByArtistName:
		return slices.Concat([]sortKey[models.Song]{
			sortByNullableColumn("artist_name", direction, func(song models.Song) any { return valueOrNil(song.ArtistName) }),
			songKeyAlbumName(db.Asc),
		}, byPlaceOnAlbum)
	case SortSongsByAlbumName:
		return slices.Concat([]sortKey[models.Song]{
			songKeyAlbumName(direction),
			sortByNullableColumn("album_id", db.Asc, func(song models.Song) any { return valueOrNil(song.AlbumID) }),
		}, byPlaceOnAlbum)
	case SortSongsByPodcastTitle:
		return []sortKey[models.Song]{songKeyPodcast("title", direction)}
	case SortSongsByPodcastAuthor:
		return []sortKey[models.Song]{songKeyPodcast("author", direction)}
	case SortSongsByGenre:
		return []sortKey[models.Song]{songKeyGenre(direction), byTitle}
	case SortSongsByRating:
		return []sortKey[models.Song]{
			sortBySub("rating", viewer.ratingOf[models.Song]("songs.id"), direction, func(song models.Song) any { return song.Rating() }),
			byTitle,
		}
	case SortSongsByFavorite:
		return []sortKey[models.Song]{
			sortBySub("favorite", viewer.favoriteCountOf[models.Song]("songs.id"), direction, func(song models.Song) any { return len(song.Favorites) }),
		}
	default:
		return []sortKey[models.Song]{songKeyTitle(direction)}
	}
}

func songKeyTitle(direction db.Direction) sortKey[models.Song] {
	return sortByColumn("title_sort", direction, func(song models.Song) any { return song.TitleSort })
}

func songKeyDisc(direction db.Direction) sortKey[models.Song] {
	return sortByColumn("disc", direction, func(song models.Song) any { return song.Disc })
}

func songKeyTrack(direction db.Direction) sortKey[models.Song] {
	return sortByNullableColumn("track", direction, func(song models.Song) any { return valueOrNil(song.Track) })
}

func songKeyAlbumName(direction db.Direction) sortKey[models.Song] {
	return sortByNullableColumn("album_name", direction, func(song models.Song) any { return valueOrNil(song.AlbumName) })
}

func songKeyPodcast(column string, direction db.Direction) sortKey[models.Song] {
	podcast := db.Table("podcasts").Select("podcasts."+column).WhereColumn("podcasts.id", "=", "songs.podcast_id")
	key := sortBySub("podcast_"+column, podcast, direction, func(models.Song) any { return nil })
	key.nullable = true

	return key
}

// songKeyGenre lets the database pick the first genre, as its collation may order names unlike Go does.
func songKeyGenre(direction db.Direction) sortKey[models.Song] {
	key := sortBySub("genre", firstGenreNameOfSong(), direction, func(song models.Song) any {
		if song.FirstGenreName == nil {
			return ""
		}

		return *song.FirstGenreName
	})
	key.load = func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
		return songs.WithMin("genres", "name")
	}

	return key
}

func firstGenreNameOfSong() *db.Query {
	return db.Table("genres").
		SelectRaw("COALESCE(MIN(genres.name), '')").
		Join("genre_song", "genre_song.genre_id", "=", "genres.id").
		WhereColumn("genre_song.song_id", "=", "songs.id")
}

// ratingOf is the viewer's rating of a T, with an unrated one counting as 0.
func (viewer Viewer) ratingOf[T any](idColumn string) *db.Query {
	return db.Table("ratings").
		SelectRaw("COALESCE(MAX(ratings.rating), 0)").
		WhereEq("ratings.rateable_type", model.MorphName[T]()).
		WhereColumn("ratings.rateable_id", "=", idColumn).
		WhereEq("ratings.user_id", viewer.ID)
}

// favoriteCountOf is 1 for a T the viewer marked as a favorite, and 0 for any other.
func (viewer Viewer) favoriteCountOf[T any](idColumn string) *db.Query {
	return viewer.favoriteOf[T](idColumn).SelectRaw("COUNT(*)")
}

func (viewer Viewer) favoriteOf[T any](idColumn string) *db.Query {
	return db.Table("favorites").
		WhereEq("favorites.favoriteable_type", model.MorphName[T]()).
		WhereColumn("favorites.favoriteable_id", "=", idColumn).
		WhereEq("favorites.user_id", viewer.ID)
}

func valueOrNil[V any](value *V) any {
	if value == nil {
		return nil
	}

	return *value
}
