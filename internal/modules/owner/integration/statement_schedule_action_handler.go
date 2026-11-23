// Package integration holds the owner module's bridges to shared infrastructure —
// currently the universal-scheduler action handler that generates monthly owner
// statements (config reorg axis F / G1).
package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
)

// ScheduleTypeMonthlyOwnerStatements is the universal-scheduler schedule_type this
// handler serves — the same type the document-only batch handler registers for.
// Registering this handler later (cross-module init) overrides that one, so
// scheduled runs persist a real statement record (and its PDF) instead of a
// document only.
const ScheduleTypeMonthlyOwnerStatements = "monthly_owner_statements"

// OwnerStatementScheduleActionHandler bridges universal-scheduler executions to
// OwnerStatementService.GenerateScheduledStatements. Implements
// scheduler.ScheduleActionHandler.
type OwnerStatementScheduleActionHandler struct {
	statementService *ownerServices.OwnerStatementService
	logger           domain.Logger
}

// NewOwnerStatementScheduleActionHandler constructs the handler.
func NewOwnerStatementScheduleActionHandler(
	svc *ownerServices.OwnerStatementService,
	logger domain.Logger,
) *OwnerStatementScheduleActionHandler {
	return &OwnerStatementScheduleActionHandler{statementService: svc, logger: logger}
}

// Handle issues owner statements for the schedule's tenant and target period.
func (h *OwnerStatementScheduleActionHandler) Handle(
	ctx context.Context,
	schedule *scheduling.TenantSchedule,
	definition *scheduling.ScheduleDefinition,
	execution *scheduling.ScheduleExecution,
) error {
	if h.statementService == nil {
		return fmt.Errorf("owner statement service not available")
	}

	period := resolvePeriod(schedule.Config)
	generatedBy := domain.MustParseID(domain.SystemUserID)

	h.logger.Info("Executing scheduled owner statements",
		domain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		domain.Field{Key: "schedule_type", Value: definition.ScheduleType},
		domain.Field{Key: "tenant_id", Value: schedule.TenantID.String()},
		domain.Field{Key: "period", Value: period.StartDate.Format("2006-01")},
	)

	run, err := h.statementService.GenerateScheduledStatements(ctx, schedule.TenantID, period, generatedBy)

	// Record progress regardless of a terminal error (partial progress is useful).
	_ = execution.UpdateProgress(run.Generated+run.Skipped+run.Failed, run.Generated+run.Skipped, run.Failed)

	if err != nil {
		return err
	}
	// Treat "every owner failed" as a schedule failure; partial success is success.
	if run.Failed > 0 && run.Generated == 0 && run.Skipped == 0 {
		return fmt.Errorf("all %d owner statement generations failed", run.Failed)
	}

	h.logger.Info("Scheduled owner statements completed",
		domain.Field{Key: "tenant_id", Value: schedule.TenantID.String()},
		domain.Field{Key: "generated", Value: run.Generated},
		domain.Field{Key: "skipped", Value: run.Skipped},
		domain.Field{Key: "failed", Value: run.Failed},
	)
	return nil
}

// currentCycleCutoffDay is the day-of-month boundary for the G3 "current vs
// previous cycle" rule: a schedule firing on/after this day covers the current
// (closing) month; firing earlier covers the previous (just-completed) month.
const currentCycleCutoffDay = 15

// resolvePeriod determines the statement period for a fire at time.Now().
func resolvePeriod(raw json.RawMessage) ownerDomain.StatementPeriod {
	return periodForFireDate(time.Now().UTC(), raw)
}

// periodForFireDate is the pure period-selection rule (config reorg axis F / G3).
// An explicit `{"period":"YYYY-MM"}` in config always wins. Otherwise the period
// is chosen "smart" by the fire date: on/after currentCycleCutoffDay → the current
// month (the cycle closing at month-end, e.g. the day-28 default); before it → the
// previous month (an early-firing schedule reports the just-completed cycle).
func periodForFireDate(now time.Time, raw json.RawMessage) ownerDomain.StatementPeriod {
	if len(raw) > 0 {
		var cfg struct {
			Period string `json:"period"`
		}
		if err := json.Unmarshal(raw, &cfg); err == nil && cfg.Period != "" {
			if t, perr := time.Parse("2006-01", cfg.Period); perr == nil {
				return ownerServices.MonthlyStatementPeriod(t.Year(), t.Month())
			}
		}
	}
	ref := now
	if now.Day() < currentCycleCutoffDay {
		ref = now.AddDate(0, -1, 0)
	}
	return ownerServices.MonthlyStatementPeriod(ref.Year(), ref.Month())
}
