package enums

import "time"

// ListeningPeriod is how far back the listening statistics look.
type ListeningPeriod string

const (
	PeriodWeek    ListeningPeriod = "week"
	PeriodMonth   ListeningPeriod = "month"
	PeriodYear    ListeningPeriod = "year"
	PeriodAllTime ListeningPeriod = "all"
)

// StartsAt is where the period starts, or the zero time for all time.
func (period ListeningPeriod) StartsAt(now time.Time) time.Time {
	switch period {
	case PeriodWeek:
		return now.AddDate(0, 0, -7)
	case PeriodMonth:
		return now.AddDate(0, 0, -30)
	case PeriodYear:
		return now.AddDate(-1, 0, 0)
	default:
		return time.Time{}
	}
}

// PreviousStartsAt is where the period before this one starts, so the two can be compared.
func (period ListeningPeriod) PreviousStartsAt(now time.Time) time.Time {
	switch period {
	case PeriodWeek:
		return now.AddDate(0, 0, -14)
	case PeriodMonth:
		return now.AddDate(0, 0, -60)
	case PeriodYear:
		return now.AddDate(-2, 0, 0)
	default:
		return time.Time{}
	}
}
