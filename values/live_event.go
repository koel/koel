package values

type LiveEvent struct {
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	URL   string         `json:"url"`
	Image string         `json:"image"`
	Dates LiveEventDates `json:"dates"`
	Venue LiveEventVenue `json:"venue"`
}

// LiveEventDates are written out for people, in the venue's own time.
type LiveEventDates struct {
	Start *string `json:"start"`
	End   *string `json:"end"`
}

type LiveEventVenue struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	City    string `json:"city"`
	Country string `json:"country"`
}
