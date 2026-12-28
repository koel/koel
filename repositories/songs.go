package repositories

import (
	"context"
	"encoding/json/jsontext"
	"iter"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/enums"
	"app/models"
)

const (
	listSizeLimit               = 500
	songsPerPage                = 50
	genrelessRandomWindowFactor = 20
)

// PaginateSongs is a page of the viewer's songs, sorted by each of the sorts in turn.
func PaginateSongs(ctx context.Context, viewer Viewer, sorts []SongSort, direction db.Direction, request PageRequest) (Page[models.Song], error) {
	return paginateSongs(ctx, viewer, viewerSongs(viewer), sorts, direction, request)
}

// PaginateSongsInGenre is a page of the viewer's songs in the genre, or without a genre when it is nil.
func PaginateSongsInGenre(ctx context.Context, viewer Viewer, genre *models.Genre, sorts []SongSort, direction db.Direction, request PageRequest) (Page[models.Song], error) {
	return paginateSongs(ctx, viewer, viewerSongs(viewer).Scope(inGenre(genre)), sorts, direction, request)
}

func paginateSongs(ctx context.Context, viewer Viewer, songs *model.Builder[models.Song], sorts []SongSort, direction db.Direction, request PageRequest) (Page[models.Song], error) {
	keys := songSortKeys(viewer, sorts, direction)

	return paginate(ctx, songs.Scope(withSongDetails(viewer)), keys, func(song models.Song) any { return song.ID }, request, songsPerPage)
}

// SongLength is all a playlist radio holds of each song while it plays a loop.
type SongLength struct {
	ID     string
	Length float64
}

func getSongLengths(ctx context.Context, songs *model.Builder[models.Song]) ([]SongLength, error) {
	return songs.Select("id", "length").Get[SongLength](ctx)
}

func FindSong(ctx context.Context, id string) (models.Song, error) {
	return model.Query[models.Song]().Find(ctx, id)
}

func CountSongsWithoutPreview(ctx context.Context) (int, error) {
	return songsWithoutPreview().Count(ctx)
}

func LazyGetSongsWithoutPreview(ctx context.Context) iter.Seq2[models.Song, error] {
	return songsWithoutPreview().LazyByID(ctx, 500)
}

func songsWithoutPreview() *model.Builder[models.Song] {
	previews := db.Table("transcodes").
		WhereColumn("transcodes.song_id", "=", "songs.id").
		WhereEq("transcodes.is_preview", true)

	return model.Query[models.Song]().WhereNull("podcast_id").WhereNotExists(previews)
}

func GetSongForViewer(ctx context.Context, viewer Viewer, id string) (models.Song, error) {
	return playablesWithDetails(viewer).Find(ctx, id)
}

// FindSongForViewer is nil for a song the viewer may not access.
func FindSongForViewer(ctx context.Context, viewer Viewer, id string) (*models.Song, error) {
	return optional(GetSongForViewer(ctx, viewer, id))
}

// SearchSongsByLyrics needs the whole phrase on SQLite, every word of it on PostgreSQL, and any word on MySQL and
// MariaDB, which have the best matches first.
func SearchSongsByLyrics(ctx context.Context, viewer Viewer, phrase string, limit int) ([]models.Song, error) {
	songs := songsWithDetails(viewer)
	if db.From(ctx).Dialect() == db.SQLite {
		songs = songs.WhereLike("lyrics", "%"+phrase+"%", false)
	} else {
		terms := db.FullText{Columns: []string{"lyrics"}, Terms: phrase}
		songs = songs.WhereFullText(terms).OrderByRelevance(terms)
	}

	return songs.OrderBy("title").OrderBy("id").Limit(limit).Get(ctx)
}

// GetSongsInGenre is the viewer's songs in the genre, or without a genre when it is nil, by title or at random.
func GetSongsInGenre(ctx context.Context, viewer Viewer, genre *models.Genre, limit int, random bool) ([]models.Song, error) {
	if !random {
		return songsWithDetails(viewer).
			Scope(inGenre(genre)).
			OrderBy("title_sort").
			OrderBy("id").
			Limit(limit).
			Get(ctx)
	}

	ids, err := pickRandomSongIDsInGenre(ctx, viewer, genre, limit)
	if err != nil {
		return nil, err
	}

	return GetSongsInOrder(ctx, viewer, ids)
}

// pickRandomSongIDsInGenre takes songs without a genre from a random window of all songs, which is fast, and sorts
// every candidate at random only when the window holds too few.
func pickRandomSongIDsInGenre(ctx context.Context, viewer Viewer, genre *models.Genre, limit int) ([]string, error) {
	if genre == nil {
		ids, err := sampleGenrelessSongIDs(ctx, viewer, limit)
		if len(ids) == limit || err != nil {
			return ids, err
		}
	}

	return unhiddenSongs(viewer).Scope(inGenre(genre)).InRandomOrder().Limit(limit).Pluck[string](ctx, "id")
}

func sampleGenrelessSongIDs(ctx context.Context, viewer Viewer, limit int) ([]string, error) {
	window, err := sampleSongIDs(ctx, unhiddenSongs(viewer), limit*genrelessRandomWindowFactor)
	if err != nil {
		return nil, err
	}

	var ids []string
	for chunk := range slices.Chunk(window, idsPerQuery) {
		genreless, err := model.Query[models.Song]().WhereIn("id", chunk).Scope(inGenre(nil)).Pluck[string](ctx, "id")
		if err != nil {
			return nil, err
		}

		if ids = append(ids, genreless...); len(ids) >= limit {
			break
		}
	}
	shuffle(ids)

	return ids[:min(len(ids), limit)], nil
}

// GetSongsForQueue is the first songs of the viewer's library in the given order, leaving out hidden ones.
func GetSongsForQueue(ctx context.Context, viewer Viewer, sorts []SongSort, direction db.Direction, limit int) ([]models.Song, error) {
	songs := unhiddenSongs(viewer).Scope(withSongDetails(viewer))

	return orderByKeys(songs, songSortKeys(viewer, sorts, direction)).OrderBy("id").Limit(limit).Get(ctx)
}

// GetSongsInWindow is in the order of the IDs, for clients that copy the whole library.
func GetSongsInWindow(ctx context.Context, viewer Viewer, window Window) ([]models.Song, error) {
	ids, err := getIDsInWindow(ctx, viewerSongs(viewer).Select("id"), "songs.id", window)
	if err != nil {
		return nil, err
	}

	return GetSongsInOrder(ctx, viewer, ids)
}

func GetSongsInGenreInWindow(ctx context.Context, viewer Viewer, genre models.Genre, window Window) ([]models.Song, error) {
	songs := viewerSongs(viewer).Scope(inGenre(&genre)).OrderBy("title_sort").Select("id")
	ids, err := getIDsInWindow(ctx, songs, "songs.id", window)
	if err != nil {
		return nil, err
	}

	return GetSongsInOrder(ctx, viewer, ids)
}

// FindSongByArtistAndTitle matches the exact names, or only the one that isn't empty.
func FindSongByArtistAndTitle(ctx context.Context, viewer Viewer, artistName, title string) (*models.Song, error) {
	if artistName == "" && title == "" {
		return nil, nil
	}

	songs := viewerSongs(viewer)
	if title != "" {
		songs = songs.WhereEq("title", title)
	}
	if artistName != "" {
		songs = songs.WhereRelationEq("artist", "name", artistName)
	}

	return optional(songs.OrderBy("id").First(ctx))
}

// SongFilter leaves out what is nil.
type SongFilter struct {
	Genre    *models.Genre
	FromYear *int64
	ToYear   *int64
}

func GetRandomSongsMatching(ctx context.Context, viewer Viewer, filter SongFilter, limit int) ([]models.Song, error) {
	songs := unhiddenSongs(viewer)
	if filter.Genre != nil {
		songs = songs.Scope(inGenre(filter.Genre))
	}
	if filter.FromYear != nil {
		songs = songs.WhereGe("year", *filter.FromYear)
	}
	if filter.ToYear != nil {
		songs = songs.WhereLe("year", *filter.ToYear)
	}

	return getRandomSongsAmong(ctx, viewer, songs, limit)
}

func GetRandomSongs(ctx context.Context, viewer Viewer, limit int) ([]models.Song, error) {
	return getRandomSongsAmong(ctx, viewer, unhiddenSongs(viewer), limit)
}

func getRandomSongsAmong(ctx context.Context, viewer Viewer, candidates *model.Builder[models.Song], limit int) ([]models.Song, error) {
	ids, err := sampleSongIDs(ctx, candidates, limit)
	if err != nil {
		return nil, err
	}
	shuffle(ids)

	return GetSongsInOrder(ctx, viewer, ids)
}

func sampleSongIDs(ctx context.Context, candidates *model.Builder[models.Song], limit int) ([]string, error) {
	return pluckFromRandomHash(ctx, candidates.Select("id"), "songs.path_hash", "songs.id", limit)
}

// GetRecentlyPlayed is what the viewer played last, episodes included.
func GetRecentlyPlayed(ctx context.Context, viewer Viewer, limit int) ([]models.Song, error) {
	return playablesWithDetails(viewer).
		Scope(playedByViewer(viewer)).
		OrderByDesc("interactions.last_played_at").
		Limit(limit).
		Get(ctx)
}

func GetRecentlyPlayedSongs(ctx context.Context, viewer Viewer, limit int) ([]models.Song, error) {
	return songsWithDetails(viewer).
		Scope(playedByViewer(viewer)).
		OrderByDesc("interactions.last_played_at").
		Limit(limit).
		Get(ctx)
}

func GetMostPlayedSongs(ctx context.Context, viewer Viewer, limit int) ([]models.Song, error) {
	return songsWithDetails(viewer).
		Scope(playedByViewer(viewer)).
		OrderByDesc("interactions.play_count").
		Limit(limit).
		Get(ctx)
}

func GetRecentlyAddedSongs(ctx context.Context, viewer Viewer, limit int) ([]models.Song, error) {
	ids, err := viewerSongs(viewer).OrderByDesc("created_at").Limit(limit).Pluck[string](ctx, "id")
	if err != nil {
		return nil, err
	}

	return GetSongsInOrder(ctx, viewer, ids)
}

// GetLeastPlayedSongs is songs the viewer never played, then the ones played least.
func GetLeastPlayedSongs(ctx context.Context, viewer Viewer, limit int) ([]models.Song, error) {
	ids, err := viewerSongs(viewer).
		DoesntHaveWhere("interactions", func(interactions *model.Builder[models.Interaction]) *model.Builder[models.Interaction] {
			return interactions.WhereEq("user_id", viewer.ID).WhereGt("play_count", 0)
		}).
		Limit(limit).
		Pluck[string](ctx, "id")
	if err != nil {
		return nil, err
	}

	if missing := limit - len(ids); missing > 0 {
		leastPlayed, err := viewerSongs(viewer).
			Scope(playedByViewer(viewer)).
			OrderBy("interactions.play_count").
			Limit(missing).
			Pluck[string](ctx, "id")
		if err != nil {
			return nil, err
		}
		ids = append(ids, leastPlayed...)
	}

	return GetSongsInOrder(ctx, viewer, ids)
}

// GetNewestEpisodes is the latest episodes of the podcasts the viewer subscribes to.
func GetNewestEpisodes(ctx context.Context, viewer Viewer, limit int) ([]models.Song, error) {
	return playablesWithDetails(viewer).
		WhereNotNull("podcast_id").
		WhereExists(subscriptionToPodcastOfSong(viewer.User)).
		OrderByDesc("created_at").
		Limit(limit).
		Get(ctx)
}

// GetSongsSimilarTo is random songs by the same artists as the given songs, or in the same genres.
func GetSongsSimilarTo(ctx context.Context, viewer Viewer, songs []models.Song, limit int) ([]models.Song, error) {
	if len(songs) == 0 {
		return nil, nil
	}

	var songIDs, artistIDs []string
	for _, song := range songs {
		songIDs = append(songIDs, song.ID)
		if song.ArtistID != nil {
			artistIDs = append(artistIDs, *song.ArtistID)
		}
	}

	genreIDs, err := db.Table("genre_song").WhereIn("song_id", songIDs).Distinct().Pluck[int64](ctx, "genre_id")
	if err != nil {
		return nil, err
	}

	candidates := unhiddenSongs(viewer).
		WhereNotIn("id", songIDs).
		WhereGroup(func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
			return songs.
				WhereIn("artist_id", artistIDs).
				OrHasWhere("genres", func(genres *model.Builder[models.Genre]) *model.Builder[models.Genre] {
					return genres.WhereIn("id", genreIDs)
				})
		})

	return getRandomSongsAmong(ctx, viewer, candidates, limit)
}

// GetFavoriteSongs is the viewer's favorite songs and episodes, in the order the viewer arranged them.
func GetFavoriteSongs(ctx context.Context, viewer Viewer) ([]models.Song, error) {
	return favoritesOf(viewer).Scope(withSongDetails(viewer)).Get(ctx)
}

func GetFavoriteSongLengths(ctx context.Context, viewer Viewer) ([]SongLength, error) {
	return getSongLengths(ctx, favoritesOf(viewer))
}

func favoritesOf(viewer Viewer) *model.Builder[models.Song] {
	return model.Query[models.Song]().
		Scope(AccessibleSongs(viewer)).
		HasWhere("favorites", ofUser[models.Favorite](viewer.User)).
		OrderBySub(viewer.favoriteOf[models.Song]("songs.id").Select("favorites.position"))
}

// GetHiddenSongs is the songs the viewer hid, the latest first.
func GetHiddenSongs(ctx context.Context, viewer Viewer) ([]models.Song, error) {
	hiddenAt := db.Table("hidden_songs").
		Select("hidden_songs.created_at").
		WhereColumn("hidden_songs.song_id", "=", "songs.id").
		WhereEq("hidden_songs.user_id", viewer.ID)

	return songsWithDetails(viewer).
		HasWhere("hidden_songs", ofUser[models.HiddenSong](viewer.User)).
		OrderBySubDesc(hiddenAt).
		Get(ctx)
}

// GetAccessibleSongs is the songs and episodes among the IDs that the viewer may access, in no particular order.
func GetAccessibleSongs(ctx context.Context, viewer Viewer, ids []string) ([]models.Song, error) {
	return getByIDs(ctx, playablesWithDetails(viewer), "id", ids)
}

// FilterAccessibleSongIDs keeps the IDs of songs and episodes that the viewer may access, in the same order.
func FilterAccessibleSongIDs(ctx context.Context, viewer Viewer, ids []string) ([]string, error) {
	return filterIDs(ctx, model.Query[models.Song]().Scope(AccessibleSongs(viewer)), ids)
}

// GetSongsByIDs is the songs and episodes among the IDs, whoever may access them.
func GetSongsByIDs(ctx context.Context, ids []string) ([]models.Song, error) {
	return getByIDs(ctx, model.Query[models.Song](), "id", ids)
}

func GetSongsByPaths(ctx context.Context, paths []string) ([]models.Song, error) {
	return getByIDs(ctx, model.Query[models.Song](), "path", paths)
}

// GetSongsWithEntities is the songs among the IDs with their artist, album, album artist and genres.
func GetSongsWithEntities(ctx context.Context, ids []string) ([]models.Song, error) {
	return getByIDs(ctx, model.Query[models.Song]().With("artist", "album.artist", "genres"), "id", ids)
}

func GetSongsInOrder(ctx context.Context, viewer Viewer, ids []string) ([]models.Song, error) {
	return getInOrder(ctx, playablesWithDetails(viewer), ids, func(song models.Song) string { return song.ID })
}

// CountSongsAndEpisodes is how many of the IDs name a song or an episode.
func CountSongsAndEpisodes(ctx context.Context, ids []string) (int, error) {
	return countByIDs(ctx, model.Query[models.Song](), ids)
}

// CountSongs is how many of the IDs name a song, leaving out episodes.
func CountSongs(ctx context.Context, ids []string) (int, error) {
	return countByIDs(ctx, model.Query[models.Song]().WhereNull("podcast_id"), ids)
}

func CountAccessibleSongs(ctx context.Context, viewer Viewer, ids []string) (int, error) {
	return countByIDs(ctx, model.Query[models.Song]().Scope(AccessibleSongs(viewer)), ids)
}

func countByIDs[T any](ctx context.Context, rows *model.Builder[T], ids []string) (int, error) {
	total := 0
	for chunk := range slices.Chunk(ids, idsPerQuery) {
		count, err := rows.WhereIn("id", chunk).Count(ctx)
		if err != nil {
			return 0, err
		}
		total += count
	}

	return total, nil
}

func GetSongsOnAlbum(ctx context.Context, viewer Viewer, album models.Album) ([]models.Song, error) {
	return playablesWithDetails(viewer).
		WhereEq("album_id", album.ID).
		OrderBy("disc").
		OrderBy("track").
		OrderBy("title_sort").
		Get(ctx)
}

// GetSongsOfArtist is the artist's own songs, and every song on the artist's albums.
func GetSongsOfArtist(ctx context.Context, viewer Viewer, artist models.Artist) ([]models.Song, error) {
	return songsWithDetails(viewer).
		Scope(ofArtist(artist.ID)).
		OrderBy("album_name").
		OrderBy("disc").
		OrderBy("track").
		OrderBy("title_sort").
		Get(ctx)
}

func ofArtist(artistID string) func(*model.Builder[models.Song]) *model.Builder[models.Song] {
	return func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
		return songs.WhereGroup(func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
			return songs.WhereEq("artist_id", artistID).OrWhereRelationEq("album", "artist_id", artistID)
		})
	}
}

// GetRadioSongLengthsInGenre is the viewer's songs in the genre without the hidden ones, in an order that stays the
// same.
func GetRadioSongLengthsInGenre(ctx context.Context, viewer Viewer, genreID int64) ([]SongLength, error) {
	return getSongLengths(ctx, unhiddenSongs(viewer).WhereRelationEq("genres", "id", genreID).OrderBy("id"))
}

// GetRadioSongLengthsOfArtist is GetRadioSongLengthsInGenre for an artist.
func GetRadioSongLengthsOfArtist(ctx context.Context, viewer Viewer, artistID string) ([]SongLength, error) {
	return getSongLengths(ctx, unhiddenSongs(viewer).Scope(ofArtist(artistID)).OrderBy("id"))
}

// GetRadioSongLengthsInLibrary is GetRadioSongLengthsInGenre for every song the viewer sees.
func GetRadioSongLengthsInLibrary(ctx context.Context, viewer Viewer) ([]SongLength, error) {
	return getSongLengths(ctx, unhiddenSongs(viewer).OrderBy("id"))
}

// CountSongsOfViewer is the songs the viewer can access, without episodes.
func CountSongsOfViewer(ctx context.Context, viewer Viewer) (int, error) {
	return viewerSongs(viewer).Count(ctx)
}

func GetTotalSongLength(ctx context.Context, viewer Viewer) (float64, error) {
	return viewerSongs(viewer).Sum[float64](ctx, "length")
}

// GetTotalSongFileSize is the bytes of every song a member of the viewer's organization owns.
func GetTotalSongFileSize(ctx context.Context, viewer Viewer) (int64, error) {
	members := func(users *model.Builder[models.User]) *model.Builder[models.User] {
		return users.WhereEq("organization_id", viewer.OrganizationID)
	}

	return model.Query[models.Song]().WhereNull("podcast_id").HasWhere("owner", members).Sum[int64](ctx, "file_size")
}

// GetSongIDsInCollaborativePlaylists is the songs among the IDs that a collaborative playlist shares.
func GetSongIDsInCollaborativePlaylists(ctx context.Context, ids []string) ([]string, error) {
	var shared []string
	for chunk := range slices.Chunk(ids, idsPerQuery) {
		found, err := model.Query[models.PlaylistEntry]().
			Join("playlist_user", "playlist_user.playlist_id", "=", "playlist_id").
			WhereEq("playlist_user.role", enums.PlaylistCollaborator).
			WhereIn("song_id", chunk).
			Distinct().
			Pluck[string](ctx, "song_id")
		if err != nil {
			return nil, err
		}
		shared = append(shared, found...)
	}

	return shared, nil
}

// FindWaveform is the waveform Koel Plus drew for the song, which SongAnalysis leaves out to keep song lists light.
func FindWaveform(ctx context.Context, song models.Song) (jsontext.Value, error) {
	waveform, err := optional(db.Table("song_analyses").WhereEq("song_id", song.ID).Value[string](ctx, "waveform"))
	if waveform == nil || err != nil {
		return nil, err
	}

	if value := jsontext.Value(*waveform); value.IsValid() {
		return value, nil
	}

	return nil, nil
}

// viewerSongs is the viewer's accessible songs, without episodes.
func viewerSongs(viewer Viewer) *model.Builder[models.Song] {
	return model.Query[models.Song]().WhereNull("podcast_id").Scope(AccessibleSongs(viewer))
}

func songsWithDetails(viewer Viewer) *model.Builder[models.Song] {
	return viewerSongs(viewer).Scope(withSongDetails(viewer))
}

func playablesWithDetails(viewer Viewer) *model.Builder[models.Song] {
	return model.Query[models.Song]().Scope(AccessibleSongs(viewer)).Scope(withSongDetails(viewer))
}

// unhiddenSongs is the viewer's songs without the ones the viewer hid, which only Koel Plus allows.
func unhiddenSongs(viewer Viewer) *model.Builder[models.Song] {
	if !viewer.IsPlus {
		return viewerSongs(viewer)
	}

	return viewerSongs(viewer).DoesntHaveWhere("hidden_songs", ofUser[models.HiddenSong](viewer.User))
}

// withSongDetails loads what a song resource shows the viewer.
func withSongDetails(viewer Viewer) func(*model.Builder[models.Song]) *model.Builder[models.Song] {
	return func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
		songs = songs.
			With("album.artist", "artist", "podcast", "owner", "genres").
			WithWhere("favorites", ofUser[models.Favorite](viewer.User)).
			WithWhere("ratings", ofUser[models.Rating](viewer.User)).
			WithWhere("interactions", func(interactions *model.Builder[models.Interaction]) *model.Builder[models.Interaction] {
				return interactions.WhereEq("user_id", viewer.ID).OrderByDesc("id")
			})

		if !viewer.IsPlus {
			return songs
		}

		return songs.With("analysis").WithWhere("hidden_songs", ofUser[models.HiddenSong](viewer.User))
	}
}

// playedByViewer joins the viewer's latest interaction with each song they played. Starting from the interactions
// lets the database skip the songs the viewer never played.
func playedByViewer(viewer Viewer) func(*model.Builder[models.Song]) *model.Builder[models.Song] {
	return func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
		newer := db.Table("interactions as newer").
			WhereColumn("newer.song_id", "=", "interactions.song_id").
			WhereColumn("newer.user_id", "=", "interactions.user_id").
			WhereColumn("newer.id", ">", "interactions.id")

		return songs.
			Join("interactions", "interactions.song_id", "=", "id").
			WhereEq("interactions.user_id", viewer.ID).
			WhereGt("interactions.play_count", 0).
			WhereNotExists(newer)
	}
}

func inGenre(genre *models.Genre) func(*model.Builder[models.Song]) *model.Builder[models.Song] {
	return func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
		if genre == nil {
			return songs.DoesntHave("genres")
		}

		return songs.WhereRelationEq("genres", "id", genre.ID)
	}
}

// GetAllSongsOnAlbum is the album's songs whoever may see them.
func GetAllSongsOnAlbum(ctx context.Context, album models.Album) ([]models.Song, error) {
	return model.Query[models.Song]().WhereEq("album_id", album.ID).Get(ctx)
}
