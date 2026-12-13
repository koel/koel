package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/enums"
)

type ListeningStatistics struct {
	Period   enums.ListeningPeriod `json:"period"`
	Timezone string                `json:"timezone"`
}

func (options *ListeningStatistics) Rules() validation.Rules {
	return validation.For(options,
		rule.Field(&options.Period, rule.Required,
			rule.In(enums.PeriodWeek, enums.PeriodMonth, enums.PeriodYear, enums.PeriodAllTime)),
		rule.Field(&options.Timezone, rule.Timezone),
	)
}
