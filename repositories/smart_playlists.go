package repositories

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
	"app/values"
)

// GetSongsOfSmartPlaylist is up to 500 songs matching the rules, leaving out the viewer's hidden songs, within the
// playlist's limit.
func GetSongsOfSmartPlaylist(ctx context.Context, viewer Viewer, playlist models.Playlist) ([]models.Song, error) {
	songs, err := songsMatchingRules(ctx, viewer, playlist).Scope(withSongDetails(viewer)).Get(ctx)

	return takeWithinTimeLimit(playlist, songs, func(song models.Song) float64 { return song.Length }), err
}

func GetSongLengthsOfSmartPlaylist(ctx context.Context, viewer Viewer, playlist models.Playlist) ([]SongLength, error) {
	songs, err := getSongLengths(ctx, songsMatchingRules(ctx, viewer, playlist))

	return takeWithinTimeLimit(playlist, songs, func(song SongLength) float64 { return song.Length }), err
}

func getLengthsInSmartPlaylist(ctx context.Context, viewer Viewer, playlist models.Playlist) ([]float64, error) {
	lengths, err := songsMatchingRules(ctx, viewer, playlist).Pluck[float64](ctx, "length")

	return takeWithinTimeLimit(playlist, lengths, func(length float64) float64 { return length }), err
}

func songsMatchingRules(ctx context.Context, viewer Viewer, playlist models.Playlist) *model.Builder[models.Song] {
	groups, _ := playlist.RuleGroups()
	limit, hasLimit := playlist.SmartPlaylistLimit()

	songLimit := listSizeLimit
	if count, ok := limit.SongCount(); ok && hasLimit {
		songLimit = int(min(count, listSizeLimit))
	}

	matcher := ruleMatcher{Viewer: viewer, now: date.Now(ctx), dialect: db.From(ctx).Dialect()}
	matching := unhiddenSongs(viewer).WhereGroup(matcher.matchingAnyGroup(groups))

	return orderSmartPlaylistSongs(viewer, matching, playlist.SmartOrder).Limit(songLimit)
}

// takeWithinTimeLimit keeps songs from the start of the list until the next one would run past the playlist's time
// limit, if it has one.
func takeWithinTimeLimit[T any](playlist models.Playlist, songs []T, lengthOf func(song T) float64) []T {
	limit, hasLimit := playlist.SmartPlaylistLimit()
	seconds, isTime := limit.Seconds()
	if !hasLimit || !isTime {
		return songs
	}

	total := 0.0
	for i, song := range songs {
		if total += lengthOf(song); total > seconds {
			return songs[:i]
		}
	}

	return songs
}

// orderSmartPlaylistSongs orders by title when the playlist has no order. A random order has no tie-breakers, so it
// reshuffles on every load.
func orderSmartPlaylistSongs(viewer Viewer, songs *model.Builder[models.Song], order *enums.SmartPlaylistOrder) *model.Builder[models.Song] {
	if order != nil {
		switch *order {
		case enums.OrderRandom:
			return songs.InRandomOrder()
		case enums.OrderMostPlayed:
			songs = songs.OrderBySubDesc(viewer.playCountOfSong())
		case enums.OrderLeastPlayed:
			songs = songs.OrderBySub(viewer.playCountOfSong())
		case enums.OrderRecentlyAdded:
			songs = songs.OrderByDesc("created_at")
		case enums.OrderRecentlyPlayed:
			songs = songs.OrderBySubDesc(viewer.isPlayedCount()).OrderBySubDesc(viewer.interactionWithSong("last_played_at"))
		case enums.OrderLeastRecentlyPlayed:
			songs = songs.OrderBySub(viewer.isPlayedCount()).OrderBySub(viewer.interactionWithSong("last_played_at"))
		case enums.OrderHighestRated:
			songs = songs.OrderBySubDesc(viewer.ratingOf[models.Song]("songs.id"))
		}
	}

	return songs.OrderBy("title_sort").OrderBy("id")
}

type ruleMatcher struct {
	Viewer
	now     time.Time
	dialect db.Dialect
}

func (matcher ruleMatcher) matchingAnyGroup(groups []values.SmartPlaylistRuleGroup) func(*model.Builder[models.Song]) *model.Builder[models.Song] {
	return func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
		for _, group := range groups {
			songs = songs.OrWhereGroup(func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
				for _, rule := range group.Rules {
					songs = songs.WhereGroup(matcher.matchingRule(rule))
				}

				return songs
			})
		}

		return songs
	}
}

func (matcher ruleMatcher) matchingRule(rule values.SmartPlaylistRule) func(*model.Builder[models.Song]) *model.Builder[models.Song] {
	return func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
		switch rule.Model {
		case enums.SmartFavorite:
			return whereRelated(songs, "favorites", rule.Flag() == (rule.Operator == enums.OperatorIs), ofUser[models.Favorite](matcher.User))
		case enums.SmartPlaylist:
			return whereExists(songs, matcher.entryInPlaylist(rule.Text(0)), rule.Operator == enums.OperatorIs)
		case enums.SmartTag:
			return whereExists(songs, matcher.tagOnSong(rule.Text(0)), rule.Operator == enums.OperatorIs)
		case enums.SmartRating:
			return compare(songs, operand{sub: matcher.ratingOf[models.Song]("songs.id")}, rule.Operator, rule.Comparands(matcher.now))
		case enums.SmartPlayCount:
			return compare(songs, operand{sub: matcher.playCountOfSong()}, rule.Operator, rule.Comparands(matcher.now))
		case enums.SmartGenre:
			return whereRelated(songs, "genres", !rule.Operator.IsNegative(), func(genres *model.Builder[models.Genre]) *model.Builder[models.Genre] {
				return matcher.compareText(genres, "genres.name", rule.Operator.Positive(), rule.Comparands(matcher.now))
			})
		}

		return matcher.matchingColumnRule(songs, rule)
	}
}

// matchingColumnRule also matches songs without a value when the rule says what the value isn't.
func (matcher ruleMatcher) matchingColumnRule(songs *model.Builder[models.Song], rule values.SmartPlaylistRule) *model.Builder[models.Song] {
	subject := matcher.subjectOfRule(rule.Model)
	operator, comparands := rule.NormalizedOperator(), rule.Comparands(matcher.now)

	if rule.Model.IsText() {
		songs = matcher.compareText(songs, subject.column, operator, comparands)
	} else {
		songs = compare(songs, subject, operator, comparands)
	}

	if operator.IsNegative() || operator == enums.OperatorNotInLast {
		songs = subject.orWhere(songs, "=", nil)
	}

	return songs
}

func (viewer Viewer) subjectOfRule(subject enums.SmartPlaylistModel) operand {
	switch subject {
	case enums.SmartAlbumName:
		return operand{column: "album_name"}
	case enums.SmartArtistName:
		return operand{column: "artist_name"}
	case enums.SmartLastPlayed:
		return operand{sub: viewer.interactionWithSong("last_played_at")}
	case enums.SmartUserID:
		return operand{sub: viewer.interactionWithSong("user_id")}
	default:
		return operand{column: string(subject)}
	}
}

func (matcher ruleMatcher) compareText[T any](rows *model.Builder[T], column string, operator enums.SmartPlaylistOperator, comparands []any) *model.Builder[T] {
	for i, comparand := range comparands {
		if text, ok := comparand.(string); ok {
			comparands[i] = strings.ToLower(text)
		}
	}

	subject := matcher.caseInsensitiveText(column, operator)
	if !operator.IsPartialMatch() {
		return compare(rows, subject, operator, comparands)
	}

	if operator == enums.OperatorNotContain {
		return subject.where(rows, "not like", likePattern(operator, comparands[0]))
	}

	return subject.where(rows, "like", likePattern(operator, comparands[0]))
}

// caseInsensitiveText leaves the column bare where its index can serve the comparison: MySQL's collations ignore
// case, as does LIKE on SQLite.
func (matcher ruleMatcher) caseInsensitiveText(column string, operator enums.SmartPlaylistOperator) operand {
	switch {
	case matcher.dialect == db.Postgres:
		return operand{expression: "LOWER(" + column + ")"}
	case matcher.dialect == db.SQLite && (operator == enums.OperatorIs || operator == enums.OperatorIsNot):
		return operand{expression: column + " COLLATE NOCASE"}
	default:
		return operand{column: column}
	}
}

func compare[T any](rows *model.Builder[T], subject operand, operator enums.SmartPlaylistOperator, comparands []any) *model.Builder[T] {
	switch operator {
	case enums.OperatorIs:
		return subject.where(rows, "=", comparands[0])
	case enums.OperatorIsNot:
		return subject.where(rows, "!=", comparands[0])
	case enums.OperatorIsGreaterThan:
		return subject.where(rows, ">", comparands[0])
	case enums.OperatorIsLessThan, enums.OperatorNotInLast:
		return subject.where(rows, "<", comparands[0])
	case enums.OperatorInLast:
		return subject.where(rows, ">=", comparands[0])
	case enums.OperatorIsBetween:
		return subject.where(subject.where(rows, ">=", comparands[0]), "<=", comparands[1])
	case enums.OperatorIsNotBetween:
		return subject.orWhere(subject.where(rows, "<", comparands[0]), ">", comparands[1])
	}

	return subject.whereLike(rows, operator, comparands[0])
}

func likePattern(operator enums.SmartPlaylistOperator, comparand any) string {
	pattern := fmt.Sprint(comparand)
	if operator != enums.OperatorBeginsWith {
		pattern = "%" + pattern
	}

	if operator != enums.OperatorEndsWith {
		pattern += "%"
	}

	return pattern
}

func (operand operand) whereLike[T any](rows *model.Builder[T], operator enums.SmartPlaylistOperator, comparand any) *model.Builder[T] {
	pattern := likePattern(operator, comparand)
	negated := operator == enums.OperatorNotContain

	switch {
	case operand.sub != nil && negated:
		return rows.WhereSub(operand.sub, "not like", pattern)
	case operand.sub != nil:
		return rows.WhereSub(operand.sub, "like", pattern)
	case negated:
		return rows.WhereNotLike(operand.column, pattern, false)
	default:
		return rows.WhereLike(operand.column, pattern, false)
	}
}

func whereRelated[R any](songs *model.Builder[models.Song], relation string, wanted bool, filter func(*model.Builder[R]) *model.Builder[R]) *model.Builder[models.Song] {
	if wanted {
		return songs.HasWhere(relation, filter)
	}

	return songs.DoesntHaveWhere(relation, filter)
}

func whereExists(songs *model.Builder[models.Song], sub *db.Query, wanted bool) *model.Builder[models.Song] {
	if wanted {
		return songs.WhereExists(sub)
	}

	return songs.WhereNotExists(sub)
}

// entryInPlaylist counts only playlists the viewer owns, or collaborates on in Koel Plus. Smart playlists have no
// entries, so they never match.
func (viewer Viewer) entryInPlaylist(playlistID string) *db.Query {
	return db.Table("playlist_song").
		Join("playlist_user", "playlist_user.playlist_id", "=", "playlist_song.playlist_id").
		WhereColumn("playlist_song.song_id", "=", "songs.id").
		WhereEq("playlist_song.playlist_id", playlistID).
		WhereEq("playlist_user.user_id", viewer.ID).
		When(!viewer.IsPlus, func(entries *db.Query) *db.Query {
			return entries.WhereEq("playlist_user.role", enums.PlaylistOwner)
		})
}

// tagOnSong counts only the viewer's own tag, on the song, its album or its artist.
func (viewer Viewer) tagOnSong(tagID string) *db.Query {
	return db.Table("tags as scoped_tags").
		WhereEq("scoped_tags.id", tagID).
		WhereEq("scoped_tags.user_id", viewer.ID).
		WhereGroup(func(taggables *db.Query) *db.Query {
			return taggables.
				WhereExists(taggedThrough("song_tag", "song_id", "songs.id")).
				OrWhereGroup(func(taggables *db.Query) *db.Query {
					return taggables.WhereExists(taggedThrough("album_tag", "album_id", "songs.album_id"))
				}).
				OrWhereGroup(func(taggables *db.Query) *db.Query {
					return taggables.WhereExists(taggedThrough("artist_tag", "artist_id", "songs.artist_id"))
				})
		})
}

func taggedThrough(table, column, songColumn string) *db.Query {
	return db.Table(table).
		WhereColumn(table+".tag_id", "=", "scoped_tags.id").
		WhereColumn(table+"."+column, "=", songColumn)
}

// interactionWithSong reads the viewer's latest interaction with the song, as nothing keeps a user from having two.
func (viewer Viewer) interactionWithSong(column string) *db.Query {
	return viewer.interactionsWithSong().Select("interactions." + column).OrderByDesc("interactions.id").Limit(1)
}

// playCountOfSong is how often the viewer played the song, with a song never played counting as 0.
func (viewer Viewer) playCountOfSong() *db.Query {
	return viewer.interactionsWithSong().SelectRaw("COALESCE(MAX(interactions.play_count), 0)")
}

// isPlayedCount is 0 for a song without a last play, which every database then sorts on the same side.
func (viewer Viewer) isPlayedCount() *db.Query {
	return viewer.interactionsWithSong().SelectRaw("COUNT(DISTINCT interactions.song_id)").WhereNotNull("interactions.last_played_at")
}

func (viewer Viewer) interactionsWithSong() *db.Query {
	return db.Table("interactions").
		WhereColumn("interactions.song_id", "=", "songs.id").
		WhereEq("interactions.user_id", viewer.ID)
}
