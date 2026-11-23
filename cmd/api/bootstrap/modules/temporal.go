package modules

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"

	"maagi/cmd/api/bootstrap"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedInfraRepos "maagi/internal/shared/infrastructure/repositories"
	heartbeatWorkflows "maagi/internal/workflows/heartbeat"
	leaseWorkflows "maagi/internal/workflows/lease"
	ownerWorkflows "maagi/internal/workflows/owner"
	rentalWorkflows "maagi/internal/workflows/rental"
	"maagi/internal/workflows/starter"
)

// TemporalModule wires the Temporal.io workflow orchestration stack.
//
// Wave 5B.3 (this PR) adds:
//   - PaymentCycleWorkflow worker on the payment-cycle task queue
//   - StatementWorkflow worker on the statement task queue
//   - Per-tenant statement Schedule reconciliation on API startup
//   - Reactive tenant-lifecycle subscription to keep Schedules converged
//   - Starter routes: rental.payment.scheduled → start PaymentCycleWorkflow
//     rental.payment.received → signal "paid" to PaymentCycleWorkflow
//
// Wave 5B.2 (already shipped) provides:
//   - ActivationWorkflow worker on the lease-activation task queue
//   - Workflow Starter Consumer bridging rental.lease.activated → ActivationWorkflow
//   - Per-tenant temporal_enabled flag with TTL cache (opt-OUT model: null/missing = true)
//
// Wave 5B.1 (already shipped) provides:
//   - HeartbeatWorkflow worker on its own task queue
//   - Hourly Schedule reconciliation for the heartbeat canary
//
// Off by default. TEMPORAL_ENABLED env var must be "true" to initialize.
// When disabled, the module is a no-op and the API runs as if Temporal
// didn't exist. This is the cluster-wide kill switch for the pilot.
//
// TEMPORAL_ADDRESS overrides the cluster address (default "temporal:7233"
// matching the maagi-network alias). TEMPORAL_NAMESPACE overrides the
// namespace (default "default").
type TemporalModule struct {
	client             client.Client
	worker             worker.Worker // heartbeat worker (Wave 5B.1)
	leaseWorker        worker.Worker // lease activation worker (Wave 5B.2)
	paymentCycleWorker worker.Worker // payment cycle worker (Wave 5B.3)
	statementWorker    worker.Worker // statement worker (Wave 5B.3)
	starter            *starter.WorkflowStarter
}

// NewTemporalModule constructs the module. Wiring happens in Startup.
func NewTemporalModule() *TemporalModule {
	return &TemporalModule{}
}

// Name implements bootstrap.Module.
func (m *TemporalModule) Name() string {
	return "Temporal"
}

// Startup connects to the Temporal cluster, registers workers and the Workflow
// Starter Consumer. No-op when TEMPORAL_ENABLED is unset or "false".
//
// Failure to connect is logged but does NOT fail module init — the API
// must boot even if Temporal is briefly unavailable.
func (m *TemporalModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	if os.Getenv("TEMPORAL_ENABLED") != "true" {
		app.Logger.Info("Temporal module disabled (TEMPORAL_ENABLED != \"true\"); skipping init")
		return nil
	}
	app.Logger.Info("Starting Temporal module (Wave 5B.3 — heartbeat + lease activation + payment cycle + statements)...")

	address := os.Getenv("TEMPORAL_ADDRESS")
	if address == "" {
		address = "temporal:7233"
	}
	namespace := os.Getenv("TEMPORAL_NAMESPACE")
	if namespace == "" {
		namespace = "default"
	}

	c, err := client.Dial(client.Options{
		HostPort:  address,
		Namespace: namespace,
	})
	if err != nil {
		// Don't fail module init — log loudly and let next API restart
		// retry. Without this the API would fail to boot every time
		// Temporal restarts or its DB has a hiccup.
		app.Logger.Error("temporal: client dial failed (cluster unreachable; module will retry on next API restart)",
			domain.Field{Key: "address", Value: address},
			domain.Field{Key: "namespace", Value: namespace},
			domain.Field{Key: "error", Value: err.Error()})
		return nil
	}
	m.client = c

	// === Heartbeat worker (Wave 5B.1) ===
	//
	// Separate task queue so the canary can't be drowned by real workflow
	// traffic, and a stuck heartbeat activity can't block the
	// lease-activation worker pool. Runs on its own goroutine inside the
	// API process; same scaling unit.
	hbActs := &heartbeatWorkflows.Activities{
		OnHeartbeat: func(ctx context.Context) error {
			// Prometheus counter goes here once metrics are wired
			// (sibling PR after 5B.2 is stable). Until then the
			// workflow's completion in the Temporal Web UI is the
			// heartbeat evidence.
			app.Logger.Info("heartbeat: tick",
				domain.Field{Key: "ts", Value: time.Now().Format(time.RFC3339)})
			return nil
		},
	}

	hbWorker := worker.New(c, heartbeatWorkflows.TaskQueueHeartbeat, worker.Options{
		MaxConcurrentActivityExecutionSize: 2,
	})
	hbWorker.RegisterWorkflowWithOptions(heartbeatWorkflows.HeartbeatWorkflow,
		workflow.RegisterOptions{Name: heartbeatWorkflows.WorkflowType})
	hbWorker.RegisterActivity(hbActs.HeartbeatActivity)
	if err := hbWorker.Start(); err != nil {
		c.Close()
		return fmt.Errorf("temporal: heartbeat worker start: %w", err)
	}
	m.worker = hbWorker

	// Reconcile the hourly heartbeat Schedule. Idempotent — if it already
	// exists, we leave it alone. Failure here logs but does NOT fail module
	// init: the worker is alive, the next startup will retry.
	if err := ensureHeartbeatSchedule(ctx, c, app.Logger); err != nil {
		app.Logger.Error("temporal: heartbeat Schedule reconcile failed (will retry on next API startup)",
			domain.Field{Key: "error", Value: err.Error()})
	}

	// === Lease activation worker (Wave 5B.2) ===
	//
	// Resolve rental.paymentRepository from the service registry. When
	// TEMPORAL_ENABLED=true, this dependency is REQUIRED — fail loud so a
	// missing registration can't silently degrade the feature. The prior
	// "WARN + return nil" pattern hid the Wave 5B.2/5B.3 rollout: heartbeat
	// kept ticking while lease activation, payment cycle, statement worker,
	// and statement Schedule reconciler all silently skipped. See
	// commit history for the postmortem.
	paymentRepoAny := app.ServiceRegistry.Get("rental.paymentRepository")
	if paymentRepoAny == nil {
		c.Close()
		return fmt.Errorf("temporal: rental.paymentRepository missing from ServiceRegistry — ensure cmd/api/bootstrap/modules/rental.go registers it (it must, when TEMPORAL_ENABLED=true)")
	}
	paymentRepo, ok := paymentRepoAny.(rentalDomain.RentPaymentRepository)
	if !ok {
		c.Close()
		return fmt.Errorf("temporal: rental.paymentRepository has wrong type in ServiceRegistry: got %T, want rentalDomain.RentPaymentRepository", paymentRepoAny)
	}

	activities := &leaseWorkflows.ActivationActivities{
		PaymentRepo: paymentRepo,
		// Closure-based wiring for portal-invite + renter-status + notify
		// activities. Phase 0 no-op closures — these side-effects are already
		// covered by the existing fire-and-forget event handlers (which
		// continue to run in parallel during the pilot). At cutover (Phase
		// 0.D.4) the closures will be wired to the actual handler logic and
		// the fire-and-forget subscriptions removed.
		PortalInviteFn: func(ctx context.Context, tenantID, leaseID domain.ID, renterIDs []domain.ID) (int, error) {
			app.Logger.Info("workflow activity: SendPortalInvite no-op (parallel handler covers)",
				domain.Field{Key: "lease_id", Value: leaseID.String()},
				domain.Field{Key: "renter_count", Value: len(renterIDs)})
			return len(renterIDs), nil
		},
		RenterStatusFn: func(ctx context.Context, tenantID domain.ID, renterIDs []domain.ID) (int, error) {
			app.Logger.Info("workflow activity: UpdateRenterStatus no-op (parallel handler covers)",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "renter_count", Value: len(renterIDs)})
			return len(renterIDs), nil
		},
		NotifyFn: func(ctx context.Context, tenantID, leaseID domain.ID) (bool, error) {
			app.Logger.Info("workflow activity: NotifyActivationComplete no-op",
				domain.Field{Key: "lease_id", Value: leaseID.String()})
			return true, nil
		},
	}

	lw := worker.New(c, leaseWorkflows.TaskQueueActivation, worker.Options{
		MaxConcurrentActivityExecutionSize: 10,
	})
	lw.RegisterWorkflow(leaseWorkflows.ActivationWorkflow)
	lw.RegisterActivity(activities)
	if err := lw.Start(); err != nil {
		hbWorker.Stop()
		c.Close()
		return fmt.Errorf("temporal: lease activation worker start: %w", err)
	}
	m.leaseWorker = lw

	// === Payment Cycle workflow (Wave 5B.3) ===
	//
	// Per-rent-payment workflow. Triggered by rental.payment.scheduled,
	// signalled "paid" by rental.payment.received via the event-as-signal
	// bridge route registered below. Activities wrap the existing
	// ReminderService + PaymentService — orchestration only.
	pcActs := buildPaymentCycleActivities(app)
	pcWorker := worker.New(c, rentalWorkflows.TaskQueuePaymentCycle, worker.Options{
		MaxConcurrentActivityExecutionSize: 10,
	})
	pcWorker.RegisterWorkflowWithOptions(rentalWorkflows.PaymentCycleWorkflow,
		workflow.RegisterOptions{Name: rentalWorkflows.WorkflowType})
	if pcActs != nil {
		pcWorker.RegisterActivity(pcActs.PaymentCycleSendRentDueReminder)
		pcWorker.RegisterActivity(pcActs.PaymentCycleSendOverdueReminder)
		pcWorker.RegisterActivity(pcActs.PaymentCycleMarkOverdueAndApplyLateFee)
	}
	if err := pcWorker.Start(); err != nil {
		lw.Stop()
		hbWorker.Stop()
		c.Close()
		return fmt.Errorf("temporal: payment-cycle worker start: %w", err)
	}
	m.paymentCycleWorker = pcWorker

	// === Owner Statement workflow (Wave 5B.3) ===
	//
	// Per-tenant monthly schedule fans out per-owner statement
	// generation. Schedules reconciled at API startup from the tenant's
	// LeaseDefaults.StatementDayOfMonth.
	stActs := buildStatementActivities(app)
	stWorker := worker.New(c, ownerWorkflows.TaskQueueStatement, worker.Options{
		MaxConcurrentActivityExecutionSize: 5,
	})
	stWorker.RegisterWorkflowWithOptions(ownerWorkflows.StatementWorkflow,
		workflow.RegisterOptions{Name: ownerWorkflows.WorkflowType})
	if stActs != nil {
		stWorker.RegisterActivity(stActs.StatementListActiveOwners)
		stWorker.RegisterActivity(stActs.StatementGenerateForOwner)
	}
	if err := stWorker.Start(); err != nil {
		pcWorker.Stop()
		lw.Stop()
		hbWorker.Stop()
		c.Close()
		return fmt.Errorf("temporal: statement worker start: %w", err)
	}
	m.statementWorker = stWorker

	if err := reconcileStatementSchedules(ctx, c, app); err != nil {
		// Same fail-open posture as heartbeat — Schedule reconciliation
		// hiccups don't block module init; next startup retries.
		app.Logger.Error("temporal: statement Schedules reconcile failed (will retry next startup)",
			domain.Field{Key: "error", Value: err.Error()})
	}

	// === Workflow Starter Consumer ===
	if app.EventSystem == nil {
		app.Logger.Warn("Temporal: EventSystem not available; Workflow Starter Consumer not wired (workflows will only run if started directly)")
		app.Logger.Info("Temporal module initialized — heartbeat + lease + payment-cycle + statement workers registered (starter skipped: no EventSystem)",
			domain.Field{Key: "heartbeat_queue", Value: heartbeatWorkflows.TaskQueueHeartbeat},
			domain.Field{Key: "lease_queue", Value: leaseWorkflows.TaskQueueActivation},
			domain.Field{Key: "payment_cycle_queue", Value: rentalWorkflows.TaskQueuePaymentCycle},
			domain.Field{Key: "statement_queue", Value: ownerWorkflows.TaskQueueStatement})
		return nil
	}

	// === Reactive tenant-lifecycle subscription (Wave 5B.3) ===
	//
	// Subscribe to the four lifecycle events so a tenant transitioning
	// in/out of eligible (active|onboarding) gets its statement Schedule
	// reconciled within seconds instead of on the next API restart.
	// PaymentCycleWorkflow + ActivationWorkflow dispatch is already
	// reactive via the per-tenant flag provider's 15s cache; this just
	// closes the gap for the Schedule-driven StatementWorkflow.
	bus := app.EventSystem.GetEventBus()
	tlh := &tenantLifecycleHandler{
		pool:           app.PilotPgxPool,
		store:          sharedInfraRepos.NewPostgresTenantConfigStore(app.PilotPgxPool),
		scheduleClient: c.ScheduleClient(),
		logger:         app.Logger,
	}
	for _, evType := range []string{
		"tenant.created",
		"tenant.activated",
		"tenant.suspended",
		"tenant.deleted",
	} {
		if err := bus.Subscribe(evType, tlh.forEventType(evType)); err != nil {
			app.Logger.Warn("temporal: tenant-lifecycle subscribe failed (Schedule reconciliation will fall back to API-restart cadence)",
				domain.Field{Key: "event_type", Value: evType},
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	flags := newTenantFlagProvider(app.PilotPgxPool)
	kill := envKillSwitch{}
	s := starter.New(c, app.EventSystem.GetEventBus(), flags, kill, app.Logger)

	// Route: rental.lease.activated → start ActivationWorkflow
	s.Register(starter.WorkflowRoute{
		EventType:    "rental.lease.activated",
		WorkflowType: "ActivationWorkflow",
		TaskQueue:    leaseWorkflows.TaskQueueActivation,
		WorkflowID: func(event domain.DomainEvent) (string, error) {
			return "lease-activation:" + event.GetAggregateID().String(), nil
		},
		WorkflowInput: func(event domain.DomainEvent) (any, error) {
			// The business fields (property_id, unit_id, activated_by,
			// renter_ids, send_portal_invite) live inside the envelope's
			// payload, not at the top level — marshaling `event` directly
			// only yields envelope fields and would leave them empty.
			// Marshal the payload, then overlay the canonical IDs from
			// the envelope accessors so we don't depend on the payload
			// happening to include them.
			payload := event.GetPayload()
			raw, err := json.Marshal(payload)
			if err != nil {
				return nil, fmt.Errorf("marshal event payload: %w", err)
			}
			var in leaseWorkflows.ActivationInput
			if err := json.Unmarshal(raw, &in); err != nil {
				return nil, fmt.Errorf("unmarshal to ActivationInput: %w", err)
			}
			if in.LeaseID == "" {
				in.LeaseID = event.GetAggregateID().String()
			}
			if in.TenantID == "" {
				in.TenantID = event.GetTenantID().String()
			}
			if in.ActivatedAt.IsZero() {
				in.ActivatedAt = event.GetOccurredAt()
			}
			return in, nil
		},
		WorkflowExecutionTimeout: 24 * time.Hour, // generous; lease activation usually completes in seconds
	})

	// === Starter route: rental.payment.scheduled → start PaymentCycleWorkflow (Wave 5B.3) ===
	s.Register(starter.WorkflowRoute{
		EventType:    "rental.payment.scheduled",
		WorkflowType: rentalWorkflows.WorkflowType,
		TaskQueue:    rentalWorkflows.TaskQueuePaymentCycle,
		WorkflowID: func(event domain.DomainEvent) (string, error) {
			return "rent-payment:" + event.GetAggregateID().String(), nil
		},
		WorkflowInput: func(event domain.DomainEvent) (any, error) {
			// Build PaymentCycleInput from the event payload. Lease's
			// grace_period_days and per-period late fee aren't in the
			// scheduled event today — fall back to defaults; the
			// workflow tolerates zero grace (skips that timer phase)
			// and a zero late fee (still marks overdue, just at 0).
			payload := event.GetPayload()
			raw, err := json.Marshal(payload)
			if err != nil {
				return nil, fmt.Errorf("marshal payment.scheduled payload: %w", err)
			}
			var ev rentalDomain.PaymentScheduledEvent
			if err := json.Unmarshal(raw, &ev); err != nil {
				return nil, fmt.Errorf("unmarshal payment.scheduled: %w", err)
			}
			return rentalWorkflows.PaymentCycleInput{
				PaymentID: ev.PaymentID.String(),
				LeaseID:   ev.LeaseID.String(),
				TenantID:  ev.TenantID.String(),
				AmountDue: ev.AmountDue.Amount,
				Currency:  ev.AmountDue.Currency,
				DueDate:   ev.DueDate,
				// TODO: lease.grace_period_days + late-fee policy snapshot
				// belong in the event so the workflow doesn't need a DB
				// lookup at start. Tracked as a roadmap follow-up.
				GracePeriodDays: 5,
				LateFeeAmount:   0,
			}, nil
		},
		WorkflowExecutionTimeout: 365 * 24 * time.Hour, // bounded by continue-as-new
	})

	// === Starter route: rental.payment.received → signal "paid" to PaymentCycleWorkflow (Wave 5B.3) ===
	//
	// Event-as-signal bridge (architecture doc §6.3). No new event
	// needed — rental.payment.received already publishes from
	// PaymentService.RecordPayment via the outbox. Signal-to-nonexistent
	// (e.g. legacy lease whose workflow predates the rollout) is
	// silently ACK'd by the bridge.
	s.Register(starter.WorkflowRoute{
		EventType:  "rental.payment.received",
		SignalName: rentalWorkflows.SignalNamePaid,
		WorkflowID: func(event domain.DomainEvent) (string, error) {
			// Aggregate ID on PaymentReceivedEvent is the payment ID,
			// matching the workflow ID convention.
			return "rent-payment:" + event.GetAggregateID().String(), nil
		},
		SignalInput: func(event domain.DomainEvent) (any, error) {
			// Signal payload is unused by the workflow — receipt of the
			// signal NAME is the message. Return nil (valid Temporal
			// signal payload).
			return nil, nil
		},
	})

	if err := s.Start(ctx); err != nil {
		stWorker.Stop()
		pcWorker.Stop()
		lw.Stop()
		hbWorker.Stop()
		c.Close()
		return fmt.Errorf("temporal: starter consumer start: %w", err)
	}
	m.starter = s

	app.Logger.Info("Temporal module initialized — heartbeat + lease activation + payment cycle + statement + Workflow Starter Consumer",
		domain.Field{Key: "address", Value: address},
		domain.Field{Key: "namespace", Value: namespace},
		domain.Field{Key: "heartbeat_queue", Value: heartbeatWorkflows.TaskQueueHeartbeat},
		domain.Field{Key: "lease_queue", Value: leaseWorkflows.TaskQueueActivation},
		domain.Field{Key: "payment_cycle_queue", Value: rentalWorkflows.TaskQueuePaymentCycle},
		domain.Field{Key: "statement_queue", Value: ownerWorkflows.TaskQueueStatement},
		domain.Field{Key: "starter_routes", Value: len(s.Routes())})
	return nil
}

// Stop shuts down workers and closes the Temporal client.
func (m *TemporalModule) Stop() error {
	if m.statementWorker != nil {
		m.statementWorker.Stop()
		m.statementWorker = nil
	}
	if m.paymentCycleWorker != nil {
		m.paymentCycleWorker.Stop()
		m.paymentCycleWorker = nil
	}
	if m.leaseWorker != nil {
		m.leaseWorker.Stop()
		m.leaseWorker = nil
	}
	if m.worker != nil {
		m.worker.Stop()
		m.worker = nil
	}
	if m.client != nil {
		m.client.Close()
		m.client = nil
	}
	return nil
}

// ensureHeartbeatSchedule registers (or no-ops on) the hourly Temporal
// Schedule entry that drives HeartbeatWorkflow. Reconciled on every
// API startup so a deploy + container restart re-creates a missing
// Schedule (e.g. after a Temporal DB restore).
//
// The Schedule fires on @hourly cron and starts a workflow with a
// freshly-generated workflow_id per tick (Schedule's default behaviour).
// We don't override the policy — duplicate-detection / overlap doesn't
// apply here because the heartbeat finishes in <5s and the interval is 1h.
func ensureHeartbeatSchedule(ctx context.Context, c client.Client, logger domain.Logger) error {
	scheduleClient := c.ScheduleClient()
	handle := scheduleClient.GetHandle(ctx, heartbeatWorkflows.ScheduleID)

	// Idempotency: Describe first. If it returns no error, the Schedule
	// already exists and we leave it alone.
	if _, descErr := handle.Describe(ctx); descErr == nil {
		logger.Info("temporal: heartbeat Schedule already present",
			domain.Field{Key: "schedule_id", Value: heartbeatWorkflows.ScheduleID})
		return nil
	}

	_, err := scheduleClient.Create(ctx, client.ScheduleOptions{
		ID: heartbeatWorkflows.ScheduleID,
		Spec: client.ScheduleSpec{
			CronExpressions: []string{"@hourly"},
		},
		Action: &client.ScheduleWorkflowAction{
			ID:        "heartbeat-run",
			Workflow:  heartbeatWorkflows.WorkflowType,
			TaskQueue: heartbeatWorkflows.TaskQueueHeartbeat,
			Args: []any{heartbeatWorkflows.HeartbeatInput{
				// Schedule overwrites ScheduledAt on each fire; this
				// placeholder just makes the struct serialise.
				ScheduledAt: time.Unix(0, 0),
			}},
		},
	})
	if err != nil {
		return fmt.Errorf("create heartbeat Schedule: %w", err)
	}
	logger.Info("temporal: heartbeat Schedule created",
		domain.Field{Key: "schedule_id", Value: heartbeatWorkflows.ScheduleID})
	return nil
}

// ----------------------------------------------------------------------
// Tenant flag provider — looks up TenantSettings.TemporalEnabled with
// a small TTL cache so the consumer doesn't hammer the tenant repo on
// every JetStream message.
//
// Opt-OUT model: null/missing temporal_enabled in the JSONB settings
// column is treated as TRUE (enabled). Only an explicit false disables.
// This matches the user requirement: all tenants are enabled by default;
// operators use PATCH /:id/feature-flags to opt individual tenants out.
// ----------------------------------------------------------------------

type tenantFlagProvider struct {
	pool  *pgxpool.Pool
	store *sharedInfraRepos.PostgresTenantConfigStore
	mu    sync.RWMutex
	cache map[string]flagCacheEntry
	ttl   time.Duration
}

type flagCacheEntry struct {
	enabled bool
	at      time.Time
}

func newTenantFlagProvider(pool *pgxpool.Pool) *tenantFlagProvider {
	return &tenantFlagProvider{
		pool:  pool,
		store: sharedInfraRepos.NewPostgresTenantConfigStore(pool),
		cache: make(map[string]flagCacheEntry),
		ttl:   15 * time.Second,
	}
}

// temporalEnabledFromStore reads the tenant's L2 workflows.temporal.enabled override
// (opt-OUT: absent/missing → true). CFG.5c+3c: the store is the sole source.
func temporalEnabledFromStore(ov customizations.TenantOverrides) bool {
	enabled := true
	if raw, ok := ov.Get("workflows.temporal.enabled"); ok {
		_ = json.Unmarshal(raw, &enabled)
	}
	return enabled
}

// statementDayFromStore reads the owner generation schedule's absolute_day from the L2
// store (0 when unset). The legacy per-tenant statement_day_of_month blob field was
// superseded by the generation schedule and dropped with the blob (CFG.5c+3c).
func statementDayFromStore(ov customizations.TenantOverrides) int {
	if raw, ok := ov.Get("statements.owner.generation_schedule"); ok {
		var sched struct {
			AbsoluteDay int `json:"absolute_day"`
		}
		if json.Unmarshal(raw, &sched) == nil {
			return sched.AbsoluteDay
		}
	}
	return 0
}

// IsTemporalEnabled reads tenant.organizations.settings->>'temporal_enabled'.
//
// Default-ON semantics: COALESCE(temporal_enabled, true) — a null or missing
// key means the tenant hasn't opted out yet and should receive workflows.
// Only an explicit "false" value (written by UpdateTemporalEnabled) disables.
//
// The JetStream consumer's context carries no HTTP-request RLS scope, so we
// wrap the lookup in RunInBackgroundRLSContext which sets
// app.current_tenant_id on a dedicated tx.
func (p *tenantFlagProvider) IsTemporalEnabled(ctx context.Context, tenantID domain.ID) (bool, error) {
	key := tenantID.String()
	p.mu.RLock()
	if e, ok := p.cache[key]; ok && time.Since(e.at) < p.ttl {
		p.mu.RUnlock()
		return e.enabled, nil
	}
	p.mu.RUnlock()

	var (
		enabled bool
		found   bool
	)
	err := database.RunInTenantTx(ctx, p.pool, key, "service",
		func(ctx context.Context, tx pgx.Tx) error {
			// COALESCE(temporal_enabled, true): null/missing → true (opt-OUT model).
			// Only explicit false disables dispatch for this tenant.
			// We gate on:
			//   - tenant lifecycle status (suspended/inactive don't get workflows)
			//   - tenant_type != 'system' (platform-admin tenant never gets
			//     Temporal). Agency AND service tenants both pass this gate
			//     so future service-domain workflows can opt in without
			//     relaxing the general flag. Workflow-specific eligibility
			//     (e.g. agency-only StatementWorkflow Schedule) is enforced
			//     at the reconciler / route level, not here.
			// Org-side eligibility gate (status + type) stays a table read; the
			// temporal_enabled flag comes from the L2 store (CFG.5c+3c: the blob was dropped).
			var orgEligible bool
			scanErr := tx.QueryRow(ctx,
				`SELECT status = ANY($1::text[]) AND tenant_type != 'system'
				 FROM tenant.organizations o WHERE o.id = $2::uuid`,
				pgArrayWorkflowEligible, tenantID.String()).Scan(&orgEligible)
			if scanErr != nil {
				// pgx.ErrNoRows means RLS hid the row or it doesn't exist —
				// treat as disabled (unknown tenant should not get workflows).
				return nil
			}
			found = true
			// workflows.temporal.enabled from the store (opt-OUT: absent → true). GetTenantOverrides
			// uses InTenantTx (enlist-or-open) so it enlists in this tenant tx.
			ov, sErr := p.store.GetTenantOverrides(ctx, tenantID)
			if sErr != nil {
				return sErr
			}
			enabled = temporalEnabledFromStore(ov) && orgEligible
			return nil
		})
	if err != nil {
		return false, err
	}
	if !found {
		return false, nil
	}

	p.mu.Lock()
	p.cache[key] = flagCacheEntry{enabled: enabled, at: time.Now()}
	p.mu.Unlock()
	return enabled, nil
}

// workflowEligibleTenantStatuses are the tenant lifecycle states for
// which the Workflow Starter dispatches workflows. Suspended and inactive
// tenants are excluded — no lease-activation workflows should run for them.
//
// Onboarding tenants ARE included: they're real tenants going through
// initial setup and may have early test leases the workflow should
// still see end-to-end.
var (
	workflowEligibleTenantStatuses = []string{"active", "onboarding"}
	pgArrayWorkflowEligible        = "{" + strings.Join(workflowEligibleTenantStatuses, ",") + "}"
)

// ----------------------------------------------------------------------
// Global kill switch — gate 1 in the starter's Handle. Reads the
// TEMPORAL_GLOBAL_DISABLED env var on every check (no caching) so ops
// can flip it via a redeploy/restart without code change.
// ----------------------------------------------------------------------

type envKillSwitch struct{}

// IsGloballyDisabled implements starter.GlobalKillSwitch. When the env
// var is exactly "true" the switch is engaged. Any other value (unset,
// empty, "false", "0", typos) leaves the switch off — fail-OPEN so a
// malformed value doesn't silently mute the cluster.
func (envKillSwitch) IsGloballyDisabled() bool {
	return os.Getenv("TEMPORAL_GLOBAL_DISABLED") == "true"
}

// ----------------------------------------------------------------------
// Reactive tenant-lifecycle handler (Wave 5B.3). Subscribes to
// tenant.created, tenant.activated, tenant.suspended, tenant.deleted on
// the event bus and converges the per-tenant statement Schedule on each
// event.
//
// We don't trust the event payload's status — events from older
// emitters might be malformed, and we'd rather re-query than guess.
// The handler looks up the tenant's CURRENT status + temporal_enabled
// + statement_day from Postgres, then calls reconcileScheduleForOneTenant
// with the right "should-have-schedule" decision. Idempotent.
// ----------------------------------------------------------------------

type tenantLifecycleHandler struct {
	pool           *pgxpool.Pool
	store          *sharedInfraRepos.PostgresTenantConfigStore
	scheduleClient client.ScheduleClient
	logger         domain.Logger
}

// forEventType returns a sub-handler bound to a specific event type so
// the event bus's per-type bookkeeping (GetHandlerName, GetEventType)
// stays accurate. The actual reconcile logic is identical across all
// four events — the four event types only matter for routing.
func (h *tenantLifecycleHandler) forEventType(evType string) domain.EventHandler {
	return &tenantLifecycleSubHandler{parent: h, eventType: evType}
}

type tenantLifecycleSubHandler struct {
	parent    *tenantLifecycleHandler
	eventType string
}

func (s *tenantLifecycleSubHandler) GetEventType() string { return s.eventType }
func (s *tenantLifecycleSubHandler) GetHandlerName() string {
	return "tenant-lifecycle-schedule-reconciler-" + sanitizeEventNameForHandler(s.eventType)
}

func sanitizeEventNameForHandler(s string) string {
	return strings.ReplaceAll(s, ".", "_")
}

// Handle reconciles the schedule for one tenant. Returns nil even on
// reconcile failure so JetStream doesn't redeliver-loop a permanent
// error — the next API startup's reconciler is the safety net.
func (s *tenantLifecycleSubHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	tenantID := event.GetTenantID()
	if tenantID.IsZero() {
		// Some emitters set tenant_id on the envelope; some put it on
		// the aggregate_id (since the aggregate IS the tenant for these
		// events). Fall back to aggregate_id.
		tenantID = event.GetAggregateID()
	}
	if tenantID.IsZero() {
		s.parent.logger.Warn("temporal: tenant-lifecycle event with no tenant id; skipping",
			domain.Field{Key: "event_type", Value: s.eventType})
		return nil
	}

	// Re-query Postgres for current state. We don't trust the event
	// payload — handlers must converge based on the latest persisted
	// fact, not what the event claimed at emission time.
	var (
		status          string
		tenantType      string
		temporalEnabled bool
		statementDay    int
		found           bool
	)
	err := database.RunInTenantTx(ctx, s.parent.pool, tenantID.String(), "service",
		func(ctx context.Context, tx pgx.Tx) error {
			// Org status/type stay a table read; temporal_enabled + the statement day come from
			// the L2 store (CFG.5c+3c: the blob was dropped). statement_day is the owner generation
			// schedule's absolute_day (the legacy per-tenant blob field was superseded by it).
			scanErr := tx.QueryRow(ctx,
				`SELECT status, tenant_type FROM tenant.organizations WHERE id = $1::uuid`,
				tenantID.String()).Scan(&status, &tenantType)
			if scanErr != nil {
				// sql.ErrNoRows or RLS-hidden — treat as "tenant gone",
				// which means: ensure the Schedule is deleted. Fall
				// through with found=false.
				return nil
			}
			found = true
			ov, sErr := s.parent.store.GetTenantOverrides(ctx, tenantID)
			if sErr != nil {
				return sErr
			}
			temporalEnabled = temporalEnabledFromStore(ov)
			statementDay = statementDayFromStore(ov)
			return nil
		})
	if err != nil {
		s.parent.logger.Error("temporal: tenant-lifecycle reconcile lookup failed",
			domain.Field{Key: "event_type", Value: s.eventType},
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil // ACK; startup reconciler will retry
	}

	// Eligibility decision — same rule as the bootstrap reconciler.
	// Agency-only: system / service tenants don't get statement Schedules.
	shouldHaveSchedule := false
	if found && temporalEnabled && tenantType == "agency" {
		for _, st := range workflowEligibleTenantStatuses {
			if st == status {
				shouldHaveSchedule = true
				break
			}
		}
	}
	// When the tenant row is missing (deleted), shouldHaveSchedule stays
	// false → the helper deletes any existing Schedule.

	outcome := reconcileScheduleForOneTenant(ctx, s.parent.scheduleClient,
		tenantID.String(), status, statementDay, shouldHaveSchedule, s.parent.logger)

	s.parent.logger.Info("temporal: tenant-lifecycle Schedule reconciled",
		domain.Field{Key: "event_type", Value: s.eventType},
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "tenant_status", Value: status},
		domain.Field{Key: "should_have_schedule", Value: shouldHaveSchedule},
		domain.Field{Key: "outcome", Value: outcomeString(outcome)})
	return nil
}

func outcomeString(o scheduleOutcome) string {
	switch o {
	case scheduleOutcomeCreated:
		return "created"
	case scheduleOutcomeDeleted:
		return "deleted"
	case scheduleOutcomeExisted:
		return "existed"
	default:
		return "skipped"
	}
}

// ----------------------------------------------------------------------
// PaymentCycle activities — thin closures into the existing rental
// services. Returns nil when the required services aren't registered
// (e.g. rental module didn't run); the worker still registers the
// activity stubs so the workflow can be dispatched, it just won't do
// real work — useful in restricted test environments.
// ----------------------------------------------------------------------

func buildPaymentCycleActivities(app *bootstrap.Application) *rentalWorkflows.Activities {
	reminderAny := app.ServiceRegistry.Get("rental.reminderService")
	reminderSvc, _ := reminderAny.(*rentalServices.ReminderService)
	paymentAny := app.ServiceRegistry.Get("rental.paymentService")
	paymentSvc, _ := paymentAny.(*rentalServices.PaymentService)

	if reminderSvc == nil && paymentSvc == nil {
		app.Logger.Warn("temporal: PaymentCycle activities — neither rental.reminderService nor rental.paymentService in registry; workflow will run but activities are no-ops")
		return &rentalWorkflows.Activities{}
	}

	acts := &rentalWorkflows.Activities{}

	if reminderSvc != nil {
		acts.SendRentDueFn = reminderSvc.SendRentDueReminderForPayment
		acts.SendOverdueFn = reminderSvc.SendOverdueReminderForPayment
	}

	if paymentSvc != nil {
		acts.MarkOverdueAndFeeFn = func(ctx context.Context, tenantID, paymentID domain.ID, fee domain.Money) error {
			// MarkPaymentAsOverdue applies the late fee + flips status
			// in one call. The "applied_by" actor is the system user
			// (zero UUID) — we don't have a human actor inside a
			// workflow activity.
			_, err := paymentSvc.MarkPaymentAsOverdue(ctx, paymentID, fee, tenantID, domain.ID{})
			// A missing payment is terminal — surface it as a non-retryable
			// typed error so Temporal doesn't retry and the workflow can
			// abandon the cycle cleanly (see payment_cycle.go).
			if errors.Is(err, rentalServices.ErrPaymentNotFound) {
				return temporal.NewNonRetryableApplicationError(
					"payment not found", rentalWorkflows.ErrTypePaymentNotFound, err)
			}
			return err
		}
	}

	return acts
}

// ----------------------------------------------------------------------
// Statement activities — wire the workflow to the existing
// OwnerStatementService + OwnerRepository. Both services must be in
// the ServiceRegistry (registered by the owner / statement modules);
// if either is missing the workflow runs but generates no statements
// (logged warning at startup).
// ----------------------------------------------------------------------

func buildStatementActivities(app *bootstrap.Application) *ownerWorkflows.Activities {
	// The owner module doesn't currently MustRegister its repository /
	// statement service in the ServiceRegistry — they're held privately
	// in the OwnerModule struct. Until that registration lands, the
	// activity closures fall through to a "no statements generated"
	// posture so the workflow itself is dispatchable + Web UI surface
	// works. Tracked as a roadmap follow-up alongside the cutover step
	// (Phase D for StatementWorkflow).
	app.Logger.Info("temporal: StatementWorkflow activities — owner module service registration pending; workflow will dispatch but generate no statements until wired")
	return &ownerWorkflows.Activities{}
}

// scheduleOutcome describes what reconcileScheduleForOneTenant did. Used
// by the bootstrap reconciler to populate its summary counters and by
// the event-driven reactive path for structured logging.
type scheduleOutcome int

const (
	scheduleOutcomeSkipped scheduleOutcome = iota // ineligible/opted-out, no Schedule was present
	scheduleOutcomeDeleted                        // ineligible/opted-out, deleted an existing Schedule
	scheduleOutcomeExisted                        // eligible+opted-in, Schedule was already present
	scheduleOutcomeCreated                        // eligible+opted-in, created a fresh Schedule
)

// reconcileScheduleForOneTenant converges the statement-cycle Schedule
// for a single tenant.
//
// As of 2026-06-18, owner-statement scheduling moved off Temporal
// Schedules onto the universal scheduler (`messaging.schedule_definitions`
// + agency-configured cron via the Échéanciers UI). The Temporal
// `StatementWorkflow` stays as the EXECUTION target for the hybrid
// flow planned in the design proposal that follows this commit — but
// the per-tenant Schedule that USED to trigger it is no longer
// authoritative. To prevent two systems racing to generate the same
// monthly statement, this reconciler now operates in cleanup-only
// mode: any existing `statement-cycle:<tenant>` Schedule is deleted;
// none are ever (re-)created.
//
// The dead creation path (the `shouldHaveSchedule == true` branch
// below + its callers' eligibility computation) gets removed in the
// follow-up "Hybrid statement flow" PR alongside the dispatcher that
// replaces it. Keeping the cleanup branch live ensures every env
// converges to the same state on next API startup or tenant lifecycle
// event — including envs where Schedules were already created and
// would otherwise persist orphaned.
//
// Idempotent — safe to call repeatedly. After all envs have processed
// at least one reconciliation pass with this build, no
// `statement-cycle:*` Schedules remain in any Temporal cluster.
func reconcileScheduleForOneTenant(ctx context.Context, scheduleClient client.ScheduleClient, tenantID, tenantStatus string, statementDay int, shouldHaveSchedule bool, logger domain.Logger) scheduleOutcome {
	// Force cleanup-only mode: ignore the caller's eligibility decision.
	// Statement Schedules are owned by the universal scheduler now; any
	// Temporal Schedule found is a leftover from the previous design and
	// must be deleted to prevent duplicate generation when the universal
	// scheduler's monthly_owner_statements handler fires.
	shouldHaveSchedule = false

	scheduleID := ownerWorkflows.ScheduleIDPrefix + tenantID
	handle := scheduleClient.GetHandle(ctx, scheduleID)
	_, descErr := handle.Describe(ctx)
	scheduleExists := descErr == nil

	if !shouldHaveSchedule {
		if scheduleExists {
			if delErr := handle.Delete(ctx); delErr != nil {
				logger.Warn("temporal: failed to delete stale statement Schedule",
					domain.Field{Key: "tenant_id", Value: tenantID},
					domain.Field{Key: "tenant_status", Value: tenantStatus},
					domain.Field{Key: "error", Value: delErr.Error()})
				return scheduleOutcomeSkipped
			}
			logger.Info("temporal: deleted statement Schedule for ineligible tenant",
				domain.Field{Key: "tenant_id", Value: tenantID},
				domain.Field{Key: "tenant_status", Value: tenantStatus})
			return scheduleOutcomeDeleted
		}
		return scheduleOutcomeSkipped
	}

	if scheduleExists {
		return scheduleOutcomeExisted
	}

	// Safe-day fallback mirrors LeaseDefaults.EffectiveStatementDayOfMonth.
	day := statementDay
	if day < 1 || day > 28 {
		day = 5
	}
	cron := fmt.Sprintf("0 6 %d * *", day)

	_, err := scheduleClient.Create(ctx, client.ScheduleOptions{
		ID: scheduleID,
		Spec: client.ScheduleSpec{
			CronExpressions: []string{cron},
		},
		Action: &client.ScheduleWorkflowAction{
			ID:        fmt.Sprintf("statement-run:%s", tenantID),
			Workflow:  ownerWorkflows.WorkflowType,
			TaskQueue: ownerWorkflows.TaskQueueStatement,
			Args: []any{ownerWorkflows.StatementInput{
				TenantID:    tenantID,
				PeriodStart: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), // placeholder; activity recomputes
				PeriodEnd:   time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC),
				TriggeredBy: domain.ID{}.String(),
			}},
		},
	})
	if err != nil {
		logger.Error("temporal: failed to create statement Schedule for tenant",
			domain.Field{Key: "tenant_id", Value: tenantID},
			domain.Field{Key: "error", Value: err.Error()})
		return scheduleOutcomeSkipped
	}
	logger.Info("temporal: created statement Schedule for tenant",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "tenant_status", Value: tenantStatus},
		domain.Field{Key: "cron", Value: cron})
	return scheduleOutcomeCreated
}

// ----------------------------------------------------------------------
// Statement Schedules — one per active tenant. Reconciles at API
// startup so a deploy or container restart re-creates missing Schedules.
//
// The Schedule's cron is "0 6 <day> * *" — fires at 06:00 UTC on the
// tenant's configured statement_day_of_month (default 5). Period
// defaults to "previous calendar month" computed by the workflow's
// activity at fire time.
// ----------------------------------------------------------------------

func reconcileStatementSchedules(ctx context.Context, c client.Client, app *bootstrap.Application) error {
	// Cross-tenant read via a SECURITY DEFINER function — same pattern as
	// tenant.lookup_tenant_by_id and friends. The function bypasses RLS
	// at its own boundary so the caller doesn't need SELECT grants on
	// tenant.organizations or RLS-bypass config. EXECUTE on the function
	// is granted to both maagi_app and app_user by the migration that
	// created it.
	//
	// RunInSystemContext is still needed for the `SET ROLE app_user`
	// step: the bare Vault dynamic user has NOINHERIT + member-only
	// access to its role grants, so it can't call functions granted to
	// maagi_app / app_user without first SET ROLE-ing into one.

	type tenantRow struct {
		id              string
		status          string
		tenantType      string
		temporalEnabled bool
		statementDay    int
	}
	var tenants []tenantRow

	err := database.RunInSystemTx(ctx, app.PilotPgxPool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id::text, status, tenant_type, temporal_enabled, statement_day_of_month
			FROM tenant.list_tenants_for_workflow_reconciler()`)
		if err != nil {
			return fmt.Errorf("list tenants: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var r tenantRow
			if err := rows.Scan(&r.id, &r.status, &r.tenantType, &r.temporalEnabled, &r.statementDay); err != nil {
				return fmt.Errorf("scan tenant row: %w", err)
			}
			tenants = append(tenants, r)
		}
		return rows.Err()
	})
	if err != nil {
		return err
	}

	// Lookup set for O(1) eligibility checks.
	eligible := make(map[string]struct{}, len(workflowEligibleTenantStatuses))
	for _, st := range workflowEligibleTenantStatuses {
		eligible[st] = struct{}{}
	}

	scheduleClient := c.ScheduleClient()
	created, existed, deleted, skipped := 0, 0, 0, 0
	for _, t := range tenants {
		// Only agency-type tenants get statement Schedules. System
		// (platform-admin) and service tenants don't operate as agencies
		// and have nothing to bill, so a monthly StatementWorkflow run
		// would fire useless workflows. If a tenant was previously
		// eligible and got reclassified, the "ineligible" branch below
		// deletes its existing Schedule automatically.
		isAgencyType := t.tenantType == "agency"
		_, isEligibleStatus := eligible[t.status]
		shouldHaveSchedule := isAgencyType && isEligibleStatus && t.temporalEnabled
		outcome := reconcileScheduleForOneTenant(ctx, scheduleClient, t.id, t.status, t.statementDay, shouldHaveSchedule, app.Logger)
		switch outcome {
		case scheduleOutcomeCreated:
			created++
		case scheduleOutcomeExisted:
			existed++
		case scheduleOutcomeDeleted:
			deleted++
			skipped++
		case scheduleOutcomeSkipped:
			skipped++
		}
	}

	app.Logger.Info("temporal: statement Schedules reconciled",
		domain.Field{Key: "tenants_total", Value: len(tenants)},
		domain.Field{Key: "schedules_created", Value: created},
		domain.Field{Key: "schedules_already_present", Value: existed},
		domain.Field{Key: "schedules_deleted_for_ineligible", Value: deleted},
		domain.Field{Key: "tenants_skipped_ineligible_or_opted_out", Value: skipped},
		domain.Field{Key: "eligible_statuses", Value: strings.Join(workflowEligibleTenantStatuses, ",")})
	return nil
}
