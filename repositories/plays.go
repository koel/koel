package repositories

import (
	"context"
	"maps"
	"slices"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/values"
)

const (
	topArtistAndAlbumCount = 10
	topSongAndGenreCount   = 12

	sumOfListeningTime = "COALESCE(SUM(songs.length), 0) AS listening_time"
	hourLayout         = "2006-01-02T15:00:00Z"
)

// GetListeningSummary sums up the plays from since on and before until. Either is open when zero.
func GetListeningSummary(ctx context.Context, user models.User, since, until time.Time) (values.ListeningSummary, error) {
	plays := playsOfSongs(user, since)
	if !until.IsZero() {
		plays = plays.WhereLt("plays.played_at", until)
	}

	return plays.
		SelectRaw("COUNT(*) AS plays, " + sumOfListeningTime + ", COUNT(DISTINCT plays.song_id) AS song_count, " +
			"COUNT(DISTINCT songs.artist_id) AS artist_count").
		First[values.ListeningSummary](ctx)
}

// GetMostPlayedSongIDs is the songs the user played since then, most played first.
func GetMostPlayedSongIDs(ctx context.Context, user models.User, since time.Time) ([]values.RankedPlays, error) {
	return playsOf(user, since).
		GroupBy("plays.song_id").
		Select("plays.song_id").
		SelectRaw("COUNT(*) AS plays").
		OrderByRaw("COUNT(*) DESC").
		OrderBy("plays.song_id").
		Limit(topSongAndGenreCount).
		Get[values.RankedPlays](ctx)
}

func GetMostListenedArtistIDs(ctx context.Context, user models.User, since time.Time) ([]values.RankedListeningTime, error) {
	return getIDsByListeningTime(ctx, user, since, "songs.artist_id")
}

func GetMostListenedAlbumIDs(ctx context.Context, user models.User, since time.Time) ([]values.RankedListeningTime, error) {
	return getIDsByListeningTime(ctx, user, since, "songs.album_id")
}

func getIDsByListeningTime(ctx context.Context, user models.User, since time.Time, column string) ([]values.RankedListeningTime, error) {
	return playsOfSongs(user, since).
		WhereNotNull(column).
		GroupBy(column).
		Select(column + " as ranked_id").
		SelectRaw(sumOfListeningTime).
		OrderByDesc("listening_time").
		OrderBy(column).
		Limit(topArtistAndAlbumCount).
		Get[values.RankedListeningTime](ctx)
}

// GetMostListenedAlbumCovers is the cover of the album the user listened to longest, by artist ID.
func GetMostListenedAlbumCovers(ctx context.Context, user models.User, since time.Time, artistIDs []string) (map[string]string, error) {
	rows, err := playsOfSongs(user, since).
		Join("albums", "albums.id", "=", "songs.album_id").
		WhereIn("songs.artist_id", artistIDs).
		WhereNe("albums.cover", "").
		GroupBy("songs.artist_id", "albums.id", "albums.cover").
		Select("songs.artist_id", "albums.cover").
		SelectRaw(sumOfListeningTime).
		OrderByDesc("listening_time").
		OrderBy("albums.id").
		Get[struct {
		ArtistID      string
		Cover         string
		ListeningTime float64
	}](ctx)
	if err != nil {
		return nil, err
	}

	covers := make(map[string]string, len(artistIDs))
	for _, row := range rows {
		if _, known := covers[row.ArtistID]; !known {
			covers[row.ArtistID] = row.Cover
		}
	}

	return covers, nil
}

func GetMostListenedGenres(ctx context.Context, user models.User, since time.Time) ([]values.GenreListeningTime, error) {
	playCounts := playsOf(user, since).
		GroupBy("plays.song_id").
		Select("plays.song_id").
		SelectRaw("COUNT(*) AS play_count")

	return db.TableSub(playCounts, "song_plays").
		Join("songs", "songs.id", "=", "song_plays.song_id").
		Join("genre_song", "genre_song.song_id", "=", "song_plays.song_id").
		Join("genres", "genres.id", "=", "genre_song.genre_id").
		GroupBy("genres.public_id", "genres.name").
		Select("genres.public_id", "genres.name").
		SelectRaw("COALESCE(SUM(songs.length * song_plays.play_count), 0) AS listening_time").
		OrderByDesc("listening_time").
		OrderBy("genres.name").
		Limit(topSongAndGenreCount).
		Get[values.GenreListeningTime](ctx)
}

// GetHourlyListening groups the plays by hour itself, since SQL has no portable way to cut a time down to its hour.
func GetHourlyListening(ctx context.Context, user models.User, since time.Time) ([]values.HourListening, error) {
	plays, err := playsOfSongs(user, since).
		Select("plays.played_at", "songs.length").
		Get[struct {
		PlayedAt time.Time
		Length   float64
	}](ctx)
	if err != nil {
		return nil, err
	}

	byHour := map[string]*values.HourListening{}
	for _, play := range plays {
		hour := play.PlayedAt.UTC().Format(hourLayout)
		if byHour[hour] == nil {
			byHour[hour] = &values.HourListening{Hour: hour}
		}
		byHour[hour].Plays++
		byHour[hour].ListeningTime += play.Length
	}

	hourly := make([]values.HourListening, 0, len(byHour))
	for _, hour := range slices.Sorted(maps.Keys(byHour)) {
		hourly = append(hourly, *byHour[hour])
	}

	return hourly, nil
}

// GetPlayedHours is the hours of UTC in which the user ever played something, in order.
func GetPlayedHours(ctx context.Context, user models.User) ([]time.Time, error) {
	playedAt, err := playsOf(user, time.Time{}).OrderBy("plays.played_at").Pluck[time.Time](ctx, "plays.played_at")
	if err != nil {
		return nil, err
	}

	for i := range playedAt {
		playedAt[i] = playedAt[i].UTC().Truncate(time.Hour)
	}

	return slices.CompactFunc(playedAt, time.Time.Equal), nil
}

func CountSongsFirstPlayedSince(ctx context.Context, user models.User, since time.Time) (int, error) {
	return countFirstPlayedSince(ctx, user, since, "songs.id")
}

func CountArtistsFirstPlayedSince(ctx context.Context, user models.User, since time.Time) (int, error) {
	return countFirstPlayedSince(ctx, user, since, "songs.artist_id")
}

func countFirstPlayedSince(ctx context.Context, user models.User, since time.Time, column string) (int, error) {
	firstPlays := playsOfSongs(user, time.Time{}).
		WhereNotNull(column).
		GroupBy(column).
		SelectRaw("MIN(plays.played_at) AS first_played_at")

	return db.TableSub(firstPlays, "first_plays").WhereGe("first_played_at", since).Count(ctx)
}

func playsOfSongs(user models.User, since time.Time) *db.Query {
	return playsOf(user, since).Join("songs", "songs.id", "=", "plays.song_id")
}

// playsOf is the user's plays since then, or all of them when since is zero.
func playsOf(user models.User, since time.Time) *db.Query {
	plays := db.Table("plays").WhereEq("plays.user_id", user.ID)
	if since.IsZero() {
		return plays
	}

	return plays.WhereGe("plays.played_at", since)
}
