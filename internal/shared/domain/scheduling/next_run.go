package scheduling

import (
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
)

// nextRunParser accepts optional-seconds (5- or 6-field) cron plus @descriptors —
// the same grammar the Universal Scheduler has always used.
var nextRunParser = cron.NewParser(
	cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
)

// NextRunAt computes the next fire time (UTC) for a cron expression evaluated in the
// given IANA timezone, strictly after fromTime. Timezone defaults to UTC when empty
// or invalid. Shared by the UniversalSchedulerService (CRUD) and the River
// schedule dispatcher so both derive next_run_at identically.
func NextRunAt(cronExpression, timezone string, fromTime time.Time) (*time.Time, error) {
	if cronExpression == "" {
		return nil, fmt.Errorf("empty cron expression")
	}
	schedule, err := nextRunParser.Parse(cronExpression)
	if err != nil {
		return nil, fmt.Errorf("invalid cron expression: %w", err)
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil || loc == nil {
		loc = time.UTC
	}
	next := schedule.Next(fromTime.In(loc)).UTC()
	return &next, nil
}
