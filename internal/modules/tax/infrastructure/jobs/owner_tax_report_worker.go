package jobs

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/riverqueue/river"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// owner_tax_report_worker.go — the owner's tax report on its schedule (property tax redesign P0.5c, RG7). Once a day
// every agency sends the reports due: after each quarter end to individuals, after the end of June and December to
// legal entities, within a week of the period's end. A report is sent once per owner and period, so a repeated or
// late run sends nothing twice.

// defaultOwnerTaxReportCron runs the pass at 06:00 UTC.
const defaultOwnerTaxReportCron = "CRON_TZ=UTC 0 0 6 * * *"

// OwnerTaxReportScheduler sends one agency's reports due today.
type OwnerTaxReportScheduler interface {
	RunSchedule(ctx context.Context, tenantID sharedDomain.ID) error
}

// OwnerTaxReportsJobArgs triggers the daily pass over every agency.
type OwnerTaxReportsJobArgs struct{}

// Kind implements river.JobArgs.
func (OwnerTaxReportsJobArgs) Kind() string { return "tax_owner_reports" }

type ownerTaxReportsWorker struct {
	river.WorkerDefaults[OwnerTaxReportsJobArgs]
	svc     func() OwnerTaxReportScheduler
	tenants WithholdingTenantLister
	logger  *slog.Logger
}

func (w *ownerTaxReportsWorker) Work(ctx context.Context, _ *river.Job[OwnerTaxReportsJobArgs]) error {
	svc := w.svc()
	if svc == nil {
		return fmt.Errorf("owner tax reports: the report service is not wired")
	}
	return RunOwnerTaxReports(ctx, svc, w.tenants, w.logger)
}

// RunOwnerTaxReports sends every agency's reports due today. A failing agency is logged and the others go on.
func RunOwnerTaxReports(ctx context.Context, svc OwnerTaxReportScheduler, tenants WithholdingTenantLister, logger *slog.Logger) error {
	ids, err := tenants.ListActiveTenantIDs(ctx)
	if err != nil {
		return fmt.Errorf("list agencies for the owner tax reports: %w", err)
	}
	for _, id := range ids {
		tctx := database.ContextWithUserRole(database.ContextWithTenant(ctx, id.String()), database.RoleAppUser)
		if err := svc.RunSchedule(tctx, id); err != nil && logger != nil {
			logger.Warn("owner tax reports failed", "tenant_id", id.String(), "error", err.Error())
		}
	}
	return nil
}

// OwnerTaxReportJobConfig registers the worker on the tax queue and its daily schedule (empty cron: 06:00 UTC).
// svc is resolved per run (the routes build the service after the jobs register).
func OwnerTaxReportJobConfig(workers *river.Workers, svc func() OwnerTaxReportScheduler, tenants WithholdingTenantLister, cronExpr string, logger *slog.Logger) (*river.Config, error) {
	if cronExpr == "" {
		cronExpr = defaultOwnerTaxReportCron
	}
	schedule, err := cronParser.Parse(cronExpr)
	if err != nil {
		return nil, fmt.Errorf("parse owner tax report cron %q: %w", cronExpr, err)
	}
	if workers == nil {
		workers = river.NewWorkers()
	}
	river.AddWorker(workers, &ownerTaxReportsWorker{svc: svc, tenants: tenants, logger: logger})
	return &river.Config{
		Schema:  "jobs",
		Logger:  logger,
		Workers: workers,
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(schedule, func() (river.JobArgs, *river.InsertOpts) {
				return OwnerTaxReportsJobArgs{}, &river.InsertOpts{Queue: taxQueue}
			}, &river.PeriodicJobOpts{RunOnStart: false}),
		},
	}, nil
}
