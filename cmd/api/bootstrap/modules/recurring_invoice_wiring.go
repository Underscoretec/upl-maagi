package modules

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/cmd/api/bootstrap"
	financialServices "maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/infrastructure/jobs"
	repositories "maagi/internal/modules/financial/infrastructure/repositories"
	financialHandlers "maagi/internal/modules/financial/presentation/handlers"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	taxRepositories "maagi/internal/modules/tax/infrastructure/repositories"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedConfig "maagi/internal/shared/config"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/scheduling"
)

// ─── adapters (bootstrap glue for the IF-5a rolling generator sweeper) ─────────

// sysRunner implements financialServices.SystemRunner over the pgx RunInSystemTx
// (SET LOCAL ROLE, no tenant GUC) for the cross-tenant enumeration — the pgx twin
// of the former RunInSystemContext(app.DB, …).
type sysRunner struct{ pool *pgxpool.Pool }

func (s sysRunner) RunInSystem(ctx context.Context, fn func(context.Context) error) error {
	return database.RunInSystemTx(ctx, s.pool, func(sysCtx context.Context, _ pgx.Tx) error {
		return fn(sysCtx)
	})
}

// tenantListerAdapter implements financialServices.TenantLister via the
// SECURITY DEFINER function tenant.list_tenants_for_workflow_reconciler(), the
// established cross-tenant enumeration pattern (same as the Temporal workflow
// reconciler). A plain FindActive under a system context returns 0 rows because
// tenant.organizations is RLS-filtered and the background/system role carries no
// tenant context; the SECURITY DEFINER function bypasses RLS to see all tenants.
type tenantListerAdapter struct{ pool *pgxpool.Pool }

func (a tenantListerAdapter) ListActiveTenantIDs(ctx context.Context) ([]sharedDomain.ID, error) {
	// Operational tenants only. 'onboarding' tenants can already have activated
	// invoice-mode leases that must be billed; only terminal states (suspended /
	// deleted / cancelled) are excluded. Per-lease billing_mode + the invoice
	// flag are the real gates — this is a coarse tenant-level guard. The SECURITY
	// DEFINER function bypasses RLS; RunInSystemTx (SET LOCAL ROLE, no tenant) is
	// the pgx twin of the former system-context GORM read.
	var ids []sharedDomain.ID
	err := database.RunInSystemTx(ctx, a.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, qErr := tx.Query(ctx,
			`SELECT id::text FROM tenant.list_tenants_for_workflow_reconciler()
			 WHERE status NOT IN ('suspended', 'deleted', 'cancelled', 'archived')`)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		for rows.Next() {
			var s string
			if sErr := rows.Scan(&s); sErr != nil {
				return sErr
			}
			if id, pErr := sharedDomain.ParseID(s); pErr == nil {
				ids = append(ids, id)
			}
		}
		return rows.Err()
	})
	return ids, err
}

// activeLeaseClientListerAdapter implements financialServices.ActiveLeaseClientLister
// for the P0.3 reconciliation drain: the distinct renter (client/profile) ids on a
// tenant's ACTIVE invoice-mode leases. lease.RenterID IS the renter profile id (=
// the credit's client_id), so no renter lookup is needed. Runs in the tenant's
// background RLS context.
type activeLeaseClientListerAdapter struct {
	leases rentalDomain.LeaseRepository
	rls    financialServices.TenantRLSRunner
}

func (a activeLeaseClientListerAdapter) ListActiveLeaseClientIDs(ctx context.Context, tenantID sharedDomain.ID) ([]sharedDomain.ID, error) {
	var ids []sharedDomain.ID
	err := a.rls.RunInTenant(ctx, tenantID, func(rctx context.Context) error {
		leases, lerr := a.leases.FindActiveLeases(rctx, tenantID)
		if lerr != nil {
			return lerr
		}
		for _, l := range leases {
			if l.RenterID == nil || l.RenterID.IsEmpty() {
				continue
			}
			ids = append(ids, *l.RenterID)
		}
		return nil
	})
	return ids, err
}

// reconcileEnqueuer implements financialHandlers.ReconcileEnqueuer over the River
// client — enqueues the on-demand reconciliation job.
type reconcileEnqueuer struct{ host *jobs.JobHost }

func (e reconcileEnqueuer) EnqueueReconcile(ctx context.Context, runID, tenantID, by sharedDomain.ID, rng financialHandlers.ReconcileRangeRequest) error {
	client := e.host.Client()
	if client == nil {
		return fmt.Errorf("background jobs are not running")
	}
	_, err := client.Insert(ctx, jobs.ReconcileJobArgs{
		RunID: runID.String(), TenantID: tenantID.String(), By: by.String(),
		From: rng.From, To: rng.To, BillingStarts: rng.BillingStarts,
	}, nil)
	return err
}

// recurringPeriodStartLister is the narrow slice of *repositories.InvoiceRepository
// the planner needs — the already-issued recurring period_starts per lease.
type recurringPeriodStartLister interface {
	ListRecurringInvoicePeriodStarts(ctx context.Context, leaseID sharedDomain.ID) ([]time.Time, error)
	ListLeaseBilledPeriods(ctx context.Context, leaseID sharedDomain.ID) ([]repositories.BilledPeriod, error)
}

// leaseDefaultsReader is the narrow slice of tenantDomain.TenantRepository the
// planner needs — the tenant-level lease defaults (L2), which carry the tenant's
// payment-profile overrides (incl. lead_time_days). Without this the tenant's
// configured lead time never reaches the sweeper.
type leaseDefaultsReader interface {
	GetLeaseDefaults(ctx context.Context, tenantID sharedDomain.ID) (tenantDomain.LeaseDefaults, error)
}

// renterGenScheduleReader is the narrow slice of the tenant repository the planner
// needs to resolve the tenant's renter generation schedule (config reorg axis F —
// absolute-day vs relative-lead-time). Without it the planner falls back to the L0
// default (DefaultRenterGenerationSchedule).
type renterGenScheduleReader interface {
	GetRenterGenerationSchedule(ctx context.Context, tenantID sharedDomain.ID) (scheduling.GenerationSchedule, error)
}

// recurringPlanAdapter implements financialServices.TenantRecurringPlanner. For
// one tenant (inside its RLS context) it enumerates invoice-mode leases,
// resolves each lease's rent/renter/profile, and computes the due-now recurring
// periods via EffectiveSchedule.DuePeriodsToIssue. This is where the rental
// domain dependency lives, keeping the sweeper service itself rental-free.
type recurringPlanAdapter struct {
	leases        rentalDomain.LeaseRepository
	renters       rentalDomain.RenterProfileRepository
	settings      *rentalServices.LeaseSettingsResolver
	country       financialServices.TenantCountryReader
	countryPack   paymentProfileReader
	leaseDefaults leaseDefaultsReader
	genSchedule   renterGenScheduleReader
	invoices      recurringPeriodStartLister
}

func (a *recurringPlanAdapter) PlanForTenant(ctx context.Context, tenantID sharedDomain.ID, now time.Time, fill financialServices.GenerationFill) ([]financialServices.PlannedRecurringLease, error) {
	leases, err := a.leases.FindActiveLeases(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	// Resolve tenant-level bits once.
	country := ""
	if a.country != nil {
		if c, cErr := a.country.GetCountry(ctx, tenantID); cErr == nil {
			country = c
		}
	}
	var countryProfile *rentalDomain.PaymentProfile
	if a.countryPack != nil {
		if snap, cpErr := a.countryPack.GetPaymentProfileForTenant(ctx, tenantID); cpErr == nil && snap != nil {
			p := rentalServices.SnapshotToPaymentProfile(*snap)
			countryProfile = &p
		}
	}
	// Tenant L2 override (lease_defaults) — carries the tenant's lead_time_days.
	var tenantProfile *rentalDomain.PaymentProfile
	if a.leaseDefaults != nil {
		if d, dErr := a.leaseDefaults.GetLeaseDefaults(ctx, tenantID); dErr == nil && d.PaymentProfile != nil {
			p := rentalServices.SnapshotToPaymentProfile(*d.PaymentProfile)
			tenantProfile = &p
		}
	}
	// Renter generation schedule (config reorg axis F) — the tenant-level knob
	// that governs WHEN each period is generated (absolute day vs relative lead).
	// Resolved once per tenant; the getter returns the L0 default on no-rows/error,
	// so a bad read degrades to the platform default rather than skipping the tenant.
	renterSched := scheduling.DefaultRenterGenerationSchedule()
	if a.genSchedule != nil {
		if gs, gErr := a.genSchedule.GetRenterGenerationSchedule(ctx, tenantID); gErr == nil {
			renterSched = gs
		}
	}

	// Which unbilled periods this run may issue (the domain mirror of fill).
	policy := rentalDomain.FillPolicy{Mode: rentalDomain.FillForward, BillingStarts: fill.BillingStarts, Hold: fill.Hold}
	switch fill.Mode {
	case financialServices.GenerationFillAll:
		policy.Mode = rentalDomain.FillAll
	case financialServices.GenerationFillRange:
		policy = rentalDomain.FillPolicy{Mode: rentalDomain.FillRange, From: fill.From, To: fill.To, BillingStarts: fill.BillingStarts, Hold: fill.Hold}
	}

	var out []financialServices.PlannedRecurringLease
	for _, lease := range leases {
		if lease.RenterID == nil || lease.RenterID.IsEmpty() {
			continue
		}
		renter, rErr := a.renters.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
		if rErr != nil || renter == nil {
			continue // best-effort per lease; a bad renter can't starve the tenant
		}

		// client_id is a soft ref (fk dropped in 20260808051128) and is the renter's
		// stable PROFILE id (rental.renters.id) — canonical billing party, matching
		// statements, the ledger poster, and the numberer. (The former portal-user-id
		// substitution is retired and backfilled — see migration 20260924203749.)
		clientID := renter.GetID()

		var leaseOverride *rentalDomain.PaymentProfile
		if lease.Settings != nil {
			leaseOverride = lease.Settings.PaymentProfile
		}
		// Proper 4-layer resolution in one call: L0 platform default < L1 country
		// pack < L2 tenant lease_defaults < L3 per-lease. (The resolver is now
		// 4-tier — this replaces the former one-override-per-call chaining; the
		// first-invoice adapter resolves the same four tiers identically.)
		profile := a.settings.Resolve(rentalDomain.DefaultPaymentProfile(), countryProfile, tenantProfile, leaseOverride)

		var issued []time.Time
		if a.invoices != nil {
			issued, _ = a.invoices.ListRecurringInvoicePeriodStarts(ctx, lease.GetID())
		}

		// Invoice-first floor: generation is a CONTINUATION of the imported
		// billing timeline, not a synthesis of history. A lease with no existing
		// recurring invoices has no billing basis, so generate nothing — never
		// fabricate periods back to lease start (which for old leases reaches years
		// before the import). The floor is the earliest existing period; periods
		// before it are dropped below. (After a clean import the earliest existing
		// period IS the earliest imported one, and go-forward generated periods are
		// always later, so the floor stays anchored to the import.)
		if len(issued) == 0 {
			continue
		}
		floor := issued[0]
		for _, t := range issued {
			if t.Before(floor) {
				floor = t
			}
		}

		es := rentalDomain.EffectiveSchedule{Profile: profile}
		var billingAnchor time.Time
		if lease.BillingAnchorDate != nil {
			billingAnchor = *lease.BillingAnchorDate
		}
		// Cadence/anchor math still keys off lease.StartDate; we only drop the
		// resulting periods that fall before the imported floor.
		allDue := es.DuePeriodsToIssueWithSchedule(lease.StartDate, lease.EndDate, now, renterSched, issued, billingAnchor)
		due := allDue[:0]
		for _, p := range allDue {
			if !p.PeriodStart.Before(floor) {
				due = append(due, p)
			}
		}
		// Never bill a period an existing invoice already bills (an imported
		// quarter can start on a different month than the schedule's), and fill a
		// hole behind the latest invoice only when the run is a reconciliation.
		if len(due) > 0 && a.invoices != nil {
			billedRows, bErr := a.invoices.ListLeaseBilledPeriods(ctx, lease.GetID())
			if bErr != nil {
				continue // best-effort per lease, like the issued-starts read: skip, never over-bill
			}
			billed := make([]rentalDomain.BilledPeriod, 0, len(billedRows))
			for _, b := range billedRows {
				billed = append(billed, rentalDomain.BilledPeriod{Start: b.Start, End: b.End})
			}
			due = rentalDomain.KeepUnbilledPeriods(due, billed, policy)
		}
		if len(due) == 0 {
			continue
		}
		periods := make([]financialServices.DueRecurringPeriod, 0, len(due))
		for _, p := range due {
			periods = append(periods, financialServices.DueRecurringPeriod{
				PeriodStart: p.PeriodStart, PeriodEnd: p.PeriodEnd, DueDate: p.DueDate,
			})
		}

		var propertyID *sharedDomain.ID
		if !lease.PropertyID.IsEmpty() {
			id := lease.PropertyID
			propertyID = &id
		}
		out = append(out, financialServices.PlannedRecurringLease{
			LeaseID:        lease.GetID(),
			PropertyID:     propertyID,
			ClientID:       clientID,
			ClientName:     renter.GetFullName(),
			ClientEmail:    renter.Email,
			Currency:       lease.MonthlyRent.Currency,
			Country:        country,
			LeaseType:      lease.LeaseType,
			MonthlyRent:    lease.MonthlyRent,
			MonthsInPeriod: profile.Frequency.MonthsPerPeriod(),
			// System-generated: attribute to whoever created the lease (a valid
			// user FK for invoice_items.created_by) — there is no human actor.
			By:         lease.CreatedBy,
			DuePeriods: periods,
		})
	}
	return out, nil
}

// ─── wiring ────────────────────────────────────────────────────────────────

// wireRecurringInvoiceGeneration builds the IF-5a rolling generator (sweeper +
// River) and stores the runtime on the module for Start/Stop. It is GATED ON
// the invoice-generation flag: with the flag off (the default everywhere today)
// River is not started at all — zero runtime change. Enabling the flag requires
// an app restart (per IF6-flag-enablement-runbook). Best-effort: any missing
// dependency logs and skips rather than failing app boot.
func wireRecurringInvoiceGeneration(app *bootstrap.Application, m *FinancialModule) error {
	if !sharedConfig.GetGlobalFlags().IsInvoiceGenerationEnabled() {
		app.Logger.Info("Rolling invoice generator not started: invoice_generation_enabled is OFF")
		return nil
	}

	rentalRepo, ok := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](app.RepositoryRegistry, "rental.rental")
	if !ok {
		app.Logger.Warn("Rolling invoice generator not wired: rental.rental repository unavailable")
		return nil
	}
	concreteInv, ok := m.invoiceRepo.(*repositories.InvoiceRepository)
	if !ok {
		app.Logger.Warn("Rolling invoice generator not wired: concrete invoice repository unavailable")
		return nil
	}

	var country financialServices.TenantCountryReader
	if raw := app.RepositoryRegistry.Get("tenant.tenant"); raw != nil {
		if r, ok := raw.(financialServices.TenantCountryReader); ok {
			country = r
		}
	}
	countryPack, ok := bootstrap.GetTyped[paymentProfileReader](app.ServiceRegistry, "tenant.countryPackReader")
	if !ok {
		app.Logger.Warn("Rolling invoice generator: tenant.countryPackReader unavailable — country-pack (L1) profile will not be consulted")
	}
	leaseDefaults, ok := bootstrap.GetTypedRepo[leaseDefaultsReader](app.RepositoryRegistry, "tenant.tenant")
	if !ok {
		app.Logger.Warn("Rolling invoice generator: tenant lease-defaults reader unavailable — tenant-level lead_time_days will not be consulted")
	}
	genSchedule, ok := bootstrap.GetTypedRepo[renterGenScheduleReader](app.RepositoryRegistry, "tenant.tenant")
	if !ok {
		app.Logger.Warn("Rolling invoice generator: renter generation-schedule reader unavailable — falling back to the L0 default schedule")
	}

	planner := &recurringPlanAdapter{
		leases:        rentalRepo.Leases(),
		renters:       rentalRepo.RenterProfiles(),
		settings:      rentalServices.NewLeaseSettingsResolver(),
		country:       country,
		countryPack:   countryPack,
		leaseDefaults: leaseDefaults,
		genSchedule:   genSchedule,
		invoices:      concreteInv,
	}

	generator := financialServices.NewRecurringInvoiceGenerator(concreteInv)
	if m.invoiceNumberer != nil {
		generator = generator.WithNumberer(m.invoiceNumberer)
	}
	generator = generator.WithOutbox(app.OutboxStore)
	// Renter withholding at source: the deduction line of each rent invoice (property tax redesign §6.2).
	generator = generator.WithRentWithholding(rentWithholdingLinesAdapter{reader: taxRepositories.NewSqlcRentWithholdingReader(app.PilotPgxPool), country: tenantCountryResolver(app)})

	// #498 Option B: post the renter-AR charge synchronously in the generate tx so a
	// large catch-up sweep can't lose the charge to the async bus. Same poster the
	// import path uses (idempotent); the async invoice.created charge subscriber
	// stays as a deduped backstop.
	if poster := m.GetInvoiceLedgerPoster(); poster != nil {
		generator = generator.WithChargePoster(poster)
		app.Logger.Info("Recurring invoice generator: synchronous charge posting wired (#498 Option B)")
	} else {
		app.Logger.Warn("Recurring invoice generator: invoice ledger poster unavailable — charge posting stays fully async")
	}

	// sqlc pilot WRITE path (Track C — GORM-exit) for the rolling sweep: route
	// each per-lease Generate onto ONE database.RunInTenantTx. concreteInv
	// (*repositories.InvoiceRepository) provides the tx-bound probe + insert. The
	// pgx write path is mandatory (Phase 0 — §5.5a; the GORM write path was
	// retired), so the pool + numberer are wired in every runtime.
	if app.PilotPgxPool != nil && m.invoiceNumberer != nil {
		generator = generator.WithSQLCPilot(
			database.NewPgxTxManager(app.PilotPgxPool),
			concreteInv,
		)
		app.Logger.Info("Recurring invoice generator: sqlc pilot WRITE path wired (pgx mandatory)")
	}

	sweeper := financialServices.NewRecurringSweeper(
		tenantListerAdapter{pool: app.PilotPgxPool},
		planner,
		generator,
		rlsRunner{pool: app.PilotPgxPool},
		sysRunner{pool: app.PilotPgxPool},
		func() bool { return sharedConfig.GetGlobalFlags().IsInvoiceGenerationEnabled() },
	)
	// Expose the sweeper for the admin force-run endpoint (RunForTenant). Registered
	// here (not flag-gated beyond this wiring) so the HTTP handler can resolve it
	// lazily at request time. Only present when the rolling generator is wired.
	// Go-live floor: the daily run never bills a period starting before the
	// billing_starts the agency's import reconciliation recorded.
	goLive := goLiveAdapter{}
	if snap, ok := bootstrap.GetTypedRepo[configSnapshotReader](app.RepositoryRegistry, "tenant.tenant"); ok {
		goLive.settings = snap
	}
	if gl, ok := repositories.NewReconciliationRunRepository(app.PilotPgxPool).(financialServices.GoLiveReader); ok {
		goLive.reconciled = gl
	}
	sweeper.SetGoLiveReader(goLive)
	app.ServiceRegistry.MustRegister("financial.recurringSweeper", sweeper)

	// Sweep cadence: hourly default; INVOICE_SWEEP_INTERVAL (a Go duration, e.g.
	// "15s") overrides it — for smoke/verification runs where waiting an hour
	// for the next sweep is impractical. Ignored if unset/invalid.
	sweepInterval := time.Duration(0)
	if v := os.Getenv("INVOICE_SWEEP_INTERVAL"); v != "" {
		if d, perr := time.ParseDuration(v); perr == nil && d > 0 {
			sweepInterval = d
			app.Logger.Info(fmt.Sprintf("Recurring invoice sweep interval overridden to %s via INVOICE_SWEEP_INTERVAL", d))
		}
	}
	riverLog := riverJobsLogger()

	// P0.3 — invoice schedule reconciliation worker (agency-admin POST
	// /invoices/reconciliations): backfill active leases' missing recurring periods +
	// drain prepaid credit. Reuses the sweeper (backfill), the renter credit
	// applier (drain), and an active-lease client lister. Best-effort: if the
	// credit applier isn't wired, the reconcile endpoint returns 503.
	var reconcileWorker *jobs.ReconcileWorker
	if creditApplier, ok := bootstrap.GetTyped[*financialServices.RenterCreditApplicationService](app.ServiceRegistry, "financial.renterCreditApplier"); ok && creditApplier != nil {
		lister := activeLeaseClientListerAdapter{leases: rentalRepo.Leases(), rls: rlsRunner{pool: app.PilotPgxPool}}
		reconSvc := financialServices.NewInvoiceScheduleReconciliationService(sweeper, creditApplier, lister)
		runRepo := repositories.NewReconciliationRunRepository(app.PilotPgxPool)
		reconcileWorker = jobs.NewReconcileWorker(reconSvc, runRepo, riverLog)
		app.Logger.Info("Wired invoice schedule reconciliation worker (POST /api/v1/invoices/reconciliations)")
	} else {
		app.Logger.Warn("Invoice schedule reconciliation not wired: renter credit applier unavailable")
	}

	host := riverJobHost(app)
	if err := host.Add("financial.invoices", jobs.InvoiceJobConfig(host.Workers(), sweeper, reconcileWorker, sweepInterval, riverLog)); err != nil {
		return err
	}
	m.invoiceJobsWired = true
	app.Logger.Info("Wired rolling invoice generator (River hourly sweep; flag ON)")
	return nil
}

var _ financialServices.GoLiveReader = (*repositories.ReconciliationRunRepository)(nil)

// goLiveKey is the agency setting holding its go-live: a month (YYYY-MM), or
// goLiveHold while an import is being validated.
const goLiveKey = "billing.go_live_month"

// goLiveHold is the go-live setting's value for an agency not billing in MAAGI
// yet: nothing is billed automatically.
const goLiveHold = "hold"

// goLiveAdapter resolves an agency's go-live: its billing.go_live_month setting
// (set by the import before any data, and kept when the tenant's data is
// cleared), else its latest import reconciliation.
type goLiveAdapter struct {
	settings   configSnapshotReader
	reconciled financialServices.GoLiveReader
}

var _ financialServices.GoLiveReader = goLiveAdapter{}

func (a goLiveAdapter) GoLiveForTenant(ctx context.Context, tenantID sharedDomain.ID) (financialServices.GoLive, error) {
	if a.settings != nil {
		if snap, err := a.settings.GetConfigLayerSnapshot(ctx, tenantID); err == nil {
			if v, ok := snap.Override(goLiveKey); ok {
				if s, ok := v.(string); ok {
					s = strings.TrimSpace(s)
					if strings.EqualFold(s, goLiveHold) {
						return financialServices.GoLive{Hold: true}, nil
					}
					if t, perr := time.Parse("2006-01", s); perr == nil {
						return financialServices.GoLive{Month: t}, nil
					}
				}
			}
		}
	}
	if a.reconciled != nil {
		return a.reconciled.GoLiveForTenant(ctx, tenantID)
	}
	return financialServices.GoLive{}, nil
}
