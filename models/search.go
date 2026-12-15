package models

import (
	"context"
	"slices"

	"go.laravel.com/model"
)

const (
	// SearchedFields is the search option for the fields to search, by the name Meilisearch gives it.
	SearchedFields = "attributesToSearchOn"
	// SongLyricsField isn't a column, so the database engine doesn't search it.
	SongLyricsField = "lyrics_text"
)

// EveryOrganization is the organization of what every organization may find, in the search indexes.
const EveryOrganization = ""

// SongNameFields are the fields of every search that isn't for lyrics.
var SongNameFields = []string{"title", "artist_name", "episode_description"}

type SongDocument struct {
	Title              string  `search:"text,weight=20"`
	ArtistName         *string `search:"text,weight=20"`
	EpisodeDescription *string `search:"text"`
	LyricsText         string  `search:"fulltext"`
	OrganizationID     string  `search:"filterable"`
}

func (Song) SearchIndexed(songs *model.Builder[Song]) *model.Builder[Song] {
	return songs.With("owner")
}

func (song Song) SearchDocument(context.Context) (SongDocument, error) {
	return SongDocument{
		Title:              song.Title(),
		ArtistName:         standardArtistName(song.ArtistName),
		EpisodeDescription: song.Metadata().Description,
		LyricsText:         song.LyricsText(),
		OrganizationID:     organizationOf(song.Owner),
	}, nil
}

func (Song) SearchNeedsReindex(event model.Updated[Song]) bool {
	return changesAny(event, "title", "path", "artist_name", "episode_metadata", "lyrics")
}

type AlbumDocument struct {
	Name           string  `search:"text"`
	ArtistName     *string `search:"text"`
	OrganizationID string  `search:"filterable"`
}

func (Album) SearchIndexed(albums *model.Builder[Album]) *model.Builder[Album] {
	return albums.With("user")
}

func (album Album) SearchDocument(context.Context) (AlbumDocument, error) {
	return AlbumDocument{
		Name:           album.Name(),
		ArtistName:     standardArtistName(album.ArtistName),
		OrganizationID: organizationOf(album.User),
	}, nil
}

func (Album) SearchNeedsReindex(event model.Updated[Album]) bool {
	return changesAny(event, "name", "artist_name")
}

type ArtistDocument struct {
	Name           string `search:"text"`
	OrganizationID string `search:"filterable"`
}

func (Artist) SearchIndexed(artists *model.Builder[Artist]) *model.Builder[Artist] {
	return OnlyStandardArtists(artists).With("user")
}

func (artist Artist) SearchDocument(context.Context) (ArtistDocument, error) {
	return ArtistDocument{Name: artist.Name(), OrganizationID: organizationOf(artist.User)}, nil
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

type RadioStationDocument struct {
	Name           string  `search:"text"`
	Description    *string `search:"text"`
	OrganizationID string  `search:"filterable"`
}

func (RadioStation) SearchIndexed(stations *model.Builder[RadioStation]) *model.Builder[RadioStation] {
	return stations.With("user")
}

func (station RadioStation) SearchDocument(context.Context) (RadioStationDocument, error) {
	return RadioStationDocument{Name: station.Name, Description: station.Description, OrganizationID: organizationOf(station.User)}, nil
}

func (RadioStation) SearchNeedsReindex(event model.Updated[RadioStation]) bool {
	return changesAny(event, "name", "description")
}

func organizationOf(owner *User) string {
	if owner == nil {
		return EveryOrganization
	}

	return owner.OrganizationID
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
