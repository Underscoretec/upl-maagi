# Temporal.io Pilot — Progress Tracker

Last updated: 2026-06-17

## Status snapshot (2026-06-17)

The pilot has shipped. Headline state, against the body of this doc which
was last refreshed during initial implementation (2026-06-06):

- **Phases 0.A – 0.C: complete** (waves 5A / 5B.1 / 5B.2 / 5B.3 merged via
  PRs #538 / #540 / #542 / #543). Code authoritative is on `main`.
- **Phase 0.D.1 (smoke validation): complete** — KCRA dev smoke green.
- **Phase 0.D.2 (production enablement): complete** — Temporal stack
  running on prod app host, worker connected, `TEMPORAL_ENABLED=true`
  default (per migration `20260614153015_flip_temporal_enabled_default.sql`).
  All 5 tenants opted in (`enabled=5, opted_out=0, missing=0` as of
  verification on 2026-06-17).
- **Phase 0.D.3 (4-week pilot run): in progress** — soaking. Concrete state:
  - **HeartbeatWorkflow** (Schedule-driven, hourly): running. 74 completions
    visible. Pure cluster heartbeat — no business side effects.
  - **StatementWorkflow** (Schedule-driven, monthly per tenant): scheduled
    but currently a stub. The tenant-lifecycle Schedule reconciler has
    spun up 4 `statement-cycle:<tenant-id>` Schedules (system tenant
    excluded per the tiered `tenant_type` filter, commit `4c74bb82`).
    Earliest upcoming run: Jul 4 2026. `buildStatementActivities` in
    `cmd/api/bootstrap/modules/temporal.go:809` returns an empty
    `Activities{}` with a startup warning — workflow will dispatch but
    generate no statements until `OwnerStatementService` lands in the
    ServiceRegistry.
  - **PaymentCycleWorkflow** (event-driven): wired with **real
    implementation**. `buildPaymentCycleActivities` (`temporal.go:760`)
    binds:
      - `SendRentDueFn       → ReminderService.SendRentDueReminderForPayment`
      - `SendOverdueFn       → ReminderService.SendOverdueReminderForPayment`
      - `MarkOverdueAndFeeFn → PaymentService.MarkPaymentAsOverdue`
    When `rental.payment.scheduled` or `rental.payment.received` fires,
    the workflow's activities execute against real services — actual
    reminders go out, actual late fees apply. **No double-fire risk:**
    the legacy `internal/modules/rental/infrastructure/scheduler/`
    `ReminderScheduler` exists but is never bootstrapped (zero callers
    of `NewReminderScheduler` across `cmd/api/` and the rest of
    `internal/`). PaymentCycleWorkflow has a clean monopoly on these
    side effects in prod.
  - **ActivationWorkflow** (event-driven): wired but **pass-through**.
    `cmd/api/bootstrap/modules/temporal.go:177-191` binds the three
    side-effect activities to no-op closures explicitly labeled
    "parallel handler covers":
      - `PortalInviteFn`  → no-op (parallel: documents handler covers)
      - `RenterStatusFn`  → no-op (parallel: owner handler covers)
      - `NotifyFn`        → no-op
    Only the gate-checking activities (`EnsurePaymentScheduleGenerated`,
    `VerifyFirstPaymentCollected`) read the DB. Real side effects come
    from the legacy event handlers in
    `internal/modules/owner/infrastructure/events/event_subscribers.go`
    and `internal/modules/documents/infrastructure/events/`. ActivationWorkflow
    is shadow-running for observability only — flipping its activities
    to real (and retiring the parallel handlers) is the Phase 0.D.4
    cutover task for this workflow.
- **Phase 0.D.4 (cutover decision): pending** — parallel event handlers
  still serve as backstop; sole-executor decision deferred until soak
  produces at least one of each event-driven type.

The detailed checkbox bodies below are preserved as historical record
of the original 2026-06-06 plan. They no longer track live state — read
git log on `main` for that. F-series follow-ups (see `FOLLOW-UPS.md`)
also all shipped before the wave PRs landed.

## Legend (historical)

- [ ] Not started
- [ ] In progress
- [x] Complete
- [ ] Blocked

**Implementation plan:** [IMPLEMENTATION_PLAN.md](./IMPLEMENTATION_PLAN.md)
**Branch (historical):** `feat/temporal-io-integration` (now superseded by waves on main)
**Pilot tenant:** KCRA · **Duration:** 4 weeks · **Workflow:** Lease activation

---

## Phase 0.A — Preconditions

### 0.A.1 — Fix `LeaseActivatedEvent` publish gap

- [x] `LeaseActivatedEvent` already exists at `internal/modules/rental/domain/events.go:56` with `GetEventType()` returning `"rental.lease.activated"` literally (verified during subagent discovery — 0.A.2 second checkbox is therefore also satisfied)
- [x] Wrap `ActivateLease()` transactional path in `database.RunInTransaction()` with outbox persistence (fallback path preserves pre-pilot behavior when outbox unwired)
- [x] Persist event via `outboxStore.SaveEvent(ctx, tx, event)` — wired in `cmd/api/bootstrap/modules/rental.go:266-274`
- [x] Removed TODO at `lease_service.go:907`
- [x] Unit test: `TestBuildLeaseActivatedEvent_SingleRenter`, `_MultiParty`, `_NoRenters` — all passing
- [x] Existing `TestActivateLease_Success` still passes (exercises the fallback path)
- [ ] Integration test: end-to-end — activate lease → `PortalInviteEventHandler` fires → email service called (deferred to 0.C.7 / smoke validation)

### 0.A.2 — `rental.lease.activated` JetStream subject

- [x] Subject verified present in `event_streams.json:184` (resolved during planning)
- [ ] When implementing 0.A.1, ensure `LeaseActivatedEvent.GetEventType()` returns `"rental.lease.activated"` literally

### 0.A.3 — Postgres CREATEDB privilege + RLS inventory

- [x] Verified `maagi_user` has `CREATEDB` in dev (Superuser, Create role, Create DB, Replication, Bypass RLS — verified via `\du maagi_user`)
- [x] No fix needed in dev (already provisioned); `docker/postgres/init/` doesn't exist
- [x] Prod prerequisite documented in runbook (`docs/operations/temporal.md` § Prod prerequisites)
- [x] Updated `rls-table-inventory.md` Rev 34 with Temporal databases exception

---

## Phase 0.B — Infrastructure

### 0.B.1 — Dev Temporal stack

- [x] Added `temporal-schema` init container to `docker-compose.dev.yml`
- [x] Added `temporal` server to `docker-compose.dev.yml`
- [x] Added `temporal-ui` to `docker-compose.dev.yml`
- [x] Created `configs/temporal/dynamicconfig/dev.yaml`
- [x] Wired into `make dev-services` (conditional block after vault)
- [x] Makefile targets: `temporal-start`, `temporal-reset`, `temporal-status`
- [ ] Smoke: `make dev-services` on fresh clone brings stack up; `tctl cluster health` OK within 30s; Web UI at http://localhost:8088 — **deferred to Agent C / user smoke validation**

### 0.B.2 — Production Temporal stack (deployed, flag-off)

- [x] Added `temporal-schema` init container to `docker-compose.production-app.yml`
- [x] Added `temporal` server with hard resource limits (0.75 CPU / 600 MB)
- [x] Added `temporal-ui` with Traefik labels + `temporal-auth@file` middleware
- [x] Created `configs/temporal/dynamicconfig/prod.yaml`
- [x] Added `temporal-auth: basicAuth` middleware to `configs/deployment/traefik/dynamic/middlewares.yml` (placeholder hash — ops must replace before flag-on)
- [x] `python3 -c 'import yaml; ...'` passes for all three compose files (Docker CLI not available in this env — YAML syntax-validated instead)
- [x] Deploy procedure documented in `docs/operations/temporal.md` § Upgrade procedure

### 0.B.3 — Monitoring + alerts

- [x] Added `temporal` scrape job to `configs/monitoring/otel-collector/otel-collector.yml` (project uses OTEL Collector → LGTM, not a separate prometheus.yml)
- [ ] Import Temporal's Grafana dashboards — **deferred** (documented as stretch in runbook § Monitoring follow-ups)
- [x] Created `configs/monitoring/alerts.yml` with 3 rules: `TemporalWorkerStarvation`, `TemporalPersistenceFailures`, `TemporalBackpressure`
- [ ] Verify dashboards populate in dev — **deferred** (depends on smoke validation + Mimir wiring follow-up)

### 0.B.4 — Backup integration

- [x] Refactored `docker/backup/backup.sh` to accept `BACKUP_DATABASES` (comma-separated, falls back to `POSTGRES_DATABASE` for backwards compat). Per-DB failure isolation; final exit code reflects all-DB status.
- [x] Updated `docker-compose.production-db.yml` backup service env: `BACKUP_DATABASES=${BACKUP_DATABASES:-maagi_db,temporal,temporal_visibility}`
- [ ] Verify backup runs locally in scratch env — **deferred to user** (requires S3-compatible target)
- [ ] Verify restorability via gunzip + psql — **deferred to user**
- [x] Backup runbook (DR procedure) documented in `docs/operations/temporal.md` § Disaster recovery

### 0.B.5 — Runbook

- [x] Created `docs/operations/temporal.md` covering:
  - Web UI entry (URL, auth, credentials replacement)
  - Reading workflow event history (`tctl workflow show`)
  - Manual signal/cancel/reset
  - Upgrade procedure
  - Rollback procedure
  - Disaster recovery from Postgres backup
  - Prod prerequisites (CREATEDB)
  - Monitoring follow-ups
  - Pilot kill switch
  - Common failure modes (4 documented)

---

## Phase 0.C — Backend (Go)

### 0.C.1 — Temporal SDK bootstrap module

- [x] Created `cmd/api/bootstrap/modules/temporal.go`
- [x] `client.Dial` against `TEMPORAL_ADDRESS` (defaults to `localhost:7233`)
- [x] Registered `ActivationWorkflow` + activities on `lease-activation-task-queue`
- [x] Honors `TEMPORAL_ENABLED` env (skip module init if false)
- [x] Shutdown handling: `worker.Stop()` + `client.Close()` on module Stop()

### 0.C.2 — Workflow Starter Consumer

- [x] Created `internal/workflows/starter/consumer.go` (uses EventBus.Subscribe — leverages existing JetStream consumer infra)
- [x] `WorkflowStarter` struct with `Register` + `Start` + `Routes`
- [x] Uses EventBus.Subscribe (project pattern) instead of raw JetStream PullSubscribe — same redelivery semantics, consistent with other event handlers
- [x] Deterministic workflow ID derivation (`lease-activation:<lease_id>`)
- [x] `WorkflowIDReusePolicy_REJECT_DUPLICATE` with explicit duplicate-error swallow
- [x] Per-tenant `temporal_enabled` flag check (with 15s TTL cache in the provider)
- [x] Unit tests (consumer_test.go): RoutesExposesRegisteredRoutes, StartSubscribesEachRouteOnce, FlagOffAcksWithoutDispatch, FlagLookupErrorFailSafe, BadWorkflowIDIsSwallowed, IsDuplicateWorkflowErr, SanitizeForName — all passing

### 0.C.3 — Lease activation workflow

- [x] Created `internal/workflows/lease/types.go` (ActivationInput, ActivationOutput + per-activity in/out types)
- [x] Created `internal/workflows/lease/activation.go` (workflow function)
- [x] Implemented 5-step workflow: EnsurePaymentScheduleGenerated → VerifyFirstPaymentCollected → SendPortalInvite (cond) → UpdateRenterStatus → NotifyActivationComplete (non-blocking)
- [x] Retry policy: 1s initial, 2.0 backoff, 5 attempts (notify step uses tighter 2-attempt policy since non-blocking)
- [x] Pass `workflowcheck` linter (verified locally — clean `{}` output for both lease and starter packages)
- [x] Created `internal/workflows/VERSIONING.md` with change-ID conventions, pattern, retirement procedure

### 0.C.4 — Activities

- [x] Created `internal/workflows/lease/activities.go`
- [x] `ActivationActivities` struct with PaymentRepo + closure-based PortalInviteFn/RenterStatusFn/NotifyFn (keeps workflows package free of handler-import graph)
- [x] Each activity is idempotent; Phase 0 bootstrap uses no-op closures (parallel handlers cover) so the workflow path is observable in Web UI without duplicating side effects
- [x] Uses `temporal.NewNonRetryableApplicationError` for the gate-rejection failure mode

### 0.C.5 — Feature flag

- [x] Added `TemporalEnabled bool` as top-level field on `TenantSettings` (peer to Workflows; chose top-level because pilot is tenant-wide, not per-workflow)
- [x] Defaults `false` (json `omitempty`)
- [x] Settings PATCH handler toggles via existing JSONB path — no handler changes needed
- [x] tenantFlagProvider caches per tenant with 15s TTL (in cmd/api/bootstrap/modules/temporal.go)

### 0.C.6 — Workflow unit tests

- [x] Created `internal/workflows/lease/activation_test.go` (5 tests)
- [x] Happy path test
- [x] Gate-rejected (first payment not collected) test
- [x] Activity retry test (fails 2 times, succeeds on 3rd — RetriesActivityThenSucceeds)
- [x] Non-blocking step failure test (NonBlockingNotifyFailureStillCompletes)
- [x] Determinism verified via `workflowcheck` linter (passes clean) plus the NoRenterIDs test which exercises the conditional code path that replay would also encounter

### 0.C.7 — Integration test

- [x] Created `internal/workflows/lease/activation_integration_test.go` (`//go:build integration`) — skips cleanly when Temporal not reachable
- [~] End-to-end test skeleton in place (currently t.Skip pending PaymentRepo wiring through bootstrap; full e2e via live API per runbook)
- [~] Crash recovery scaffolding in place — exercise via runbook "Common operations" once API runs against dev Temporal with TEMPORAL_ENABLED=true
- [x] Feature flag off test (TestRouteHandler_FlagOffAcksWithoutDispatch — unit-level)
- [x] Picked up by existing `go test -tags=integration` invocation (no Makefile change needed — already wired)

### 0.C.8 — Determinism linter in CI

- [x] Added `.github/workflows/workflowcheck.yml` running `workflowcheck` on PR + nightly
- [x] Triggers on PRs touching `internal/workflows/**`, `go.mod`, `go.sum`, or the workflow itself
- [x] Fails build on violations (`go vet -vettool=$(which workflowcheck)` exit code propagates)

---

## Phase 0.D — Validation + Cutover

### 0.D.1 — End-to-end smoke in dev

- [ ] `make dev-services` brings full stack up
- [ ] Create lease via API; record first payment
- [ ] Temporal Web UI shows workflow + all activities complete
- [ ] DB shows lease active, portal invite sent, renter active
- [ ] No errors or determinism warnings in logs

### 0.D.2 — Production enablement

- [ ] Deploy compose changes (stack runs, flag off for all tenants)
- [ ] Cluster health OK via `temporal.maagi.app`
- [ ] Enable `temporal_enabled=true` for KCRA only
- [ ] 24h watch before further rollout

### 0.D.3 — Pilot run (4 weeks)

- [ ] Week 1: close monitoring; document operator UI uses
- [ ] Week 2-3: track replay rate, activity latency, recoveries
- [ ] Week 4: pilot review meeting

### 0.D.4 — Cutover decision

- [ ] Apply outcome: cutover (workflow becomes sole handler + rolling tenant enablement) OR revert

---

## Test gate (must be green before any PR merge)

- [ ] `make test-unit` green (all packages)
- [ ] `make test-integration` green (temporal scope)
- [ ] `workflowcheck` clean for `internal/workflows/**`

---

## Decision log

| Date | Decision | Rationale |
|---|---|---|
| 2026-06-06 | Plan drafted, awaiting approval | Three-track fanout: backend, infra, validation. KCRA pilot for 4 weeks. |
| 2026-06-06 | Open questions Q1-Q5 resolved by codebase pass | TenantSettings.Workflows exists; no Goose for CREATE DATABASE (use temporal-sql-tool); backup at docker/backup/backup.sh; Traefik basicAuth pattern at configs/deployment/traefik/dynamic/middlewares.yml; outbox subject = event.GetEventType() literal |
| 2026-06-06 | Plan approved by user; fanning out Agents A + B | User: "You can proceed" |

---

## Agent assignment log

| Agent | Workstream | Status | Started | Reported complete |
|---|---|---|---|---|
| A | Backend (Go) | executed by parent agent (in main session) — complete | 2026-06-06 | 2026-06-06 |
| B | Infrastructure | executed by parent agent (in main session) — complete | 2026-06-06 | 2026-06-06 |
| C | Validation (smoke) | pending — `make dev-services && curl POST /activate-lease + Web UI check` | | |

## Fanout blocker (2026-06-06)

Both agents (two retries, two different agent types) hit a path-scoped sandbox: subagents inherit an allowed-paths list captured at session init, and the worktree at `/Users/seby/Projects/maagi-temporal-io/` was created mid-session via `git worktree add` — so subagents have **read** access (it's a sibling of an allowed path) but **no Edit/Write** to anything in the worktree except files the parent had already touched in this session (PROGRESS.md is the only one).

This isn't agent confusion — both retries on different agent types failed identically. Creating a different worktree won't help because any path created mid-session has the same problem.

**Resolution:** parent agent (main session) executes the work directly. Agent C (smoke validation) is still viable via sub-agent once A and B are done by the parent, since the smoke test only reads files + runs `make`/`podman` commands (not write-bound).

All `[!]` marks reverted to `[ ]` — the tasks themselves aren't blocked, just the fanout mechanism is. Status will progress as the parent works through them.
