package modules

import (
	"context"
	"fmt"
	"strings"
	"time"

	authServices "maagi/internal/modules/auth/application/services"
	engagementServices "maagi/internal/modules/engagement/application/services"
	financialServices "maagi/internal/modules/financial/application/services"
	reportingServices "maagi/internal/modules/reporting/application/services"
	userServices "maagi/internal/modules/user/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// engagementStatsAdapter wraps EngagementService to satisfy reportingServices.EngagementStatsProvider.
type engagementStatsAdapter struct {
	svc *engagementServices.EngagementService
}

func newEngagementStatsAdapter(svc *engagementServices.EngagementService) reportingServices.EngagementStatsProvider {
	return &engagementStatsAdapter{svc: svc}
}

func (a *engagementStatsAdapter) GetStatistics(ctx context.Context, tenantID domain.ID) (*reportingServices.EngagementStatsResult, error) {
	resp, err := a.svc.GetStatistics(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return &reportingServices.EngagementStatsResult{
		Total:           resp.Total,
		ByStatus:        resp.ByStatus,
		ByType:          resp.ByType,
		ByTypeAndStatus: resp.ByTypeAndStatus,
		ExpiringSoon:    resp.ExpiringSoon,
		DraftsCount:     resp.DraftsCount,
	}, nil
}

// agencyStatsAdapter wraps AgencyAccountService to satisfy reportingServices.AgencyStatsProvider.
type agencyStatsAdapter struct {
	svc *financialServices.AgencyAccountService
}

func newAgencyStatsAdapter(svc *financialServices.AgencyAccountService) reportingServices.AgencyStatsProvider {
	return &agencyStatsAdapter{svc: svc}
}

func (a *agencyStatsAdapter) GetStats(ctx context.Context, tenantID domain.ID) (*reportingServices.AgencyStatsResult, error) {
	resp, err := a.svc.GetStats(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return &reportingServices.AgencyStatsResult{
		NetBalance:  resp.NetBalance,
		MTDIncome:   resp.MTDIncome,
		MTDExpenses: resp.MTDExpenses,
	}, nil
}

// activityFeedAdapter wraps UserActivityService to satisfy
// reportingServices.ActivityFeedReader for the Home/Overview recent-activity
// block (Phase 2). Deliberately narrow: it never leaks userDomain.UserActivity
// past this adapter, so the reporting port stays domain-import-free.
type activityFeedAdapter struct {
	svc *userServices.UserActivityService
}

func newActivityFeedAdapter(svc *userServices.UserActivityService) reportingServices.ActivityFeedReader {
	return &activityFeedAdapter{svc: svc}
}

func (a *activityFeedAdapter) GetRecentActivity(ctx context.Context, tenantID domain.ID, limit int) ([]reportingServices.ActivityFeedItem, error) {
	activities, err := a.svc.GetActivitiesByFilters(ctx, userDomain.ActivityFilters{}, tenantID, limit, 0)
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
			summary = strings.TrimSpace(fmt.Sprintf("%s %s", act.Action, act.Resource))
		}
		items = append(items, reportingServices.ActivityFeedItem{
			Type:    string(act.Category),
			Summary: summary,
			At:      act.StartedAt,
		})
	}
	return items, nil
}

// collectionStatsReader is the narrow seam the collection-rate adapter needs:
// a due-date-windowed billed/paid aggregate. Implemented by the concrete
// *repositories.InvoiceRepository (CollectionStatsByDueWindow).
type collectionStatsReader interface {
	CollectionStatsByDueWindow(ctx context.Context, tenantID domain.ID, from, to time.Time) (paidMinor, totalMinor int64, err error)
}

// collectionRateAdapter satisfies reportingServices.CollectionRateReader for the
// Home/Overview financial_cycle block. The rate is "of rent DUE in the current
// calendar month, how much is collected" — keyed on invoice due_date, not
// created_at, so it reflects actual collection performance instead of being
// pinned near 100% whenever few invoices were generated in-month.
type collectionRateAdapter struct {
	reader collectionStatsReader
}

func newCollectionRateAdapter(reader collectionStatsReader) reportingServices.CollectionRateReader {
	return &collectionRateAdapter{reader: reader}
}

func (a *collectionRateAdapter) GetCollectionRate(ctx context.Context, tenantID domain.ID) (float64, error) {
	if a.reader == nil {
		return 0, nil
	}
	now := time.Now().UTC()
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, 0) // exclusive upper bound: start of next month
	paid, total, err := a.reader.CollectionStatsByDueWindow(ctx, tenantID, from, to)
	if err != nil {
		return 0, err
	}
	if total <= 0 {
		return 0, nil
	}
	return float64(paid) / float64(total) * 100, nil
}

// financialViewCheckerAdapter wraps AuthorizationService to satisfy
// reportingServices.FinancialViewChecker, gating the Home/Overview
// financial_cycle block on the financial:view permission (Phase 2; see
// docs/proposals/agency/home-and-leasing/permission-matrix.md §4).
type financialViewCheckerAdapter struct {
	authz *authServices.AuthorizationService
}

func newFinancialViewCheckerAdapter(authz *authServices.AuthorizationService) reportingServices.FinancialViewChecker {
	return &financialViewCheckerAdapter{authz: authz}
}

func (a *financialViewCheckerAdapter) CanViewFinancials(ctx context.Context, userID domain.ID) bool {
	allowed, err := a.authz.CanAccessResource(ctx, userID, "financial", "view")
	if err != nil {
		return false
	}
	return allowed
}
