package statistics

import (
	"testing"
	"time"

	"app/values"
)

func TestStreaks(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 10, 9, 12, 0, 0, 0, time.UTC)
	for name, test := range map[string]struct {
		hours    []string
		timezone *time.Location
		want     values.ListeningStreak
	}{
		"no plays": {nil, time.UTC, values.ListeningStreak{}},
		"days in a row up to today": {
			[]string{"2026-10-07T08", "2026-10-08T08", "2026-10-09T08", "2026-10-09T09"},
			time.UTC, values.ListeningStreak{CurrentDays: 3, LongestDays: 3},
		},
		"nothing played today yet": {
			[]string{"2026-10-07T08", "2026-10-08T08"}, time.UTC, values.ListeningStreak{CurrentDays: 2, LongestDays: 2},
		},
		"nothing played since the day before yesterday": {
			[]string{"2026-10-06T08", "2026-10-07T08"}, time.UTC, values.ListeningStreak{LongestDays: 2},
		},
		"a longer streak earlier": {
			[]string{"2026-09-01T08", "2026-09-02T08", "2026-09-03T08", "2026-10-09T08"},
			time.UTC, values.ListeningStreak{CurrentDays: 1, LongestDays: 3},
		},
		"hours that share a day only in UTC": {
			[]string{"2026-10-09T02", "2026-10-09T10"}, newYork, values.ListeningStreak{CurrentDays: 2, LongestDays: 2},
		},
	} {
		t.Run(name, func(t *testing.T) {
			hours := make([]time.Time, len(test.hours))
			for i, hour := range test.hours {
				if hours[i], err = time.Parse("2006-01-02T15", hour); err != nil {
					t.Fatal(err)
				}
			}

			if streak := StreakOf(hours, now, test.timezone); streak != test.want {
				t.Errorf("got %+v, want %+v", streak, test.want)
			}
		})
	}
}
