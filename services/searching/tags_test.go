package searching

import (
	"slices"
	"testing"

	"app/models"
)

func TestTheBestMatchingTagsAreTheExactThenThoseStartingWithTheTerms(t *testing.T) {
	tags := []models.Tag{
		{ID: "hard-rock", Name: "Hard Rock"},
		{ID: "rocket", Name: "Rocket"},
		{ID: "rock", Name: "rock"},
		{ID: "rockabilly", Name: "Rockabilly"},
	}

	if got := bestMatchingTagIDs(tags, "Rock"); !slices.Equal(got, []string{"rock", "rockabilly", "rocket"}) {
		t.Errorf("got the tags %v", got)
	}
}
