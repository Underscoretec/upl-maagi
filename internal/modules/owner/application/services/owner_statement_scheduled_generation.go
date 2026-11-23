package services

import (
	"context"
	"fmt"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// owner_statement_scheduled_generation.go — the scheduled (cron-triggered) owner
// statement run. Config reorg axis F / G1: closes the gap where the
// monthly_owner_statements schedule rendered a statement *document* but persisted
// no owner.owner_statements record. GenerateScheduledStatements issues a real,
// idempotent statement per active owner (which in turn triggers the PDF), so the
// scheduled path produces the authoritative statement record + its document.

// ScheduledStatementRun reports the per-tenant outcome of a scheduled run.
type ScheduledStatementRun struct {
	Generated int // new statements issued
	Skipped   int // owners that already had a statement for the period
	Failed    int // owners whose generation errored (run continues)
}

// GenerateScheduledStatements issues a monthly statement for every active owner in
// the tenant for the given period, skipping owners that already have a statement
// for that period (idempotent re-fire). Each issued statement persists the
// owner.owner_statements record AND triggers the PDF render via GenerateStatement.
// Per-owner failures are logged and counted; the run continues.
func (s *OwnerStatementService) GenerateScheduledStatements(
	ctx context.Context,
	tenantID domain.ID,
	period ownerDomain.StatementPeriod,
	generatedBy domain.ID,
) (ScheduledStatementRun, error) {
	var run ScheduledStatementRun

	owners, err := s.ownerRepo.List(ctx, tenantID, ownerDomain.OwnerFilters{
		Status: "active",
		Page:   1,
		Limit:  10000, // one page: all active owners for the tenant
	})
	if err != nil {
		return run, fmt.Errorf("list active owners: %w", err)
	}

	for i := range owners.Owners {
		owner := owners.Owners[i]

		exists, exErr := s.statementExistsForPeriod(ctx, tenantID, owner.ID, period)
		if exErr != nil {
			s.logger.Warn("scheduled owner statement: existence check failed; skipping owner",
				domain.Field{Key: "owner_id", Value: owner.ID},
				domain.Field{Key: "error", Value: exErr.Error()},
			)
			run.Failed++
			continue
		}
		if exists {
			run.Skipped++
			continue
		}

		if _, gErr := s.GenerateStatement(ctx, GenerateStatementRequest{
			OwnerID:       owner.ID,
			TenantID:      tenantID,
			GeneratedBy:   generatedBy,
			StatementType: ownerDomain.StatementTypeMonthly,
			Period:        period,
			IncludeEmpty:  true, // scheduled run is a full audit — include zero-rent active-lease properties
		}); gErr != nil {
			s.logger.Warn("scheduled owner statement: generation failed",
				domain.Field{Key: "owner_id", Value: owner.ID},
				domain.Field{Key: "error", Value: gErr.Error()},
			)
			run.Failed++
			continue
		}
		run.Generated++
	}

	return run, nil
}

// statementExistsForPeriod reports whether an owner already has a statement whose
// period falls in [period.StartDate, period.EndDate]. Mirrors the idempotency
// probe used by findStatementForPeriod in the financial-integration flow.
func (s *OwnerStatementService) statementExistsForPeriod(
	ctx context.Context,
	tenantID, ownerID domain.ID,
	period ownerDomain.StatementPeriod,
) (bool, error) {
	ps, pe := period.StartDate, period.EndDate
	res, err := s.financialRepo.GetStatementsByOwner(ctx, tenantID, ownerID, ownerDomain.StatementFilters{
		PeriodStart: &ps,
		PeriodEnd:   &pe,
		Page:        1,
		Limit:       1,
	})
	if err != nil {
		return false, err
	}
	return res != nil && len(res.Statements) > 0, nil
}

// MonthlyStatementPeriod builds a full-calendar-month StatementPeriod (UTC) for
// the given year/month. Exported for the scheduling action handler.
func MonthlyStatementPeriod(year int, month time.Month) ownerDomain.StatementPeriod {
	start := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0).Add(-time.Second)
	return ownerDomain.StatementPeriod{
		StartDate: start,
		EndDate:   end,
		Month:     int(month),
		Year:      year,
		Quarter:   (int(month)-1)/3 + 1,
	}
}
