# Temporal.io Workflow Orchestration Architecture

> **Status**: Draft for review
> **Last Updated**: 2026-06-08
> **Module**: `internal/workflows/` (lease activation, heartbeat, owner statement, payment cycle) · `cmd/api/bootstrap/modules/temporal.go` (wiring) · `internal/workflows/starter/` (event → workflow bridge)
> **Companion docs**:
> - [Proposal: integration](../proposals/agency/workflows/temporal/integration.md) (why Temporal, options compared, deployment)
> - [Proposal: PMS architecture — DDD + NATS JetStream + Temporal](../proposals/agency/workflows/temporal/pms-architecture-ddd-nats-jetstream-temporal.md) (broader PMS layering)
> - [Proposal: multi-tenancy](../proposals/agency/workflows/temporal/multi-tenancy.md) (namespace strategy)
> - [Proposal: roadmap](../proposals/agency/workflows/temporal/roadmap.md) (which workflows next, decision criteria)
> - [Runbook: docs/operations/temporal.md](../operations/temporal.md) (ops procedures)

## Table of Contents

- [1. Overview](#1-overview)
- [2. Design Goals](#2-design-goals)
- [3. What Temporal Is (and Is Not) Here](#3-what-temporal-is-and-is-not-here)
- [4. Architecture Diagram](#4-architecture-diagram)
- [5. Component Inventory](#5-component-inventory)
- [6. Integration Patterns](#6-integration-patterns)
- [7. Tenant Activation Model](#7-tenant-activation-model)
- [8. Workflows in Scope (this phase)](#8-workflows-in-scope-this-phase)
- [9. Rollout Plan](#9-rollout-plan)
- [10. Schema + Config Changes](#10-schema--config-changes)
- [11. Operational Concerns](#11-operational-concerns)
- [12. Risks + Decisions Log](#12-risks--decisions-log)
- [13. What We Are Building Now vs Deferring](#13-what-we-are-building-now-vs-deferring)
- [14. Key Files Reference](#14-key-files-reference)

---

## 1. Overview

MAAGI already has two distinct "workflow" concepts in the codebase, and we're adding a third. Naming matters because they coexist:

| Concept | Module | What it does | When to reach for it |
|---|---|---|---|
| **Workflow Engine** (existing) | `internal/shared/domain/` | Config-driven state machine for short, well-defined business pipelines (prospect→renter, lease lifecycle, maintenance request). Each tenant can enable/disable stages. | Multi-stage forms / approvals where each step is a UI action by a user. The "stages" are nouns. |
| **Event-driven handlers** (existing) | per module, e.g. `internal/modules/documents/infrastructure/events/` | Fire-and-forget reactions to domain events. Idempotent, short-lived, single-step. | Send an email, write an audit log, regenerate an index after a write. |
| **Temporal workflows** (new — this doc) | `internal/workflows/` | Long-running, durable, multi-step orchestrations with timers, signals, child workflows, and crash-resume semantics. | Things that span minutes to months, need to wait for human or external input, or have saga semantics. |

The three layers compose: Temporal **orchestrates** long-running flows whose individual steps **call into** application services that may themselves drive the Workflow Engine's state machine and publish domain events that fire-and-forget handlers consume. Temporal does not replace either of the existing layers.

This document describes the architecture for the **third layer** (Temporal). It cross-references the existing proposals + ops runbook rather than restating them.

---

## 2. Design Goals

1. **Durable orchestration.** Multi-step workflows survive worker crashes, API restarts, deploys, and partial network failures with no manual intervention. State lives in PostgreSQL (Temporal's persistence layer), not in process memory.
2. **No new operational silo.** Temporal runs on the existing App Server's Docker compose alongside the API, Traefik, Vault, NATS, Redis, Postgres-on-DB-Server. No new managed service; same backup pipeline, same observability stack.
3. **Reusable activity surface.** Every activity is a thin wrapper that calls an existing application service. Domain logic stays in `internal/modules/<x>/application/services/`; Temporal is the orchestrator, not a re-implementation.
4. **Parallel-run during cutover.** New workflows ship alongside the existing fire-and-forget handlers. The Temporal path is observational at first (activities are no-ops or audit-only), then becomes authoritative per-workflow once the chain is proven. The handler-skip step happens at cutover time, not at flag-flip time.
5. **Default-on, opt-out per tenant.** Once a workflow has cut over, all tenants get it by default. A per-tenant opt-out exists for narrow rollback; a global kill switch exists for emergency. No per-tenant opt-in is required to ship a workflow.
6. **Honest gating semantics.** The flag's name + default reflect that Temporal is the default behaviour after rollout. We do not pretend opt-OUT is the same as "feature flag for new feature" — that framing only fit Phase 0.

---

## 3. What Temporal Is (and Is Not) Here

### Is

- **A durable executor** for long-running workflow code expressed as plain Go functions in `internal/workflows/<domain>/<workflow>.go`. The Temporal Go SDK replays the function on every event, restoring state from the persisted event history.
- **A timer service.** Workflows can `workflow.Sleep(30 * 24 * time.Hour)` and Temporal guarantees the workflow resumes 30 days later even if every process in the system has restarted 100 times in between.
- **A signal bus** for "wake this specific workflow up because something happened." Used to bridge `rental.payment.received` into a `paid` signal on the matching `rent-payment:<payment_id>` workflow.
- **A scheduler.** Temporal Schedules replace ad-hoc cron logic for "fire this workflow type once a month per tenant" patterns.
- **An ops console.** The Web UI at `temporal.maagi.app` (basicAuth) gives ops a per-workflow event history + search-attribute filter. Replaces ad-hoc "where is this stuck?" log grepping.

### Is Not

- **A replacement for NATS JetStream.** JetStream stays the event bus. Temporal subscribes to allowlisted event types via the existing event bus through the **Workflow Starter Consumer** seam. Most events still flow event → handler with no Temporal involvement.
- **A replacement for the existing Workflow Engine.** That engine remains the source of truth for short, UI-driven state machines (prospect → renter, lease lifecycle stages, maintenance request stages). Temporal can call into the engine via activities; the engine never calls Temporal.
- **A replacement for fire-and-forget handlers.** Single-step idempotent reactions (send email, write audit log, update index) stay as event handlers. Temporalising them would add latency and ops surface for no gain.
- **A second persistence store with business data.** Temporal stores workflow event history. Business data (leases, payments, owners, units) stays in the existing modular monolith schemas with RLS isolation. Activities query the business data via the existing application services.
- **Tenant-aware natively.** Temporal sees a single `default` namespace. Tenant isolation is enforced at the data layer (activities pass `tenant_id` through to RLS-scoped queries). A `TenantId` search attribute lets ops filter the UI. Decision criteria for moving to namespace-per-tenant are in `proposals/agency/workflows/temporal/multi-tenancy.md`.

---

## 4. Architecture Diagram

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ App Server (Hetzner, 4 vCPU / 8 GB)                                          │
│                                                                              │
│   maagi-api (Go, blue/green slots)                                           │
│     ┌──────────────────────────┐         ┌──────────────────────────────┐    │
│     │ Application services     │ ◀────── │ Temporal worker (in-process) │    │
│     │  - LeaseService          │         │  - registers ActivationWf    │    │
│     │  - OwnerStatementService │         │  - registers StatementWf     │    │
│     │  - PaymentService        │         │  - registers PaymentCycleWf  │    │
│     │  - ReminderService       │         │  - registers HeartbeatWf     │    │
│     └────────────┬─────────────┘         └────┬─────────────────────────┘    │
│                  │                            │                              │
│        ┌─────────▼──────────┐                 │ ExecuteWorkflow              │
│        │ Outbox table       │                 │ SignalWorkflow               │
│        │ (Postgres)         │                 │                              │
│        └─────────┬──────────┘                 │                              │
│                  │ outbox processor           │                              │
│                  ▼                            │                              │
│        ┌──────────────────┐                   │ gRPC :7233                   │
│        │ NATS JetStream   │                   │ (internal-only)              │
│        └────────┬─────────┘                   │                              │
│                 │                             ▼                              │
│                 │           ┌─────────────────────────────────────┐          │
│                 └──────────▶│ Workflow Starter Consumer           │          │
│                             │  (internal/workflows/starter/)      │          │
│                             │  - routes event type → workflow     │          │
│                             │  - tenant flag check (default-on)   │          │
│                             │  - global kill switch (env var)     │          │
│                             │  - bridges events → signals         │          │
│                             └────────────┬────────────────────────┘          │
│                                          │                                   │
│                                          ▼                                   │
│   maagi-temporal (server, single-node, ~600 MB / 0.75 CPU)                   │
│     ┌─────────────────────────────────────────────────────────┐              │
│     │ frontend / history / matching / worker (4 in-process)   │              │
│     │ Web UI :8080 ──▶ Traefik (basicAuth via GHA secret)     │              │
│     └─────────────────────────────────────────────────────────┘              │
│                            │ persists workflow histories                     │
│                            │ + visibility (search attributes)                │
└────────────────────────────┼─────────────────────────────────────────────────┘
                             ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│ DB Server (Hetzner)                                                          │
│   maagi-postgres                                                             │
│     - maagi_db                ← business data (leases, payments, etc.)       │
│     - temporal                ← workflow event histories                     │
│     - temporal_visibility     ← search-attribute index                       │
│                                                                              │
│   maagi-db-backup (nightly → Garage S3)                                      │
└──────────────────────────────────────────────────────────────────────────────┘
```

Key invariants in the diagram:
- The **outbox** (existing) is the only writer to JetStream from business code. Workflows are triggered by the **Workflow Starter Consumer**, which itself is a JetStream subscriber — no special "workflow trigger" code path bypasses the outbox.
- The **Temporal worker** is a goroutine inside `maagi-api`. No separate worker process. Worker scaling = API scaling.
- Activities run in-process with the worker; they call application services directly through dependency injection, NOT via HTTP.
- Temporal's persistence is **physically separated** from business data (different databases, same Postgres instance). Restoring `maagi_db` from backup does NOT require restoring `temporal` — they're independent.

---

## 5. Component Inventory

### Existing (already in place from Phase 0)

| Component | Location | Status | Notes |
|---|---|---|---|
| Temporal server (1.31.0) | `docker-compose.production-app.yml` :: `temporal` | Compose-wired; not deployed yet | Single-node, all 4 services in one process; ~600 MB RAM / 0.75 CPU |
| Temporal schema init | same file :: `temporal-schema` | Compose-wired | Runs `temporal-sql-tool` to create `temporal` + `temporal_visibility` DBs |
| Temporal Web UI (2.51.0) | same file :: `temporal-ui` | Compose-wired; routed via `temporal.maagi.app` | basicAuth from GHA secret `TEMPORAL_AUTH_USERS` |
| In-process worker | `cmd/api/bootstrap/modules/temporal.go` | Code complete; gated by `TEMPORAL_ENABLED` env | Registers all workflows + activities on startup |
| Workflow Starter Consumer | `internal/workflows/starter/` | Code complete | Subscribes to allowlisted event types, dispatches workflows with `TenantId` search attribute |
| ActivationWorkflow (Phase 0) | `internal/workflows/lease/` | Dev smoke passing | Activities are stubs; existing fire-and-forget handlers do the real work in parallel |
| Tenant feature flag | `tenant.organizations.settings.temporal_enabled` | Default `false` (Phase 0 opt-in) | PATCH `/api/v1/tenants/:id/feature-flags`, system-admin only |
| `TenantId` search attribute | Registered on `default` namespace during bootstrap | Live in dev | Lets ops filter the Web UI by tenant |
| Ops script | `scripts/ops/temporal-prod.sh` | Code complete | `status` + `bootstrap` subcommands; run from App Server |
| Multi-tenancy stance | Option A: single namespace + `tenant_id` in payload | Approved | Re-evaluation triggers in `proposals/agency/workflows/temporal/multi-tenancy.md` |

### To be added (this architecture)

| Component | Location | Purpose |
|---|---|---|
| `TEMPORAL_GLOBAL_DISABLED` env var | `cmd/api/bootstrap/modules/temporal.go` | Emergency kill switch — when `true`, the starter short-circuits before per-tenant lookup. Default `false`. |
| Tenant flag default flip | Goose migration | `temporal_enabled` default → `true`. Existing rows: bulk-set to `true` (only KCRA in dev had ever been opted in). |
| Tenant flag semantics rename (docs/UI only) | `tenant_settings_handler.go` + frontend | "Enable Temporal" → "Use Temporal workflow orchestration (recommended)". DB column name unchanged. |
| `HeartbeatWorkflow` | `internal/workflows/heartbeat/` | 1-step sync ping registered via Temporal Schedule (hourly). Validates the chain in prod without touching tenant data. |
| `StatementWorkflow` | `internal/workflows/owner/statement.go` | Per-tenant monthly schedule fans out to one child per active owner. Activities orchestrate the existing `OwnerStatementService`. |
| `PaymentCycleWorkflow` | `internal/workflows/rental/payment_cycle.go` | Per-rent-payment workflow with grace-period timer + reminder loop. Activities orchestrate `ReminderService` + `PaymentService`. |
| `rental.payment.scheduled` event | `internal/modules/rental/domain/events.go` | NEW — fires when a `rent_payment` row is inserted by the schedule generator. Triggers `PaymentCycleWorkflow`. |
| Event→signal bridge for `rental.payment.received` | `internal/workflows/starter/` | NEW route type that signals an existing workflow instead of starting one. Sends `paid` signal to `rent-payment:<payment_id>`. |
| `tenant_lease_defaults.statement_day_of_month` | Goose migration + domain field | NEW field driving the per-tenant statement schedule. Default 5 (5th of each month). |
| Public single-payment helpers on `ReminderService` | `reminder_service.go` | Expose `SendOverdueReminderForPayment(ctx, leaseID, paymentID, daysOverdue)` so the workflow's activity can call it without going through the existing batch entry point. |
| Schedule bootstrap | `cmd/api/bootstrap/modules/temporal.go` | On startup, ensure one `temporal-schedules` entry per active tenant for the statement workflow. Idempotent. |
| Synthetic-tenant config | `configs/temporal/synthetic.yaml` | Defines the synthetic tenant_id + namespace + retention for the heartbeat. Stays out of `tenant.organizations`. |

### Old fire-and-forget handlers (cutover surface)

| Handler | Will be replaced by | When |
|---|---|---|
| `PortalInviteEventHandler` (`rental.lease.activated`) | `ActivationWorkflow.SendPortalInvite` activity | Phase D for ActivationWorkflow (post-shadow window) |
| `RenterStatusEventHandler` (`rental.lease.activated`) | `ActivationWorkflow.UpdateRenterStatus` activity | Same |
| `reminder_scheduler.ProcessOverdueRemindersForAllTenants` | `PaymentCycleWorkflow` reminder loop | Phase D for PaymentCycleWorkflow |
| `batch_schedule_handler.ScheduleTypeMonthlyOwnerStatements` | `StatementWorkflow` | Phase D for StatementWorkflow |

The handler-skip mechanism (Phase D): each old handler gets a one-line guard `if temporalAuthoritativeFor(ctx, event.TenantID, "<workflow-id>") { return nil }`. Per-workflow, per-tenant. Idempotent. Reversible by removing the guard.

---

## 6. Integration Patterns

Four patterns cover everything we ship:

### 6.1 Event-Triggered Workflow

Domain event → outbox → JetStream → Workflow Starter Consumer → `ExecuteWorkflow`. Same pattern as Phase 0's `ActivationWorkflow`. New uses:

- `rental.payment.scheduled` → `PaymentCycleWorkflow(payment_id)`
- (future) `rental.lease.terminated` → `LeaseTerminationWorkflow(lease_id)`

### 6.2 Scheduled Workflow

Temporal Schedule (one entry per tenant, registered at bootstrap from `tenant_lease_defaults`) → fires on cron expression → `ExecuteWorkflow`. New use:

- Monthly schedule per tenant → `StatementWorkflow(tenant_id, period_start, period_end)` → child workflows per owner

The schedule entry itself lives in Temporal's `default` namespace under name `statement-cycle:<tenant_id>`. Bootstrap is idempotent: on every API startup, reconcile schedules against `tenant_lease_defaults`.

### 6.3 Event-as-Signal Bridge

A new route type in the Workflow Starter: instead of starting a workflow, **signal an existing one**. The mapping is:

```
event_type "rental.payment.received"
  → workflow_id_template "rent-payment:{{.PaymentID}}"
  → signal_name "paid"
  → signal_payload extracted from event.payload
```

Implementation: extend `WorkflowRoute` with `SignalName *string` + `WorkflowIDFromEvent func(...)` (we already have the latter). When `SignalName` is non-nil, the starter calls `temporalClient.SignalWorkflow(...)` instead of `ExecuteWorkflow(...)`. Signal-to-nonexistent-workflow is a no-op (logged + ACK'd) — handles the case where a payment is received outside the workflow's lifetime.

### 6.4 Synthetic Heartbeat

Scheduled workflow that does nothing except prove the chain is alive:

```go
// HeartbeatWorkflow runs once per hour. It's the canary for "is the
// entire outbox → starter → temporal → activity → DB chain still working
// end-to-end in production?". If 3 consecutive runs miss, alert fires.
func HeartbeatWorkflow(ctx workflow.Context) error {
    return workflow.ExecuteActivity(ctx, HeartbeatActivity).Get(ctx, nil)
}

// HeartbeatActivity logs + emits a Prometheus counter.
func HeartbeatActivity(ctx context.Context) error { ... }
```

No tenant data touched. Synthetic tenant_id = all-zeros UUID. Schedule fires hourly. Run history retained 7 days (Temporal default).

---

## 7. Tenant Activation Model

The current per-tenant `temporal_enabled` flag is repurposed for **opt-out**, not opt-in. Mechanics:

### Three gates, evaluated in this order

```
1. TEMPORAL_GLOBAL_DISABLED (env var, default false)
   └── if true → starter skips all events, regardless of tenant
                 (emergency kill switch; redeploy to flip)

2. Per-workflow registration check
   └── if workflow type is not registered for this event → no-op
                 (controls which workflows ship; no per-tenant aspect)

3. Per-tenant temporal_enabled flag (column default flipped to true)
   └── if false for this tenant → starter skips
                 (per-tenant opt-out)
```

When all three gates pass, the workflow dispatches.

### Old handlers (after Phase D cutover for a workflow)

Old handlers consult the **same three gates** (factored into a helper):

```go
// temporalAuthoritativeFor returns true when the Temporal workflow has
// authoritative ownership of this event/workflow for this tenant. Old
// fire-and-forget handlers call this first and skip if true.
func temporalAuthoritativeFor(ctx context.Context, tenantID domain.ID, workflowKey string) bool {
    if os.Getenv("TEMPORAL_GLOBAL_DISABLED") == "true" { return false }
    if !isWorkflowRegistered(workflowKey) { return false }
    return tenantFlagProvider.IsTemporalEnabled(ctx, tenantID)
}
```

So flipping `temporal_enabled=false` for a tenant simultaneously:
- Tells the Workflow Starter to skip → no workflow dispatched
- Tells the old handler "you're authoritative again" → old handler does the work

This is the per-tenant opt-out semantics the user asked for. The default-on default and the global kill switch together let us deploy without opting tenants in one at a time.

### What "opt-out" means UX-wise

The system-admin endpoint `PATCH /api/v1/tenants/:id/feature-flags` accepts `{"temporal_enabled": false}` as an opt-out signal. The platform admin records the reason in a free-text field (TBD: add `opt_out_reason` to the schema). Frontend label changes from "Enable Temporal" to "Use Temporal workflow orchestration (recommended)".

Agency admins do not see or control this flag. Pilot-phase opt-out decisions are platform owners' calls; once Temporal is normalised (post-cutover phase), the toggle may move under agency-admin control, but that's a future decision.

---

## 8. Workflows in Scope (this phase)

Four workflows ship as part of this architecture. Detailed sketches live in `proposals/agency/workflows/temporal/roadmap.md`; this section is the index.

| Workflow | Type | Trigger | Lifetime | Activities |
|---|---|---|---|---|
| **ActivationWorkflow** | Event-triggered | `rental.lease.activated` | Seconds | EnsurePaymentSchedule, VerifyFirstPayment, SendPortalInvite, UpdateRenterStatus, Notify |
| **HeartbeatWorkflow** | Scheduled (hourly) | Temporal Schedule | ~5 seconds | HeartbeatActivity (log + Prometheus increment) |
| **StatementWorkflow** | Scheduled (monthly per tenant) | Temporal Schedule | ~Minutes (fan-out child per owner); child waits up to 3d for human review signal | GatherOwnerRents, ComputeFeesAndCommission, PersistDraftStatement, GeneratePDF, DeliverStatement, RecordPayout |
| **PaymentCycleWorkflow** | Event-triggered | `rental.payment.scheduled` (NEW) | ~30 days (lease period) — bounded by `WorkflowExecutionTimeout` + `continue-as-new` for long-overdue cases | SendRentDueReminder, MarkOverdue, ApplyLateFee, SendOverdueReminder (looped) |

ActivationWorkflow already exists; the other three are net-new.

---

## 9. Rollout Plan

Four phases. The user's correction (KCRA is dev-only, no real prod tenant for the pilot) means the rollout no longer pivots on a single pilot tenant.

```
                 (we are here)
                       │
        ┌──────────────┼──────────────────────────────────────────────────────┐
        ▼              ▼                                                      ▼
  ┌──────────┐  ┌──────────┐  ┌──────────────┐  ┌──────────────┐  ┌────────────────┐
  │  Dev     │  │ Phase A: │  │ Phase B:     │  │ Phase C:     │  │ Phase D:       │
  │ validated│  │ Prod     │  │ Synthetic    │  │ Cluster-wide │  │ Per-workflow   │
  │ (smoke   │  │ infra +  │  │ heartbeat    │  │ enable       │  │ cutover (old   │
  │ green)   │  │ flag OFF │  │ workflow     │  │ (kill switch │  │ handler skips) │
  │          │  │ globally │  │ running      │  │ flipped off) │  │                │
  └──────────┘  └──────────┘  └──────────────┘  └──────────────┘  └────────────────┘
       │             │              │                  │                  │
   (already)    (next deploy)  (~1 week after)    (~2 weeks after)  (per-workflow,
                                                                    weeks apart)
```

### Phase A — Prod infra deployed, globally disabled

`TEMPORAL_GLOBAL_DISABLED=true` set in `.env` on the App Server. Compose brings Temporal server + UI up; schema init runs; namespace + `TenantId` search attribute bootstrapped via `scripts/ops/temporal-prod.sh bootstrap`. No workflows fire. Validates:

- Vault renders POSTGRES_PASSWORD into the temporal-schema env
- `maagi-postgres` accepts the new `temporal` + `temporal_visibility` DBs
- Traefik routes `temporal.maagi.app` with basicAuth from GHA secret
- Prometheus scrapes `temporal:9091`
- The renderer step (`Render Traefik middlewares.yml from .tpl`) succeeds on the deploy workflow

Exit criteria: `temporal-prod.sh status` is green; UI reachable; no warnings in the API logs about Temporal.

### Phase B — Synthetic heartbeat live

`HeartbeatWorkflow` registered + Temporal Schedule entry created (one-shot bootstrap). Workflow runs hourly, completes in <5s, increments a Prometheus counter `temporal_heartbeat_completed_total`. An alert rule fires if no completion is observed for 90 minutes.

Validates the full chain (`maagi-api` Temporal worker ↔ `temporal` server ↔ Postgres) in production WITHOUT touching tenant data. Run for ~1 week to establish baseline before flipping the global kill switch.

Exit criteria: heartbeat completes 7×24=168 times with zero gaps > 1h; alert rule does not fire.

### Phase C — Cluster-wide enable

`TEMPORAL_GLOBAL_DISABLED=false`. Now every tenant's `lease.activated` event dispatches a workflow. The workflow's activities are still observational (Phase-0 stubs) — the old `PortalInviteEventHandler` and `RenterStatusEventHandler` still do the real work in parallel. The workflow is a pure audit/visibility surface for the cluster: ops can see every lease activation in the Web UI, filter by `TenantId`, replay history, etc.

Exit criteria: 4 weeks of clean operation. Every lease activation seen by the old handler is also seen by a workflow. No double-effects (verified by spot-checking that the workflow's no-op stubs log "no-op" while the handler logs "did the work").

### Phase D — Per-workflow cutover

For each of the four workflows (ActivationWorkflow first, then HeartbeatWorkflow — already cutover by definition since there's no old equivalent, then StatementWorkflow, then PaymentCycleWorkflow), replace activity stubs with calls to the existing services AND add the `skip-if-temporal-on` guard to the corresponding old handler. This is the moment Temporal becomes authoritative for that workflow.

Per-workflow cutover is reversible: re-deploy with the guard removed and the old handler resumes authority.

Cutover order rationale:
1. **ActivationWorkflow** first — smallest scope, already running in shadow mode, fewest moving parts.
2. **StatementWorkflow** next — monthly cadence means each cutover gives a long observation window before the next firing.
3. **PaymentCycleWorkflow** last — most state, longest-running, most consequential if it misbehaves.

---

## 10. Schema + Config Changes

### Goose migrations

| Filename | Purpose |
|---|---|
| `<ts>_flip_temporal_enabled_default.sql` | `ALTER COLUMN tenant.organizations.settings ... default true`. Backfill existing rows: set `temporal_enabled = true` where unset. Idempotent. |
| `<ts>_add_statement_day_of_month_to_lease_defaults.sql` | Add `statement_day_of_month INT NOT NULL DEFAULT 5` to `tenant.lease_defaults` (or wherever the JSONB schema lives). Drives the per-tenant statement Temporal Schedule. |

No new domain events require schema changes — `rental.payment.scheduled` is published through the existing outbox + JetStream pipeline.

### Env vars

| Name | Default | Where read | Purpose |
|---|---|---|---|
| `TEMPORAL_ENABLED` | `false` | `cmd/api/bootstrap/modules/temporal.go` | Whether the Temporal module initialises at all. Stays as-is. |
| `TEMPORAL_GLOBAL_DISABLED` | `false` | same | NEW — emergency kill switch. When `true`, starter skips all events. |
| `TEMPORAL_ADDRESS` | `temporal:7233` | same | gRPC address. Stays as-is. |
| `TEMPORAL_NAMESPACE` | `default` | same | Namespace. Stays as-is. |

### GHA secrets

| Name | Purpose |
|---|---|
| `TEMPORAL_AUTH_USERS` | basicAuth htpasswd entry for `temporal.maagi.app`. Already wired. |

### Temporal Schedules (registered at bootstrap)

| Schedule ID | Cron / Spec | Workflow | Notes |
|---|---|---|---|
| `heartbeat` | `@hourly` | `HeartbeatWorkflow` | Single global schedule, all tenants. |
| `statement-cycle:<tenant_id>` | `0 6 {statement_day_of_month} * *` (tenant local time) | `StatementWorkflow` | One per active tenant, reconciled on every API startup against `tenant.lease_defaults`. |

---

## 11. Operational Concerns

### Monitoring

- Existing alert rules in `configs/monitoring/alerts.yml`: `TemporalPersistenceFailures`, `TemporalWorkerStarvation`, `TemporalBackpressure`. Activation tracked as Phase 0.B.3 stretch in the implementation plan.
- NEW alert: `TemporalHeartbeatStalled` — no `temporal_heartbeat_completed_total` increment for >90 minutes. Active before Phase C (the heartbeat is what validates Phase B).
- Web UI search: ops filter by `TenantId` to triage per-tenant issues.

### Runbook surface

- `docs/operations/temporal.md` — already updated to the new CLI, host markers, and GHA-secret flow. Needs an addendum for the new rollout phases A/B/C/D.
- `scripts/ops/temporal-prod.sh` — `status` + `bootstrap`. Add `enable-cluster` / `disable-cluster` subcommands as thin wrappers that flip `TEMPORAL_GLOBAL_DISABLED` in `/opt/maagi/.env` + redeploy the API slot. (Or stay manual — TBD.)

### Rollback

- **Per-tenant**: `PATCH /tenants/:id/feature-flags {"temporal_enabled": false}`. Takes effect after the 15s flag-provider cache TTL.
- **Per-workflow cutover (Phase D)**: re-deploy with the `skip-if-temporal-on` guard removed from the old handler.
- **Global emergency**: `TEMPORAL_GLOBAL_DISABLED=true` in `.env`, redeploy. Starter and all old handlers immediately fall back to the pre-Temporal behaviour. Takes effect on API restart (sub-30s).
- **Disaster recovery for Temporal state**: Postgres backup pipeline already includes `temporal` + `temporal_visibility`. Restore procedure in `docs/operations/temporal.md` (RPO 24h, RTO ~15 minutes).

### Capacity

KCRA-equivalent scale (~50 leases/week, ~200 active leases): ~5-10 active workflows on average, spike to ~50 during monthly statement runs. Single-node Temporal handles ~1000 active workflows comfortably with the 600 MB / 0.75 CPU budget. Headroom for ~20× growth before we need to split workers into a sidecar binary (proposal §3 Option B).

---

## 12. Risks + Decisions Log

### Risks

| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| Activity panics crash worker → all workflows stall | Low | High | Worker auto-restarts on panic; Temporal redrives the failing activity 3× before marking the workflow as failed. Alert on `TemporalWorkerStarvation`. |
| Schema migration on `temporal` DB fails mid-deploy | Low | High | `temporal-sql-tool update-schema` is idempotent; previous version stays running until migration succeeds. Rollback path: redeploy old image (schema is backward-compatible within a Temporal minor version). |
| `rental.payment.scheduled` not published reliably → workflows never start | Medium | Medium | Use outbox pattern (same as all other events). Outbox publisher already has DLQ + retry. |
| Workflow histories grow unbounded for long-overdue payments | Medium | Medium | `continue-as-new` at every reminder loop iteration caps history at ~50 events per cycle. |
| Cluster-wide enable surfaces a hidden bug for one tenant → blast radius is all tenants | Medium | High | Phase C is observation-only (workflow activities are stubs); the worst-case impact is "Web UI shows weird history". Phase D cutover is per-workflow, not per-tenant — gives a window to revert. |
| The double-receipt-generation path becomes a real bug under load | Low | Low | Already deduped at the document layer; flagged in `proposals/.../roadmap.md` for cleanup after the pilot stabilises. Not blocking. |
| Temporal namespace count grows if we ever move to Option B (namespace-per-tenant) | Low | Medium | Decision criteria in `proposals/.../multi-tenancy.md`. Not triggered today. |

### Decisions log

| # | Decision | Rationale | Reversible? |
|---|---|---|---|
| 1 | Single Temporal namespace (`default`); `tenant_id` in payload | Pilot scale; per-tenant retention not yet required | Yes — migration plan in multi-tenancy proposal |
| 2 | In-process worker inside `maagi-api` | No new operational silo; worker = API scaling | Yes — split to sidecar binary later |
| 3 | Activities orchestrate existing services; no domain logic in activities | Reuse, no duplication | N/A — design principle |
| 4 | Parallel-run during cutover (Phase C), per-workflow cutover (Phase D) | Reversibility; observation window before authority transfer | Yes — remove handler-skip guards |
| 5 | Default-on with per-tenant opt-out + global kill switch | User decision (this doc's review) | Yes — flip the default back |
| 6 | New event `rental.payment.scheduled` is the only schema-level event addition | Reuses `rental.payment.received` for the `paid` signal via the new event-as-signal bridge | N/A — additive event |
| 7 | `temporal-auth` basicAuth hash held in GHA secret, not committed | Standard credential hygiene | Yes — but no reason to revert |
| 8 | `TenantId` search attribute registered now even though we stay on single namespace | Pays off in B/C later; ops UI win today | Yes — drop the attribute, no code break |

---

## 13. What We Are Building Now vs Deferring

### In scope (this architecture's implementation phase)

- `TEMPORAL_GLOBAL_DISABLED` env var + check in the starter
- Tenant flag default flip (migration + handler default)
- `HeartbeatWorkflow` + its Schedule registration
- `StatementWorkflow` + its per-tenant Schedule registration
- `PaymentCycleWorkflow` + `rental.payment.scheduled` event + event-as-signal bridge for `rental.payment.received`
- `tenant.lease_defaults.statement_day_of_month` migration + domain field + tenant-settings exposure
- Public single-payment helpers on `ReminderService`
- Runbook addendum for phases A/B/C/D
- `TemporalHeartbeatStalled` alert rule
- Tests for the new workflows + the new starter route type

### Deferred to Phase D (per-workflow cutover)

- `skip-if-temporal-on` guards on the existing old fire-and-forget handlers
- Removal of stubs in `ActivationWorkflow` activities; wire to real services
- Removal of the old `reminder_scheduler.ProcessOverdueRemindersForAllTenants` cron tick for tenants where `PaymentCycleWorkflow` is authoritative
- Removal of the old `batch_schedule_handler.ScheduleTypeMonthlyOwnerStatements` batch tick for tenants where `StatementWorkflow` is authoritative

### Out of scope (future, with explicit triggers)

| Item | Trigger to start |
|---|---|
| Namespace-per-tenant migration | Compliance retention divergence, OR noisy-neighbor incident, OR tenant-facing UI |
| Sidecar worker binary | Worker CPU consistently >70% of API container's allocation |
| Lease termination workflow (Tier 2) | First customer asks for it after cutover proves out |
| Renter onboarding / vetting workflow (Tier 2) | When external credit / background-check integrations land |
| Eviction workflow (spawned from PaymentCycleWorkflow's reminder loop) | Eviction domain logic gets defined |
| Receipt double-path cleanup | After post-pilot stabilisation window |
| Per-statement DocuSign signature collection | Not requested |
| Tenant-facing UI showing workflow state | Not requested |
| Schedules for Tier 3 workflows (vendor onboarding, tax remittance, insurance renewals) | Per-workflow decision in roadmap |

---

## 14. Key Files Reference

### Code

| Path | Purpose |
|---|---|
| `cmd/api/bootstrap/modules/temporal.go` | Module wiring — client, worker, activities, starter, Schedules |
| `internal/workflows/starter/consumer.go` | Workflow Starter Consumer — event routing, signal bridge, tenant flag gate |
| `internal/workflows/lease/activation.go` | ActivationWorkflow (Phase 0, exists) |
| `internal/workflows/heartbeat/heartbeat.go` | HeartbeatWorkflow (NEW) |
| `internal/workflows/owner/statement.go` | StatementWorkflow (NEW) |
| `internal/workflows/rental/payment_cycle.go` | PaymentCycleWorkflow (NEW) |
| `internal/modules/rental/application/services/reminder_service.go` | Reminder activities call new single-payment helpers added here |
| `internal/modules/rental/application/services/payment_service.go` | Payment cycle activities call existing `MarkPaymentAsOverdue` + `ApplyLateFee` |
| `internal/modules/owner/application/services/owner_statement_service.go` | Statement activities call existing `GenerateStatement` + review/finalize lifecycle |
| `internal/modules/rental/domain/events.go` | NEW `rental.payment.scheduled` event |
| `internal/modules/tenant/domain/tenant.go` | NEW `TenantSettings.TemporalEnabled` default flip; UI label change |

### Infrastructure

| Path | Purpose |
|---|---|
| `docker-compose.production-app.yml` | Temporal server + UI + schema-init services; `TEMPORAL_GLOBAL_DISABLED` env on maagi-api |
| `configs/temporal/dynamicconfig/prod.yaml` | Temporal server tuning (already exists) |
| `configs/deployment/traefik/dynamic/middlewares.yml.tpl` | `temporal-auth` basicAuth (rendered from GHA secret) |
| `scripts/ops/temporal-prod.sh` | Bootstrap + status, plus future `enable-cluster` / `disable-cluster` |
| `.github/workflows/deploy-production-hetzner.yml` | Already ships compose + configs + ops script + middlewares template |

### Migrations

| Path | Purpose |
|---|---|
| `internal/infrastructure/database/migrations/<ts>_flip_temporal_enabled_default.sql` | Flip column default + backfill |
| `internal/infrastructure/database/migrations/<ts>_add_statement_day_of_month_to_lease_defaults.sql` | New field for the per-tenant statement schedule |

### Docs

| Path | Purpose |
|---|---|
| `docs/architecture/temporal-workflow-orchestration.md` | **This document** — the single architecture reference |
| `docs/proposals/agency/workflows/temporal/integration.md` | Why Temporal, deployment options compared |
| `docs/proposals/agency/workflows/temporal/multi-tenancy.md` | Namespace strategy options |
| `docs/proposals/agency/workflows/temporal/roadmap.md` | Workflow shortlist + sketches for next-up workflows |
| `docs/proposals/agency/workflows/temporal/pms-architecture-ddd-nats-jetstream-temporal.md` | Broader PMS architecture (predates the pilot) |
| `docs/operations/temporal.md` | Ops runbook (CLI usage, first-time deploy, DR, failure modes) |
| `docs/implementation/agency/workflows/temporal-io-pilot/IMPLEMENTATION_PLAN.md` | Phase 0 implementation plan + status |
| `docs/implementation/agency/workflows/temporal-io-pilot/FOLLOW-UPS.md` | Findings F1–F8 from Phase 0 smoke testing |
