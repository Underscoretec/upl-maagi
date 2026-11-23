package modules

import (
	"context"
	"strings"
	"time"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	notificationDomain "maagi/internal/modules/notifications/domain"
	propertyRepos "maagi/internal/modules/property/infrastructure/repositories"
	reportingServices "maagi/internal/modules/reporting/application/services"
	userServices "maagi/internal/modules/user/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
)

// my_work_adapters.go — Home/My Work Phase 3 bootstrap adapters
// (docs/proposals/agency/home-and-leasing/home-and-leasing-consolidation-proposal.md §2).
//
// Each adapter wraps a real module service/repository to satisfy one of
// reportingServices' narrow, consumer-owned My Work ports. They live here
// (not in the reporting module) precisely so the reporting package never
// imports another module's /domain — see kpi_adapters.go and
// maintenance_adapters.go for the established precedent.

// ---------------------------------------------------------------------------
// UserAgendaReader — scheduling.TenantScheduleRepository
// ---------------------------------------------------------------------------

// userAgendaAdapter wraps scheduling.TenantScheduleRepository to satisfy
// reportingServices.UserAgendaReader for My Work's "my agenda" block.
type userAgendaAdapter struct {
	repo scheduling.TenantScheduleRepository
}

func newUserAgendaAdapter(repo scheduling.TenantScheduleRepository) reportingServices.UserAgendaReader {
	return &userAgendaAdapter{repo: repo}
}

func (a *userAgendaAdapter) GetTodayAgenda(ctx context.Context, tenantID, userID domain.ID, day time.Time) ([]reportingServices.AgendaEvent, error) {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	// Agenda window: today + the next 7 days (matches reporting's agendaWindowDays)
	// so upcoming calendar events surface, not just today's.
	end := start.AddDate(0, 0, 7)

	schedules, err := a.repo.FindCalendarEventsByDateRangeForUser(ctx, tenantID, userID, start, end)
	if err != nil {
		return nil, err
	}

	events := make([]reportingServices.AgendaEvent, 0, len(schedules))
	for _, s := range schedules {
		if s == nil {
			continue
		}
		events = append(events, reportingServices.AgendaEvent{
			Title:     s.EventTitle,
			Location:  s.EventLocation,
			StartTime: s.EventStartTime,
			EndTime:   s.EventEndTime,
			AllDay:    s.IsAllDay,
			EventType: s.CalendarEventType,
		})
	}
	return events, nil
}

// ---------------------------------------------------------------------------
// PortfolioActivityReader — UserActivityService + manager-scoped property IDs
// ---------------------------------------------------------------------------

// portfolioActivityAdapter wraps UserActivityService + the property module's
// manager-scoped property-ID lookup to satisfy
// reportingServices.PortfolioActivityReader for My Work's "portfolio
// activity" block. Deliberately narrow: it never leaks userDomain.UserActivity
// or propertyDomain types past this adapter.
type portfolioActivityAdapter struct {
	activitySvc  *userServices.UserActivityService
	propertyRepo *propertyRepos.PropertyRepository
}

func newPortfolioActivityAdapter(activitySvc *userServices.UserActivityService, propertyRepo *propertyRepos.PropertyRepository) reportingServices.PortfolioActivityReader {
	return &portfolioActivityAdapter{activitySvc: activitySvc, propertyRepo: propertyRepo}
}

func (a *portfolioActivityAdapter) GetPortfolioActivity(ctx context.Context, tenantID, userID domain.ID, limit int) ([]reportingServices.ActivityFeedItem, error) {
	propertyIDs, err := a.propertyRepo.FindIDsByManager(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}
	if len(propertyIDs) == 0 {
		return []reportingServices.ActivityFeedItem{}, nil
	}

	activities, err := a.activitySvc.GetActivitiesByPropertyIDs(ctx, propertyIDs, tenantID, limit, 0)
	if err != nil {
		return nil, err
	}

	items := make([]reportingServices.ActivityFeedItem, 0, len(activities))
	for _, act := range activities {
		if act == nil {
			continue
		}
		summary := strings.TrimSpace(act.Description)
		if summary == "" {
			summary = strings.TrimSpace(act.Action + " " + act.Resource)
		}
		items = append(items, reportingServices.ActivityFeedItem{
			Type:    string(act.Category),
			Summary: summary,
			At:      act.StartedAt,
		})
	}
	return items, nil
}

// ---------------------------------------------------------------------------
// AssignedCaseReader — maintenance's MaintenanceRequestRepository
// ---------------------------------------------------------------------------

// assignedCaseAdapter wraps maintenanceDomain.MaintenanceRequestRepository to
// satisfy reportingServices.AssignedCaseReader for My Work's "my files"
// maintenance block and the overdue KPI.
type assignedCaseAdapter struct {
	repo maintenanceDomain.MaintenanceRequestRepository
}

func newAssignedCaseAdapter(repo maintenanceDomain.MaintenanceRequestRepository) reportingServices.AssignedCaseReader {
	return &assignedCaseAdapter{repo: repo}
}

// newWorkItemCaseReader exposes the same adapter as the unified-queue
// maintenance item source (my_work_items_service.go).
func newWorkItemCaseReader(repo maintenanceDomain.MaintenanceRequestRepository) reportingServices.WorkItemCaseReader {
	return &assignedCaseAdapter{repo: repo}
}

// ListOpenCases returns the tenant's non-terminal maintenance requests as
// normalized work items (unified My Work queue). Completed/cancelled cases are
// excluded; priority is normalized to the task scale (low|medium|high|critical)
// so the board sorts both sources uniformly.
func (a *assignedCaseAdapter) ListOpenCases(ctx context.Context, tenantID domain.ID, limit int) ([]reportingServices.WorkMaintenanceItem, error) {
	reqs, err := a.repo.List(ctx, tenantID, 0, limit)
	if err != nil {
		return nil, err
	}
	items := make([]reportingServices.WorkMaintenanceItem, 0, len(reqs))
	for _, req := range reqs {
		if req == nil {
			continue
		}
		if req.Status == maintenanceDomain.MaintenanceRequestStatusCompleted ||
			req.Status == maintenanceDomain.MaintenanceRequestStatusCancelled {
			continue
		}
		assignedTo := ""
		if req.AssignedTo != nil {
			assignedTo = req.AssignedTo.String()
		}
		unitID := ""
		if req.UnitID != nil {
			unitID = req.UnitID.String()
		}
		items = append(items, reportingServices.WorkMaintenanceItem{
			ID:         req.ID.String(),
			Title:      req.Title,
			Subtitle:   string(req.Category),
			Status:     string(req.Status),
			Priority:   normalizeMaintenancePriority(string(req.Priority)),
			AssignedTo: assignedTo,
			UnitID:     unitID,
			DueAt:      req.UrgentBy,
		})
	}
	return items, nil
}

// normalizeMaintenancePriority maps the maintenance priority scale
// (emergency|urgent|high|medium|low) onto the task scale
// (critical|high|medium|low) the unified queue sorts on.
func normalizeMaintenancePriority(p string) string {
	switch strings.ToLower(p) {
	case "emergency":
		return "critical"
	case "urgent", "high":
		return "high"
	case "medium":
		return "medium"
	case "low":
		return "low"
	default:
		return "medium"
	}
}

func (a *assignedCaseAdapter) GetAssignedCaseSummary(ctx context.Context, tenantID, userID domain.ID) (*reportingServices.AssignedCaseSummary, error) {
	assigned, err := a.repo.FindByAssignee(ctx, userID, tenantID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := startOfDay.AddDate(0, 0, 1)
	endOfWeek := startOfDay.AddDate(0, 0, 7)

	byStatus := map[string]int{}
	dueToday, dueThisWeek := 0, 0
	for _, req := range assigned {
		if req == nil {
			continue
		}
		byStatus[string(req.Status)]++

		if req.UrgentBy == nil {
			continue
		}
		if req.Status == maintenanceDomain.MaintenanceRequestStatusCompleted ||
			req.Status == maintenanceDomain.MaintenanceRequestStatusCancelled {
			continue
		}
		due := *req.UrgentBy
		if !due.Before(startOfDay) && due.Before(endOfDay) {
			dueToday++
		}
		if !due.Before(startOfDay) && due.Before(endOfWeek) {
			dueThisWeek++
		}
	}

	// Overdue is computed from the tenant-wide overdue query, filtered down to
	// this user's assignments (per the proposal: "FindOverdueRequests filtered
	// to assignee"). A failure here degrades overdue to 0 rather than failing
	// the whole summary — the assigned-case breakdown above is still useful.
	overdue := 0
	if overdueList, oerr := a.repo.FindOverdueRequests(ctx, tenantID); oerr == nil {
		for _, req := range overdueList {
			if req != nil && req.AssignedTo != nil && *req.AssignedTo == userID {
				overdue++
			}
		}
	}

	return &reportingServices.AssignedCaseSummary{
		ByStatus:    byStatus,
		Overdue:     overdue,
		DueToday:    dueToday,
		DueThisWeek: dueThisWeek,
	}, nil
}

// ---------------------------------------------------------------------------
// NotificationCountReader — notifications' NotificationRepository
// ---------------------------------------------------------------------------

// notificationCountAdapter wraps notificationDomain.NotificationRepository to
// satisfy reportingServices.NotificationCountReader for My Work's
// awaiting_third_party KPI.
type notificationCountAdapter struct {
	repo notificationDomain.NotificationRepository
}

func newNotificationCountAdapter(repo notificationDomain.NotificationRepository) reportingServices.NotificationCountReader {
	return &notificationCountAdapter{repo: repo}
}

func (a *notificationCountAdapter) GetUnreadCount(ctx context.Context, tenantID, userID domain.ID) (int, error) {
	count, err := a.repo.GetUnreadCount(ctx, userID, tenantID)
	if err != nil {
		return 0, err
	}
	return int(count), nil
}
