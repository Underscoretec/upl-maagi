package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// funding_plan_activation_worker.go — the daily activation of owner-approved funding plan versions (property
// tax redesign P0.3 part B, section 4.2 step 4): a version approved before its effective_from becomes active
// when the date is reached, and the previous active version is superseded on that date.

// defaultFundingPlanActivationCron runs the pass daily at 00:10 UTC, before the day's rent allocations.
const defaultFundingPlanActivationCron = "CRON_TZ=UTC 0 10 0 * * *"

// FundingPlanActivator activates the approved versions of one agency whose date has been reached.
type FundingPlanActivator interface {
	ActivateDue(ctx context.Context, tenantID domain.ID, asOf time.Time) (int, error)
}

// FundingPlanActivationJobArgs triggers one pass over every agency.
type FundingPlanActivationJobArgs struct{}

// Kind implements river.JobArgs.
func (FundingPlanActivationJobArgs) Kind() string { return "tax_funding_plan_activation" }

type fundingPlanActivationWorker struct {
	river.WorkerDefaults[FundingPlanActivationJobArgs]
	svc     FundingPlanActivator
	tenants WithholdingTenantLister
	logger  *slog.Logger
	now     func() time.Time
}

func (w *fundingPlanActivationWorker) Work(ctx context.Context, _ *river.Job[FundingPlanActivationJobArgs]) error {
	return RunFundingPlanActivation(ctx, w.svc, w.tenants, w.now(), w.logger)
}

// RunFundingPlanActivation activates the due versions of every agency. A failing agency is logged and the
// others go on.
func RunFundingPlanActivation(ctx context.Context, svc FundingPlanActivator, tenants WithholdingTenantLister, today time.Time, logger *slog.Logger) error {
	ids, err := tenants.ListActiveTenantIDs(ctx)
	if err != nil {
		return fmt.Errorf("list agencies for funding plan activation: %w", err)
	}
	for _, id := range ids {
		tctx := database.ContextWithUserRole(database.ContextWithTenant(ctx, id.String()), database.RoleAppUser)
		n, err := svc.ActivateDue(tctx, id, today)
		if logger != nil && (n > 0 || err != nil) {
			logger.Info("funding plan activation", "tenant_id", id.String(), "activated", n, "error", err)
		}
	}
	return nil
}

// FundingPlanActivationJobConfig builds the River config of the daily activation (empty cron: daily 00:10 UTC).
func FundingPlanActivationJobConfig(workers *river.Workers, svc FundingPlanActivator, tenants WithholdingTenantLister, cronExpr string, logger *slog.Logger) (*river.Config, error) {
	if cronExpr == "" {
		cronExpr = defaultFundingPlanActivationCron
	}
	schedule, err := cronParser.Parse(cronExpr)
	if err != nil {
		return nil, fmt.Errorf("parse funding plan activation cron %q: %w", cronExpr, err)
	}
	if workers == nil {
		workers = river.NewWorkers()
	}
	river.AddWorker(workers, &fundingPlanActivationWorker{svc: svc, tenants: tenants, logger: logger, now: time.Now})
	// The tax queue is declared by TaxQueueJobConfig; this job only adds
	// its worker and schedule to it.
	return &river.Config{
		Schema:  "jobs",
		Logger:  logger,
		Workers: workers,
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(schedule, func() (river.JobArgs, *river.InsertOpts) {
				return FundingPlanActivationJobArgs{}, &river.InsertOpts{Queue: taxQueue}
			}, &river.PeriodicJobOpts{RunOnStart: false}),
		},
	}, nil
}
