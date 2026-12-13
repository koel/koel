package statistics

import (
	"time"

	"app/values"
)

// StreakOf counts days in the time zone. Today breaks the current streak only once it ends without a play.
func StreakOf(playedHours []time.Time, now time.Time, timezone *time.Location) values.ListeningStreak {
	var streak values.ListeningStreak
	var lastDay time.Time
	run := 0

	for _, hour := range playedHours {
		day := dayOf(hour, timezone)

		switch {
		case day.Equal(lastDay):
			continue
		case day.Equal(lastDay.AddDate(0, 0, 1)):
			run++
		default:
			run = 1
		}

		lastDay = day
		streak.LongestDays = max(streak.LongestDays, run)
	}

	if !lastDay.Before(dayOf(now, timezone).AddDate(0, 0, -1)) {
		streak.CurrentDays = run
	}

	return streak
}

// dayOf is the date in the time zone, as a time of UTC, so that days are always 24 hours apart.
func dayOf(moment time.Time, timezone *time.Location) time.Time {
	year, month, day := moment.In(timezone).Date()

	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
