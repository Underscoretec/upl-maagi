# Universal / Tenant-Schedule → River Consolidation (Scoping)

> Status: **Scoping / design** (no code yet). Companion to
> [`project_river_vs_custom_scheduler`](../../../..) and the GORM-exit plans. This is the
> last scheduling mechanism not on River; migrating it realises the standing
> "consolidate all scheduling onto River" directive (docs/BACKLOG.md, dedicated row;
> direction set 2026-09-06).

## Revision History
| Date | Change |
|------|--------|
| 2026-10-04 | **PR 3 shipped — in-process cron engine removed; River is the only engine.** Deleted `cron_scheduler.go` (`CronSchedulerImpl`) + `metrics.go`; the `SCHEDULING_ENGINE` flag + cron branch are gone — `SchedulingModule` always builds the River dispatcher runtime. The `UniversalSchedulerService` keeps its `CronScheduler` seam satisfied by a permanent no-op (`next_run_at` in the DB is the source of truth); fully removing that vestigial interface + the cron-specific `GetCronStatus`/`/debug/cron-status` endpoint is a trivial follow-up. BACKLOG corrected (the "GORM holdout" note for `tenant_schedules` was stale — it's pgx/sqlc). **Cutover complete** (ships after the dev soak of #1126/#1127). |
| 2026-10-04 | PR 1 (#1126, engine flag-OFF) + PR 2 (#1127, first-boot `next_run_at` normalization) shipped. |
| 2026-10-04 | Initial scoping. Maps the current Universal/Tenant-Schedule subsystem; recommends the **River dispatcher-sweep** design (Option A) over per-row periodic jobs or Temporal dispatch; defines the correctness requirements (authoritative `next_run_at` + atomic claim), a flag-gated cutover, and a PR breakdown. |

## 1. Why
Every *fixed-cadence* scheduler is now on River (financial invoice sweep, tasks, messaging announcements #1121, tax installment-due #1122, financial sweeps #1124; dead crons deleted #1122/#1123). The **only** remaining non-River scheduling is the **Universal Scheduler** — the generic, per-tenant, user-editable schedule engine backing `messaging.tenant_schedules` (the Échéanciers / agency-settings UI). It still runs on an **in-process robfig/cron** engine, which has correctness problems in a multi-instance deployment (below).

**Not a GORM task.** This subsystem is already fully pgx/sqlc (repo `PostgresTenantScheduleRepository`, SECDEF cross-tenant reads). The BACKLOG line calling `tenant_schedules` a "GORM holdout" is **stale** — correct it when this lands.

## 2. Current architecture (as-is)
Three cooperating pieces (all gorm-free):

- **`UniversalSchedulerService`** (`internal/shared/application/services/universal_scheduler_service.go`) — CRUD + lifecycle of schedules (create/update/pause/resume/delete), computes `next_run_at` via `calculateNextRun(cron, tz, from)` (robfig parser, 5/6-field, tz-aware). **Has no tick loop and no background goroutine.** On each mutation it also calls `cronScheduler.Register/Unregister/UpdateJob`.
- **`CronSchedulerImpl`** (`internal/shared/infrastructure/scheduler/cron_scheduler.go`) — the actual engine: a `robfig/cron` instance started at construction, holding **one in-memory cron entry per active schedule** (`map[scheduleID]EntryID`). Each entry's callback calls `executor.ExecuteSchedule(id)`. Populated at startup from `RecoverJobs(FindAllActive())`; mutated live by the service's CRUD.
- **`ScheduleExecutorImpl`** (`internal/shared/infrastructure/scheduler/schedule_executor.go`) — on fire: load the schedule (`FindByID`, system-tx fallback), write a `schedule_execution_history` row, dispatch to the `ScheduleActionHandler` registered for the schedule's `ScheduleType`, record success/failure on the row, and publish a `ScheduleTriggeredEvent`. Already has due-based entry points: **`ExecuteSchedulesNow()`** (iterates `FindActiveSchedulesDueForExecution`) and `RecoverMissedExecutions(downtimeSince)`.

Persistence: `messaging.tenant_schedules` (FORCE RLS; pgx/sqlc) with `cron_expression`, `timezone`, `config` jsonb, `status`, `next_run_at`/`last_run_at`, run counters, `consecutive_failures`, `max_runs`, `start_date`/`end_date`, `occurrence_type` (one_time|recurring), calendar-event columns. Cross-tenant reads (the scheduler path) go through **SECDEF** functions `messaging.list_active_tenant_schedules` / `list_due_tenant_schedules` / `get_tenant_schedule_by_id` under `RunInSystemTx`; per-request CRUD runs under `RunInTenantTx`. Execution history → `messaging.schedule_execution_history`.

Action handlers (keyed by `definition.ScheduleType`):
| ScheduleType(s) | Handler | Calls |
|-----------------|---------|-------|
| `tax_due_reminder`, `tax_overdue_reminder`, `tax_escalation` | `TaxScheduleActionHandler` (tax/integration) | `TaxReminderService.ProcessUpcomingPaymentReminders` / `ProcessOverduePaymentReminders` / `ProcessEscalations` |
| `invoice_generation` | `DocumentScheduleActionHandler` (documents/integration) | `DocumentGenerationService.GenerateDocument` |
| `monthly_owner_statements`, `monthly_rental_invoices` | `BatchDocumentGenerationHandler` (documents/.../autogen) | batch document generation |

HTTP: full CRUD + `pause`/`resume`/`test`/`run-now`/`run-due`/`history`/`calendar` under `/api/v1/schedules` (`internal/shared/interfaces/http/scheduling/`).

Bootstrap: `SchedulingModule.Startup` builds repos→executor (registers doc handlers)→`NewCronScheduler`(starts ticking)→service→`FindAllActive`+`RecoverJobs`. Tax handlers registered later via `GetExecutor()`. **No `Stop()` is wired** — the cron engine is never gracefully drained at shutdown.

## 3. Problems with the as-is design
1. **Multi-instance double-fire (the headline).** Each API instance constructs its own `CronSchedulerImpl` and registers the same schedules → in blue/green or any N>1 deployment, every schedule fires **N times**. There is **no leader election, no cross-instance guard, no overlap guard** — only per-row optimistic `version` locking (which does not prevent two executors both dispatching the same fire). `prod` runs blue/green (two instances during a deploy) → real duplicate-execution exposure.
2. **In-memory registry must be synced to the DB per instance.** A CRUD change on instance A updates A's cron map but **not** B's — B keeps firing the old cadence until restart.
3. **No graceful stop** — in-flight handler work is cut at shutdown; no drain.
4. **`next_run_at` is advisory, not authoritative.** The executor explicitly keeps it as-is on recurring runs (`schedule_executor.go:128` — "recalculated by cron"). Firing cadence lives only in robfig/cron's memory, so `next_run_at` can drift from reality and is unusable as a source of truth.

River fixes #1–#3 structurally: jobs live in Postgres and are dequeued by **exactly one** worker across all instances.

## 4. The modeling challenge
River `PeriodicJob`s are a **fixed set declared in code at client start** — they are *not* DB-row-driven. The tenant_schedules are **dynamic, user-editable cron rows** (hundreds, created/edited/paused at runtime). You cannot register a River periodic job per schedule row. So a 1:1 "cron entry → River periodic job" port is impossible; the design must invert to **DB-driven dispatch**.

## 5. Options

### Option A — River "dispatcher sweep" (RECOMMENDED)
A **single** River periodic job (the *dispatcher*, e.g. every 30–60s) replaces the entire per-schedule cron registry:
1. Dispatcher tick reads **due** schedules (`next_run_at <= now`, active, not past `end_date`, under `max_runs`) cross-tenant via the existing `list_due_tenant_schedules` SECDEF under `RunInSystemTx`.
2. For each due row it **atomically claims** it (see §6) and enqueues a per-schedule River job `ExecuteScheduleJobArgs{ScheduleID}` (one queue, e.g. `scheduling`).
3. `ExecuteScheduleWorker` runs the **existing** `ScheduleExecutorImpl` logic (history row + action-handler dispatch + event) and then **advances `next_run_at`** via `calculateNextRun` (or marks `completed` for one-time / max-runs-reached).

**Removes:** `CronSchedulerImpl` + robfig/cron + `RecoverJobs`/`RegisterJob`/`UnregisterJob`/`UpdateJob` and all the live-registry sync. **Keeps:** `UniversalSchedulerService` CRUD + `calculateNextRun`; `ScheduleExecutorImpl` dispatch; all action handlers **unchanged**; the SECDEFs; the HTTP surface. CRUD simplifies to "write the row + set `next_run_at`" — no cron registration side-effects.

Why it fits: exactly-once across instances (River dequeues the dispatcher tick once; each ExecuteSchedule job once); no in-memory registry to sync; `next_run_at` becomes the single source of truth; the due-execution path (`ExecuteSchedulesNow` + `/run-due`) **already exists** — the dispatcher essentially promotes it to the primary trigger. Reuses the established per-module River pattern (financial/tasks/messaging/tax) + `cron.Schedule`→`river.PeriodicSchedule` for the dispatcher tick.

### Option B — Universal Scheduler dispatches Temporal workflows
Existing proposal: `docs/proposals/agency/workflows/temporal/universal-scheduler-temporal-dispatch.md`. **Rejected** for now: Temporal's prod stack is gated ([[project_temporal_push_gated]]); the standing directive is River as the single primitive. (Temporal remains the right host for *multi-step, long-running* per-entity workflows like rental PaymentCycle — not the generic schedule tick.)

### Option C — keep robfig/cron + add leader election
Add a Postgres advisory-lock leader so only one instance ticks. **Rejected:** doesn't consolidate onto River (leaves a second scheduling primitive), still an in-memory registry needing per-leader DB sync, and re-introduces a single-point failover concern River already solves.

## 6. Correctness requirements (Option A)
These are the real work — the dispatcher is easy; *exactly-once dynamic scheduling* is the substance.

1. **`next_run_at` becomes authoritative.** The worker MUST advance it after every run using `calculateNextRun(cron, tz, prevRun)`. Flip `schedule_executor.go:128` from "keep as-is (cron owns it)" to "compute + persist".
2. **Atomic claim (anti-double-dispatch).** Even one dispatcher instance can overlap ticks (slow run) and, defensively, two could exist mid-deploy. Claim via a conditional update: `UPDATE tenant_schedules SET next_run_at = <advanced> WHERE id = $1 AND next_run_at = <observed> AND status='active'` → **only the winner** (rowcount 1) enqueues/executes. This makes dispatch idempotent regardless of dispatcher cardinality and is the functional replacement for cron's in-memory dedup. (Alternatively claim inside the SECDEF with `FOR UPDATE SKIP LOCKED`.)
3. **Lifecycle gates** honoured by the dispatcher/worker (today split between the domain entity's `CanRun`/`RecordSuccess`/`RecordFailure` and cron): `status != active` → skip; past `end_date` or `max_runs` reached → mark `completed`, stop scheduling; `consecutive_failures` ≥ threshold → auto-pause (existing domain behaviour — reuse `RecordFailure`).
4. **One-time events** (`occurrence_type=one_time`, calendar): fire once at `event_start_time`, then `completed` (no reschedule). Dispatcher handles naturally (due when `next_run_at<=now`, no next computed).
5. **Timezone**: `calculateNextRun` already loads the row's IANA tz — keep using it (don't evaluate in server-local).
6. **Precision tradeoff**: a 30–60s dispatcher tick loses robfig's sub-minute (6-field) precision. Audit existing `cron_expression`s for sub-minute cadences (user-facing schedules are daily/weekly — expected none); document the floor, pick 30s if any minute-level jobs need tight alignment.
7. **Missed-run recovery** comes for free: after downtime, due rows simply have `next_run_at` in the past → the next dispatcher tick picks them up. `RecoverMissedExecutions` can be retired (or kept as a manual admin op). Decide catch-up policy: fire-once vs fire-each-missed (recommend **fire-once**, then advance to the next future slot — avoids thundering-herd after an outage).
8. **Graceful stop**: the River runtime's `Stop(ctx)` drains in-flight jobs — fixes the current no-drain gap.

## 7. Cutover plan (no double-run)
The cron registry and a River dispatcher **must not both run** (double-fire). So cut over behind a flag, never in parallel.

- **PR 1 — dispatcher + worker, flag OFF.** Add `scheduling` River jobs (dispatcher periodic + `ExecuteScheduleWorker`), the atomic-claim repo method, and authoritative `next_run_at` advancement in the executor (guarded so cron-mode behaviour is unchanged when the flag is off). Wire a `SchedulingModule` River runtime (start/stop). Unit + integration tests for claim idempotency (two concurrent claims → one wins) and next_run advancement. **Default: cron mode.**
- **PR 2 — flip on dev/staging, soak.** Flag `SCHEDULING_ENGINE=river`: `SchedulingModule.Startup` skips `NewCronScheduler`/`RecoverJobs` and starts the River runtime instead. Smoke on the populated dev DB (grants/RLS — testcontainers mask them). Verify per-tenant schedules fire exactly once with two API instances up.
- **PR 3 — delete cron.** Remove `CronSchedulerImpl` + robfig/cron usage from the subsystem + the registry-sync side-effects in `UniversalSchedulerService`; drop the flag. Update BACKLOG (correct the stale "GORM holdout" note) + the scheduling architecture docs.

Rollback at any phase = flip the flag back to cron.

## 8. Risks
- **Double-fire during cutover** — mitigated by flag (never both engines) + the atomic claim (idempotent even if misconfigured).
- **`next_run_at` drift on existing rows** — on first River boot, backfill/normalise `next_run_at` for active schedules (compute from `cron`+`last_run_at`/now) so nothing is skipped or storm-fired.
- **Action-handler long-running work** — River worker timeouts + `MaxWorkers` on the `scheduling` queue; handlers are idempotent today (history-row guarded) so retries are safe.
- **Event-bus coupling** — `ScheduleTriggeredEvent` still published from the worker; unchanged.
- **Catch-up storm after downtime** — fire-once policy (§6.7).

## 9. Effort / sizing
Medium. Shared-infra change, 3 PRs. The dispatcher + worker + wiring is small (mirrors the 4 River migrations already shipped); the **substance is the atomic-claim + authoritative-`next_run_at` + lifecycle-gate correctness** and the two-instance exactly-once verification. No new SECDEF needed (reuse `list_due_tenant_schedules`; optionally add a `FOR UPDATE SKIP LOCKED` claim variant). No schema change required (all columns exist); possibly one migration if we add a claim helper function.

## 10. Out of scope / open questions
- **Dispatcher cadence** (30s vs 60s) — pending the sub-minute cron audit (§6.6).
- **Catch-up policy** (fire-once vs fire-each-missed) — recommend fire-once; confirm with product for financial/document schedules.
- Folding the **financial sweep / tax installment-due** fixed-cadence River jobs into this generic engine is **not** proposed — they're fine as dedicated periodic jobs; this engine is for *user-editable per-tenant* schedules.
- Temporal dispatch (Option B) stays documented but deferred.
