package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	taxServices "maagi/internal/modules/tax/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// withholding_request_worker.go — the daily check of renter withholding proofs (property tax redesign
// §6.2 part 6): for every agency, the renters whose proof is missing after the owner's instalment date get
// the official request, once.

// defaultWithholdingRequestCron runs the check daily at 08:00 UTC (after the 07:00 instalment pass).
const defaultWithholdingRequestCron = "CRON_TZ=UTC 0 0 8 * * *"

// WithholdingTenantLister lists the agencies to check (a cross-tenant read).
type WithholdingTenantLister interface {
	ListActiveTenantIDs(ctx context.Context) ([]domain.ID, error)
}

// WithholdingRequestJobArgs triggers one pass over every agency.
type WithholdingRequestJobArgs struct{}

// Kind implements river.JobArgs.
func (WithholdingRequestJobArgs) Kind() string { return "tax_withholding_proof_requests" }

type withholdingRequestWorker struct {
	river.WorkerDefaults[WithholdingRequestJobArgs]
	svc     *taxServices.WithholdingProofService
	tenants WithholdingTenantLister
	logger  *slog.Logger
	now     func() time.Time
}

func (w *withholdingRequestWorker) Work(ctx context.Context, _ *river.Job[WithholdingRequestJobArgs]) error {
	return RunWithholdingRequests(ctx, w.svc, w.tenants, w.now(), w.logger)
}

// RunWithholdingRequests sends the due official requests of every agency. A failing agency is logged and
// the others go on.
func RunWithholdingRequests(ctx context.Context, svc *taxServices.WithholdingProofService, tenants WithholdingTenantLister, today time.Time, logger *slog.Logger) error {
	ids, err := tenants.ListActiveTenantIDs(ctx)
	if err != nil {
		return fmt.Errorf("list agencies for withholding requests: %w", err)
	}
	for _, id := range ids {
		tctx := database.ContextWithUserRole(database.ContextWithTenant(ctx, id.String()), database.RoleAppUser)
		sent, failed, err := svc.SendDueRequests(tctx, id, today)
		if logger != nil && (sent > 0 || failed > 0 || err != nil) {
			logger.Info("renter withholding requests", "tenant_id", id.String(), "sent", sent, "not_delivered", failed, "error", err)
		}
	}
	return nil
}

// WithholdingRequestJobConfig builds the River config of the daily check (empty cron: daily 08:00 UTC).
func WithholdingRequestJobConfig(workers *river.Workers, svc *taxServices.WithholdingProofService, tenants WithholdingTenantLister, cronExpr string, logger *slog.Logger) (*river.Config, error) {
	if cronExpr == "" {
		cronExpr = defaultWithholdingRequestCron
	}
	schedule, err := cronParser.Parse(cronExpr)
	if err != nil {
		return nil, fmt.Errorf("parse withholding request cron %q: %w", cronExpr, err)
	}
	if workers == nil {
		workers = river.NewWorkers()
	}
	river.AddWorker(workers, &withholdingRequestWorker{svc: svc, tenants: tenants, logger: logger, now: time.Now})
	// The tax queue is declared by the instalment job's config (TaxInstallmentJobConfig); this job only
	// adds its worker and schedule to it.
	return &river.Config{
		Schema:  "jobs",
		Logger:  logger,
		Workers: workers,
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(schedule, func() (river.JobArgs, *river.InsertOpts) {
				return WithholdingRequestJobArgs{}, &river.InsertOpts{Queue: taxQueue}
			}, &river.PeriodicJobOpts{RunOnStart: false}),
		},
	}, nil
}
