# temporal.io Integration — Self-Hosted on the Existing VPS

**Status:** Proposal · awaiting CTO sign-off
**Authors:** Architecture Team
**Decision target:** Adopt temporal.io for long-running workflows alongside the in-house engine described in [`workflow_engine_architecture_go_postgres_rls_apis.md`](./workflow_engine_architecture_go_postgres_rls_apis.md), or decline.

## Revision History

| Date       | Change                                                                                              |
|------------|-----------------------------------------------------------------------------------------------------|
| 2026-06-06 | Initial proposal. Anchored to the 4 vCPU / 8 GB VPS budget. Self-hosted single-node Docker only.    |
| 2026-06-06 | Reality-checked against current implementation. Corrected single-VPS assumption → two-server Hetzner topology. Replaced `auto-setup` in prod with explicit Server + schema migration (per PMS architecture doc). Added Workflow Starter Consumer pattern (NATS JetStream is the upstream, not REST signals). Added concrete dev + prod compose snippets and Makefile targets matching the existing vault-unseal pattern. Surfaced the `LeaseActivatedEvent` publish gap as Phase 0 scope. Pre-answered open questions 1, 2, 6 based on what the codebase already commits to. |
| 2026-06-06 | Removed `auto-setup` from dev as well (it's deprecated upstream). Dev now uses the same `temporalio/server` + `temporalio/admin-tools` schema-init container as prod — same shape, just with Postgres on the same compose network instead of a separate host. True dev↔prod parity, matching the philosophy applied to the recent vault sealed-mode dev work. |
| 2026-06-06 | Bumped image versions to current stable: `temporalio/server:1.31.0`, `temporalio/admin-tools:1.31.0`, `temporalio/ui:2.51.0`. Switched the Postgres driver name from `postgres12` (legacy `lib/pq`) to `postgres12_pgx` (jackc/pgx-based, recommended for PostgreSQL 14+). Codebase confirmed: Postgres 17 in both `docker-compose.dev.yml` (`postgres:17-alpine`) and `docker-compose.production-db.yml` (same). Temporal's `postgres12_pgx` driver name is a wire-protocol identifier — `12` refers to minimum PG version supported (PG12-17), not the PG version we're actually running. |

---

## 1. Executive Summary

A five-line decision frame for the CTO:

- **Developer surface changes.** Workflows become first-class Go functions with deterministic replay; activities map 1:1 to existing domain services. No more hand-rolled state machines for multi-step flows.
- **Ops surface grows.** One more service to run, monitor, and upgrade. Single-node deployment means **no HA** — if temporal goes down, in-flight workflows pause until it comes back (they don't lose state, but they don't progress).
- **Cost stays at zero new dollars.** MIT-licensed binary, reuses the existing Postgres instance (separate database), wires into the existing Prometheus + Grafana stack. No managed-service tier.
- **In-house engine work doesn't go away.** Configurable per-stage transitions (the bulk of [`configurable-workflows-and-regulatory-profiles.md`](./configurable-workflows-and-regulatory-profiles.md)) remains the right tool for **operator-configurable** state machines. Temporal owns **engineering-defined** long-running flows (lease activation, owner statement runs, payment matcher batches). They coexist; they do not replace each other.
- **What we lose by declining.** We continue to hand-roll retries, idempotency, timer scheduling, and crash-recovery for every long-running flow. Each new flow re-litigates these problems against ad-hoc patterns. The "matcher hook" scaffolding shipped in Phase 4 of the lease-cadence work is a representative example of what we'll keep doing.

**Recommendation:** **Pilot** (see §9). Single workflow, co-located worker, kill-switch via feature flag. Decision to scale up reassessed after a 4-week pilot against a real production load (lease activation flow, ~50 leases/week at KCRA).

---

## 1.5 Reality Check Against Current Implementation

Before scoping the pilot we ran four targeted audits against the codebase to make sure the proposal doesn't assume a world that doesn't exist. The findings here meaningfully reshape sections 3, 4, 6, and 8.

### What's already in place (and stays)

- **NATS JetStream is the platform event backbone.** 17 streams are configured today (`configs/events/event_streams.json`) — `financial-events`, `rental-events`, `owner-events`, `maintenance-events`, plus 13 others. Streams use `interest` retention, 24-48h max-age, replicas=1, and a 120s duplicate window. Stream-naming convention is `<domain>-events` with flat `domain.entity.action` subjects (e.g. `rental.lease.activated`), not the `events.<domain>` hierarchy the PMS sketch suggested.
- **The outbox pattern is production-grade.** `messaging.event_outbox` with a full state machine (`pending → published → dead_letter → discarded`), PostgreSQL LISTEN/NOTIFY for sub-100ms push, 30s polling fallback, batch processing with row-level locking, retry exhaustion → DLQ promotion, 7-day published-row cleanup. Domain services write to the outbox inside the same transaction as the aggregate change (e.g. `PaymentService.ProcessPayment` at `payment_service.go:683-705`); a separate processor loop publishes to JetStream.
- **An inbox-based idempotency pattern exists for event handlers.** `PortalInviteEventHandler` and `RenterStatusEventHandler` both wrap their work in `inboxStore.ProcessIdempotent(...)` keyed on `tenant_id + event_id + handler_name`.
- **Receipt-ID deterministic dedup for bulk imports.** `receipt_id.DeriveReceiptID(tenantID, leaseID, paidAt, amount, ref|cheque)` produces a SHA-256 hash that import processors check before applying. This is the existing first-line idempotency guard for payment ingestion.
- **A hand-rolled "vetting saga" already exists in the rental module.** Four parallel handlers (`BackgroundCheck`, `EmploymentVerification`, `CreditCheck`, `ReferenceCheck`) subscribe to `rental.vetting.workflow_started`. This is the closest analog today to what temporal would model as a child-workflow fan-out.

### What's NOT in place (and matters for the pilot)

- **No Workflow Starter Consumer pattern.** Every JetStream subscriber today is a fire-and-forget handler. The PMS architecture doc's Integration Pattern (Domain Event → JetStream → Workflow Starter Consumer → Temporal Workflow) doesn't exist yet — there's nothing that reads `rental.lease.activated` and starts a long-running flow. The pilot has to introduce this seam.
- **`LeaseActivatedEvent` is never published.** `lease_service.go:907` has a TODO comment: *"Publish lease activated event when event interface is properly implemented"*. As a result, `PortalInviteEventHandler` and `RenterStatusEventHandler` are wired but never fire — renter portal invites and renter-status-to-active transitions only happen via other code paths (or not at all). **Phase 0 of the temporal pilot must close this gap as a precondition**, otherwise the workflow has nothing to trigger on.
- **Schedule is generated at lease creation, not activation.** `LeaseService.generatePaymentSchedule` (line 1333-1411) runs inside `CreateLease`, immediately after the lease is persisted. `ActivateLease` does not re-trigger it. This is fine as-is, but the workflow should not assume "on activation event → generate schedule" — the activity will need an idempotent `EnsurePaymentScheduleGenerated` that no-ops if already present.
- **First-payment detection is implicit.** No `is_first_payment` column on `rental.rent_payments`; consumers infer it from `PaymentReceivedEvent.PriorAmountPaid == 0` (set at `payment_service.go:619`). The workflow trigger condition must match this convention or break consumers downstream.
- **Production is two servers, not one.** The "single VPS" framing in v1 of this proposal was wrong. App Server (Traefik, API, frontends, Redis, NATS, Vault, Observability, OCR) and DB Server (PostgreSQL, Vault Agent, backups) run as separate 4 vCPU / 8 GB Hetzner instances over a private network. Confirmed via `docker-compose.production-app.yml`, `docker-compose.production-db.yml`, and `docs/deployment/releases/1.0/DEPLOYMENT_PROPOSALS.md`. The temporal Server container goes on App Server (low-latency gRPC to API + workers); its two databases (`temporal`, `temporal_visibility`) live on the DB Server's PostgreSQL.
- **Most App-Server services have no resource limits.** Only OCR (1.5 CPU / 1.5 GB) and Postgres (2 GB on DB Server) have caps. API, NATS, Vault, Observability are all unbounded — meaning the "1.5 GB headroom" figure in v1 was optimistic. Realistic headroom is ~1.0 GB after temporal lands. Capping the uncapped services is a separate hardening task and not a blocker, but it should be on the roadmap.

### Saga-shaped flows the codebase already hand-rolls (temporal migration candidates)

1. **Lease activation orchestration** — `CreateLease → generatePaymentSchedule → (later) activateLeaseWithGate → lease.Activate → unit.MarkOccupied → KPI track → [missing] publish LeaseActivatedEvent → [unfires] PortalInvite + RenterStatus handlers`. The pilot.
2. **Payment matcher import (Phase 4)** — `RenterPaymentImportProcessor` owns the batch loop + per-row transaction + summary aggregation; `MatcherImportHook` is pure per-row decision logic (classify → validate → match → bootstrap). Mid-batch crash recovery is ad-hoc. Natural Phase 1 target.
3. **Payment reverse + statement supersede (Wave 2.5)** — `PaymentService.Reverse → OwnerStatementSuperseder.Supersede → freeze original + issue revision`. Currently relies on single-DB transaction atomicity; a temporal workflow would make compensation explicit and survive cross-service failures when we eventually split services.

None of these currently span multiple services, so they all rely on PostgreSQL transactional atomicity for "compensation." That works *today*. The reason to migrate is **explicit recovery + visibility + a clean home for the next wave of multi-step flows** (invoice runs, owner statement monthly batch, escrow disbursement), not because the current code is broken.

---

## 2. The Decision Question

The in-house engine docs cover **state-machine configuration** — letting operators add/remove stages, gate transitions on regulatory profiles, route documents. That's a different problem from what temporal solves.

A third system is already in place: **NATS JetStream + the outbox pattern** for event distribution. The decision frame is not "in-house engine OR temporal" — it's "where does each tool sit relative to the JetStream backbone we already have."

| Concern | In-house engine | NATS JetStream + outbox (today) | temporal.io |
|---|---|---|---|
| Operator-configurable stage pipelines | ✅ purpose-built | ❌ | ❌ workflows are code |
| Per-tenant regulatory variants | ✅ purpose-built | ❌ | △ feasible but awkward (workflow versioning) |
| Durable event distribution | ❌ | ✅ in production | △ workflow-internal events only |
| Long-running flows with timers (days/months) | △ requires custom scheduler + recovery | ❌ event handlers are fire-and-forget | ✅ first-class |
| Idempotent retries with backoff | △ hand-rolled per flow | △ inbox pattern per handler (hand-rolled per handler) | ✅ first-class |
| Crash recovery mid-flow | △ depends on flow's persistence strategy | △ JetStream redelivery, but handler-level only | ✅ first-class (replay from history) |
| Saga / compensation | ❌ no primitive | ❌ | ✅ first-class |
| Operator visibility into in-flight work | △ requires custom UI per flow | △ NATS CLI shows queue depth, not workflow state | ✅ Temporal Web UI free |
| Determinism / replay for debugging | ❌ | ❌ | ✅ first-class |

**The three systems are complementary**: in-house engine owns operator-configurable state pipelines; JetStream is the event backbone all systems publish to and consume from; temporal owns engineering-defined long-running orchestration that bridges multiple events with durable state. The question is not *replace*, it's *layer*.

---

## 3. Architecture — How It Slots In

```
                    ┌──────────────────────────────────────────┐
                    │            Vue 3 Frontend                │
                    └──────────────────┬───────────────────────┘
                                       │ REST
┌────────────────────────────────────  APP SERVER  ─────────────────────────────────────┐
│                                                                                       │
│  ┌──────────────────────────────────────────────────────────────────────────────────┐ │
│  │              Go API (Gin) — modular monolith                                     │ │
│  │                                                                                  │ │
│  │   ┌──────────────┐  ┌──────────────────┐  ┌────────────────────────────────┐    │ │
│  │   │ Domain       │  │ In-house         │  │ Temporal worker (co-located)   │    │ │
│  │   │ services     │◀─│ workflow engine  │  │  - long-poll task queues       │    │ │
│  │   │ (DDD)        │  │ (stage pipeline) │  │  - executes activities =       │    │ │
│  │   └──────┬───────┘  └──────────────────┘  │    in-process service calls    │    │ │
│  │          │                                └────────────────────────────────┘    │ │
│  │   ┌──────▼─────────────────┐                                                    │ │
│  │   │ Outbox writer (TX)     │── INSERT messaging.event_outbox                    │ │
│  │   └────────────────────────┘                                                    │ │
│  │                  ▲                                                              │ │
│  │                  │ LISTEN/NOTIFY + 30s poll fallback                            │ │
│  │   ┌──────────────┴─────────┐                                                    │ │
│  │   │ Outbox processor       │── publishes to JetStream                           │ │
│  │   └────────────────────────┘                                                    │ │
│  │                                                                                 │ │
│  │   ┌────────────────────────┐  ┌────────────────────────────────────────────┐   │ │
│  │   │ Existing fire-and-     │  │ NEW: Workflow Starter Consumer             │   │ │
│  │   │ forget event handlers  │  │  - JetStream durable consumer              │   │ │
│  │   │ (PortalInvite,         │  │  - For configured subjects, calls          │   │ │
│  │   │  RenterStatus, …)      │  │    client.SignalWithStartWorkflow(...)     │   │ │
│  │   └────────────────────────┘  └────────────────────────────────────────────┘   │ │
│  └─────────────────────────────────────────────────────────────────────────────────┘ │
│            │                                  │                          │           │
│            │ publish/subscribe                │ gRPC :7233               │           │
│            ▼                                  ▼                          ▼           │
│  ┌──────────────────┐              ┌──────────────────────┐   ┌──────────────────┐  │
│  │ NATS JetStream   │              │  Temporal Server     │   │  Temporal UI     │  │
│  │ 17 streams       │              │  (frontend+history+  │   │  (Traefik subdomain│ │
│  │ (rental-events,  │              │   matching+internal  │   │   + auth gate)   │  │
│  │  financial-      │              │   worker)            │   └──────────────────┘  │
│  │  events, …)      │              │  Same image dev+prod │                          │
│  └──────────────────┘              │  schema via admin-   │                          │
│                                    │  tools init container│                          │
│                                    └──────────┬───────────┘                          │
└───────────────────────────────────────────────┼──────────────────────────────────────┘
                                                │ Postgres protocol (private network)
┌────────────────────────────────────  DB SERVER  ──────────────────────────────────────┐
│                                                                                       │
│   ┌────────────────────────────────────────────────────────────────────────────┐     │
│   │   PostgreSQL 17                                                            │     │
│   │   ┌────────────┬────────────────────┬──────────────┬─────────────────────┐ │     │
│   │   │ maagi_db   │ messaging schema   │ temporal     │ temporal_visibility │ │     │
│   │   │ (existing) │  event_outbox      │ (new)        │ (new)               │ │     │
│   │   │            │  inbox             │ event history│ search index for UI │ │     │
│   │   └────────────┴────────────────────┴──────────────┴─────────────────────┘ │     │
│   └────────────────────────────────────────────────────────────────────────────┘     │
│                              │                                                        │
│                              ▼  pg_dump (extended to cover new DBs)                  │
│                       Daily backup → Garage                                          │
└───────────────────────────────────────────────────────────────────────────────────────┘
```

### Workflow lifecycle in this topology

1. **Trigger** — a domain service commits its aggregate change and writes an event to `messaging.event_outbox` in the same transaction.
2. **Publish** — the outbox processor (PostgreSQL LISTEN/NOTIFY, 30s poll fallback) reads the row and publishes to the appropriate JetStream subject (e.g. `rental.lease.activated`).
3. **Two consumers in parallel**:
   - Existing **fire-and-forget handlers** (PortalInvite, RenterStatus, KPI projectors, …) continue to receive the event and do their thing. Idempotent via the inbox store.
   - The **Workflow Starter Consumer** — new — also subscribes, and for events on its allowlist calls `temporalClient.SignalWithStartWorkflow(...)` to begin or signal a durable workflow.
4. **Execution** — the co-located worker in the API binary picks tasks off the queue. Activities are plain Go function calls to existing domain services (no serialization, no extra hop).
5. **State** — workflow event history lives on the DB Server's `temporal` DB; visibility/search index lives in `temporal_visibility`. Both are backed up alongside `maagi_db` by the existing `pg_dump` job.

**Key design choice — worker placement.** Two options:

| Option | Worker location | Pros | Cons |
|---|---|---|---|
| **A. Co-located** | Workers run inside the existing API binary as goroutines started at boot | Zero deploy overhead; activities call domain services directly (no serialization, no extra hop); minimal RAM (~30 MB extra); reuses existing logging, tracing, DB connections | API restart kills workers mid-task. Temporal retries the activity, but in a single-node deploy there's no other worker — so the workflow pauses until the API is back. Today's deploy strategy is rolling-restart-via-Traefik so this is a short pause, not data loss. |
| **B. Sidecar binary** | `cmd/worker/main.go` — separate process, shares the codebase, deployed in its own container | Survives API restarts independently; clean separation of concerns; can scale workers without scaling API | +1 container; +~200 MB RAM (fresh Go runtime + own DB pool); activities must call domain services via the API (REST/gRPC) — adds latency and serialization; doubles the surface area for observability & alerts |

**Recommendation: A for the pilot, decision to switch to B reassessed at end of pilot.** Resolves open question §10/#1.

Three reasons A is right for Phase 0:
1. The audit confirmed activities map 1:1 to existing domain services. In-process calls preserve the existing transactional boundaries (e.g. activity wrapping `LeaseService.ActivateLease` keeps the lease repo update, unit status flip, KPI track, and outbox write all inside the same `RunInTransaction` block).
2. App Server headroom is tighter than the v1 proposal assumed (~1.0 GB, not 1.5 GB). The +200 MB cost of B eats 20% of remaining headroom for a benefit (independent restart) that the pilot doesn't yet need.
3. The pilot's "scale up signal" (§9) is qualitative (did the Temporal Web UI prove useful? did crash recovery actually work?), not quantitative. The decision to split to B is a known-cheap follow-up — wrap `worker.New(...)` invocations behind a flag and add a `cmd/worker/main.go` skeleton. Don't prematurely take the cost.

**Which workflows belong in temporal** (anchored to what the codebase actually does today):

| Flow | Today's implementation | Temporal | Why migrate |
|---|---|---|---|
| Lease prospect → renter onboarding | In-house engine | ❌ | Operator-configurable stages, regulatory variants — fits the in-house pattern perfectly |
| Maintenance work-order state machine | In-house engine | ❌ | Same — see [`migration-guide-maintenance.md`](./migration-guide-maintenance.md) |
| **Lease activation** (Phase 0 pilot) | `LeaseService.ActivateLease()` + `activateLeaseWithGate()` at `lease_service.go:124,866`. `LeaseActivatedEvent` NEVER published (TODO at line 907). `PortalInviteEventHandler` and `RenterStatusEventHandler` wired but unfires. | ✅ | Forces us to fix the publish gap. Long-running (hours-to-days between steps). Compensation needed when activation rolled back. Workflow becomes the single owner of "what happens when a lease activates." |
| **Payment matcher batch import** (Phase 1) | `RenterPaymentImportProcessor` owns batch loop + per-row TX + summary aggregation. `MatcherImportHook` is per-row decision logic. Mid-batch crash recovery is ad-hoc (operator restarts the job, hopes dedup catches duplicates). | ✅ | The 3-hour debug session last week (incorrect resume after partial failure) becomes replay-from-last-activity. Receipt-ID dedup stays; workflow adds resumability. |
| **Owner statement generation** (Phase 1) | `OwnerStatementSuperseder.Supersede` handles bounce-and-correct as a one-shot. No retry, no scheduling. | ✅ | Multi-day flow with external dependencies (PDF service, SMTP). Saga handles "PDF generated → email bounced → re-generate with corrected email" cleanly. |
| **Rental vetting saga** (Phase 1) | 4 parallel handlers on `rental.vetting.workflow_started` racing on shared state in the renter aggregate. | ✅ | Single parent workflow + 4 child workflows via `workflow.NewSelector`. Removes the race-on-shared-state pattern. Operator visibility via Web UI. |
| **Invoice runs** (Phase 2) | Hand-rolled cron + per-lease scheduling. | ✅ | Per-lease child workflow + month-long timer per row. Removes the external scheduler. |
| **Async payment clearance** (post-pilot review) | `RentPaymentEventPendingRecorded` → operator clears → state transitions. Already event-sourced via `rental.rent_payment_events`. | △ | Currently working well via the event log + handler pattern. Migrate only if it grows into a multi-step flow (e.g. auto-clear from bank feed). |

Migrating just **lease activation** as the pilot covers the failure modes that justify the adoption: durable execution across an async timer (between lease creation and first payment), compensation if activation fails partway, idempotent re-execution, and visibility into in-flight state. **It also forces the team to fix the `LeaseActivatedEvent` publish gap as a precondition**, which has been a latent bug blocking PortalInvite/RenterStatus handlers regardless of whether temporal lands.

---

## 4. Deployment Topology

Two environments, **same compose pattern**. Dev mirrors prod by design (sealed-mode-style parity, like the recent vault-unseal work) — same `temporalio/server` image, same `temporalio/admin-tools` init container for schema management, same dynamic-config layout. The only differences are environment-specific: Postgres location (same container in dev vs. separate host in prod), port exposure (published-to-host in dev for `tctl`/browser, internal-only in prod), Traefik wiring (none in dev), and resource limits (uncapped in dev).

> **Why no `auto-setup`?** The `temporalio/auto-setup` image is deprecated upstream. Using it in dev only would re-introduce the dev↔prod skew we removed for vault. Same image and same migration path in both environments means dev catches the next "broken on first prod deploy" bug before it ships.

### 4.1 Dev — `docker-compose.dev.yml` addition

Two new services + one one-shot init container. First `make dev-services` boots the init container, which creates the two databases against the dev Postgres and runs all schema migrations; the server then comes up against migrated schema. Subsequent boots: init container re-runs (idempotent, exits in <1s) and the server starts immediately.

```yaml
services:
  # One-shot schema setup + migration. Runs every dev startup; idempotent.
  temporal-schema:
    image: docker.io/temporalio/admin-tools:1.31.0
    container_name: maagi-temporal-schema-dev
    restart: "no"
    depends_on:
      postgres:
        condition: service_healthy
    environment:
      SQL_PLUGIN: postgres12_pgx
      SQL_HOST: postgres                      # compose-network alias
      SQL_PORT: "5432"
      SQL_USER: maagi_user
      SQL_PASSWORD: ${POSTGRES_PASSWORD:-maagi_password}
    entrypoint:
      - /bin/sh
      - -c
      - |
        set -e
        # create-database is a no-op if the DB already exists
        temporal-sql-tool --plugin postgres12_pgx --ep "$$SQL_HOST" -u "$$SQL_USER" \
          --pw "$$SQL_PASSWORD" --db temporal create-database || true
        temporal-sql-tool --plugin postgres12_pgx --ep "$$SQL_HOST" -u "$$SQL_USER" \
          --pw "$$SQL_PASSWORD" --db temporal_visibility create-database || true
        # setup-schema bootstraps on first run; update-schema applies forward
        # migrations on every subsequent run (no-op if already current).
        temporal-sql-tool --plugin postgres12_pgx --ep "$$SQL_HOST" -u "$$SQL_USER" \
          --pw "$$SQL_PASSWORD" --db temporal setup-schema -v 0.0
        temporal-sql-tool --plugin postgres12_pgx --ep "$$SQL_HOST" -u "$$SQL_USER" \
          --pw "$$SQL_PASSWORD" --db temporal update-schema \
          -d /etc/temporal/schema/postgresql/v12/temporal/versioned
        temporal-sql-tool --plugin postgres12_pgx --ep "$$SQL_HOST" -u "$$SQL_USER" \
          --pw "$$SQL_PASSWORD" --db temporal_visibility setup-schema -v 0.0
        temporal-sql-tool --plugin postgres12_pgx --ep "$$SQL_HOST" -u "$$SQL_USER" \
          --pw "$$SQL_PASSWORD" --db temporal_visibility update-schema \
          -d /etc/temporal/schema/postgresql/v12/visibility/versioned
        # Register the default namespace (no-op if already present)
        tctl --address temporal:7233 namespace describe default >/dev/null 2>&1 || \
          tctl --address temporal:7233 namespace register default

  temporal:
    image: docker.io/temporalio/server:1.31.0
    container_name: maagi-temporal-dev
    restart: unless-stopped
    depends_on:
      temporal-schema:
        condition: service_completed_successfully
    environment:
      SERVICES: frontend,history,matching,worker
      DB: postgres12_pgx                      # pgx driver; wire-compatible with PG17
      DB_PORT: 5432
      POSTGRES_USER: maagi_user
      POSTGRES_PWD: ${POSTGRES_PASSWORD:-maagi_password}
      POSTGRES_SEEDS: postgres
      DBNAME: temporal
      DBNAME_VISIBILITY: temporal_visibility
      DYNAMIC_CONFIG_FILE_PATH: /etc/temporal/dynamicconfig/dev.yaml
      PROMETHEUS_ENDPOINT: 0.0.0.0:9091
      LOG_LEVEL: info
      TEMPORAL_BROADCAST_ADDRESS: temporal    # internal compose alias
    volumes:
      - ./configs/temporal/dynamicconfig/dev.yaml:/etc/temporal/dynamicconfig/dev.yaml:ro
    ports:
      - '7233:7233'                           # gRPC — for `tctl` from laptop
      - '9091:9091'                           # prometheus
    healthcheck:
      test: ['CMD', 'tctl', '--address', 'temporal:7233', 'cluster', 'health']
      interval: 10s
      timeout: 5s
      retries: 5
      start_period: 20s

  temporal-ui:
    image: docker.io/temporalio/ui:2.51.0
    container_name: maagi-temporal-ui-dev
    restart: unless-stopped
    depends_on:
      temporal:
        condition: service_healthy
    environment:
      TEMPORAL_ADDRESS: temporal:7233
      TEMPORAL_CORS_ORIGINS: http://localhost:3000,http://localhost:5173
    ports:
      - '8088:8080'                           # web UI: http://localhost:8088
```

**Makefile targets (mirror the vault pattern):**

```makefile
TEMPORAL_DEV_CONTAINER  := maagi-temporal-dev
TEMPORAL_SCHEMA_DEV     := maagi-temporal-schema-dev
TEMPORAL_UI_DEV         := maagi-temporal-ui-dev

temporal-start: ## Start Temporal Server + UI (dev) — auto-runs schema init
	@echo "🕰  Starting Temporal..."
	@podman-compose -f docker-compose.dev.yml up -d temporal temporal-ui
	@echo "⏳ Waiting for Temporal cluster (schema migration runs first)..."
	@for i in $$(seq 1 60); do \
	  podman exec $(TEMPORAL_DEV_CONTAINER) tctl --address temporal:7233 cluster health >/dev/null 2>&1 && break; \
	  sleep 2; \
	done
	@echo "✅ Temporal: gRPC :7233 · Web UI http://localhost:8088"

temporal-reset: ## Nuke dev Temporal state (drops the two databases, forces re-init)
	@echo "💣 Resetting dev Temporal state..."
	@podman rm -f $(TEMPORAL_DEV_CONTAINER) $(TEMPORAL_SCHEMA_DEV) $(TEMPORAL_UI_DEV) 2>/dev/null || true
	@podman exec maagi-postgres-dev psql -U maagi_user -d postgres -c \
	  "DROP DATABASE IF EXISTS temporal; DROP DATABASE IF EXISTS temporal_visibility;" 2>/dev/null || true
	@echo "✅ Temporal state wiped — run 'make temporal-start' to re-init"

temporal-status: ## Show cluster + namespace health
	@podman exec $(TEMPORAL_DEV_CONTAINER) tctl --address temporal:7233 cluster health
	@podman exec $(TEMPORAL_DEV_CONTAINER) tctl --address temporal:7233 namespace describe default
```

`make dev-services` gets one new conditional block (same shape as the recent vault-unseal addition):

```makefile
@if ! podman ps | grep -q maagi-temporal-dev; then \
  echo "🕰  Starting Temporal..."; \
  podman-compose -f docker-compose.dev.yml up -d temporal temporal-ui; \
  sleep 5; \
fi
```

### 4.2 Production — `docker-compose.production-app.yml` addition

Same `temporalio/server` + `temporalio/admin-tools` schema-init pattern as dev. The only differences from dev are environmental: Postgres lives on the DB Server (private-network IP), the gRPC port is internal-only, Traefik fronts the UI with auth, and hard resource caps apply. The compose snippet below shows only those diffs — copy from §4.1 for the rest.

```yaml
services:
  # One-shot init container — runs schema setup + upgrade on every deploy.
  # Idempotent; exits 0 immediately if schema is current.
  temporal-schema:
    image: temporalio/admin-tools:1.31.0
    container_name: maagi-temporal-schema
    restart: "no"                             # one-shot
    depends_on:
      # In production-app.yml; postgres is reached over private network on
      # the DB Server. SQL_HOST set explicitly because we're crossing hosts.
    environment:
      SQL_PLUGIN: postgres12_pgx
      SQL_HOST: ${DB_HOST}                    # DB Server private IP
      SQL_PORT: "5432"
      SQL_USER: maagi_user
      SQL_PASSWORD: ${POSTGRES_PASSWORD}      # sourced from Vault
    entrypoint:
      - /bin/sh
      - -c
      - |
        set -e
        # Schemas idempotent — sql-tool create-database is a no-op if it exists
        temporal-sql-tool --plugin postgres12_pgx --ep "$$SQL_HOST" -u "$$SQL_USER" \
          --pw "$$SQL_PASSWORD" --db temporal create-database || true
        temporal-sql-tool --plugin postgres12_pgx --ep "$$SQL_HOST" -u "$$SQL_USER" \
          --pw "$$SQL_PASSWORD" --db temporal_visibility create-database || true
        # Setup on first run; update on subsequent (idempotent)
        temporal-sql-tool --plugin postgres12_pgx --ep "$$SQL_HOST" -u "$$SQL_USER" \
          --pw "$$SQL_PASSWORD" --db temporal setup-schema -v 0.0
        temporal-sql-tool --plugin postgres12_pgx --ep "$$SQL_HOST" -u "$$SQL_USER" \
          --pw "$$SQL_PASSWORD" --db temporal update-schema -d schema/postgresql/v12/temporal/versioned
        temporal-sql-tool --plugin postgres12_pgx --ep "$$SQL_HOST" -u "$$SQL_USER" \
          --pw "$$SQL_PASSWORD" --db temporal_visibility setup-schema -v 0.0
        temporal-sql-tool --plugin postgres12_pgx --ep "$$SQL_HOST" -u "$$SQL_USER" \
          --pw "$$SQL_PASSWORD" --db temporal_visibility update-schema -d schema/postgresql/v12/visibility/versioned
    networks:
      - maagi-network

  temporal:
    image: temporalio/server:1.31.0
    container_name: maagi-temporal
    restart: unless-stopped
    depends_on:
      temporal-schema:
        condition: service_completed_successfully
    environment:
      SERVICES: frontend,history,matching,worker  # all four in one process
      DB: postgres12_pgx                      # pgx driver; wire-compatible with PG17
      DB_PORT: 5432
      POSTGRES_USER: maagi_user
      POSTGRES_PWD: ${POSTGRES_PASSWORD}      # from Vault
      POSTGRES_SEEDS: ${DB_HOST}              # DB Server private IP
      DBNAME: temporal
      DBNAME_VISIBILITY: temporal_visibility
      DYNAMIC_CONFIG_FILE_PATH: /etc/temporal/dynamicconfig/prod.yaml
      PROMETHEUS_ENDPOINT: 0.0.0.0:9091
      LOG_LEVEL: info
      TEMPORAL_BROADCAST_ADDRESS: temporal    # internal compose alias
    volumes:
      - ./configs/temporal/dynamicconfig/prod.yaml:/etc/temporal/dynamicconfig/prod.yaml:ro
    networks:
      - maagi-network                         # bound to internal only — no host port
    deploy:
      resources:
        limits:
          cpus: "0.75"
          memory: 600M
        reservations:
          cpus: "0.25"
          memory: 400M
    healthcheck:
      test: ["CMD", "tctl", "--address", "temporal:7233", "cluster", "health"]
      interval: 30s
      timeout: 5s
      retries: 3
      start_period: 30s

  temporal-ui:
    image: temporalio/ui:2.51.0
    container_name: maagi-temporal-ui
    restart: unless-stopped
    depends_on:
      temporal:
        condition: service_healthy
    environment:
      TEMPORAL_ADDRESS: temporal:7233
      TEMPORAL_CORS_ORIGINS: https://temporal.maagi.app
    labels:
      # Traefik exposes ONLY the UI publicly, behind an auth middleware.
      - "traefik.enable=true"
      - "traefik.http.routers.temporal-ui.rule=Host(`temporal.maagi.app`)"
      - "traefik.http.routers.temporal-ui.tls.certresolver=letsencrypt"
      - "traefik.http.routers.temporal-ui.middlewares=temporal-auth@file"
      - "traefik.http.services.temporal-ui.loadbalancer.server.port=8080"
    networks:
      - maagi-network
    deploy:
      resources:
        limits:
          cpus: "0.1"
          memory: 80M
```

**Key prod-only choices vs. dev:**

| | Dev | Prod |
|---|---|---|
| Server image | `temporalio/server:1.31.0` | `temporalio/server:1.31.0` (same) |
| Schema management | `temporal-schema` init container (`admin-tools`), runs on every boot — idempotent | Same — `temporal-schema` init container, runs on every deploy |
| Postgres location | same container network (`postgres` alias) | private network to DB Server (`${DB_HOST}`) |
| Web UI exposure | `localhost:8088` direct | `https://temporal.maagi.app` via Traefik + auth middleware (resolves §10/#2) |
| gRPC :7233 | published to host (for `tctl` from laptop) | internal compose network only — never exposed publicly |
| Resource limits | none | hard caps (0.75 CPU / 600 MB server, 0.1 CPU / 80 MB UI) |
| Dynamic config | `dynamicconfig/dev.yaml` (verbose logging, low throttles) | `dynamicconfig/prod.yaml` (conservative throttles, INFO logging) |

### 4.3 Persistence and backup

- **Two new databases on the DB Server**: `temporal` (workflow event history) and `temporal_visibility` (search index for the Web UI). Created and migrated by the `temporal-schema` init container.
- **Backup strategy**: extend the existing `pg_dump` job to include both databases. Today's job dumps `maagi_db`; updated invocation: `pg_dump --dbname=postgresql://... --include-database='(maagi_db|temporal|temporal_visibility)'`. Backup size delta is small (audit projection: ~30 MB / month at KCRA scale).
- **Archival**: Temporal's built-in archival writes completed workflow histories to S3-compatible storage. Target the existing Garage instance. **Enable by month 6** of the pilot, once we have a baseline event-history growth rate. Until then, completed workflows accumulate at the projected ~30 MB/month — manageable.
- **Schema upgrades**: every Temporal version bump requires re-running `temporal-sql-tool update-schema`. The `temporal-schema` init container handles this automatically on deploy — bump the image tag in compose, deploy, init container runs migrations, server comes up against migrated schema. Document this in the upgrade runbook before the pilot.

### 4.4 Monitoring + observability

- Add scrape target to `configs/monitoring/prometheus.yml`:
  ```yaml
  - job_name: 'temporal'
    static_configs:
      - targets: ['temporal:9091']
    metrics_path: /metrics
    scrape_interval: 30s
  ```
- Import Temporal's published Grafana dashboards (workflow latency, task queue backlog, history shard health). No new observability stack — reuses the existing LGTM (Loki + Grafana + Tempo + Mimir) container on App Server.
- Add alerts to `configs/monitoring/alerts.yml`:
  - `temporal_workflow_task_schedule_to_start_latency_p95 > 1s for 5m` — worker starvation
  - `temporal_persistence_request_failure_total > 0` — DB connectivity issue
  - `temporal_service_pending_requests > 100` — backpressure

---

## 5. Go SDK Integration

### 5.1 Worker registration (co-located in the API)

```go
// cmd/api/bootstrap/modules/temporal.go
import (
    "go.temporal.io/sdk/client"
    "go.temporal.io/sdk/worker"
    "maagi/internal/workflows/lease"
)

func (m *TemporalModule) Init(app *App) error {
    c, err := client.Dial(client.Options{
        HostPort:  os.Getenv("TEMPORAL_ADDRESS"),  // "temporal:7233" in compose
        Namespace: "maagi-default",
    })
    if err != nil { return err }
    m.client = c

    w := worker.New(c, "lease-activation-task-queue", worker.Options{
        MaxConcurrentActivityExecutionSize: 10,
    })
    w.RegisterWorkflow(lease.ActivationWorkflow)
    w.RegisterActivity(lease.NewActivationActivities(app.LeaseService, app.PaymentService))
    return w.Start()  // long-running goroutine — survives until shutdown
}
```

### 5.2 Activities map 1:1 to domain services

```go
// internal/workflows/lease/activities.go
type ActivationActivities struct {
    leaseSvc   *rentalServices.LeaseService
    paymentSvc *rentalServices.PaymentService
}

// Activities are plain methods. Temporal handles serialization (JSON by default),
// retries (per the workflow's RetryPolicy), and timeouts.
func (a *ActivationActivities) RecordFirstPayment(ctx context.Context, in RecordIn) (RecordOut, error) {
    // Call existing domain service — already idempotent (Phase 4 receipt_id).
    return a.paymentSvc.ProcessFirstPayment(ctx, in.LeaseID, in.Receipt)
}
```

### 5.3 Workflows are deterministic Go functions

```go
// internal/workflows/lease/activation.go
func ActivationWorkflow(ctx workflow.Context, in ActivationInput) (ActivationOutput, error) {
    ao := workflow.ActivityOptions{
        StartToCloseTimeout: 30 * time.Second,
        RetryPolicy: &temporal.RetryPolicy{
            InitialInterval: time.Second, BackoffCoefficient: 2.0,
            MaximumAttempts: 5,
        },
    }
    ctx = workflow.WithActivityOptions(ctx, ao)

    // 1. Block on first payment (signal from REST handler when operator records it).
    var receipt RecordIn
    workflow.GetSignalChannel(ctx, "first-payment-received").Receive(ctx, &receipt)

    // 2. Apply it via the existing payment service.
    var rec RecordOut
    if err := workflow.ExecuteActivity(ctx, a.RecordFirstPayment, receipt).Get(ctx, &rec); err != nil {
        return ActivationOutput{}, err
    }

    // 3. Activate the lease (the existing transition).
    _ = workflow.ExecuteActivity(ctx, a.ActivateLease, in.LeaseID).Get(ctx, nil)

    // 4. Generate the recurring schedule.
    _ = workflow.ExecuteActivity(ctx, a.GenerateSchedule, in.LeaseID).Get(ctx, nil)

    // 5. Notify renter — non-blocking; failure doesn't roll back activation.
    workflow.ExecuteActivity(ctx, a.NotifyActivationComplete, in.LeaseID)

    return ActivationOutput{ActivatedAt: workflow.Now(ctx)}, nil
}
```

### 5.4 Versioning + replay-determinism rule

Workflow code must be **deterministic** — never call `time.Now()`, `rand`, `http.Get`, or any external API directly inside the workflow function. Always go through `workflow.Now(ctx)`, `workflow.SideEffect`, or an activity. The replay engine fast-forwards historical executions through the same code path; any non-determinism crashes the worker on the offending workflow.

**Versioning** is via `workflow.GetVersion(ctx, "change-id", ...)` — old executions replay with the old branch, new ones get the new branch. This is more nuanced than a plain code deploy and **must** be documented in a `VERSIONING.md` next to each workflow file.

### 5.5 Testing

Temporal ships `testsuite.WorkflowTestSuite` — workflows run in-memory with mocked activities, replay events at fast-forward, validate determinism. No infrastructure needed for unit tests. CI runs them in <1s per workflow.

### 5.6 Workflow Starter Consumer (the new seam)

The audit confirmed there is **no existing pattern** that bridges NATS events to a long-running workflow engine. Every JetStream subscriber today is a fire-and-forget handler. Phase 0 introduces a single new component that fills this gap.

```go
// internal/workflows/starter/consumer.go
//
// A durable JetStream consumer that, for an allowlisted set of subjects,
// signals or starts a Temporal workflow. Existing fire-and-forget handlers
// continue to receive the same events in parallel — this consumer does NOT
// replace them, it adds an additional subscriber for workflow orchestration.

type WorkflowStarter struct {
    temporal   client.Client
    js         nats.JetStreamContext
    logger     domain.Logger
    routes     map[string]WorkflowRoute // subject → workflow def
}

type WorkflowRoute struct {
    WorkflowType string                              // e.g. "lease.ActivationWorkflow"
    TaskQueue    string                              // e.g. "lease-activation-task-queue"
    WorkflowID   func(payload []byte) (string, error) // derive deterministic ID from event payload
    Signal       string                              // optional: signal name when workflow exists
    SignalArgs   func(payload []byte) (any, error)   // optional: arg payload for signal
}

func (s *WorkflowStarter) Start(ctx context.Context) error {
    for subject, route := range s.routes {
        sub, err := s.js.PullSubscribe(subject, "workflow-starter",
            nats.AckWait(30*time.Second),
            nats.MaxDeliver(5),
        )
        if err != nil { return err }
        go s.consume(ctx, sub, route)
    }
    return nil
}

func (s *WorkflowStarter) consume(ctx context.Context, sub *nats.Subscription, r WorkflowRoute) {
    for {
        msgs, err := sub.Fetch(10, nats.MaxWait(5*time.Second))
        if err != nil && !errors.Is(err, nats.ErrTimeout) {
            s.logger.Error("starter fetch", domain.Field{Key: "err", Value: err})
            continue
        }
        for _, m := range msgs {
            if err := s.dispatch(ctx, m, r); err != nil {
                s.logger.Error("starter dispatch", domain.Field{Key: "err", Value: err})
                _ = m.Nak()  // retried via JetStream redelivery
                continue
            }
            _ = m.Ack()
        }
    }
}

func (s *WorkflowStarter) dispatch(ctx context.Context, m *nats.Msg, r WorkflowRoute) error {
    wfID, err := r.WorkflowID(m.Data)
    if err != nil { return err }

    opts := client.StartWorkflowOptions{
        ID:                       wfID,                                    // deterministic — replay-safe
        TaskQueue:                r.TaskQueue,
        WorkflowIDReusePolicy:    enums.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE,
        WorkflowExecutionTimeout: 30 * 24 * time.Hour,
    }

    if r.Signal == "" {
        // Start-only
        _, err = s.temporal.ExecuteWorkflow(ctx, opts, r.WorkflowType, m.Data)
    } else {
        // Signal-with-start: idempotent — signals existing workflow if running,
        // starts a new one if not. Perfect for "lease activation might begin
        // from any of several upstream events" scenarios.
        sigArgs, e := r.SignalArgs(m.Data)
        if e != nil { return e }
        _, err = s.temporal.SignalWithStartWorkflow(ctx, wfID, r.Signal, sigArgs, opts, r.WorkflowType, m.Data)
    }
    return err
}
```

**Route registration** (wired into `cmd/api/bootstrap/modules/temporal.go`):

```go
starter := starter.New(temporalClient, jsContext, logger)
starter.Register("rental.lease.activated", starter.WorkflowRoute{
    WorkflowType: "lease.ActivationWorkflow",
    TaskQueue:    "lease-activation-task-queue",
    WorkflowID:   func(p []byte) (string, error) {
        var ev rental.LeaseActivatedEvent
        if err := json.Unmarshal(p, &ev); err != nil { return "", err }
        return fmt.Sprintf("lease-activation:%s", ev.LeaseID), nil  // deterministic
    },
})
return starter.Start(ctx)
```

**Why a JetStream consumer instead of calling `ExecuteWorkflow` directly from the domain service:**

1. **Existing seam.** Domain services already write to the outbox; the outbox already publishes to JetStream. Reusing that pipeline means we don't introduce a second "did the workflow start?" failure mode parallel to the existing event-publish one — they're the same code path.
2. **Decoupling.** Workflow allowlist is config, not code in the domain service. Adding a new workflow is `starter.Register(...)`, not a domain-service edit.
3. **Replay through JetStream.** If the workflow starter crashes during a deploy, JetStream redelivers from the last `Ack`. Workflow IDs are deterministic, so `SignalWithStartWorkflow` is naturally idempotent — re-delivery either signals the existing workflow (no-op if same signal) or starts the same one (rejected by `REJECT_DUPLICATE` policy).
4. **Aligns with the PMS architecture doc.** The Integration Pattern in [`pms-architecture-ddd-nats-jetstream-temporal.md`](./pms-architecture-ddd-nats-jetstream-temporal.md) describes exactly this seam: Domain Event → NATS JetStream → **Workflow Starter Consumer** → Temporal Workflow → Activity → Application Service → Domain Model.

---

## 6. Migration Path

### Phase 0 — Pilot (week 1-4)

**Preconditions (must land before workflow code starts):**

- **Fix the `LeaseActivatedEvent` publish gap** at `lease_service.go:907`. Without this, the Workflow Starter Consumer has nothing to subscribe to. Implementation: after `lease.Activate()` succeeds and the lease repo is updated, write a `LeaseActivatedEvent` to the outbox inside the same transaction (matches the existing `PaymentReceivedEvent` pattern at `payment_service.go:683-705`). Verify the existing `PortalInviteEventHandler` and `RenterStatusEventHandler` start firing — they'll do so automatically once the event is published, since they're already wired.
- **Confirm `rental.lease.activated` subject exists** in `configs/events/event_streams.json` and is published by the outbox processor. If not, add it to the `rental-events` stream.
- **Provision dev Temporal** (§4.1) and confirm `make dev-services` brings up the full stack cleanly on a fresh clone, including auto-init.

**Pilot scope:**

- Add prod compose containers (§4.2) with feature flag `temporal_enabled` defaulting to `false` for all tenants.
- Implement the `lease.ActivationWorkflow` (signal-driven: starts on `rental.lease.activated`, signals on `rental.payment.received` for the first-payment receipt, runs activities for `EnsurePaymentScheduleGenerated`, `SendPortalInvite`, `UpdateRenterStatus`, `NotifyActivationComplete`).
- Register the workflow with the Workflow Starter Consumer for the `rental.lease.activated` subject.
- **Keep the existing fire-and-forget handlers running in parallel.** This is critical — the workflow is additive, not a replacement. For the pilot, both paths execute. We compare outcomes from logs and the Temporal Web UI.
- Set `temporal_enabled` flag for the KCRA tenant only. Run 4 weeks against real production traffic (~50 leases/week).

**Pass criteria:**

- Zero unrecoverable workflow failures (recoverable retries don't count against this).
- Replay-rate < 1% (determinism violations would push this up).
- p95 activity latency < 500ms.
- At least one demonstrated crash recovery (Temporal container or API restart mid-workflow) without manual intervention.
- At least 3 operator uses of the Temporal Web UI to diagnose a stuck flow — anecdotal evidence that the visibility benefit is real, not theoretical.

**Cutover after pass:**

- Remove the parallel fire-and-forget handlers for events that the workflow now handles (PortalInvite, RenterStatus). The workflow becomes the sole handler. Update event handler tests.
- Flip `temporal_enabled` to true for additional tenants in rolling batches.

### Phase 1 — Expand (month 2-3)

- **Migrate the payment matcher import batch.** `RenterPaymentImportProcessor` becomes a parent workflow; `MatcherImportHook.MatchAndApply` becomes a per-row activity. Mid-batch crash recovery becomes trivial — Temporal replays from the last successful row. Today's "where did this 15k-row import die?" log dive becomes a Temporal Web UI lookup. Removes hand-rolled retry & summary aggregation.
- **Migrate owner-statement monthly run.** Per-owner child workflow with long-timer steps: collect activity → compute commission → render PDF → email → wait for ACK → reissue if bounced. Saga pattern handles the bounce-and-correct flow currently implemented as `OwnerStatementSuperseder` (one-shot, no retry).
- **Migrate the rental vetting "saga."** The 4 parallel handlers on `rental.vetting.workflow_started` become a workflow with `workflow.NewSelector` + 4 child workflows. Removes the current "4 handlers race against shared state in the renter aggregate" pattern.

### Phase 2 — Steady state (month 4+)

- All new long-running engineering-owned flows default to temporal.
- The in-house engine continues to own operator-configurable stages (per [`configurable-workflows-and-regulatory-profiles.md`](./configurable-workflows-and-regulatory-profiles.md)). Maintenance & prospect migrations proceed with the in-house engine as planned ([`migration-guide-maintenance.md`](./migration-guide-maintenance.md), [`migration-guide-prospect.md`](./migration-guide-prospect.md)).
- The in-house engine's stage pipeline **can signal a temporal workflow** at well-defined transition points (resolves §10/#6). Example: prospect engine reaches `approved` state → publishes `prospect.approved` event → Workflow Starter Consumer kicks off `lease.OnboardingWorkflow`. The two engines remain separate; JetStream is the seam.

### Kill switch

`temporal_enabled=false` tenant-level flag. When off, the Workflow Starter Consumer skips the route for that tenant; the parallel fire-and-forget handlers continue to do the work. Existing in-flight workflows for that tenant continue to completion (Temporal doesn't kill them; they just stop receiving new signals via the starter). Rolling back the containers requires no schema rollback — the databases go dormant.

For full rollback before cutover: leave the parallel handlers in place; the workflow path becomes dead code. After cutover, rollback means re-enabling the parallel handlers via git revert + redeploy. Document this in the runbook.

---

## 7. Pros & Cons

### Pros (specific, not generic)

- **Crash recovery is free.** The payment matcher import that took the user 3 hours to debug last week (incorrect resume after partial failure) is a one-liner under temporal — the workflow replays from the last successful activity.
- **Idempotency is enforced by the model.** Activities are retried, but Temporal won't double-execute a successful one. The Phase 4 receipt_id hash work was solving this problem for one specific flow; temporal solves it for all.
- **Long timers are first-class.** "Bill the renter on the 5th of next month, then wait 4 grace days, then escalate to overdue" is a workflow with two `workflow.Sleep` calls — no external scheduler, no cron, no missed timer recovery.
- **In-flight visibility for free.** The Temporal Web UI shows every in-flight workflow, every signal, every retry. Today the user has to grep logs to find out where an import is stuck.
- **Saga / compensation.** "Generate statement → email it → if email bounces, void the statement and notify the owner via SMS." Temporal's compensation pattern handles this declaratively.
- **Workflow tests don't need a DB.** Replay-based unit tests run in milliseconds.
- **MIT license confirmed** — no licensing risk.

### Cons (honest)

- **One more service to operate.** Boot order matters (Postgres before temporal before API). Upgrades require running schema migrations (`temporal-sql-tool`). Failure modes are subtle: a hot history shard can wedge the cluster without obvious symptoms; needs runbook investment.
- **No HA in this deployment.** Single node. If the temporal container is down, no workflow progresses (existing workflows pause, new ones can't start). Existing API requests that signal/start workflows fail. Mitigation: workflows are designed to tolerate temporal being briefly unavailable — `client.Dial` retries with backoff. But operators may see "operation pending" toasts during a 30s downtime.
- **Postgres growth.** Workflow event history persists until the workflow completes or is archived. A long-running monthly-invoice workflow accumulates ~100 events. At 600 active leases that's 60k events/month, ~30 MB of history. Manageable, but plan archival (S3 via Garage) by month 6.
- **Determinism discipline.** Workflow code that calls `time.Now()` directly will silently work in tests then crash on replay in production. Needs a linter (`temporalio/sdk-go` ships one) wired into CI.
- **Versioning is a discipline.** A workflow definition change that adds a step breaks in-flight executions unless gated by `GetVersion`. Junior developers will get this wrong at least once.
- **Web UI exposed.** Temporal Web UI has no built-in tenant isolation — anyone with access sees every tenant's workflows. Either firewall it to ops (recommend) or roll a thin reverse proxy that filters by namespace.
- **Worker placement trade-off.** Co-located workers in the API (recommended for the pilot) mean an API restart pauses workflow execution; a sidecar binary adds RAM and serialization overhead.

---

## 8. Resource Budget Delta

The production deployment is **two Hetzner VPS** (4 vCPU / 8 GB each, private network): App Server runs Traefik, API, frontends, Redis, NATS, Vault, Observability, OCR; DB Server runs PostgreSQL + Vault Agent + backups. Temporal Server goes on App Server (low-latency gRPC to API + workers); its two databases live on DB Server.

### Audit baseline (current production allocation)

| Server | Service | CPU limit | Memory limit | Source |
|---|---|---|---|---|
| App | OCR | 1.5 | 1.5 GB | `docker-compose.production-infra.yml:251-256` |
| App | Redis | — | 256 MB (`--maxmemory` flag) | not a Docker limit, soft eviction |
| App | API, Frontend, NATS, Vault, Observability, Traefik | **uncapped** | **uncapped** | no `deploy.resources` blocks |
| DB | PostgreSQL | — | 2 GB | `docker-compose.production-db.yml:78` |

**App Server resource picture (empirical, no hard caps on most services):**

- Defined limits: 1.5 CPU / 1.5 GB (OCR only)
- Estimated steady-state usage of uncapped services: ~1.5-2.5 GB (API + NATS JetStream + Vault + Observability LGTM stack + Traefik)
- **Realistic headroom: ~1.0 GB / 0.5-1.5 CPU**, not the ~1.5 GB / 1.5 CPU stated in v1 of this proposal

### Temporal addition

| Component | Server | RAM (hard limit) | CPU (hard limit) | Notes |
|---|---|---|---|---|
| `temporalio/server:1.31.0` (frontend+history+matching+worker) | App | 600 MB | 0.75 | Reservations: 400 MB / 0.25 CPU. Includes the SDK worker if co-located in API (~30 MB extra in the API binary, shared) |
| `temporalio/ui:2.51.0` | App | 80 MB | 0.10 | Static SPA + thin Go server |
| `temporalio/admin-tools:1.31.0` (schema init) | App | — | — | One-shot, exits in <30s after each deploy |
| `temporal` database growth | DB | n/a | n/a | ~30 MB / month at KCRA scale (60k events/month × ~500 bytes/event); ~12 months runway before archival is needed against the 2 GB Postgres cap |
| `temporal_visibility` database growth | DB | n/a | n/a | smaller — visibility records are summaries, not full histories |
| Network heartbeats (App ↔ DB private network) | both | n/a | n/a | ~2 KB/s per active workflow |
| **App Server total added** | | **~680 MB** | **~0.85 CPU** | hard limits |
| **DB Server total added** | | **~30 MB/month** | **negligible** | within existing 2 GB Postgres cap |

### Headroom check

- **App Server**: 680 MB / 1000 MB realistic headroom = **68% consumed**. This is tight. Acceptable for the pilot but does NOT leave room for further additions (e.g. an LLM inference container, the proposed Temporal Web UI if it grows, an alternate metrics shipper). Adding caps to API/NATS/Vault/Observability is a separate hardening task and would clarify how much true headroom remains.
- **DB Server**: trivially absorbs the new databases for the foreseeable future. Postgres `shared_buffers` may need a small bump if both `temporal` databases stay hot — review at month 3.

### Watch-list

- If active workflow count exceeds 1000, history shard contention may force a CPU/RAM bump or shard count tuning (default 4 shards).
- If Postgres `temporal` database exceeds 1.5 GB, enable archival to Garage (the runway is ~12 months from current projections, so this is a Q1 2027 concern).
- If activity throughput exceeds 100/s sustained, move workers to a sidecar binary (Phase 1+).
- **If App Server memory headroom drops below 500 MB after the pilot launches** (visible via existing LGTM dashboards), cap API and NATS first — the easiest wins.

### Hardening prerequisite (not a blocker, but worth flagging)

The fact that API, NATS, Vault, and Observability have no resource caps means **a memory spike in any of them today can OOM the host**. Adding Temporal (which DOES have caps) actually *improves* the picture slightly by making one more service well-behaved. Capping the uncapped services should land as a small follow-up PR — separate from the temporal work but on the same roadmap.

---

## 9. Recommendation

**Pilot.** Wire the containers in dev, ship the lease activation workflow behind a tenant feature flag, enable it for KCRA, run 4 weeks against production traffic (~50 leases/week).

**The decision signal to scale up:** by end of pilot, the lease activation workflow has handled at least one crash recovery (API or temporal container restart mid-flow) without manual intervention, and the Temporal Web UI has been used at least 3 times by ops to diagnose a stuck flow that would have required a log dive previously.

**The decision signal to decline:** if pilot reveals (a) determinism violations in production workflows that the linter missed, (b) Postgres temporal-database growth >100 MB/week unprojected, or (c) ops cycle time on temporal upgrades >2 hours/quarter.

**Do NOT** adopt temporal for operator-configurable workflows (prospect/maintenance/regulatory variants) — that's the in-house engine's domain. The two systems are complementary, not competing. Anyone proposing to merge them is reading the problem wrong.

---

## 10. Open Questions

### Resolved by the codebase audit (decisions locked in this revision)

| # | Question | Decision | Why |
|---|---|---|---|
| **1** | Worker placement A vs. B | **A — co-located in the API binary** | Activities are direct calls to existing domain services; in-process preserves transactional boundaries. App Server has ~1 GB headroom — the +200 MB cost of B isn't justified for the pilot. Sidecar split is a known-cheap follow-up if needed. See §3 worker-placement table. |
| **2** | Web UI exposure | **Traefik subdomain (`temporal.maagi.app`) behind auth middleware** | PMS architecture doc commits to this pattern explicitly (lines 219-231: "Public: app/api/temporal subdomain, Internal: temporal:7233"). Auth middleware enforces ops-team allowlist; tenant isolation is a UI-level concern handled by namespace filter (single `default` namespace for the pilot — multi-namespace is a future hardening). See §4.2 Traefik labels. |
| **6** | In-house engine ↔ temporal seam | **JetStream is the seam, mediated by the Workflow Starter Consumer** | In-house engine publishes domain events to its own subjects (e.g. `prospect.approved`); Workflow Starter Consumer subscribes and starts the appropriate temporal workflow via `SignalWithStartWorkflow`. No direct coupling between the two engines. See §5.6. |

### Still open (need decisions before second workflow ships)

| # | Question | Owner | Why it matters |
|---|---|---|---|
| 3 | Archival policy — retention before workflows move to S3 | Product (compliance dep.) | Audit-trail requirements vary by tenant. KCRA in particular may require 7-year retention for payment-related workflows. Decision affects when archival to Garage is enabled. |
| 4 | Versioning convention — `GetVersion` change-id naming scheme | Architecture team | Needed before any second workflow ships, but lease activation alone won't trigger it. Suggested format: `<workflow-name>.<change-summary-slug>` (e.g. `lease-activation.add-pre-activation-credit-check`). Document in `VERSIONING.md`. |
| 5 | CI integration — determinism linter on every PR or nightly? | Platform | Catches non-determinism before merge. Suggested: every PR that touches `internal/workflows/**`, nightly across the rest. `temporalio/sdk-go` ships a linter. |
| 7 | Backup window impact — pg_dump for `temporal_visibility` | Ops | Audit projects ~30 MB/month combined growth; backup window impact should be negligible but worth measuring after Phase 1 (matcher import workflows produce more event history per run). |

### New open questions surfaced by the audit

| # | Question | Owner | Why it matters |
|---|---|---|---|
| **8** | Should the existing fire-and-forget handlers (`PortalInviteEventHandler`, `RenterStatusEventHandler`) be removed at pilot cutover, or kept as a safety net? | Architecture team | Phase 0 runs them in parallel. After 4-week pilot success, do we cut over (workflow is sole handler) or keep parallel paths indefinitely? Keeping parallel doubles event-handler maintenance; cutting over removes a known-good fallback. |
| **9** | Should the resource caps on uncapped services (API, NATS, Vault, Observability) land before, alongside, or after the temporal pilot? | Ops + Architecture | Audit found these uncapped today. Adding Temporal alone doesn't worsen this, but the combined picture is "we're adding a capped service to a host where most services are uncapped." Capping the existing services is a small PR and would let us measure true headroom. |
| **10** | What's the procedure for handling a Temporal version upgrade in prod? | Ops | `temporal-sql-tool update-schema` is automated by the init container, but if a schema migration fails mid-deploy, what's the rollback? Needs runbook before going live. |

---

**End of proposal.** Discuss in the next architecture review; if approved-as-pilot, the next deliverable is a Phase 0 implementation plan with concrete ticket breakdown and a `cmd/worker/main.go` skeleton.
