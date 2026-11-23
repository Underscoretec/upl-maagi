package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/tasks/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// reminder_sweep_service.go — Home Phase 4's River-scheduled reminder/overdue
// sweep (docs/proposals/agency/home-and-leasing/home-and-leasing-consolidation-proposal.md
// §6: "scheduling via River in the TENANT'S timezone").
//
// Two concerns, deliberately handled differently:
//   - "due today" (the reminder window) is a CALENDAR-DAY question — whether
//     a UTC instant falls on "today" depends on the viewer's timezone, so this
//     is the one place the sweep converts to the tenant's IANA timezone before
//     computing the day boundary, then converts back to UTC instants to query.
//   - "overdue" is a plain INSTANT comparison (due_at < now) — a stored
//     timestamptz is already an absolute point in time, so no timezone
//     conversion changes whether it has passed. Kept as a UTC wall-clock
//     comparison (matching domain.Task.IsOverdue / TaskFilter.OverdueAsOf).
//
// Both are idempotent across repeated sweep runs via the reminder_sent_at /
// overdue_notified_at marker columns (TaskRepository.MarkReminderSent /
// MarkOverdueNotified).

// TenantTimezoneReader is the consumer-owned port for resolving a tenant's
// IANA timezone (tenant.organizations.settings.timezone). Satisfied by an
// adapter over tenant.TenantRepository in cmd/api/bootstrap — this module
// never imports the tenant module's /domain package directly.
type TenantTimezoneReader interface {
	// GetTenantTimezone returns tenantID's configured IANA timezone (e.g.
	// "Africa/Dakar"). Implementations should default to "UTC" rather than
	// erroring when unset.
	GetTenantTimezone(ctx context.Context, tenantID sharedDomain.ID) (string, error)
}

// TenantLister is the consumer-owned port enumerating tenants the sweep must
// visit. Satisfied by an adapter over the existing cross-tenant
// tenant.list_tenants_for_workflow_reconciler() SECURITY DEFINER function
// (the same enumeration the invoice rolling-generator sweep reuses).
type TenantLister interface {
	ListActiveTenantIDs(ctx context.Context) ([]sharedDomain.ID, error)
}

// TaskNotifier is the consumer-owned port for dispatching a reminder/overdue
// notification. Satisfied by an adapter over notifications.NotificationService
// in cmd/api/bootstrap.
type TaskNotifier interface {
	NotifyReminder(ctx context.Context, tenantID, recipientUserID sharedDomain.ID, task *domain.Task) error
	NotifyOverdue(ctx context.Context, tenantID, recipientUserID sharedDomain.ID, task *domain.Task) error
}

// sweepPageLimit bounds how many due-soon/overdue tasks one tenant sweep pass
// fetches per category — generous for a single agency's daily task volume.
const sweepPageLimit = 500

// ReminderSweepService runs one tenant-timezone-aware pass: due-soon reminders
// + overdue surfacing. It has no River dependency itself — the River worker
// (infrastructure/jobs) is a thin adapter that calls SweepAllTenants once per
// periodic job run.
type ReminderSweepService struct {
	tasks    domain.TaskRepository
	tenants  TenantLister
	tz       TenantTimezoneReader
	notifier TaskNotifier
	logger   sharedDomain.Logger
	clock    func() time.Time // seam for tests
}

// NewReminderSweepService constructs a ReminderSweepService. notifier may be
// nil — a safe degrade: due-soon/overdue tasks are simply skipped (NOT
// marked as sent), so they stay pending and are delivered on a later sweep
// once a real notifier is wired, rather than being silently lost.
func NewReminderSweepService(
	tasks domain.TaskRepository,
	tenants TenantLister,
	tz TenantTimezoneReader,
	notifier TaskNotifier,
	logger sharedDomain.Logger,
) *ReminderSweepService {
	return &ReminderSweepService{
		tasks: tasks, tenants: tenants, tz: tz, notifier: notifier, logger: logger,
		clock: time.Now,
	}
}

// SweepResult summarizes one SweepAllTenants pass (for logging/tests).
type SweepResult struct {
	TenantsSwept   int
	RemindersSent  int
	OverdueAlerted int
	TenantsErrored int
}

// SweepAllTenants enumerates active tenants and runs one reminder+overdue pass
// per tenant. A per-tenant failure is logged and does not abort the sweep for
// other tenants (best-effort, matching the financial rolling-sweep's posture).
func (s *ReminderSweepService) SweepAllTenants(ctx context.Context) (SweepResult, error) {
	var result SweepResult
	if s.tenants == nil || s.tasks == nil {
		return result, nil
	}

	tenantIDs, err := s.tenants.ListActiveTenantIDs(ctx)
	if err != nil {
		return result, fmt.Errorf("list active tenants: %w", err)
	}

	for _, tenantID := range tenantIDs {
		reminders, overdue, err := s.sweepTenant(ctx, tenantID)
		result.TenantsSwept++
		result.RemindersSent += reminders
		result.OverdueAlerted += overdue
		if err != nil {
			result.TenantsErrored++
			if s.logger != nil {
				s.logger.Warn("tasks reminder sweep: tenant pass failed",
					sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()},
				)
			}
		}
	}
	return result, nil
}

// sweepTenant runs the due-soon-reminder + overdue passes for one tenant.
func (s *ReminderSweepService) sweepTenant(ctx context.Context, tenantID sharedDomain.ID) (remindersSent, overdueAlerted int, err error) {
	tzName := "UTC"
	if s.tz != nil {
		if resolved, tzErr := s.tz.GetTenantTimezone(ctx, tenantID); tzErr == nil && resolved != "" {
			tzName = resolved
		}
	}
	now := s.clock().UTC()

	startUTC, endUTC, dayErr := LocalDayWindowUTC(now, tzName)
	if dayErr != nil {
		// Unknown/invalid tz — fall back to a UTC calendar day rather than
		// failing the whole tenant pass.
		startUTC, endUTC, _ = LocalDayWindowUTC(now, "UTC")
	}

	// --- due-soon reminders: tasks due within the tenant's "today" window ---
	dueToday, _, listErr := s.tasks.List(ctx, domain.TaskFilter{
		TenantID:        tenantID,
		Statuses:        []domain.TaskStatus{domain.TaskStatusOpen, domain.TaskStatusInProgress},
		DueAfter:        &startUTC,
		DueBefore:       &endUTC,
		ReminderPending: true,
		Limit:           sweepPageLimit,
	})
	if listErr != nil {
		return 0, 0, fmt.Errorf("list due-today tasks: %w", listErr)
	}
	for _, task := range dueToday {
		if task.AssigneeUserID == nil {
			continue
		}
		// No notifier wired: skip WITHOUT marking as sent, so the reminder
		// stays pending and is delivered on a later sweep once a notifier is
		// wired, rather than being silently lost.
		if s.notifier == nil {
			continue
		}
		if notifyErr := s.notifier.NotifyReminder(ctx, tenantID, *task.AssigneeUserID, task); notifyErr != nil {
			if s.logger != nil {
				s.logger.Warn("tasks reminder sweep: reminder notification failed",
					sharedDomain.Field{Key: "task_id", Value: task.ID.String()},
					sharedDomain.Field{Key: "error", Value: notifyErr.Error()})
			}
			continue
		}
		if markErr := s.tasks.MarkReminderSent(ctx, task.ID, tenantID, now); markErr == nil {
			remindersSent++
		}
	}

	// --- overdue surfacing: a plain UTC-instant comparison, no tz involved ---
	overdueTasks, _, listErr := s.tasks.List(ctx, domain.TaskFilter{
		TenantID:                   tenantID,
		OverdueAsOf:                &now,
		OverdueNotificationPending: true,
		Limit:                      sweepPageLimit,
	})
	if listErr != nil {
		return remindersSent, 0, fmt.Errorf("list overdue tasks: %w", listErr)
	}
	for _, task := range overdueTasks {
		if task.AssigneeUserID == nil {
			continue
		}
		if s.notifier == nil {
			continue
		}
		if notifyErr := s.notifier.NotifyOverdue(ctx, tenantID, *task.AssigneeUserID, task); notifyErr != nil {
			if s.logger != nil {
				s.logger.Warn("tasks reminder sweep: overdue notification failed",
					sharedDomain.Field{Key: "task_id", Value: task.ID.String()},
					sharedDomain.Field{Key: "error", Value: notifyErr.Error()})
			}
			continue
		}
		if markErr := s.tasks.MarkOverdueNotified(ctx, task.ID, tenantID, now); markErr == nil {
			overdueAlerted++
		}
	}

	return remindersSent, overdueAlerted, nil
}

// LocalDayWindowUTC computes the [start, end) UTC instant window
// corresponding to "the calendar day containing `at`, in IANA timezone tz".
// This is the sole timezone-conversion point in the tasks module: everything
// else compares UTC instants directly.
//
// An empty or unrecognized tz falls back to UTC (err is returned so callers
// can log the fallback; the returned window is still valid, computed as UTC).
func LocalDayWindowUTC(at time.Time, tz string) (start, end time.Time, err error) {
	loc, locErr := time.LoadLocation(tz)
	if locErr != nil || tz == "" {
		loc = time.UTC
		err = locErr
	}
	local := at.In(loc)
	startLocal := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	endLocal := startLocal.AddDate(0, 0, 1)
	return startLocal.UTC(), endLocal.UTC(), err
}
