# Temporal.io Pilot — Implementation Plan

**Date:** 2026-06-06
**Status:** Awaiting approval
**Source proposals:**

- [Temporal.io Integration — Self-Hosted on the Existing VPS](../../../../proposals/agency/workflows/temporal/integration.md) (v2 — reality-checked, dev↔prod parity)
- [PMS Architecture — DDD + NATS JetStream + Temporal](../../../../proposals/agency/workflows/temporal/pms-architecture-ddd-nats-jetstream-temporal.md)
- [Multi-tenancy design](../../../../proposals/agency/workflows/temporal/multi-tenancy.md)
- [Roadmap — pilot expansion](../../../../proposals/agency/workflows/temporal/roadmap.md)

**Pilot tenant:** KCRA (~50 leases/week)
**Pilot duration:** 4 weeks against real production traffic
**Pilot workflow:** Lease activation (`internal/workflows/lease/ActivationWorkflow`)

---

## Pilot Scope (from proposal §6)

- One workflow only: lease activation.
- Co-located worker in the API binary (`worker.New(...)` from inside the existing bootstrap path).
- `temporal_enabled` tenant-level feature flag, default `false`.
- Parallel execution: existing fire-and-forget handlers continue to run; the workflow is additive.
- Same `temporalio/server:1.31.0` image in dev and prod (no `auto-setup`).
- Schema migration via `temporalio/admin-tools:1.31.0` one-shot init container; `postgres12_pgx` driver.

## Success criteria (gate to Phase 1)

- Zero unrecoverable workflow failures (recoverable retries don't count).
- Replay-rate < 1% — determinism violations would push this up.
- p95 activity latency < 500ms.
- At least one demonstrated crash recovery (Temporal container OR API restart mid-workflow) without manual intervention.
- At least 3 documented operator uses of the Temporal Web UI to diagnose a stuck flow.

## Failure criteria (decline + revert)

- Determinism violations in production that the linter missed.
- `temporal` Postgres database growth > 100 MB/week unprojected.
- Ops cycle time on a Temporal upgrade > 2 hours/quarter.
- Sustained App-Server memory pressure > 90% (current realistic headroom is ~1.0 GB).

---

## Cross-cutting principles (apply to every task)

- **Tests are mandatory.** New code lands with passing unit + integration tests. `make test-unit` and `make test-integration` must be green before any PR merges.
- **Follow existing patterns.** DDD module layout, presentation helpers from `internal/shared/presentation/errors.go`, snake_case JSON tags, tenant extraction from JWT context.
- **DB changes via Goose only.** No ad-hoc `psql` migrations. Temporal's own schemas (`temporal`, `temporal_visibility`) are managed by `temporal-sql-tool`, *not* by Goose — they're Temporal internals, not MAAGI tables.
- **RLS preservation.** Phase 0 adds no MAAGI tables, so no new RLS policies. Temporal's databases (`temporal`, `temporal_visibility`) are NOT tenant-scoped and do NOT use RLS — they're Temporal cluster internals. Update `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` to document this exception explicitly so the next audit doesn't flag it.
- **API guidelines compliance.** No new HTTP endpoints in Phase 0. The feature flag is toggled via the existing tenant-settings PATCH handler — already compliant. If a `/api/v1/workflows/:workflow_id` query endpoint is added later (for the operator UI), follow [CLAUDE-API-GUIDELINES.md](../../../../CLAUDE-API-GUIDELINES.md): `presentation.SendSuccessResponse`, tenant extraction, snake_case JSON tags, Swagger annotations.
- **i18n.** No frontend changes in Phase 0. Lease activation flow's existing UI is untouched. If the Temporal Web UI surfaces operator-facing errors in MAAGI's own UI (Phase 1+), all strings ship with both `en` and `fr` localizations.
- **No `git push` before user testing.** Every deliverable lands locally first, user reviews, then push.

---

## Implementation Phases

### Phase 0 — Pilot

Single-tenant proof of concept against KCRA production traffic. Three workstreams designed to run in parallel after preconditions land.

### Phase 1 — Expand (out of scope, planned)

Migrate the payment matcher import batch, owner statement monthly run, and rental vetting saga. Triggered only after Phase 0 passes the success-criteria gate.

### Phase 2 — Steady state (out of scope, planned)

All new long-running engineering-owned flows default to temporal. In-house engine continues to own operator-configurable stages.

---

## Phase 0.A — Preconditions (must land before workflow code starts)

### 0.A.1 — Fix `LeaseActivatedEvent` publish gap

**File:** `internal/modules/rental/application/services/lease_service.go:907` (TODO comment today)

The Phase 0 workflow has nothing to trigger on until this lands. Without it, `PortalInviteEventHandler` and `RenterStatusEventHandler` (already wired) also never fire.

Implementation: after `lease.Activate()` succeeds and `leaseRepo.Update()` commits, write a `LeaseActivatedEvent` to the outbox *inside the same transaction*. Matches the existing `PaymentReceivedEvent` pattern at `payment_service.go:683-705`.

- [ ] Define `LeaseActivatedEvent` in `internal/modules/rental/domain/events.go` (if not already present — verify)
- [ ] Wrap the body of `ActivateLease()` in `database.RunInTransaction()`
- [ ] Build and persist the event via `outboxStore.SaveEvent(ctx, tx, event)`
- [ ] Remove the TODO comment
- [ ] Unit tests: assert event is produced on successful activation; assert event is NOT produced when the activation gate rejects
- [ ] Integration test: end-to-end — activate a lease → assert `PortalInviteEventHandler` receives the event → assert email service is called

### 0.A.2 — `rental.lease.activated` JetStream subject

**Resolved during planning:** subject already exists in `configs/events/event_streams.json:184` under the `rental-events` stream. No work needed.

**Convention confirmed:** `internal/shared/infrastructure/events/nats_event_bus.go:596` derives JetStream subject from `event.GetEventType()` literally — so the `LeaseActivatedEvent.GetEventType()` method (Phase 0.A.1) must return exactly `"rental.lease.activated"`.

- [x] Subject verified present in event_streams.json
- [ ] When implementing 0.A.1, ensure `LeaseActivatedEvent.GetEventType()` returns `"rental.lease.activated"` literally

### 0.A.3 — Postgres CREATEDB privilege + RLS inventory update

**Resolved during planning:** there is no existing Goose migration pattern for `CREATE DATABASE` (Goose runs inside a single DB). The `temporalio/admin-tools` schema-init container's `temporal-sql-tool create-database` already handles DB creation idempotently — no Goose migration needed. Only requirement: `maagi_user` must have `CREATEDB` privilege so the tool can run.

- [ ] Verify dev Postgres role: `podman exec maagi-postgres-dev psql -U maagi_user -d postgres -c '\du maagi_user'` — confirm `CREATEDB` is in the role's attributes
- [ ] If missing in dev, fix in the postgres init scripts at `docker/postgres/init/` (locate; this is one-time bootstrap, not a Goose migration)
- [ ] Document the prod equivalent in the runbook (0.B.5) — the prod postgres role needs the same privilege
- [ ] Update `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` with a "Temporal cluster databases" section noting that `temporal` and `temporal_visibility` are NOT RLS-protected (cluster internals, not tenant data) and are explicitly excluded from RLS audits

---

## Phase 0.B — Infrastructure (parallelizable with 0.C once 0.A.3 lands)

### 0.B.1 — Dev Temporal stack

**File:** `docker-compose.dev.yml` (additions per proposal §4.1)

- [ ] Add `temporal-schema` init container (`temporalio/admin-tools:1.31.0`, `postgres12_pgx`)
- [ ] Add `temporal` server (`temporalio/server:1.31.0`)
- [ ] Add `temporal-ui` (`temporalio/ui:2.51.0`)
- [ ] Create `configs/temporal/dynamicconfig/dev.yaml` (verbose logging, low throttles)
- [ ] Wire into `make dev-services` (conditional block matching the recent vault-unseal addition)
- [ ] Add Makefile targets: `temporal-start`, `temporal-reset`, `temporal-status`
- [ ] Smoke: `make dev-services` on a fresh clone brings the stack up; `tctl cluster health` returns OK within 30s; Web UI loads at `http://localhost:8088`

### 0.B.2 — Production Temporal stack (deployed but flag-off)

**File:** `docker-compose.production-app.yml` (additions per proposal §4.2)

- [ ] Add `temporal-schema` init container with `SQL_HOST: ${DB_HOST}` (private network to DB Server)
- [ ] Add `temporal` server with hard resource limits (0.75 CPU / 600 MB)
- [ ] Add `temporal-ui` with Traefik labels for `temporal.maagi.app` + auth middleware
- [ ] Create `configs/temporal/dynamicconfig/prod.yaml` (conservative throttles, INFO logging)
- [ ] Configure Traefik auth middleware for the UI subdomain
- [ ] Verify via `compose config --quiet` and a deployment to staging
- [ ] Document the deploy procedure: schema-init container runs first, then server, then UI

### 0.B.3 — Monitoring + alerts

**Files:** `configs/monitoring/prometheus.yml`, `configs/monitoring/alerts.yml`

- [ ] Add scrape target for `temporal:9091`
- [ ] Import temporal's published Grafana dashboards (workflow latency, task queue backlog, history shard health)
- [ ] Add alert rules:
  - `temporal_workflow_task_schedule_to_start_latency_p95 > 1s for 5m` — worker starvation
  - `temporal_persistence_request_failure_total > 0` — DB connectivity issue
  - `temporal_service_pending_requests > 100` — backpressure
- [ ] Verify in dev that the dashboards populate with data

### 0.B.4 — Backup integration

**Resolved during planning:** backup job lives at `docker/backup/backup.sh`. Today it backs up a single database (`POSTGRES_DATABASE` env). Refactor to loop over a comma-separated list (`BACKUP_DATABASES`) so `temporal` and `temporal_visibility` can be added without breaking the existing `maagi_db` backup.

- [ ] Refactor `docker/backup/backup.sh` to accept `BACKUP_DATABASES` (comma-separated; falls back to `POSTGRES_DATABASE` for backwards compat). Loop over the list; one S3 upload per DB.
- [ ] Update `docker-compose.production-db.yml` backup service env: `BACKUP_DATABASES=maagi_db,temporal,temporal_visibility`
- [ ] Verify backup runs locally in scratch env (against a dev compose with the three DBs)
- [ ] Verify restorability (`gunzip < backup.sql.gz | psql ...`) in scratch env
- [ ] Document in the backup runbook (locate via `find docs -iname '*backup*'`; create if missing)

### 0.B.5 — Runbook updates

**File:** `docs/operations/temporal.md` (new)

- [ ] Create runbook covering:
  - Operator entry to the Temporal Web UI (URL, auth, what to look at first)
  - How to read a stuck workflow's event history
  - How to manually signal/cancel/reset a workflow
  - Upgrade procedure (bump image tag → schema-init runs migration → verify cluster health)
  - Rollback procedure (revert image tag → schema-tool downgrade if needed)
  - Disaster recovery: rebuilding from Postgres backup

---

## Phase 0.C — Backend (parallelizable with 0.B once 0.A lands)

### 0.C.1 — Temporal SDK bootstrap module

**File:** `cmd/api/bootstrap/modules/temporal.go` (new)

- [ ] Implement `TemporalModule` matching the existing bootstrap module pattern (compare against `nats.go`, `vault.go` for conventions)
- [ ] `client.Dial` against `TEMPORAL_ADDRESS` env (defaults: `temporal:7233` in compose, `localhost:7233` for local-binary dev)
- [ ] Register the `ActivationWorkflow` and its activities on a worker bound to `lease-activation-task-queue`
- [ ] Honor `TEMPORAL_ENABLED` env var — if `false`, skip module init entirely (no worker, no client)
- [ ] Wire shutdown — `worker.Stop()` + `client.Close()` on signal

### 0.C.2 — Workflow Starter Consumer

**File:** `internal/workflows/starter/consumer.go` (new)

Implementation per proposal §5.6. Durable JetStream consumer that, for allowlisted subjects, calls `SignalWithStartWorkflow`.

- [ ] Implement `WorkflowStarter` struct with `Register(subject, WorkflowRoute)` and `Start(ctx)`
- [ ] Use `js.PullSubscribe` with `nats.AckWait(30*time.Second)` and `nats.MaxDeliver(5)`
- [ ] Workflow ID derivation must be deterministic (`fmt.Sprintf("lease-activation:%s", leaseID)`) for replay-safety
- [ ] Use `WorkflowIDReusePolicy_REJECT_DUPLICATE` to make re-delivery idempotent
- [ ] Per-tenant feature flag check — if `temporal_enabled` is false for the event's tenant, skip dispatch silently (existing fire-and-forget handlers continue to do the work)
- [ ] Unit tests: route dispatch with mocked NATS + mocked Temporal client; cover the flag-off path

### 0.C.3 — Lease activation workflow

**Files:** `internal/workflows/lease/activation.go`, `internal/workflows/lease/types.go` (new)

Workflow signature per proposal §5.3. Deterministic Go function.

- [ ] Define `ActivationInput`, `ActivationOutput` types
- [ ] Implement `ActivationWorkflow(ctx workflow.Context, in ActivationInput) (ActivationOutput, error)`
- [ ] Workflow steps:
  1. `EnsurePaymentScheduleGenerated(ctx, leaseID)` — idempotent activity
  2. `VerifyFirstPaymentCollected(ctx, leaseID)` — gate check (matches `activateLeaseWithGate` logic)
  3. (workflow already triggered by `LeaseActivatedEvent`, so lease is already active — skip the activation activity itself; the existing service call already did it)
  4. `SendPortalInvite(ctx, leaseID, renterIDs)` — wraps existing `PortalInviteEventHandler` logic
  5. `UpdateRenterStatus(ctx, renterIDs)` — wraps existing `RenterStatusEventHandler` logic
  6. `NotifyActivationComplete(ctx, leaseID)` — non-blocking, failure doesn't roll back
- [ ] Retry policy: `InitialInterval: time.Second, BackoffCoefficient: 2.0, MaximumAttempts: 5`
- [ ] **NEVER** call `time.Now()`, `rand`, `http.Get` directly inside the workflow function. Use `workflow.Now(ctx)`, `workflow.SideEffect`, or activities.
- [ ] Workflow versioning: gate any future step additions with `workflow.GetVersion(ctx, "change-id", ...)`. Document the convention in `internal/workflows/VERSIONING.md`.

### 0.C.4 — Activities

**File:** `internal/workflows/lease/activities.go` (new)

Activities are plain methods on a struct that holds the existing domain services. No serialization between activity and service — direct in-process calls.

- [ ] Define `ActivationActivities` struct with deps: `LeaseService`, `PaymentService`, `RenterService`, `EmailService`, `OutboxStore`
- [ ] Implement each activity method (see workflow steps above)
- [ ] Each activity is idempotent — uses the existing inbox/dedup patterns where applicable
- [ ] Activities propagate errors with retry hints (`temporal.NewNonRetryableApplicationError` for permanent failures like validation errors)

### 0.C.5 — Feature flag

**Resolved during planning:** `TenantSettings` lives at `internal/modules/tenant/domain/tenant.go:115` and already has a `Workflows map[string]domain.TenantWorkflowOverrides` field (line 125) feeding into the configurable-workflows engine. Read `TenantWorkflowOverrides` to decide if `TemporalEnabled` belongs there or as a peer top-level field.

- [ ] Read `domain.TenantWorkflowOverrides` definition; choose placement (sub-field of an override entry vs. new top-level `TenantSettings.TemporalEnabled bool`)
- [ ] Default to `false` for all tenants
- [ ] Verify the existing tenant settings PATCH handler at `internal/modules/tenant/presentation/handlers/tenant_settings_handler.go` can toggle the new field (no handler changes expected — JSONB-backed)
- [ ] Workflow Starter Consumer reads this flag per event-tenant (cache for 5-30s — fresh enough for cutover, doesn't hammer the tenant DB)

### 0.C.6 — Workflow unit tests

**File:** `internal/workflows/lease/activation_test.go` (new)

Uses `testsuite.WorkflowTestSuite` — in-memory, mocked activities, fast.

- [ ] Test: happy path (all activities succeed → workflow completes)
- [ ] Test: payment-not-collected gate fails → workflow errors with `ErrLeaseFirstPaymentNotCollected`
- [ ] Test: portal-invite activity fails 3 times → succeeds on 4th retry → workflow completes
- [ ] Test: portal-invite activity permanently fails → workflow continues anyway (non-blocking step)
- [ ] Test: workflow replays cleanly (record history → replay → assert identical decisions). This is the determinism guard.

### 0.C.7 — Integration test

**File:** `internal/workflows/lease/activation_integration_test.go` (new, behind `//go:build integration`)

Runs against the dev Temporal stack.

- [ ] Test: end-to-end — start workflow → first-payment recorded → workflow drives portal invite + renter status update → assert side effects in DB and email mock
- [ ] Test: crash recovery — kill the worker mid-workflow → restart → workflow resumes from last activity
- [ ] Test: feature flag off — `temporal_enabled=false` for tenant → Workflow Starter Consumer skips dispatch → existing handlers do the work
- [ ] Wire into `make test-integration`

### 0.C.8 — Determinism linter in CI

**File:** `.github/workflows/lint.yml` or equivalent (locate existing CI config)

- [ ] Add `go vet -vettool=$(which workflowcheck)` step (Temporal ships this linter)
- [ ] Run on every PR that touches `internal/workflows/**`
- [ ] Fail the build on violations

---

## Phase 0.D — Validation + Cutover (sequential after 0.A/0.B/0.C complete)

### 0.D.1 — End-to-end smoke in dev

- [ ] `make dev-services` brings up the whole stack including Temporal
- [ ] Create a lease via API; record first payment
- [ ] Verify in Temporal Web UI: workflow appears, completes within seconds, history shows all activities
- [ ] Verify in MAAGI DB: lease status = active, portal invite sent, renter status = active
- [ ] Verify in MAAGI logs: no errors, no determinism warnings

### 0.D.2 — Production enablement

- [ ] Deploy compose changes to production (Temporal stack runs but flag is off for all tenants)
- [ ] Verify cluster health via `temporal.maagi.app` UI
- [ ] Enable `temporal_enabled=true` for KCRA tenant only
- [ ] Watch dashboards for 24h before any further rollout

### 0.D.3 — Pilot run (4 weeks)

Calendar time. Owner: ops + engineering. No code changes during pilot unless a bug is found.

- [ ] Week 1: monitor closely; document any operator UI uses
- [ ] Week 2-3: track success criteria metrics (replay rate, activity latency, recoveries)
- [ ] Week 4: pilot review meeting; decide cutover vs. extend vs. decline

### 0.D.4 — Cutover decision

- [ ] If success criteria met: remove the parallel `PortalInviteEventHandler` and `RenterStatusEventHandler` subscriptions for events the workflow now owns. Workflow becomes the sole handler. Bump `temporal_enabled` to true for remaining tenants in rolling batches (resolves §10/#8).
- [ ] If failure criteria hit: revert compose changes, leave the parallel handlers in place, document the failure mode in this plan and the proposal.

---

## Testing strategy summary

| Layer | Tool | Where it runs | Gate |
|---|---|---|---|
| Workflow logic | `testsuite.WorkflowTestSuite` | in-memory, no infra | `make test-unit` |
| Activity logic | standard Go test against mocked services | in-memory | `make test-unit` |
| End-to-end | integration test against dev Temporal | requires `make dev-services` | `make test-integration` |
| Determinism | `workflowcheck` linter | CI on every PR touching `internal/workflows/**` | required green to merge |
| Replay | replay test (record history, replay, assert) | unit-test scope | `make test-unit` |

**Gate before merge:** `make test-unit` green, `make test-integration` green for the temporal scope, `workflowcheck` green.

---

## RLS + migration register

| Item | RLS? | Migration owner | Notes |
|---|---|---|---|
| `temporal` database | NO — cluster internals | `temporal-sql-tool` (NOT Goose) | Cross-tenant by design; RLS would break Temporal's persistence layer |
| `temporal_visibility` database | NO — cluster internals | `temporal-sql-tool` (NOT Goose) | Same as above |
| `CREATE DATABASE temporal/temporal_visibility OWNER maagi_user` | n/a — DB-level grant | Goose migration (Phase 0.A.3) | Pre-create with least-privilege ownership |
| Tenant settings `TemporalEnabled` field | inherits existing RLS on tenant settings table | code change (no migration if JSONB column already in use) | Verify the existing settings table is already RLS-protected |

**Update required:** `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` — add a "Temporal cluster databases" section explicitly excluding `temporal` and `temporal_visibility` from RLS audits, with a one-line justification.

---

## Risk register

| # | Risk | Mitigation |
|---|---|---|
| R1 | `LeaseActivatedEvent` publish gap fix breaks existing handlers in unexpected ways | The handlers are already wired but unfires. Phase 0.A.1 explicitly tests that they fire correctly post-fix. Integration test covers email service call. |
| R2 | Workflow determinism violation crashes worker in prod | `workflowcheck` linter in CI (Phase 0.C.8) catches pre-merge. Workflow code reviewed with determinism rules called out (proposal §5.4). |
| R3 | Cross-host gRPC latency (App → DB Postgres) bottlenecks Temporal | Measure during dev integration tests. Temporal heartbeats at ~2 KB/s per active workflow; KCRA volume is low. If p95 exceeds 500ms, revisit. |
| R4 | Two parallel handlers (existing + workflow) cause duplicate side effects | Both paths use inbox idempotency (event_id + handler_name). Test explicitly. |
| R5 | App-Server memory pressure spikes when Temporal lands | Hard caps on Temporal containers; capping uncapped existing services is a separate hardening PR (proposal §8 Hardening prerequisite). Monitor via existing LGTM dashboards. |
| R6 | Schema migration fails mid-deploy in prod | `temporal-sql-tool` is idempotent; failed migrations leave the DB in a recoverable state. Document rollback in 0.B.5 runbook. Resolves §10/#10 (new). |
| R7 | Feature flag fails open — wrong tenant gets workflow path | Flag check is in Workflow Starter Consumer (single chokepoint). Tested in 0.C.6. If a bug bypasses it, the parallel handlers do the work anyway — no data loss, just double-side-effect risk that inbox idempotency catches. |

---

## Agent fanout plan (post-approval)

Three parallel workstreams. Each agent owns a scoped set of files and reports back when **all** assigned tasks are complete with passing tests.

### Agent A — Backend (Go workflow + activities + starter + bootstrap)

**Owns:** Tasks 0.A.1, 0.A.2 verification, 0.C.1, 0.C.2, 0.C.3, 0.C.4, 0.C.5, 0.C.6, 0.C.7, 0.C.8

**Files in scope:**

- `internal/modules/rental/application/services/lease_service.go` (publish fix)
- `internal/modules/rental/domain/events.go` (LeaseActivatedEvent)
- `cmd/api/bootstrap/modules/temporal.go` (new)
- `internal/workflows/starter/consumer.go` (new)
- `internal/workflows/lease/{activation.go,activities.go,types.go,VERSIONING.md}` (new)
- `internal/modules/tenant/domain/tenant_settings.go` (TemporalEnabled flag)
- `configs/events/event_streams.json` (verify `rental.lease.activated` subject)
- Unit + integration test files alongside the above
- `.github/workflows/*.yml` (workflowcheck linter)

**Reports when complete:** `make test-unit` green, `make test-integration` green for the temporal scope, `workflowcheck` clean, PROGRESS.md updated.

### Agent B — Infrastructure (compose + monitoring + runbook + backup)

**Owns:** Tasks 0.A.3 (Goose migration for DB pre-create), 0.B.1, 0.B.2, 0.B.3, 0.B.4, 0.B.5

**Files in scope:**

- `internal/infrastructure/database/migrations/<timestamp>_temporal_db_setup.sql` (new)
- `docker-compose.dev.yml` (additions per proposal §4.1)
- `docker-compose.production-app.yml` (additions per proposal §4.2)
- `configs/temporal/dynamicconfig/{dev.yaml,prod.yaml}` (new)
- `Makefile` (temporal-start, temporal-reset, temporal-status, dev-services hook)
- `configs/monitoring/{prometheus.yml,alerts.yml}` (additions)
- `docs/operations/temporal.md` (new runbook)
- `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` (update with Temporal exception)
- Backup scripts under `scripts/ops/` or `docker/backup/` (update)

**Reports when complete:** dev stack stands up cleanly on a fresh clone (`make vault-reset && make dev-services` proves repeatability), all monitoring scrapes return data, runbook reviewed, PROGRESS.md updated.

### Agent C — Validation (post-A + post-B)

**Owns:** Task 0.D.1 (end-to-end smoke in dev)

**Files in scope:** none new — runs scripts and curl commands, captures evidence.

**Reports when complete:** smoke test artefacts captured (Web UI screenshot, lease state in DB, log excerpts), PROGRESS.md updated. **Blocks on Agent A and Agent B both reporting complete.**

### Coordination rules (tight)

- Agents A and B run in parallel from the start.
- Both must update `PROGRESS.md` as they complete each numbered task. Status uses the legend `[ ]/[~]/[x]/[!]`.
- Agent A's 0.A.1 (publish fix) blocks Agent A's 0.C.3 (workflow) — workflow can't be smoke-tested without the trigger event. Internal to Agent A's sequencing.
- Agent B's 0.A.3 (DB pre-create migration) blocks Agent B's 0.B.1 (dev compose) — the dev stack can't initialize without the databases. Internal to Agent B's sequencing.
- If any agent hits a blocker (`[!]`), it reports back immediately with the blocker described; do NOT continue with downstream tasks.
- Both agents must run `make test-unit` and `make test-integration` locally before reporting complete. Failures are not "I'll fix this in a follow-up" — they block reporting.
- After both report complete, Agent C runs the smoke test. If smoke fails, Agent C reports the failure with reproducible steps; A or B picks up the fix.

---

## Open questions — resolved during planning

All five original open questions were resolved by a codebase pass before fanout. Answers baked into the affected tasks above.

| # | Question | Answer |
|---|---|---|
| Q1 | Tenant settings shape | `internal/modules/tenant/domain/tenant.go:115` defines `TenantSettings`; line 125 has `Workflows map[string]domain.TenantWorkflowOverrides`. Agent A picks placement of `TemporalEnabled` (sub-field vs. peer top-level) after reading `TenantWorkflowOverrides`. See 0.C.5. |
| Q2 | Goose `CREATE DATABASE` pattern | None — Goose runs inside a single DB. `temporal-sql-tool create-database` (in the schema-init container) handles it. Only `maagi_user` CREATEDB privilege is required. See 0.A.3. |
| Q3 | pg_dump job location | `docker/backup/backup.sh` — currently single-database via `POSTGRES_DATABASE` env. Refactor to loop over `BACKUP_DATABASES`. See 0.B.4. |
| Q4 | Traefik auth middleware pattern | `configs/deployment/traefik/dynamic/middlewares.yml` already has `dashboard-auth: basicAuth`. Add `temporal-auth: basicAuth` middleware in the same file; compose label `temporal-auth@file` from the proposal is correct. See 0.B.2. |
| Q5 | Outbox → JetStream subject derivation | `internal/shared/infrastructure/events/nats_event_bus.go:596` derives subject from `event.GetEventType()` literally. The `rental.lease.activated` subject is already configured in `configs/events/event_streams.json:184`. Agent A's `LeaseActivatedEvent.GetEventType()` must return exactly `"rental.lease.activated"`. See 0.A.2. |

---

## Out of scope (explicitly NOT in Phase 0)

- Payment matcher import migration (Phase 1)
- Owner statement monthly run migration (Phase 1)
- Rental vetting saga migration (Phase 1)
- Frontend changes (lease activation UI is untouched; Temporal Web UI is operator-facing only)
- Cloud-KMS auto-unseal for Vault (separate prod-resilience plan)
- Resource caps on currently-uncapped App Server services (separate hardening PR — noted in proposal §8)
- Multi-namespace Temporal setup (single `default` namespace for pilot)
- Archival to Garage S3 (enable by month 6 of pilot)
