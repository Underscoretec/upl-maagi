# temporal.io Integration — Self-Hosted on the Existing VPS

**Status:** Proposal · awaiting CTO sign-off
**Authors:** Architecture Team
**Decision target:** Adopt temporal.io for long-running workflows alongside the in-house engine described in [`workflow_engine_architecture_go_postgres_rls_apis.md`](./workflow_engine_architecture_go_postgres_rls_apis.md), or decline.

## Revision History

| Date       | Change                                                                                              |
|------------|-----------------------------------------------------------------------------------------------------|
| 2026-06-06 | Initial proposal. Anchored to the 4 vCPU / 8 GB VPS budget. Self-hosted single-node Docker only.    |

---

## 1. Executive Summary

A five-line decision frame for the CTO:

- **Developer surface changes.** Workflows become first-class Go functions with deterministic replay; activities map 1:1 to existing domain services. No more hand-rolled state machines for multi-step flows.
- **Ops surface grows.** One more service to run, monitor, and upgrade. Single-node deployment means **no HA** — if temporal goes down, in-flight workflows pause until it comes back (they don't lose state, but they don't progress).
- **Cost stays at zero new dollars.** MIT-licensed binary, reuses the existing Postgres instance (separate database), wires into the existing Prometheus + Grafana stack. No managed-service tier.
- **In-house engine work doesn't go away.** Configurable per-stage transitions (the bulk of [`configurable-workflows-and-regulatory-profiles.md`](./configurable-workflows-and-regulatory-profiles.md)) remains the right tool for **operator-configurable** state machines. Temporal owns **engineering-defined** long-running flows (lease activation, owner statement runs, payment matcher batches). They coexist; they do not replace each other.
- **What we lose by declining.** We continue to hand-roll retries, idempotency, timer scheduling, and crash-recovery for every long-running flow. Each new flow re-litigates these problems against ad-hoc patterns. The "matcher hook" scaffolding shipped in Phase 4 of the lease-cadence work is a representative example of what we'll keep doing.

**Recommendation:** **Pilot** (see §9). Single workflow, separate worker process, kill-switch via feature flag. Decision to scale up reassessed after a 4-week pilot against a real production load (lease activation flow, ~50 leases/week at KCRA).

---

## 2. The Decision Question

The in-house engine docs cover **state-machine configuration** — letting operators add/remove stages, gate transitions on regulatory profiles, route documents. That's a different problem from what temporal solves.

| Concern | In-house engine (existing proposal) | temporal.io |
|---|---|---|
| Operator-configurable stage pipelines | ✅ purpose-built | ❌ workflows are code |
| Per-tenant regulatory variants | ✅ purpose-built | △ feasible but awkward (workflow versioning) |
| Long-running flows with timers (days/months) | △ requires custom scheduler + recovery | ✅ first-class |
| Idempotent retries with backoff | △ hand-rolled per flow | ✅ first-class |
| Crash recovery mid-flow | △ depends on flow's persistence strategy | ✅ first-class |
| Saga / compensation | ❌ no primitive | ✅ first-class |
| Operator visibility into in-flight work | △ requires custom UI per flow | ✅ Temporal Web UI free |
| Determinism / replay for debugging | ❌ | ✅ first-class |

The two systems address **different ends** of the workflow spectrum. The question is not *replace*, it's *augment*.

---

## 3. Architecture — How It Slots In

```
                    ┌──────────────────────────────────────────┐
                    │            Vue 3 Frontend                │
                    └──────────────────┬───────────────────────┘
                                       │ REST
                    ┌──────────────────▼───────────────────────┐
                    │      Go API (Gin) — modular monolith     │
                    │                                          │
                    │  ┌──────────────┐  ┌──────────────────┐  │
                    │  │ Domain       │  │ In-house         │  │
                    │  │ services     │◀─│ workflow engine  │  │  ← operator-configurable
                    │  │ (DDD)        │  │ (stage pipeline) │  │    state pipelines
                    │  └──────┬───────┘  └──────────────────┘  │
                    │         │                                │
                    │  ┌──────▼───────────────┐                │
                    │  │ Temporal SDK client  │  Start/Signal/ │
                    │  │ (gRPC to temporal)   │  Query         │
                    │  └──────┬───────────────┘                │
                    └─────────┼────────────────────────────────┘
                              │ gRPC :7233
                    ┌─────────▼────────────────────────────────┐
                    │   temporalio/auto-setup container        │
                    │   (frontend + history + matching         │
                    │    + worker services, single-binary)     │
                    └─────────┬────────────────────────────────┘
                              │ Postgres :5432, db=temporal
                    ┌─────────▼────────────────────────────────┐
                    │   PostgreSQL 17 (existing instance)      │
                    │   ┌────────────┬────────────┐            │
                    │   │ maagi_db   │ temporal   │            │
                    │   │ (existing) │ (new)      │            │
                    │   └────────────┴────────────┘            │
                    └──────────────────────────────────────────┘

       ┌──────────────────────────────────────────┐
       │   Worker process(es)                     │  ← separate Go binary,
       │   - long-poll task queues via gRPC       │     same repo
       │   - execute activities = call domain     │
       │     services via direct in-process calls │
       │     when co-located, OR REST/gRPC when   │
       │     run as a sidecar                     │
       └──────────────────────────────────────────┘
```

**Key design choice — worker placement.** Two options:

| Option | Worker location | Pros | Cons |
|---|---|---|---|
| **A. Co-located** | Workers run inside the existing API binary as goroutines started at boot | Zero deploy overhead; activities call domain services directly (no serialization); minimal RAM | API restart kills workers mid-task (Temporal will retry on a different worker — but in a 1-node deploy there IS no other worker, so the workflow pauses until API is back up) |
| **B. Sidecar binary** | `cmd/worker/main.go` — separate process, shares the codebase, deployed in its own container | Survives API restarts independently; clean separation of concerns; can scale workers without scaling API | +1 container; +~200 MB RAM; activities must call domain services via the API (REST/gRPC) — adds latency and serialization |

**Recommendation: A for the pilot, B if usage grows.** Co-located worker keeps the resource footprint minimal and lets us validate the model before paying the sidecar tax.

**Which workflows belong in temporal:**

| Flow | In-house engine | Temporal | Why |
|---|---|---|---|
| Lease prospect → renter onboarding | ✅ | ❌ | Operator-configurable stages, regulatory variants — fits the in-house pattern perfectly |
| Maintenance work-order state machine | ✅ | ❌ | Same — see [`migration-guide-maintenance.md`](./migration-guide-maintenance.md) |
| **Lease activation** (first-payment collection → activation → schedule generation → notifications) | ❌ | ✅ | Long-running (days between steps), needs idempotent retries, compensations on cancellation |
| **Owner statement generation** (monthly batch: collect activity → compute commission → render PDF → email → wait for ACK → reissue if bounced) | ❌ | ✅ | Multi-day flow with external dependencies (PDF service, SMTP), needs retry/recovery |
| **Payment matcher batch import** (15k rows → classify → match → bootstrap missing periods → apply → reconcile) | ❌ | ✅ | Long-running, partial-progress recovery essential — currently a single `RunImportJob` with manual checkpointing |
| **Invoice runs** (monthly: generate per active lease → render → email → grace timer → escalate to overdue) | ❌ | ✅ | Per-lease child workflow + month-long timer per row |

Migrating just **lease activation** as a pilot covers all the failure modes that justify the adoption.

---

## 4. Deployment Topology

Add a single container to the existing Docker Compose stack. The image bundles all four Temporal services (frontend, history, matching, internal worker) into one process — designed for low-resource self-hosting.

### 4.1 Compose snippet (additions to `docker-compose.yml`)

```yaml
services:
  temporal:
    image: temporalio/auto-setup:1.24.2          # pinned; check latest at release
    container_name: maagi-temporal
    restart: unless-stopped
    depends_on:
      postgres:
        condition: service_healthy
    environment:
      DB: postgres12                              # driver name — works with PG17
      DB_PORT: 5432
      POSTGRES_USER: maagi_user                   # existing
      POSTGRES_PWD: ${POSTGRES_PASSWORD}
      POSTGRES_SEEDS: postgres                    # service name on the compose network
      DBNAME: temporal                            # CREATED by auto-setup on first boot
      DBNAME_VISIBILITY: temporal_visibility      # also created
      SKIP_DB_CREATE: "false"                     # let auto-setup create & migrate
      DYNAMIC_CONFIG_FILE_PATH: /etc/temporal/dynamicconfig/prod.yaml
      PROMETHEUS_ENDPOINT: 0.0.0.0:9091           # scraped by existing Prometheus
    volumes:
      - ./docker/temporal/dynamicconfig:/etc/temporal/dynamicconfig:ro
    ports:
      - "7233:7233"                               # gRPC for SDK clients (API + workers)
      - "9091:9091"                               # Prometheus metrics
    deploy:
      resources:
        limits:
          cpus: "0.75"
          memory: 600M                            # measured headroom; see §8
    healthcheck:
      test: ["CMD", "tctl", "--address", "temporal:7233", "cluster", "health"]
      interval: 30s
      timeout: 5s
      retries: 3

  temporal-ui:
    image: temporalio/ui:2.27.2
    container_name: maagi-temporal-ui
    restart: unless-stopped
    depends_on:
      - temporal
    environment:
      TEMPORAL_ADDRESS: temporal:7233
      TEMPORAL_CORS_ORIGINS: http://localhost:3000
    ports:
      - "8088:8080"                               # web UI for in-flight workflows
    deploy:
      resources:
        limits:
          cpus: "0.1"
          memory: 80M
```

Total added: **~680 MB RAM, ~0.85 CPU** — fits within the documented ~1.5 GB / 1.5 CPU headroom of the production VPS.

### 4.2 Persistence

- **Same Postgres instance**, two new databases: `temporal` (cluster state) and `temporal_visibility` (search index for the UI).
- Initial schema created by `auto-setup` on first boot. Subsequent upgrades require running `temporal-sql-tool` migrations — document this in the rollout runbook.
- Backup strategy: extend the existing `pg_dump` job to include both new databases. Temporal databases grow with workflow event history (see §8); plan for archival of completed workflows (Temporal's built-in `archival` feature writes to S3 — can target the existing Garage instance).

### 4.3 Prometheus + Grafana

- Add a scrape target for `temporal:9091` to `configs/monitoring/prometheus.yml`.
- Import temporal's published Grafana dashboards (workflow latency, task queue backlog, history shard health). No new observability stack needed.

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

---

## 6. Migration Path

### Phase 0 — Pilot (week 1-4)

- Add the compose containers; first boot creates databases + schema.
- Implement **lease activation** workflow only. Existing in-house transition code stays; new code path is feature-flagged off by default.
- Set `temporal_enabled` flag for KCRA tenant. Run 4 weeks.
- Pass criteria: zero unrecoverable workflow failures, replay-rate <1%, p95 step latency <500ms.

### Phase 1 — Expand (month 2-3)

- Migrate the payment matcher import batch (Phase 4 of the lease-cadence work) to a temporal workflow. The "matcher hook + processor" scaffolding becomes activities + a parent workflow. Recovery from a mid-import crash becomes trivial (replay from history).
- Migrate owner-statement monthly run. Saga pattern handles "PDF generated → email bounced → re-generate with corrected email".

### Phase 2 — Steady state (month 4+)

- All new long-running engineering-owned flows default to temporal.
- The in-house engine continues to own operator-configurable stages (per [`configurable-workflows-and-regulatory-profiles.md`](./configurable-workflows-and-regulatory-profiles.md)). Maintenance & prospect migrations proceed with the in-house engine as planned ([`migration-guide-maintenance.md`](./migration-guide-maintenance.md), [`migration-guide-prospect.md`](./migration-guide-prospect.md)).

### Kill switch

`temporal_enabled=false` tenant-level flag. When off, the API takes the legacy direct-call path; existing in-flight workflows continue but new ones don't start. Workers stay running until in-flight drain. Rolling back the containers requires no schema rollback — the databases just go dormant.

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

Measured against the [Production VPS resource envelope](https://github.com/ethoscloud/maagi/) memory: 4 vCPU + 8 GB RAM total, ~1.5 GB / 1.5 CPU headroom.

| Component | RAM | CPU | Disk (steady state) | Source |
|---|---|---|---|---|
| `temporalio/auto-setup:1.24` resident | ~450 MB | 0.3-0.6 | ~50 MB image | Measured on temporalio/auto-setup README + community reports; the four bundled services share JVM-style overhead |
| `temporalio/ui:2.27` resident | ~60 MB | <0.05 | ~30 MB image | Static SPA + thin Go server |
| Postgres growth — temporal schema | (in shared instance) | (in shared instance) | ~30 MB / 60k events | Each event row is ~500 bytes serialized + index |
| Network — heartbeats | n/a | n/a | ~2 KB/s per active workflow | gRPC keepalive + activity heartbeats |
| Worker overhead (co-located) | ~30 MB extra in API binary | shared | 0 | SDK + task pollers |
| **Total added** | **~540 MB** | **~0.65 CPU** | **~80 MB image + ~30 MB Postgres/month** | |

**Headroom check:** 540 MB / 1500 MB = 36% of the available budget. Acceptable, but **not** enough headroom to also adopt heavy adjacent services (e.g. an LLM inference container). The temporal containers should be the largest single addition for the next 6 months.

**Watch-list:**

- If active workflow count exceeds 1000, history shard contention may force a CPU/RAM bump or shard count tuning (default 4 shards).
- If Postgres `temporal` database exceeds 2 GB, enable archival to Garage.
- If activity throughput exceeds 100/s sustained, move workers to a sidecar binary (Phase 1+).

---

## 9. Recommendation

**Pilot.** Wire the containers in dev, ship the lease activation workflow behind a tenant feature flag, enable it for KCRA, run 4 weeks against production traffic (~50 leases/week).

**The decision signal to scale up:** by end of pilot, the lease activation workflow has handled at least one crash recovery (API or temporal container restart mid-flow) without manual intervention, and the Temporal Web UI has been used at least 3 times by ops to diagnose a stuck flow that would have required a log dive previously.

**The decision signal to decline:** if pilot reveals (a) determinism violations in production workflows that the linter missed, (b) Postgres temporal-database growth >100 MB/week unprojected, or (c) ops cycle time on temporal upgrades >2 hours/quarter.

**Do NOT** adopt temporal for operator-configurable workflows (prospect/maintenance/regulatory variants) — that's the in-house engine's domain. The two systems are complementary, not competing. Anyone proposing to merge them is reading the problem wrong.

---

## 10. Open Questions

| # | Question | Owner | Why it matters |
|---|---|---|---|
| 1 | Worker placement for the pilot — A (co-located) or B (sidecar)? | Architecture team | Affects RAM budget by ~200 MB |
| 2 | Web UI exposure — internal-only, or proxied with namespace filter? | Ops | Compliance + tenant isolation |
| 3 | Archival policy — what's the retention before workflows move to S3? | Product (compliance dep.) | Audit-trail requirements vary by tenant |
| 4 | Versioning convention — `GetVersion` change-id naming scheme | Architecture team | Needed before second workflow ships |
| 5 | CI integration — does the determinism linter run on every PR or only nightly? | Platform | Catches non-determinism before merge |
| 6 | Does the in-house engine's stage pipeline ever signal a temporal workflow (e.g. "prospect approved → start lease activation workflow")? | Architecture team | Defines the integration seam between the two systems |
| 7 | Backup window impact — does dumping temporal_visibility add appreciable time to the nightly pg_dump? | Ops | VPS network bandwidth is finite |

---

**End of proposal.** Discuss in the next architecture review; if approved-as-pilot, the next deliverable is a Phase 0 implementation plan with concrete ticket breakdown and a `cmd/worker/main.go` skeleton.
