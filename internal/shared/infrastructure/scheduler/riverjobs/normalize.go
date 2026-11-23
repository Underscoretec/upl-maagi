package riverjobs

import (
	"context"
	"log/slog"
	"time"

	"maagi/internal/shared/domain/scheduling"
)

// NormalizeNextRun is a one-shot, first-boot repair for the River engine: active
// schedules whose next_run_at is NULL would never be selected by the dispatcher's due
// query (next_run_at <= now excludes NULL), so they'd silently never fire. In the old
// cron engine next_run_at was advisory (cron owned firing), so some rows legitimately
// have no value. It seeds next_run_at and persists via the atomic claim (observed =
// NULL → matches only still-NULL rows), making the fix idempotent and safe to run on
// every instance at startup (the first writer wins; the rest no-op):
//   - RECURRING rows → next_run_at = next cron slot;
//   - FUTURE non-calendar ONE-TIME rows → next_run_at = event_start_time.
//
// It deliberately does NOT touch:
//   - rows with a non-NULL next_run_at (a stale past value is fine — the dispatcher
//     fires it once, then advances: the intended fire-once catch-up);
//   - calendar events (is_calendar_event) — display entries that never dispatch;
//   - PAST one-time rows — auto-firing a months-old one-time event would be wrong.
//
// Returns the number of rows normalized.
func NormalizeNextRun(ctx context.Context, repo scheduling.TenantScheduleRepository, logger *slog.Logger) (int, error) {
	active, err := repo.FindAllActive(ctx)
	if err != nil {
		return 0, err
	}
	now := time.Now().UTC()
	normalized := 0
	for _, s := range active {
		if s.NextRunAt != nil {
			continue
		}
		var next *time.Time
		if s.IsOneTime() {
			// One-time ACTION schedules fire once at event_start_time. Seed it only for
			// FUTURE, non-calendar rows: calendar events (is_calendar_event) are display
			// entries that never dispatch, and auto-firing a past/stale one-time event
			// would be wrong — leave both unscheduled (next_run_at stays NULL).
			if s.IsCalendarEvent || s.EventStartTime == nil || !s.EventStartTime.After(now) {
				continue
			}
			next = s.EventStartTime
		} else {
			n, nerr := scheduling.NextRunAt(s.CronExpression, s.Timezone, now)
			if nerr != nil {
				if logger != nil {
					logger.Warn("normalize: skip schedule — next-run calc failed",
						"schedule_id", s.ID.String(), "error", nerr)
				}
				continue
			}
			next = n
		}
		// observed = s.NextRunAt (nil) → claim matches only rows still NULL.
		claimed, cerr := repo.ClaimDueSchedule(ctx, s, next)
		if cerr != nil {
			if logger != nil {
				logger.Warn("normalize: claim failed", "schedule_id", s.ID.String(), "error", cerr)
			}
			continue
		}
		if claimed {
			normalized++
		}
	}
	if logger != nil && normalized > 0 {
		logger.Info("normalize: seeded next_run_at for recurring schedules", "count", normalized)
	}
	return normalized, nil
}
