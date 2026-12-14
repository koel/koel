package models

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/model"
)

const (
	// SearchedFields is the search option for the fields to search, by the name Meilisearch gives it.
	SearchedFields = "attributesToSearchOn"
	// SongLyricsField isn't a column, so the database engine doesn't search it.
	SongLyricsField = "lyrics_text"
)

// SongNameFields are the fields of every search that isn't for lyrics.
var SongNameFields = []string{"title", "artist_name", "episode_description"}

type SongDocument struct {
	Title              string  `search:"text,weight=20"`
	ArtistName         *string `search:"text,weight=20"`
	EpisodeDescription *string `search:"text"`
	LyricsText         string  `search:"fulltext"`
}

func (song Song) SearchDocument(context.Context) (SongDocument, error) {
	return SongDocument{
		Title:              song.Title(),
		ArtistName:         standardArtistName(song.ArtistName),
		EpisodeDescription: song.Metadata().Description,
		LyricsText:         strings.Join(song.LyricsLines(), "\n"),
	}, nil
}

func (Song) SearchNeedsReindex(event model.Updated[Song]) bool {
	return changesAny(event, "title", "path", "artist_name", "episode_metadata", "lyrics")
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

func (Artist) SearchIndexed(artists *model.Builder[Artist]) *model.Builder[Artist] {
	return OnlyStandardArtists(artists)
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
