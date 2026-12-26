package resources

import (
	"encoding/json"

	"go.laravel.com/web"

	"app/models"
	"app/services/ticketmaster"
	"app/values"
)

// nothingKnown is an empty object, which browsers expect in place of null.
type nothingKnown struct{}

// AlbumInformation shows the cover Koel stores rather than the encyclopedia's.
func AlbumInformation(r *web.Request, album models.Album, information *values.AlbumInformation) any {
	if information == nil {
		return nothingKnown{}
	}

	return WithStoredCover(r, album, *information)
}

func WithStoredCover(r *web.Request, album models.Album, information values.AlbumInformation) values.AlbumInformation {
	if cover := GuestView(r).imageURL(album.Cover); cover != nil {
		information.Cover = cover
	}

	return information
}

// ArtistInformation shows the image Koel stores rather than the encyclopedia's.
func ArtistInformation(r *web.Request, artist models.Artist, information *values.ArtistInformation) any {
	if information == nil {
		return nothingKnown{}
	}

	return WithStoredImage(r, artist, *information)
}

func WithStoredImage(r *web.Request, artist models.Artist, information values.ArtistInformation) values.ArtistInformation {
	if image := GuestView(r).imageURL(artist.Image); image != nil {
		information.Image = image
	}

	return information
}

type LiveEventResource struct {
	Type string `json:"type"`
	values.LiveEvent
}

type ArtistEventsResource struct {
	Events []LiveEventResource `json:"events"`
	Nearby bool                `json:"nearby"`
}

func ArtistEvents(events []values.LiveEvent, areNearby bool) ArtistEventsResource {
	return ArtistEventsResource{
		Events: mapTo(events, func(event values.LiveEvent) LiveEventResource {
			return LiveEventResource{Type: "live-events", LiveEvent: event}
		}),
		Nearby: areNearby,
	}
}

type ArtistLiveEventResource struct {
	LiveEventResource
	Artist struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"artist"`
}

type NearbyEventsResource struct {
	Events     []ArtistLiveEventResource `json:"events"`
	IsChecking bool                      `json:"checking"`
}

func NearbyEvents(nearby ticketmaster.NearbyEvents) NearbyEventsResource {
	return NearbyEventsResource{
		Events: mapTo(nearby.Events, func(event ticketmaster.ArtistEvent) ArtistLiveEventResource {
			resource := ArtistLiveEventResource{LiveEventResource: LiveEventResource{Type: "live-events", LiveEvent: event.Event}}
			resource.Artist.ID, resource.Artist.Name = event.Artist.ID, event.Artist.Name()

			return resource
		}),
		IsChecking: nearby.IsChecking,
	}
}

// YouTubeVideos is YouTube's own answer.
func YouTubeVideos(videos []byte) any {
	if videos == nil {
		return nothingKnown{}
	}

	return json.RawMessage(videos)
}
