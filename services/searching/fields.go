package searching

import (
	"context"
	"errors"
	"strings"

	"app/models"
	"app/repositories"
)

const maxValueWords = 10

type fieldSearch struct {
	viewer repositories.Viewer
	fields map[string][]string
	filter repositories.SongFilterByID
	limit  int
}

// searchFields gives the songs that match the fields and the other words, with the artists and albums of the fields.
// Without any, it gives the terms that are left to search.
func searchFields(ctx context.Context, viewer repositories.Viewer, terms string, limit int) (Excerpt, string, error) {
	query := parseQuery(terms)
	if len(query.fields) == 0 {
		return Excerpt{}, query.words, nil
	}

	search := fieldSearch{viewer, query.fields, repositories.SongFilterByID{}, limit}
	songs, err := search.findSongs(ctx, query.words, "artist", "album")
	if err != nil || len(songs) == 0 {
		return Excerpt{}, terms, err
	}

	artistIDs, albumIDs := search.filter["artist_id"], search.filter["album_id"]
	artists, artistsErr := repositories.GetArtistsInOrder(ctx, viewer, artistIDs[:min(len(artistIDs), limit)])
	albums, albumsErr := repositories.GetAlbumsInOrder(ctx, viewer, albumIDs[:min(len(albumIDs), limit)])

	return Excerpt{Songs: songs, Artists: artists, Albums: albums}, "", errors.Join(artistsErr, albumsErr)
}

// findSongs moves words from the end of a name to the other words until it finds songs.
func (search fieldSearch) findSongs(ctx context.Context, words string, names ...string) ([]models.Song, error) {
	if len(names) == 0 {
		return search.findFilteredSongs(ctx, words)
	}

	value := search.fields[names[0]]
	if value == nil {
		return search.findSongs(ctx, words, names[1:]...)
	}

	for count := min(len(value), maxValueWords); count > 0; count-- {
		ids, err := repositories.SearchNames(ctx, search.viewer, names[0], strings.Join(value[:count], " "), search.filter)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			continue
		}
		search.filter[names[0]+"_id"] = ids

		otherWords := strings.TrimSpace(words + " " + strings.Join(value[count:], " "))
		if songs, err := search.findSongs(ctx, otherWords, names[1:]...); len(songs) > 0 || err != nil {
			return songs, err
		}
	}

	return nil, nil
}

func (search fieldSearch) findFilteredSongs(ctx context.Context, title string) ([]models.Song, error) {
	if lyrics := strings.Join(search.fields["lyric"], " "); lyrics != "" {
		return searchLyrics(ctx, search.viewer, lyrics, title, search.filter, nil, search.limit)
	}

	return repositories.SearchFilteredSongs(ctx, search.viewer, title, search.filter, search.limit)
}
