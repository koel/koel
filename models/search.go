package models

import (
	"context"
	"slices"

	"go.laravel.com/model"
)

type SongDocument struct {
	Title              string  `search:"text,weight=20"`
	ArtistName         *string `search:"text,weight=20"`
	EpisodeDescription *string `search:"text"`
}

func (song Song) SearchDocument(context.Context) (SongDocument, error) {
	return SongDocument{
		Title:              song.Title(),
		ArtistName:         standardArtistName(song.ArtistName),
		EpisodeDescription: song.Metadata().Description,
	}, nil
}

func (Song) SearchNeedsReindex(event model.Updated[Song]) bool {
	return changesAny(event, "title", "path", "artist_name", "episode_metadata")
}

type AlbumDocument struct {
	Name       string  `search:"text"`
	ArtistName *string `search:"text"`
}

func (album Album) SearchDocument(context.Context) (AlbumDocument, error) {
	return AlbumDocument{Name: album.Name(), ArtistName: standardArtistName(album.ArtistName)}, nil
}

func (Album) SearchNeedsReindex(event model.Updated[Album]) bool {
	return changesAny(event, "name", "artist_name")
}

type ArtistDocument struct {
	Name string `search:"text"`
}

// SearchIndexed leaves out Unknown Artist and Various Artists.
func (Artist) SearchIndexed(artists *model.Builder[Artist]) *model.Builder[Artist] {
	return artists.WhereNotIn("name", []string{UnknownArtistName, VariousArtistName})
}

func (artist Artist) SearchDocument(context.Context) (ArtistDocument, error) {
	return ArtistDocument{Name: artist.Name()}, nil
}

func (Artist) SearchNeedsReindex(event model.Updated[Artist]) bool {
	return changesAny(event, "name")
}

type PodcastDocument struct {
	URL         string  `search:"text" db:"url"`
	Title       string  `search:"text"`
	Description string  `search:"text"`
	Author      *string `search:"text"`
}

func (podcast Podcast) SearchDocument(context.Context) (PodcastDocument, error) {
	return PodcastDocument{
		URL:         podcast.URL,
		Title:       podcast.Title,
		Description: podcast.Description,
		Author:      podcast.Metadata().Author,
	}, nil
}

func (Podcast) SearchNeedsReindex(event model.Updated[Podcast]) bool {
	return changesAny(event, "url", "title", "description", "metadata")
}

func standardArtistName(name *string) *string {
	if name == nil || !IsStandardArtistName(*name) {
		return nil
	}

	return name
}

func changesAny[M any](event model.Updated[M], columns ...string) bool {
	return slices.ContainsFunc(event.Changes, func(change model.Change) bool {
		return slices.Contains(columns, change.Column)
	})
}
