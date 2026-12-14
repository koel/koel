package eventstreams

import (
	"slices"
	"strconv"
	"strings"
)

// Position is how far a browser has read: every event up to Highest, except the Missing ones. Those were stored
// together with a later event but became visible after it, or never will.
type Position struct {
	Highest int64
	Missing []int64
}

// ParsePosition reads what String wrote, and returns false for anything else.
func ParsePosition(text string) (Position, bool) {
	highest, missing, hasMissing := strings.Cut(text, "-")

	var position Position
	var err error
	if position.Highest, err = strconv.ParseInt(highest, 10, 64); err != nil {
		return Position{}, false
	}

	if !hasMissing {
		return position, true
	}

	for id := range strings.SplitSeq(missing, ",") {
		missingID, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return Position{}, false
		}
		position.Missing = append(position.Missing, missingID)
	}

	return position, true
}

// String is the highest ID, followed by the missing ones if there are any, such as 105 or 105-102,103.
func (position Position) String() string {
	highest := strconv.FormatInt(position.Highest, 10)
	if len(position.Missing) == 0 {
		return highest
	}

	missing := make([]string, len(position.Missing))
	for i, id := range position.Missing {
		missing[i] = strconv.FormatInt(id, 10)
	}

	return highest + "-" + strings.Join(missing, ",")
}

func (position Position) HasPassed(eventID int64) bool {
	return eventID <= position.Highest && !slices.Contains(position.Missing, eventID)
}
