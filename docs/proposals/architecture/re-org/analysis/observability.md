# MAAGI — End-to-End Observability

Purpose: a general, system-wide view of how MAAGI is instrumented (traces, metrics, logs, health)
and a prioritized set of recommendations. Grounded in
`internal/shared/infrastructure/telemetry/otel.go`, `cmd/api/bootstrap/router.go`, the event/outbox
metrics collectors, and `configs/monitoring/`.

---

## 1. The three pillars — current state

MAAGI ships a unified OpenTelemetry pipeline that exports **traces, metrics, and logs** over
**OTLP/gRPC** to an **LGTM stack** (Grafana + Loki + Tempo + Mimir/Prometheus, packaged as
`grafana/otel-lgtm`), with a Prometheus scrape path in parallel.

```
                         ┌──────────────── MAAGI API (Go) ────────────────┐
 HTTP req ─ otelgin ───▶ │  OTel SDK: TracerProvider / MeterProvider /     │
 (W3C traceparent)       │  LoggerProvider  (telemetry/otel.go)            │
                         │  Zap structured logs ──otelzap bridge──▶ logs   │
                         └───────────────┬───────────────┬────────────────┘
                                OTLP/gRPC │               │ /metrics (promhttp)
                                          ▼               ▼
                              otel-collector          Prometheus scrape
                              (configs/monitoring)          │
                          ┌───────┴────────┬──────────┐     │
                          ▼                ▼          ▼     ▼
                        Tempo            Loki       (logs) Prometheus/Mimir
                       (traces)         (logs)             (metrics)
                          └──────────────┴─────────────┬───┘
                                                       ▼
                                                    Grafana (dashboards)
```

### 1.1 Tracing
- `telemetry.Initialize` builds a `TracerProvider` with a **batch exporter** (5s timeout, 512 max
  batch) and a **configurable sampler**: `AlwaysSample` (rate ≥ 1.0), `NeverSample` (≤ 0.0), or
  `TraceIDRatioBased(rate)` otherwise.
- **Propagation:** W3C `TraceContext` + `Baggage` composite propagator (distributed tracing across
  services and NATS is possible).
- **HTTP spans:** `otelgin` middleware (`bootstrap/router.go: SetupHTTPTracing`) wired *after*
  telemetry init (so it captures the real global provider), **filtering** `/metrics`, `/health`,
  `/health/live`, `/health/ready` to avoid infra-span noise.
- **Event spans:** the events layer has tracing support (`events/tracing.go`) for NATS/JetStream.

### 1.2 Metrics
- OTLP metric export via a **periodic reader (30s interval)**, plus a **Prometheus `/metrics`**
  endpoint (`promhttp`) for scrape-based collection.
- Domain metrics already exist: **event/JetStream metrics** (`events/metrics.go`,
  `jetstream_metrics_collector.go`), **outbox metrics** (unpublished/dead-letter counts,
  surfaced via `/api/v1/outbox/metrics`), **scheduler metrics** (`scheduler/metrics.go`), gRPC
  metrics (`grpc/metrics`), and a health-module **Prometheus `MetricsCollector`**.

### 1.3 Logging
- **Zap** structured logging behind the `domain.Logger` interface
  (`shared/infrastructure/logger`), with an **otelzap bridge**: `telemetry.Initialize` calls
  `otellogglobal.SetLoggerProvider(...)`, which the logger picks up at build time so logs are also
  exported via OTLP to Loki.
- Log export uses a batch processor (5s interval, 512 max batch).

### 1.4 Health & readiness
- Endpoints: `/health` (liveness), `/health/live`, `/health/ready`, and dependency checks
  `/health/db`, `/health/nats`, `/health/redis`.
- A dedicated **health module** (`internal/modules/health`) tracks health metrics and snapshots and
  exposes them to Prometheus.

### 1.5 Monitoring configuration (`configs/monitoring/`)
- `otel-collector/otel-collector.yml` — the collector pipeline.
- `tempo/` — trace store, with **separate prod retention** (`tempo-retention-prod.yaml`).
- `loki/` — log store, with prod retention (`loki-retention-prod.yaml`).
- `observability/prometheus.yaml` — scrape config.
- `grafana/dashboards/` + `grafana/provisioning/` — provisioned dashboards.

---

## 2. Strengths

- **Single, standards-based pipeline.** One OTLP path for all three signals; vendor-neutral
  (portable to Grafana Cloud or any OTLP backend). Correlation across traces/logs/metrics is
  possible because they share the same resource attributes and trace context.
- **Configurable sampling** with head-based ratio — cost control is already a knob.
- **Domain-aware metrics** for the async backbone (events, outbox, scheduler) — the parts most
  likely to silently fail are already instrumented.
- **Layered health checks** distinguishing liveness/readiness/dependencies.
- **Retention split** for prod vs dev on traces and logs.

---

## 3. Issues & gaps (grounded)

- **O1 — Hardcoded resource attributes.** `telemetry/otel.go` sets
  `ServiceVersion = "1.0.0"` (constant) and `getEnvironment()` **returns `"development"`
  unconditionally** (with a `// Could be enhanced to read from config` note). So every environment
  reports as `development` at version `1.0.0` — dashboards and alerts can't distinguish prod from
  dev, and can't correlate a regression to a deploy. **This is a real bug.**
- **O2 — No trace/log correlation guarantee in app logs.** Logs are exported via OTLP, but unless
  every log line carries the active `trace_id`/`span_id`, jumping from a slow trace to its logs in
  Grafana isn't reliable. Confirm the otelzap bridge injects trace context (and that handlers log
  with the request context).
- **O3 — Tenant dimension not standardized.** For a multi-tenant system, the highest-value label is
  `tenant_id` on metrics/traces/logs (via baggage or a span attribute). Without it you can't answer
  "which tenant is causing the load / the errors." (Careful: `tenant_id` as an unbounded metric
  label causes cardinality blowups — use it on traces/logs and exemplars, not as a raw Prometheus
  label.)
- **O4 — No documented SLOs / alerting rules.** Dashboards exist, but there's no evident SLO
  definition (latency/error-rate objectives) or alert ruleset (e.g. outbox dead-letter growth,
  DLQ age, NATS consumer lag, DB pool saturation, migration-on-boot failures).
- **O5 — Business-level observability is thin.** The async backbone is instrumented, but
  correctness-critical *business* signals are not obviously emitted: ledger projection lag,
  double-entry imbalance count, invoice-vs-ledger reconciliation drift, payment webhook
  failure rate, Temporal workflow failure/continue-as-new counts. These are the events that hurt
  most if they fail silently.
- **O6 — `/metrics` publicly routable.** The Prometheus endpoint is filtered from tracing but is on
  the public listener (see [`api-surface.md`](./api-surface.md) §8) — move it to the internal plane.
- **O7 — Sampling vs debugging tradeoff.** Head-based ratio sampling can drop the very traces you
  need (errors, slow requests). No tail-based sampling / error-biased sampling is configured.

---

## 4. Recommendations

### P0 — correctness of the telemetry itself
- **R-obs-1:** Fix `getEnvironment()` and `ServiceVersion` to read from config/build info
  (`getEnvironment()` from `cfg.Server.Env`; `ServiceVersion` from the `-ldflags` `version`/
  `gitCommit` already injected in `cmd/api/main.go`). Without this, prod telemetry is mislabeled
  (O1). Small change, high leverage.
- **R-obs-2:** Ensure every log line carries `trace_id`/`span_id` (verify the otelzap bridge +
  always log with the request context) so trace↔log correlation works in Grafana (O2).

### P1 — make it operable
- **R-obs-3:** Define **SLOs** (API p95/p99 latency, error rate per plane) and a **Prometheus alert
  ruleset**: outbox unpublished/dead-letter growth and DLQ age, NATS consumer lag, DB pool
  saturation, Redis availability, elevated 5xx, and **startup-migration failure**. Provision them
  alongside the existing dashboards (O4).
- **R-obs-4:** Add a standard **`tenant_id` (and `user_id`) span attribute + log field** via
  baggage, set once in the tenant-context middleware, so every downstream span/log is
  tenant-attributable — while keeping `tenant_id` **off** high-cardinality Prometheus labels
  (use exemplars instead) (O3).

### P1 — business observability
- **R-obs-5:** Emit and dashboard the **money-integrity signals**: ledger projector lag (event→leg
  latency), count of unbalanced transactions, invoice↔ledger reconciliation drift, disbursement
  stuck count, payment-webhook success/failure rate, and Temporal workflow failure / retry /
  continue-as-new counts. These map directly to the financial risks in
  [`design/financial.md`](./design/financial.md) (O5).

### P2 — refinement
- **R-obs-6:** Move `/metrics` (and deep `/health/*`) to the **internal plane / listener**
  ([`api-surface.md`](./api-surface.md) §8) (O6).
- **R-obs-7:** Consider **tail-based / error-biased sampling** in the collector so 100% of error and
  slow traces are kept regardless of head-sample rate (O7).
- **R-obs-8:** Add **RED/USE dashboards per plane** (public / portal / admin / ops) and a
  per-module error budget, so a noisy portal doesn't mask a core-API regression.

---

## 5. Quick reference

| Concern | Where |
|---|---|
| OTel init (traces/metrics/logs) | `internal/shared/infrastructure/telemetry/otel.go` |
| HTTP tracing wiring + path filter | `cmd/api/bootstrap/router.go` (`SetupHTTPTracing`) |
| Structured logging | `internal/shared/infrastructure/logger/` (Zap + otelzap bridge) |
| Event/JetStream metrics | `internal/shared/infrastructure/events/{metrics.go,jetstream_metrics_collector.go,tracing.go}` |
| Outbox metrics | `internal/shared/infrastructure/messaging/outbox/` + `/api/v1/outbox/metrics` |
| Scheduler metrics | `internal/shared/infrastructure/scheduler/metrics.go` |
| Health module | `internal/modules/health/` + `/health*` endpoints |
| Monitoring config / dashboards | `configs/monitoring/` |

See also: [`architecture-overview.md`](./architecture-overview.md) (§3),
[`critical-analysis.md`](./critical-analysis.md), [`security.md`](./security.md).
