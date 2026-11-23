package modules

import (
	"context"
	"time"

	reportingServices "maagi/internal/modules/reporting/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
)

// control_center_schedule_adapters.go — Financial Control Center, Increment 1
// (upcoming deadlines) bootstrap adapter. Wraps the EXISTING
// scheduling.TenantScheduleRepository (internal/shared/domain/scheduling) to
// satisfy reportingServices.DeadlinesReader — mirrors the UserAgendaReader
// adapter in my_work_adapters.go exactly, including why it lives here rather
// than in the reporting module: Reporting (priority 3) starts well before
// Scheduling (priority 19), so this is wired from scheduling.go's Startup,
// AFTER both module's services exist (see that file's Phase 6).

// deadlinesAdapter wraps scheduling.TenantScheduleRepository to satisfy
// reportingServices.DeadlinesReader for the Control Center's
// upcoming_deadlines block.
type deadlinesAdapter struct {
	repo scheduling.TenantScheduleRepository
}

func newDeadlinesAdapter(repo scheduling.TenantScheduleRepository) reportingServices.DeadlinesReader {
	return &deadlinesAdapter{repo: repo}
}

// GetUpcomingDeadlines reuses FindCalendarEventsByDateRange — the same
// calendar-event read FindCalendarEventsByDateRangeForUser (My Work's "my
// agenda") is a per-user variant of — scoped to the whole tenant rather than
// one user, since the Control Center is an agency-wide cockpit.
func (a *deadlinesAdapter) GetUpcomingDeadlines(ctx context.Context, tenantID domain.ID, from, to time.Time) ([]reportingServices.ControlCenterDeadline, error) {
	schedules, err := a.repo.FindCalendarEventsByDateRange(ctx, tenantID, from, to)
	if err != nil {
		return nil, err
	}

	deadlines := make([]reportingServices.ControlCenterDeadline, 0, len(schedules))
	for _, s := range schedules {
		if s == nil {
			continue
		}

		due := to
		switch {
		case s.NextRunAt != nil:
			due = *s.NextRunAt
		case s.EventStartTime != nil:
			due = *s.EventStartTime
		}

		label := s.EventTitle
		if label == "" {
			label = s.Name
		}

		kind := s.CalendarEventType
		if kind == "" {
			kind = string(s.OccurrenceType)
		}

		deadlines = append(deadlines, reportingServices.ControlCenterDeadline{
			Key:     s.ID.String(),
			Label:   label,
			DueDate: due,
			Kind:    kind,
		})
	}
	return deadlines, nil
}
