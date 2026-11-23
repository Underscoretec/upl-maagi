package services

import (
	"context"
	"sort"
	"time"

	"maagi/internal/shared/domain"
)

// control_center_deadlines.go — Financial Control Center, Increment 1
// (upcoming deadlines). Reuses the EXISTING shared scheduling repository
// (internal/shared/infrastructure/repositories/postgres_tenant_schedule_repository.go)
// via a narrow, consumer-owned DeadlinesReader port — no new schedule types,
// no new table. Mirrors the UserAgendaReader precedent (my_work_service.go):
// one method, ctx + shared/domain.ID + primitives in, a LOCAL DTO out.
//
// Deliberately scoped to calendar-event schedules only
// (scheduling.TenantScheduleRepository.FindCalendarEventsByDateRange) — the
// repo's FindSchedulesNeedingAttention/FindActiveSchedulesDueForExecution
// surface a different signal (broken/paused schedules, due-for-execution
// background jobs), which belongs with the exceptions queue, not a deadlines
// calendar. Keeping this port to one query keeps the adapter
// (cmd/api/bootstrap/modules) trivial and avoids re-deriving "due" semantics
// twice.

// ControlCenterDeadline is one upcoming-deadline row: a schedule occurrence
// (renter-invoice generation, owner payout run, lease renewal reminder, etc.)
// due within the aggregation window.
type ControlCenterDeadline struct {
	Key     string    `json:"key"`
	Label   string    `json:"label"`
	DueDate time.Time `json:"due_date"`
	Kind    string    `json:"kind"`
}

// DeadlinesReader is the Control Center's consumer-owned port over the shared
// scheduling module's calendar-event read. Satisfied by an adapter over
// scheduling.TenantScheduleRepository (internal/shared/domain/scheduling),
// wired in cmd/api/bootstrap/modules/scheduling.go alongside the My Work
// UserAgendaReader wiring (same repo, same module-start-order constraint:
// Scheduling starts after Reporting).
type DeadlinesReader interface {
	GetUpcomingDeadlines(ctx context.Context, tenantID domain.ID, from, to time.Time) ([]ControlCenterDeadline, error)
}

// buildControlCenterDeadlines fetches the upcoming-deadlines block for
// [periodFrom, periodTo] — the SAME selected-month window GetControlCenter
// resolved via resolveControlCenterMonth for every other queue block (Fix 1,
// finance-control-center-and-clearance.md). Previously this used a fixed
// rolling "next 30 days from now" window regardless of the requested
// ?month=; now a deadline is included iff its due_date falls in the period.
// Nil-safe/best-effort: an unwired reader or a failing read leaves the block
// as an empty (not nil) slice rather than failing the whole aggregation,
// matching every other optional Control Center block.
func (s *KPITrackerService) buildControlCenterDeadlines(ctx context.Context, tenantID domain.ID, periodFrom, periodTo time.Time) []ControlCenterDeadline {
	if s.deadlinesReader == nil {
		return []ControlCenterDeadline{}
	}
	deadlines, err := s.deadlinesReader.GetUpcomingDeadlines(ctx, tenantID, periodFrom, periodTo)
	if err != nil || deadlines == nil {
		return []ControlCenterDeadline{}
	}
	sort.Slice(deadlines, func(i, j int) bool { return deadlines[i].DueDate.Before(deadlines[j].DueDate) })
	return deadlines
}

// SetDeadlinesReader sets the upcoming-deadlines source for the Control
// Center's UpcomingDeadlines block. Optional — if nil, the block defaults to
// an empty slice.
func (s *KPITrackerService) SetDeadlinesReader(reader DeadlinesReader) {
	s.deadlinesReader = reader
}
