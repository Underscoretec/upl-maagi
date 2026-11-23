# Hybrid Scheduling — Universal Scheduler Dispatches Temporal Workflows

**Status:** Proposed
**Author:** Platform engineering
**Date:** 2026-06-18

## Revision History

| Date | Change |
|---|---|
| 2026-06-18 | Initial draft |

## TL;DR

The universal scheduler (`messaging.schedule_definitions` + Échéanciers UI) stays the **single source of truth** for *when* tenant-configurable scheduled work runs. For a small set of schedule types that are heavy multi-step batch operations, the handler dispatches a Temporal workflow instead of executing directly — gaining durability, per-activity retries, deterministic replay, and platform-side observability without changing the agency-facing surface.

The Temporal Web UI remains platform-admin-only. Agencies see scheduling outcomes in MAAGI via `scheduling.schedule_executions`, unchanged.

## Context

### What the universal scheduler does today

- Per-tenant Schedule entries in `scheduling.tenant_schedules`, configured by the agency via the Échéanciers UI
- Cron engine (`internal/shared/infrastructure/scheduler/cron_scheduler.go`) fires Schedules on cadence
- `ScheduleExecutor` (`schedule_executor.go`) looks up a registered handler for the Schedule's `schedule_type` and calls `handler.Handle(ctx, schedule, definition, execution)`
- Execution outcomes (success / error / item counts) recorded in `scheduling.schedule_executions` — the agency reads this for run history
- 19 schedule types currently seeded (see `20251122000002_seed_schedule_definitions.sql` + later seed migrations)

### What's wrong today

Some schedule types are simple notifications — `rent_reminder`, `tax_due_reminder`, `payment_confirmation`. Fire-and-forget email / SMS, fits the universal scheduler's direct-execution model cleanly.

Others are heavy batch operations — `monthly_owner_statements`, `monthly_rental_invoices`, `invoice_generation`, `monthly_financial_report`. The handler today is a synchronous loop that:

1. Queries all active owners (or renters / payment recipients) for the tenant
2. For each: fetches transactions, builds the artifact, persists it, optionally notifies
3. Aggregates counts + returns

Problems with this shape:

| Problem | Impact today |
|---|---|
| **Mid-batch crash = full re-run** | API restart at owner #47/120 → next cron tick retries from owner #1, re-doing 46 statements OR the handler has hand-rolled idempotency (most don't) |
| **Per-owner retry granularity** | If owner #92's DB lookup transiently fails, the whole batch errors out. No per-item retry. |
| **Observability** | `scheduling.schedule_executions.error_message` is one string. "Why did owner X fail" requires tailing logs and correlating timestamps. |
| **Cancellation** | Cron has fired a goroutine. Killing it mid-batch without leaving inconsistent state is hard. |
| **Logic versioning** | Mid-monthly deploy = new code processes whatever's still in the batch. No way for an in-flight batch to finish on its existing code version. |

These cost platform-team time when statement generation fails on edge cases. They don't impact small fan-out runs (1-3 owners) but bite agencies with many properties.

### What Temporal pilot tried first (and why it was wrong)

Wave 5B.3 shipped a `StatementWorkflow` + per-tenant `statement-cycle:<tenant>` Schedule reconciled at startup + on tenant lifecycle events. Two systems trying to schedule the same monthly statement. The redundancy was masked until now only because `buildStatementActivities` returns an empty `Activities{}` (the workflow dispatches but generates nothing).

PR #566 reverted that: the reconciler is now cleanup-only. The universal scheduler is the single scheduler again. This proposal describes how to put Temporal back into the picture in the right place — as execution backend, not scheduler.

## Proposal

### Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│  Agency UI (Échéanciers — French / Schedules — English)                 │
│  Type d'Horaire dropdown → "Monthly Owner Statements"                   │
│  Creates row in scheduling.tenant_schedules                             │
└─────────────────────┬───────────────────────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  cron_scheduler.go fires on configured cadence                          │
│  Looks up the registered ScheduleActionHandler for schedule_type        │
└─────────────────────┬───────────────────────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  Handler choice depends on schedule_type:                               │
│                                                                         │
│  ┌──── Lightweight notification types ────┐                             │
│  │  rent_reminder, tax_due_reminder, ...   │                             │
│  │                                         │                             │
│  │  ┌────────────────────────┐             │                             │
│  │  │ DirectHandler (today)  │             │                             │
│  │  │ Sends notification     │             │                             │
│  │  │ Returns outcome        │             │                             │
│  │  └────────────────────────┘             │                             │
│  └────────────────────────────────────────┘                             │
│                                                                         │
│  ┌──── Heavy batch types (this proposal) ────────────────────┐          │
│  │  monthly_owner_statements, monthly_rental_invoices, ...    │          │
│  │                                                            │          │
│  │  ┌──────────────────────────┐    ┌──────────────────────┐ │          │
│  │  │ TemporalDispatchHandler  │───▶│ Temporal cluster      │ │          │
│  │  │ Starts workflow with    │    │                       │ │          │
│  │  │ deterministic ID:        │    │  StatementWorkflow    │ │          │
│  │  │ statement:<tenant>:<YM>  │    │  ListActiveOwners    │ │          │
│  │  │ REJECT_DUPLICATE policy  │    │  Per-owner activity  │ │          │
│  │  │ Awaits completion        │    │  ...                  │ │          │
│  │  │ Returns outcome          │    │  Terminal state       │ │          │
│  │  └──────────────────────────┘    └──────────────────────┘ │          │
│  └────────────────────────────────────────────────────────────┘          │
└─────────────────────┬───────────────────────────────────────────────────┘
                      │
                      ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  Outcome recorded in scheduling.schedule_executions                     │
│  Agency sees run history in MAAGI UI — same path regardless of backend  │
└─────────────────────────────────────────────────────────────────────────┘
```

Agency sees one experience. Platform team gets observability + durability for the types that benefit. Other types stay simple.

### `TemporalDispatchHandler` — the new reusable building block

```go
// internal/shared/infrastructure/scheduler/temporal_dispatch_handler.go

package scheduler

import (
    "context"
    "fmt"
    "time"

    "go.temporal.io/api/enums/v1"
    "go.temporal.io/api/serviceerror"
    "go.temporal.io/sdk/client"

    "maagi/internal/shared/domain"
    "maagi/internal/shared/domain/scheduling"
)

// WorkflowDispatchConfig describes how a TemporalDispatchHandler turns a
// universal-scheduler execution into a Temporal workflow start.
type WorkflowDispatchConfig struct {
    // WorkflowType is the registered Temporal workflow name to start.
    // e.g. "StatementWorkflow", "MonthlyInvoiceWorkflow"
    WorkflowType string

    // TaskQueue the workflow runs on. Each batch type owns its own queue
    // so a stuck job in one type doesn't head-of-line block others.
    TaskQueue string

    // WorkflowIDPrefix prepended to the period segment to form the
    // deterministic workflow ID. e.g. "statement-cycle:" → workflow IDs
    // look like "statement-cycle:<tenant_id>:202607"
    WorkflowIDPrefix string

    // PeriodFor returns (start, end) of the billing/processing period
    // the workflow should run against, given the execution's trigger
    // time. For monthly_owner_statements: previous calendar month.
    // For rent reminders (if migrated): the day's due payments.
    PeriodFor func(trigger time.Time) (start, end time.Time)

    // InputBuilder constructs the workflow's input argument from the
    // (tenant_id, period_start, period_end, triggered_by) tuple. Each
    // workflow type has its own input shape; this lets the dispatcher
    // be type-agnostic.
    InputBuilder func(tenantID domain.ID, periodStart, periodEnd time.Time, triggeredBy domain.ID) any

    // ExecutionTimeout caps the whole workflow. For monthly batches:
    // typically 30 min — enough for hundreds of owners with retries,
    // not so long that a wedged workflow ties up resources forever.
    ExecutionTimeout time.Duration
}

type TemporalDispatchHandler struct {
    temporalClient client.Client
    config         WorkflowDispatchConfig
    logger         domain.Logger
}

func NewTemporalDispatchHandler(
    c client.Client,
    cfg WorkflowDispatchConfig,
    logger domain.Logger,
) *TemporalDispatchHandler {
    return &TemporalDispatchHandler{temporalClient: c, config: cfg, logger: logger}
}

func (h *TemporalDispatchHandler) Handle(
    ctx context.Context,
    schedule *scheduling.TenantSchedule,
    definition *scheduling.ScheduleDefinition,
    execution *scheduling.ScheduleExecution,
) error {
    // Derive the period for this run from the execution's trigger
    // timestamp. PeriodFor's contract is "given when I fired, what
    // (start, end) should the workflow process".
    triggerAt := execution.TriggeredAt
    periodStart, periodEnd := h.config.PeriodFor(triggerAt)

    // Deterministic workflow ID. Two dispatchers (e.g. a cron tick +
    // an operator's manual "Run now") for the same (tenant, period)
    // resolve to the same workflow ID, and REJECT_DUPLICATE means the
    // second one no-ops cleanly. Idempotent.
    wfID := fmt.Sprintf("%s%s:%s",
        h.config.WorkflowIDPrefix,
        schedule.TenantID.String(),
        periodStart.Format("200601"))

    input := h.config.InputBuilder(
        schedule.TenantID,
        periodStart,
        periodEnd,
        execution.TriggeredBy,
    )

    opts := client.StartWorkflowOptions{
        ID:                       wfID,
        TaskQueue:                h.config.TaskQueue,
        WorkflowExecutionTimeout: h.config.ExecutionTimeout,
        WorkflowIDReusePolicy:    enums.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE,
    }

    we, err := h.temporalClient.ExecuteWorkflow(ctx, opts, h.config.WorkflowType, input)
    if err != nil {
        // ALREADY_EXISTS = duplicate dispatch caught by REJECT_DUPLICATE.
        // Treat as success — the other dispatcher started it; this one
        // just records the outcome from observing the same workflow.
        var already *serviceerror.WorkflowExecutionAlreadyStarted
        if errors.As(err, &already) {
            h.logger.Info("temporal dispatch: workflow already running for period (dedup)",
                domain.Field{Key: "workflow_id", Value: wfID},
                domain.Field{Key: "schedule_type", Value: definition.ScheduleType})
            return h.observeExistingWorkflow(ctx, wfID, execution)
        }
        return fmt.Errorf("dispatch %s: %w", h.config.WorkflowType, err)
    }

    h.logger.Info("temporal dispatch: workflow started",
        domain.Field{Key: "workflow_id", Value: we.GetID()},
        domain.Field{Key: "run_id", Value: we.GetRunID()},
        domain.Field{Key: "schedule_type", Value: definition.ScheduleType})

    // Block until the workflow terminates. The universal scheduler's
    // execution row records the outcome; the agency UI reads that row
    // and shows whatever the workflow ultimately produced.
    var result any
    if err := we.Get(ctx, &result); err != nil {
        return fmt.Errorf("workflow %s terminated with error: %w", wfID, err)
    }
    return nil
}

// observeExistingWorkflow handles the dedup case: another dispatcher
// already started the workflow for this (tenant, period). Block on
// the existing run's completion so the universal scheduler's execution
// row reflects the actual outcome.
func (h *TemporalDispatchHandler) observeExistingWorkflow(ctx context.Context, wfID string, execution *scheduling.ScheduleExecution) error {
    we := h.temporalClient.GetWorkflow(ctx, wfID, "")
    var result any
    if err := we.Get(ctx, &result); err != nil {
        return fmt.Errorf("observed-workflow %s: %w", wfID, err)
    }
    return nil
}
```

This single struct supports any batch workflow type — `StatementWorkflow`, `MonthlyInvoiceWorkflow`, future ones. The `WorkflowDispatchConfig` carries the per-type specialization.

### Wiring for `monthly_owner_statements`

```go
// cmd/api/bootstrap/modules/scheduling.go (replacing the current
// docIntegration.batchHandler registration for monthly_owner_statements)

statementDispatcher := scheduler.NewTemporalDispatchHandler(
    temporalClient,
    scheduler.WorkflowDispatchConfig{
        WorkflowType:     ownerWorkflows.WorkflowType,             // "StatementWorkflow"
        TaskQueue:        ownerWorkflows.TaskQueueStatement,       // "owner-statement-task-queue"
        WorkflowIDPrefix: "statement-cycle:",                       // matches old Schedule prefix
        PeriodFor:        periodForPreviousMonth,                   // statements bill prior month
        InputBuilder: func(tenantID domain.ID, ps, pe time.Time, by domain.ID) any {
            return ownerWorkflows.StatementInput{
                TenantID:    tenantID.String(),
                PeriodStart: ps,
                PeriodEnd:   pe,
                TriggeredBy: by.String(),
            }
        },
        ExecutionTimeout: 30 * time.Minute,
    },
    app.Logger,
)

m.executor.RegisterActionHandler(
    docIntegration.ScheduleTypeMonthlyOwnerStatements,
    statementDispatcher,
)
```

`periodForPreviousMonth(triggerAt)` is a small helper returning `(first day of previous month 00:00 UTC, end of previous month 23:59:59 UTC)`. Same shape any other monthly batch can reuse.

### `OwnerStatementService` registry wiring + `buildStatementActivities` real implementation

```go
// cmd/api/bootstrap/modules/owner.go — register service so temporal.go can find it
app.ServiceRegistry.MustRegister("owner.statementService", m.statementService)
app.ServiceRegistry.MustRegister("owner.ownerRepository", m.ownerRepo)
```

```go
// cmd/api/bootstrap/modules/temporal.go — buildStatementActivities, replacing the stub
func buildStatementActivities(app *bootstrap.Application) *ownerWorkflows.Activities {
    svcAny := app.ServiceRegistry.Get("owner.statementService")
    statementSvc, _ := svcAny.(*ownerServices.OwnerStatementService)
    repoAny := app.ServiceRegistry.Get("owner.ownerRepository")
    ownerRepo, _ := repoAny.(ownerDomain.OwnerRepository)

    if statementSvc == nil || ownerRepo == nil {
        app.Logger.Warn("temporal: StatementWorkflow activities — owner service / repo not in registry; workflow will dispatch but generate no statements")
        return &ownerWorkflows.Activities{}
    }

    return &ownerWorkflows.Activities{
        ListActiveOwnersFn: func(ctx context.Context, tenantID sharedDomain.ID) ([]sharedDomain.ID, error) {
            owners, err := ownerRepo.ListActiveForTenant(ctx, tenantID)
            if err != nil {
                return nil, err
            }
            ids := make([]sharedDomain.ID, len(owners))
            for i, o := range owners {
                ids[i] = o.ID
            }
            return ids, nil
        },
        GenerateStatementFn: func(ctx context.Context, tenantID, ownerID sharedDomain.ID, periodStart, periodEnd time.Time, triggeredBy sharedDomain.ID) error {
            _, err := statementSvc.GenerateForOwnerPeriod(ctx, tenantID, ownerID, periodStart, periodEnd, triggeredBy)
            return err
        },
    }
}
```

The activity functions become thin adapters from Temporal's serialization shape (`StatementInput{}` etc.) to existing service-layer calls. No new business logic — the `OwnerStatementService.GenerateForOwnerPeriod` method already exists and is the right unit to retry per owner.

### Override flow — unchanged

The supersede pattern from Rev 26 (`owner.owner_statements.revision_number`, `supersedes_statement_id`, etc.) handles the "agency edits a generated statement" case orthogonally to which scheduler triggered generation. Workflow generates the initial draft → agency UI lists pending statements → agency reviews → either approves (→ `issued`) or supersedes with a new revision via the existing `OwnerStatementService.Supersede(...)` path. The workflow has no part in this. PR #566's RLS inventory update has the supersede column inventory.

## Why this beats the alternatives

| Alternative | Why we're not picking it |
|---|---|
| **Keep universal scheduler direct (status quo)** | Loses durability + per-owner retry + observability wins for batch operations specifically. Acceptable today only because we haven't hit the edge cases at scale. Will become a problem as agencies grow. |
| **Move ALL 19 schedule types to Temporal** | Lightweight notifications (rent_reminder, payment_confirmation, etc.) get nothing from Temporal. The cost — determinism discipline, workflow versioning maintenance, an extra hop — buys zero value for them. 100 ms email send doesn't need durability machinery. |
| **Temporal Schedules + per-tenant reconciler (the original Wave 5B.3 design)** | Two scheduling systems racing for the same monthly trigger. PR #566 just deleted this. |
| **Replace universal scheduler entirely with Temporal Schedules** | Agency UI is the universal scheduler. Migrating the UI + the 19 type handlers + the audit/execution history + the agency education to a Temporal-native model is a massive lift with no clear ROI over the hybrid. |

## Which schedule types to migrate (and which to leave alone)

| Schedule type | Migrate? | Why |
|---|---|---|
| `monthly_owner_statements` | **Yes (first migration)** | Multi-step fan-out per owner, long-running, agency value is high, mid-run crashes are painful |
| `monthly_rental_invoices` | Yes (after first migration soaks) | Same shape as statements |
| `invoice_generation` | Yes (after first migration soaks) | Recurring invoice batches across tenants |
| `monthly_financial_report` | Yes if it grows beyond a single SELECT-INTO | Today it might be small enough; revisit when reports get complex |
| `rent_reminder` | **No** | Per-renter notification, fire-and-forget email/SMS. Direct handler is fine. |
| `tax_due_reminder`, `tax_escalation`, `tax_overdue_reminder` | No | Same shape as rent_reminder |
| `payment_confirmation` | No | Single-recipient notification |
| `lease_expiry_notice` | No | Notification with optional follow-up; doesn't need workflow machinery |
| `maintenance_update` | No | Notification |
| `calendar_*` (8 types: viewing, inspection, meeting, etc.) | No | Calendar reminders, not background work. Direct handler is overkill already. |

Convention to write down: **a schedule type is a Temporal candidate iff the handler runs longer than ~30 seconds OR fans out across more than ~10 entities per run.** Notifications fail both tests; batch operations pass both.

## Failure / observability story

### Agency-facing (MAAGI UI)

Unchanged. The agency sees `scheduling.schedule_executions` rows with status, duration, item counts, error message — all the same fields they see today. They don't know (or care) whether the handler executed directly or dispatched a Temporal workflow.

Failure handling: same as today — universal scheduler retries on its configured policy, agency sees the retry count.

### Platform-admin-facing (Temporal UI)

For Temporal-dispatched types, the platform admin can pivot from the universal scheduler's execution row to the Temporal workflow via the workflow_id (a known-format string). In the Temporal UI they see:

- Execution event history per workflow run
- Per-activity retries, payload, timing
- Failed activities with the precise error
- Replay debugging if needed

Per `project_temporal_ui_platform_admin_only.md`: this UI is NOT exposed to agencies. Only the platform team uses it. The agency-facing flow stays in MAAGI.

### Workflow-vs-schedule outcome reconciliation

The universal scheduler's `ScheduleExecution.MarkComplete` / `MarkFailed` is called by the handler. For `TemporalDispatchHandler`, success/failure of `we.Get(ctx, &result)` drives that. If the workflow times out (30 min cap), the dispatcher gets a deadline error and records the execution as failed; the in-flight workflow continues in Temporal until termination, and the platform admin handles it manually in the Temporal UI if needed.

This is an intentional asymmetry: from the agency's perspective the run failed at 30 min; the workflow might still complete later. The platform team has tools to reconcile. We accept this rather than letting the universal scheduler block indefinitely waiting for a wedged workflow.

## Implementation plan

Lands as a SEPARATE PR (this one is the design proposal only — no code).

### Sequence

| Step | What | Branch | Risk |
|---|---|---|---|
| 1 | `OwnerStatementService` registry wiring (owner.go) + real `buildStatementActivities` (temporal.go) | `feat/wire-owner-statement-service` | Low — the workflow already dispatches; this gives it real activities to call. Without step 2, no one dispatches it yet. Zero behavioral change. |
| 2 | `TemporalDispatchHandler` + `WorkflowDispatchConfig` in `internal/shared/infrastructure/scheduler/` | `feat/temporal-dispatch-handler` | Low — new file, no existing code paths affected |
| 3 | Register `TemporalDispatchHandler` for `monthly_owner_statements` (scheduling.go) — replacing the current `docIntegration.batchHandler` registration | `feat/owner-statements-via-temporal` | Medium — flip the cutover. After this lands, monthly_owner_statements fires StatementWorkflow on the universal scheduler's cron. |
| 4 | Soak — observe Jul + Aug owner statement runs in prod. Check Temporal UI for execution trees, verify execution rows in `scheduling.schedule_executions` correctly reflect workflow outcomes. | (no PR — operational) | None — observation only |
| 5 | After 1-2 soak months: migrate next candidate (`monthly_rental_invoices`, then `invoice_generation`) | one PR per type | Low — pattern proven |

### Out of scope for this PR family

- Migrating notification-type schedules (`rent_reminder`, etc.) to Temporal — explicitly decided against
- Adding new schedule types — orthogonal
- Changing the override / supersede pattern — orthogonal
- Modifying the Échéanciers UI — agency surface unchanged

## Open questions

1. **Should `TemporalDispatchHandler` await workflow completion synchronously, or fire-and-forget + reconcile outcome via a callback?** Synchronous = simpler implementation, matches handler contract. Fire-and-forget = doesn't tie up handler goroutines for long batches. Going with synchronous in v1 because the execution timeout caps the wait; revisit if we see handler goroutine exhaustion.

2. **Manual "Run Now" from the universal scheduler UI** — should it dispatch via Temporal too, or skip the dispatcher? Currently the universal scheduler treats "Run Now" the same as a cron tick (calls the same handler). The deterministic workflow ID handles dedup correctly. Leaving as-is.

3. **Per-tenant Temporal kill switch** — `tenant.settings.temporal_enabled` was originally checked by the Wave 5B.3 reconciler. With the hybrid model, the universal scheduler's handler can check the same flag and either dispatch via Temporal OR fall back to direct execution. Worth considering as a safety net in case Temporal has an outage and we want individual agencies to fall back to direct. Will design in step 2's PR.

## References

- [PR #566 — stop creating statement-cycle Schedules (cleanup-only)](https://github.com/ethoscloud/maagi/pull/566) — the redundancy removal this proposal builds on
- [PR #560 — Temporal pilot design + runbook landing](https://github.com/ethoscloud/maagi/pull/560) — the broader pilot context
- [Temporal pilot PROGRESS.md](../../../implementation/agency/workflows/temporal-io-pilot/PROGRESS.md) — current pilot state
- [Temporal architecture doc](../../../architecture/temporal-workflow-orchestration.md) — design framing
- [Memory: project_temporal_ui_platform_admin_only.md](../../../../../) — Temporal UI access policy
- [Memory: project_recurring_fees_ui.md](../../../../../) — adjacent pending UI work; not blocked by this proposal
