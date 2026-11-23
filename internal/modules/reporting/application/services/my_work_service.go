package services

import (
	"context"
	"sort"
	"time"

	"maagi/internal/shared/domain"
)

// my_work_service.go — Home/My Work Phase 3
// (docs/proposals/agency/home-and-leasing/home-and-leasing-consolidation-proposal.md §2).
//
// GetMyWork is a personal, per-user aggregation scoped to the logged-in user
// and their portfolio — distinct from GetAgencyOverview (Phase 2), which is
// agency-wide. It composes four narrow, consumer-owned read ports, mirroring
// the Phase 2 pattern (agency_overview_service.go):
//   - UserAgendaReader        (today's calendar events for the user)
//   - PortfolioActivityReader (recent activity scoped to properties the user manages)
//   - AssignedCaseReader      (maintenance case counts assigned to the user)
//   - NotificationCountReader (unread notification count for the user)
// None of these ports import another module's /domain package (the
// cross-module coupling ratchet, internal/architecture/cross_module_baseline.txt,
// only allows shrinking that set); adapters live in cmd/api/bootstrap.
//
// Editable "day" task types (owner-decision, collection follow-up,
// move-in/out, dispute) have no assignable work item yet — that is the
// net-new `tasks` module in Phase 4. This aggregation only reads what already
// exists: maintenance is the sole module with staff assignment today, and
// work orders are contractor-scoped (no staff assignee) — both gaps are
// surfaced via MyFiles.Notes rather than silently omitted.

// AgendaEvent is one entry in My Work's "my agenda" block — a narrow
// projection of a calendar event (shared/domain/scheduling.TenantSchedule)
// scoped to events the caller created or is an attendee of. Deliberately
// narrow (no scheduling domain types) so this port stays outside the
// cross-module coupling ratchet.
type AgendaEvent struct {
	Title     string     `json:"title"`
	Location  string     `json:"location,omitempty"`
	StartTime *time.Time `json:"start_time,omitempty"`
	EndTime   *time.Time `json:"end_time,omitempty"`
	AllDay    bool       `json:"all_day"`
	EventType string     `json:"event_type,omitempty"`
}

// UserAgendaReader is the consumer-owned port for My Work's "my agenda"
// block. Satisfied by an adapter over
// scheduling.TenantScheduleRepository.FindCalendarEventsByDateRangeForUser.
type UserAgendaReader interface {
	// GetTodayAgenda returns the calendar events relevant to userID (attendee
	// or creator) whose date range covers the calendar day containing day.
	GetTodayAgenda(ctx context.Context, tenantID, userID domain.ID, day time.Time) ([]AgendaEvent, error)
}

// PortfolioActivityReader is the consumer-owned port for My Work's
// "portfolio activity" block — recent activity scoped to the properties the
// caller manages (property.properties.manager_id). Satisfied by an adapter
// over UserActivityService.GetActivitiesByPropertyIDs + a manager-scoped
// property-ID lookup (property.PropertyRepository.FindIDsByManager).
type PortfolioActivityReader interface {
	// GetPortfolioActivity returns up to limit of the most recent activities
	// in userID's portfolio, newest first.
	GetPortfolioActivity(ctx context.Context, tenantID, userID domain.ID, limit int) ([]ActivityFeedItem, error)
}

// AssignedCaseSummary bundles My Work's "my files" maintenance case counts
// for one user: open+closed cases broken down by status, plus due-date
// buckets computed from open cases' UrgentBy field.
type AssignedCaseSummary struct {
	ByStatus    map[string]int `json:"by_status"`
	Overdue     int            `json:"overdue"`
	DueToday    int            `json:"due_today"`
	DueThisWeek int            `json:"due_this_week"`
}

// AssignedCaseReader is the consumer-owned port for My Work's "my files"
// maintenance block and the overdue KPI. Satisfied by an adapter over
// maintenance's MaintenanceRequestRepository (FindByAssignee +
// FindOverdueRequests, filtered to the caller).
type AssignedCaseReader interface {
	GetAssignedCaseSummary(ctx context.Context, tenantID, userID domain.ID) (*AssignedCaseSummary, error)
}

// NotificationCountReader is the consumer-owned port for My Work's
// awaiting_third_party KPI (unread notification count). Satisfied by an
// adapter over notifications' NotificationRepository.GetUnreadCount.
type NotificationCountReader interface {
	GetUnreadCount(ctx context.Context, tenantID, userID domain.ID) (int, error)
}

// TaskCounts mirrors the native `tasks` module's contribution to My Work's KPI
// strip — the counts are ADDED to maintenance's (via AssignedCaseReader) to
// give the full cross-module to_do/overdue picture Phase 3 could not.
type TaskCounts struct {
	Overdue     int `json:"overdue"`
	DueToday    int `json:"due_today"`
	DueThisWeek int `json:"due_this_week"`
}

// TaskCategoryCounts mirrors My Work's "my files" case-count breakdown for the
// native task categories that had no assignable work item before Phase 4.
type TaskCategoryCounts struct {
	OwnerDecisions int `json:"owner_decisions"`
	Collection     int `json:"collection"`
	MoveInOut      int `json:"move_in_out"`
	Disputes       int `json:"disputes"`
}

// TasksReader is the consumer-owned port over the Phase 4 `tasks` module —
// replaces the Phase 3 owner-decision/collection/move-in-out/dispute stubs.
// Satisfied by an adapter over tasks' TaskService in cmd/api/bootstrap.
// Maintenance stays folded in via the existing AssignedCaseReader (tasks does
// NOT duplicate maintenance's own assignment tracking).
type TasksReader interface {
	// GetMyDayTaskCounts returns userID's assigned-task KPI counts (overdue,
	// due today, due this week) across ALL native task categories.
	GetMyDayTaskCounts(ctx context.Context, tenantID, userID domain.ID) (*TaskCounts, error)
	// GetMyFilesByCategory returns userID's open/in_progress task counts,
	// broken down by the "my files" categories.
	GetMyFilesByCategory(ctx context.Context, tenantID, userID domain.ID) (*TaskCategoryCounts, error)
}

// MyFilesMaintenance mirrors My Work's maintenance case-count breakdown.
type MyFilesMaintenance struct {
	ByStatus map[string]int `json:"by_status"`
	Total    int            `json:"total"`
}

// MyFiles mirrors My Work's "my files" case-count block. Maintenance is
// sourced from AssignedCaseReader; owner-decisions/collection/move-in-out/
// disputes are sourced from the Phase 4 `tasks` module via TasksReader. Work
// orders remain a known gap (contractor-scoped only, no staff assignee) —
// surfaced via Notes rather than silently omitted.
type MyFiles struct {
	Maintenance    MyFilesMaintenance `json:"maintenance"`
	WorkOrders     int                `json:"work_orders"`
	OwnerDecisions int                `json:"owner_decisions"`
	Collection     int                `json:"collection"`
	MoveInOut      int                `json:"move_in_out"`
	Disputes       int                `json:"disputes"`
	Notes          []string           `json:"notes,omitempty"`
}

// MyWorkKPICounts mirrors My Work's KPI strip.
type MyWorkKPICounts struct {
	// Overdue counts overdue maintenance requests assigned to the caller.
	Overdue int `json:"overdue"`
	// AwaitingThirdParty counts the caller's unread notifications.
	AwaitingThirdParty int `json:"awaiting_third_party"`
	// ToDoToday/ThisWeek are derived from assigned-maintenance due dates
	// (UrgentBy) only — full cross-module task counts are Phase 4.
	ToDoToday int `json:"to_do_today"`
	ThisWeek  int `json:"this_week"`
}

// MyWorkResponse is the response for GET /api/v1/reporting/my-work.
type MyWorkResponse struct {
	MyAgenda          []AgendaEvent      `json:"my_agenda"`
	PortfolioActivity []ActivityFeedItem `json:"portfolio_activity"`
	MyFiles           MyFiles            `json:"my_files"`
	KPICounts         MyWorkKPICounts    `json:"kpi_counts"`
	LastUpdated       time.Time          `json:"last_updated"`
}

// myWorkPortfolioActivityLimit caps My Work's portfolio-activity feed.
const myWorkPortfolioActivityLimit = 10

// myFilesGapNotes documents the "my files" case types still lacking a
// staff-assignable work item after Phase 4 — work orders remain
// contractor-scoped only (owner_decisions/collection/move_in_out/disputes are
// now sourced from the `tasks` module via TasksReader).
var myFilesGapNotes = []string{
	"work_orders are contractor-scoped only (no staff assignee)",
}

// GetMyWork assembles the personal, per-user Home/My Work aggregation: today's
// agenda, portfolio activity, assigned maintenance case counts, and KPI
// counts. Unlike GetAgencyOverview (agency-wide), every block here is scoped
// to userID. Each read-port is nil-safe so the response degrades gracefully
// (empty slice / zero counts) when a dependency hasn't been wired or a
// per-block read fails.
func (s *KPITrackerService) GetMyWork(ctx context.Context, tenantID, userID domain.ID) (*MyWorkResponse, error) {
	response := &MyWorkResponse{
		MyAgenda:          []AgendaEvent{},
		PortfolioActivity: []ActivityFeedItem{},
		MyFiles: MyFiles{
			Maintenance: MyFilesMaintenance{ByStatus: map[string]int{}},
			Notes:       myFilesGapNotes,
		},
		LastUpdated: time.Now(),
	}

	// My agenda — calendar events for the window PLUS the caller's own upcoming
	// dated work (tasks + maintenance due within the window), time-ordered.
	// Non-blocking, nil-safe: a missing source simply contributes nothing.
	response.MyAgenda = s.buildAgenda(ctx, tenantID, userID, response.LastUpdated)

	// Portfolio activity — non-blocking, nil-safe.
	if s.portfolioActivityReader != nil {
		if items, err := s.portfolioActivityReader.GetPortfolioActivity(ctx, tenantID, userID, myWorkPortfolioActivityLimit); err == nil {
			response.PortfolioActivity = items
		}
	}

	// My files (maintenance) + the overdue/to-do KPIs it feeds — non-blocking,
	// nil-safe.
	var overdue, toDoToday, thisWeek int
	if s.assignedCaseReader != nil {
		if summary, err := s.assignedCaseReader.GetAssignedCaseSummary(ctx, tenantID, userID); err == nil && summary != nil {
			if summary.ByStatus != nil {
				response.MyFiles.Maintenance.ByStatus = summary.ByStatus
			}
			total := 0
			for _, count := range response.MyFiles.Maintenance.ByStatus {
				total += count
			}
			response.MyFiles.Maintenance.Total = total
			overdue = summary.Overdue
			toDoToday = summary.DueToday
			thisWeek = summary.DueThisWeek
		}
	}

	// Awaiting third party (unread notifications) — non-blocking, nil-safe.
	var awaitingThirdParty int
	if s.notificationCountReader != nil {
		if count, err := s.notificationCountReader.GetUnreadCount(ctx, tenantID, userID); err == nil {
			awaitingThirdParty = count
		}
	}

	// Native tasks (Phase 4) — "my files" owner-decision/collection/
	// move-in-out/dispute counts, and their contribution to the KPI strip
	// (ADDED to maintenance's overdue/due-today/due-this-week, not replacing
	// it — My Work's counts are cross-module). Non-blocking, nil-safe.
	if s.tasksReader != nil {
		if categories, err := s.tasksReader.GetMyFilesByCategory(ctx, tenantID, userID); err == nil && categories != nil {
			response.MyFiles.OwnerDecisions = categories.OwnerDecisions
			response.MyFiles.Collection = categories.Collection
			response.MyFiles.MoveInOut = categories.MoveInOut
			response.MyFiles.Disputes = categories.Disputes
		}
		if counts, err := s.tasksReader.GetMyDayTaskCounts(ctx, tenantID, userID); err == nil && counts != nil {
			overdue += counts.Overdue
			toDoToday += counts.DueToday
			thisWeek += counts.DueThisWeek
		}
	}

	response.KPICounts = MyWorkKPICounts{
		Overdue:            overdue,
		AwaitingThirdParty: awaitingThirdParty,
		ToDoToday:          toDoToday,
		ThisWeek:           thisWeek,
	}

	return response, nil
}

// agendaWindowDays is how far ahead "My agenda" looks (today + the next N days);
// agendaMaxItems caps the merged list.
const (
	agendaWindowDays = 7
	agendaMaxItems   = 8
)

// buildAgenda merges calendar events with the caller's upcoming dated work into
// one time-ordered agenda. Each source is nil-safe and non-blocking.
func (s *KPITrackerService) buildAgenda(ctx context.Context, tenantID, userID domain.ID, now time.Time) []AgendaEvent {
	agenda := []AgendaEvent{}
	if s.userAgendaReader != nil {
		if events, err := s.userAgendaReader.GetTodayAgenda(ctx, tenantID, userID, now); err == nil {
			agenda = append(agenda, events...)
		}
	}
	agenda = append(agenda, s.upcomingWorkItemAgenda(ctx, tenantID, userID, now)...)
	sortAgenda(agenda)
	if len(agenda) > agendaMaxItems {
		agenda = agenda[:agendaMaxItems]
	}
	return agenda
}

// upcomingWorkItemAgenda surfaces the caller's own tasks + maintenance cases
// due within the agenda window as time-ordered entries, so "My agenda" reflects
// the operator's actual upcoming work (not only calendar events). Reuses the
// unified-queue readers — no extra module coupling.
func (s *KPITrackerService) upcomingWorkItemAgenda(ctx context.Context, tenantID, userID domain.ID, now time.Time) []AgendaEvent {
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	end := start.AddDate(0, 0, agendaWindowDays)
	me := userID.String()
	inWindow := func(due *time.Time) bool {
		return due != nil && !due.Before(start) && due.Before(end)
	}

	out := []AgendaEvent{}
	if s.workItemTasksReader != nil {
		if tasks, err := s.workItemTasksReader.ListOpenTasks(ctx, tenantID, myWorkItemsFetchLimit); err == nil {
			for _, t := range tasks {
				if t.AssigneeUserID == me && inWindow(t.DueAt) {
					out = append(out, AgendaEvent{Title: t.Title, StartTime: t.DueAt, AllDay: true, EventType: t.Category})
				}
			}
		}
	}
	if s.workItemCaseReader != nil {
		if cases, err := s.workItemCaseReader.ListOpenCases(ctx, tenantID, myWorkItemsFetchLimit); err == nil {
			for _, c := range cases {
				if c.AssignedTo == me && inWindow(c.DueAt) {
					out = append(out, AgendaEvent{Title: c.Title, StartTime: c.DueAt, AllDay: true, EventType: "maintenance"})
				}
			}
		}
	}
	return out
}

// sortAgenda orders agenda entries by start time (earliest first; undated last).
func sortAgenda(events []AgendaEvent) {
	sort.SliceStable(events, func(i, j int) bool {
		a, b := events[i].StartTime, events[j].StartTime
		if (a == nil) != (b == nil) {
			return a != nil
		}
		if a != nil && b != nil {
			return a.Before(*b)
		}
		return false
	})
}
