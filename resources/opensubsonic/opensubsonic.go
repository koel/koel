// Package opensubsonic holds what the Subsonic API answers with, by the names of
// https://opensubsonic.netlify.app/docs/responses/. Clients take a missing field for an unknown one, so none is null.
package opensubsonic

import (
	"math"
	"path/filepath"
	"strings"
	"time"

	"app/models"
)

func MapTo[T, R any](items []T, shape func(item T) R) []R {
	mapped := make([]R, len(items))
	for i, item := range items {
		mapped[i] = shape(item)
	}

	return mapped
}

func formatDate(date *time.Time) *string {
	if date == nil {
		return nil
	}

	return new(date.UTC().Format("2006-01-02T15:04:05+00:00"))
}

func starredAt(favorites []models.Favorite) *string {
	if len(favorites) == 0 {
		return nil
	}

	return formatDate(&favorites[0].CreatedAt)
}

func roundSeconds(length float64) int64 {
	return int64(math.Round(length))
}

func suffixOf(path string) string {
	return strings.TrimPrefix(filepath.Ext(path), ".")
}

// idWithCover is the ID of the item, which getCoverArt takes, when it has a cover.
func idWithCover(id string, cover *string) string {
	if cover == nil || *cover == "" {
		return ""
	}

	return id
}
