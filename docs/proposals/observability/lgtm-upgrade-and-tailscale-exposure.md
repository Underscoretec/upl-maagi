# Observability Upgrade — LGTM 0.13.0 → 0.28.0 + Tailscale-only Grafana / Temporal UI exposure

**Date:** 2026-06-11
**Status:** Proposal — pre-deploy
**Related:**
- [`temporal-workflow-orchestration.md`](../../architecture/temporal-workflow-orchestration.md)
- Memory: [Production VPS resource envelope](../../../../seby/.claude/projects/-Users-seby-Projects-MAAGI/memory/project_prod_resource_envelope.md) (4 vCPU / 8 GB total; new sidecar ≤ 1.5 GB / 1.5 CPU)
- Recent dev work:
  - `61af57a2` LGTM 0.28 bump in dev + Tempo queryType correction
  - `b879f49f` OTLP log exporter + otelzap bridge so the Logs Dashboard receives data

## Revision History

| Date       | Change |
|------------|--------|
| 2026-06-11 | Initial proposal. Bundles three coupled changes: LGTM image bump in prod compose files, Grafana exposure via Tailscale + Traefik (internal-only), Temporal UI exposure via Tailscale + Traefik (internal-only). |
| 2026-06-11 | Added "Retention" section. The Loki default in the LGTM bundle is **unbounded** — verified by `cat /otel-lgtm/loki-config.yaml` inside the running 0.28.0 image. With the otelzap bridge from commit `b879f49f` shipping every API log line to Loki, this becomes a disk-fill risk on the 4 vCPU / 8 GB VPS. Proposal now includes a budget (20 GB total, 7d Loki / 7d Tempo / 15d Prom-or-5GB), override files committed under `configs/monitoring/{loki,tempo}/`, and an alert rule for `>85%` volume usage. **This change is a hard prerequisite for the upgrade — flipping LGTM without retention overrides is not safe.** |
| 2026-06-12 | Tailscale exposure section clarified: Traefik already runs **both** Let's Encrypt and Tailscale resolvers concurrently — the comment in `traefik.yml` that says "only one at a time" is stale. Documented the real source of certs (manual `sudo tailscale cert <hostname>` on the host, files mounted via `/var/lib/tailscale/certs:/certs:ro`, 90-day renewal cadence — script already in `docs/deployment/tailscale/tailscale-ssl-setup.md`). Also tightened the prod retention budget from 20 GB → **10 GB** after reviewer flagged the 80 GB VPS with significant existing usage. Loki + Tempo cut from 7d → 3d; Prom from 5GB → 2GB. Dev intentionally keeps the larger 7d/5GB values from commit `c4668ec9`. New steady-state: ~3-4 GB, worst-case incident burst: ~8 GB. |
| 2026-11-28 | LGTM 0.28.0 → 0.41.1 (Tempo 3). The Tempo overlays (`configs/monitoring/tempo/`) were rebuilt from the 0.41.1 bundle: Tempo 3 refuses the `ingester` and `compactor` blocks and the flat processors override. Retention is now `overrides.defaults.compaction.block_retention` (7d dev, 3d prod). Loki and Prometheus bundled configs are unchanged. Tracked in `docs/proposals/operations/platform-image-versions/IMPLEMENTATION-PLAN.md` (2.5). |

---

## Scope

Three production changes that all touch `docker-compose.production-infra.yml` and `docker-compose.vps.yml`, so they ship as one PR:

1. **Bump `grafana/otel-lgtm:0.13.0` → `:0.28.0`** in both prod compose files.
2. **Expose Grafana** at `https://<vps-tailscale-name>/grafana` through Traefik with the existing Tailscale cert resolver. No external/public exposure.
3. **Expose Temporal UI** at `https://<vps-tailscale-name>/temporal` through Traefik with the existing Tailscale cert resolver. Will be a no-op until the Temporal stack actually deploys (still gated per the saved memory note); the route is wired so it's ready.

## Why

- **Three Grafana dashboards now exist and were verified end-to-end in dev** (Traces, Logs, NATS Event Metrics). Two of the three require the LGTM 0.28 stack to query correctly (the Tempo plugin in 0.13 doesn't accept `queryType:"traceql"` with `metricsQueryType:"range"` — see Grafana 12.3 → 13.0.1 plugin diff).
- **Operations needs a hands-off view of prod** without SSH-ing into the VPS to `curl localhost:3001`. Tailscale gives identity-bound TLS without exposing anything publicly.
- **Temporal UI will be the only way to inspect schedule / workflow status** once Workflow 2 + 3 ship. Wiring the route now lets us deploy the Temporal stack as a pure-data change later.

## Disruption analysis

The VPS is a single host running ~13 containers. Any compose-level change goes through a `docker compose pull && docker compose up -d`. The observability sidecar is **not on the critical path** for API serving:

| Observability component down | API impact | Data impact |
|---|---|---|
| Grafana (Web UI) | none — read-only consumer | none |
| Tempo (trace storage) | none — API exports lazily | traces emitted during the gap are buffered ~5s then dropped on Tempo restart |
| Loki (log storage) | none — same buffering | same |
| Prometheus (metric storage) | none — same scrape semantics | metrics for the scrape gap show as "no data" |
| Embedded OTel collector | none — API has built-in retry/backoff on the gRPC exporter | spans/logs/metrics queued in API process memory until the collector returns |

The API process itself is **not restarted** in this rollout. Only the observability container is recreated. With the volume reattached, Grafana state, Loki blocks, and Tempo blocks all persist.

Total downtime for the dashboards: **~60-90 seconds** during the `docker compose up -d observability` step.

## The actual rollout plan

```
Pre-flight (one-time)
─────────────────────
[any laptop]
  1. Pull the new image to verify no auth issues:
       docker pull grafana/otel-lgtm:0.28.0
  2. Bench-test locally one more time against the dev stack (already done; see
     commits 61af57a2 + b879f49f).

Phase 1 — VPS image cache warm-up (zero impact)
───────────────────────────────────────────────
[App Server]
  3. SSH into the VPS via Tailscale.
  4. docker pull grafana/otel-lgtm:0.28.0
     # ~600 MB. Cached on the host before we change the compose file.

Phase 2 — Compose update (the change being deployed here)
─────────────────────────────────────────────────────────
[any laptop]
  5. Merge this PR. CI builds the API image with otelzap bridge included.

Phase 3 — Volume snapshot (rollback insurance)
──────────────────────────────────────────────
[App Server]
  6. cd /opt/maagi
  7. docker compose stop observability
     # the API keeps running — see disruption table
  8. tar czf /tmp/observability-data-pre-0.28.tgz \
       /var/lib/docker/volumes/maagi_observability-data/_data
     # ~500 MB to a few GB depending on retention

Phase 4 — Recreate with new image
─────────────────────────────────
[App Server]
  9. docker compose pull observability
 10. docker compose up -d observability
 11. watch -n2 'docker ps --format "{{.Names}} {{.Status}}" | grep observability'
     # wait for "(healthy)"
 12. curl -s https://<vps-tailscale-name>/grafana/api/health
     # expect {"database":"ok","version":"13.0.1",...}

Phase 5 — Verify dashboards
───────────────────────────
[any laptop on Tailnet]
 13. Open https://<vps-tailscale-name>/grafana
 14. Visit each of the three dashboards. Confirm panels render
     within the default time window. Service name expected:
     "maagi-api" (the OTEL_SERVICE_NAME var must already be set
     correctly in the API's environment — check the .env on the VPS
     before this PR ships).

Phase 6 — Temporal UI (deferred; route only)
───────────────────────────────────────────
 15. No action until the Temporal stack deploys. The Traefik
     labels added in this PR sit dormant until the temporal-ui
     container actually starts.

Rollback
────────
If anything in Phase 5 looks wrong:
 R1. docker compose stop observability
 R2. rm -rf /var/lib/docker/volumes/maagi_observability-data/_data/*
 R3. tar xzf /tmp/observability-data-pre-0.28.tgz \
       -C /var/lib/docker/volumes/maagi_observability-data/_data
 R4. Revert the compose tag locally:
       sed -i 's|grafana/otel-lgtm:0.28.0|grafana/otel-lgtm:0.13.0|g' \
         docker-compose.{production-infra,vps}.yml
 R5. docker compose up -d observability
 R6. Snapshot is throwaway after a clean rollback window (~24 h).
```

## Tailscale exposure plan

### How Traefik runs two cert resolvers concurrently

Traefik already serves **both** Let's Encrypt and Tailscale certificates side-by-side on this stack — the comment in `configs/deployment/traefik/traefik.yml` that says "Only one is used at a time" is stale. The actual current state:

| Route source | Routers | `tls.certResolver` | Cert valid for |
|---|---|---|---|
| `configs/deployment/traefik/dynamic/routing.yml` (lines 14, 26, 35, 47) | Public `app1.maagi.foo.com`, `app2.maagi.foo.com`, etc. | `letsencrypt` | the public DNS names — ACME HTTP-01 over `:80` |
| `docker-compose.{production-infra,vps}.yml` compose labels | Traefik dashboard, MAAGI api / ws / frontend | `tailscale` | the VPS's `*.ts.net` magicDNS name |

Both resolvers are pre-declared in the static `certificatesResolvers:` block of `traefik.yml`. Each router picks its resolver by label; routes never collide because TLS routing is by **SNI on the incoming hostname**, not by IP:

- `https://app1.maagi.foo.com` → SNI=`app1.maagi.foo.com` → matches the `routing.yml` router → serve the Let's Encrypt cert.
- `https://maagi-vps.<tailnet>.ts.net/grafana` → SNI=`maagi-vps.<tailnet>.ts.net` → matches the new label-based router → serve the Tailscale cert.
- A public-IP scanner hitting `:443` with no SNI gets Traefik's fallback (self-signed) cert. No router rule matches their request hostname, so they can't reach Grafana over the public internet even if they find the IP.

**Wave 4 does NOT need any change to the static `traefik.yml`.** The two new routers (Grafana + Temporal UI) just add more labels using the resolver that's already configured. The only static-config-side cleanup worth doing in this PR is removing the stale comment header that confuses future readers.

### Tailscale cert provisioning — **manual step required**

The static `traefik.yml` declares the Traefik-native resolver:

```yaml
tailscale:
  tailscale: {}
```

That resolver would auto-provision certs by talking to the `tailscaled` socket — but the compose files only export the `TS_SOCKET` env var without bind-mounting the actual socket from the host. So Traefik never reaches the daemon, and the **native resolver path is dormant**.

The certs that Traefik actually serves come from a different mechanism: the host's filesystem at `/var/lib/tailscale/certs/<hostname>.{crt,key}`, bind-mounted into the container at `/certs:ro` and wired up via `configs/deployment/traefik/dynamic/tls.yml`'s `tls.stores.default.defaultCertificate` block. Those files are populated by **running `sudo tailscale cert <hostname>.ts.net` on the host** — documented in `configs/deployment/traefik/dynamic/tls.yml`, `docker-compose.vps.yml:20`, and `docs/deployment/tailscale/tailscale-ssl-setup.md`.

**Operational implications for Wave 4:**

1. **Initial install on the VPS** — before the upgrade lands:
   ```bash
   [App Server] sudo tailscale cert $(tailscale status --json | jq -r '.Self.DNSName' | sed 's/\.$//')
   [App Server] sudo mv <hostname>.ts.net.crt /var/lib/tailscale/certs/
   [App Server] sudo mv <hostname>.ts.net.key /var/lib/tailscale/certs/
   ```
   Once the file is in place, Traefik picks it up on the next config reload — no container restart needed.

2. **Renewal — every 90 days.** Tailscale certs expire on that cadence. `docs/deployment/tailscale/tailscale-ssl-setup.md` (lines 360-395) contains a renewal script that can be wired into a systemd timer or cron. Already in the repo; just needs to be installed.

3. **Optional follow-up (out of scope for Wave 4)** — bind-mount the host's `tailscaled` socket so the native `tailscale: {}` resolver takes over and removes the manual step + 90-day renewal entirely. Worth a separate small PR once the basic exposure works.

### New routers to add

**Grafana** (Traefik labels on the observability service):

```yaml
labels:
  - "traefik.enable=true"
  - "traefik.http.routers.grafana.rule=PathPrefix(`/grafana`)"
  - "traefik.http.routers.grafana.entrypoints=websecure"
  - "traefik.http.routers.grafana.tls.certResolver=tailscale"
  - "traefik.http.routers.grafana.service=grafana"
  - "traefik.http.routers.grafana.middlewares=strip-grafana@docker"
  - "traefik.http.middlewares.strip-grafana.stripprefix.prefixes=/grafana"
  - "traefik.http.services.grafana.loadbalancer.server.port=3000"
```

Required Grafana env tweak so it knows it's served under `/grafana`:

```yaml
environment:
  - GF_SERVER_ROOT_URL=https://<vps-tailscale-name>/grafana
  - GF_SERVER_SERVE_FROM_SUB_PATH=true
```

**Temporal UI** (port 8088 inside the temporal-ui container, when it deploys):

```yaml
labels:
  - "traefik.enable=true"
  - "traefik.http.routers.temporal-ui.rule=PathPrefix(`/temporal`)"
  - "traefik.http.routers.temporal-ui.entrypoints=websecure"
  - "traefik.http.routers.temporal-ui.tls.certResolver=tailscale"
  - "traefik.http.routers.temporal-ui.service=temporal-ui"
  - "traefik.http.routers.temporal-ui.middlewares=strip-temporal@docker"
  - "traefik.http.middlewares.strip-temporal.stripprefix.prefixes=/temporal"
  - "traefik.http.services.temporal-ui.loadbalancer.server.port=8088"
```

Temporal UI takes the same `TEMPORAL_UI_PATH=/temporal` style env in its image to render correct links under a sub-path. The env var name varies by Temporal UI version; needs verification against the version in the eventual pin.

## Retention — **the most important risk on a 4 vCPU / 8 GB VPS**

### Current defaults in the LGTM bundle (verified inside the running 0.28.0 image)

| Component | Default retention | Where it's set |
|---|---|---|
| **Loki** | **unbounded** (no `compactor.retention_enabled` in `/otel-lgtm/loki-config.yaml`) — logs accumulate forever | Loki YAML config |
| **Tempo** | **14 days** (Tempo default `block_retention`; not overridden in `/otel-lgtm/tempo-config.yaml`) | Tempo YAML config |
| **Prometheus** | **15 days OR fills the volume** (Prom default, no `--storage.tsdb.retention.*` flag in `run-prometheus.sh`) | Prom CLI flag |
| **Grafana** | dashboard state + login session storage only — bounded by its own SQLite | n/a |

The Loki "unbounded" default is the dangerous one. With this branch's
`otelzap` bridge sending every API log line to Loki, an unpoliced prod
loop could fill 10 GB / day during a noisy incident and the dashboard
itself would then be unusable.

### Storage footprint observed in dev (4 days of light traffic)

```
384K  /data/loki
1.6M  /data/tempo
762M  /data/prometheus   ← biggest consumer
134M  /data/grafana
1.2G  /data total
```

### Recommended **explicit** budget for prod (do not deploy without these)

Total budget: **10 GB** on the observability volume — sized for the production VPS's 80 GB disk with significant existing usage from Postgres data, container images, Garage object storage, and the Vault data dir. We want observability to be useful, not to compete with the operational workload for disk.

| Component | Retention | Approx steady-state on disk | Burst headroom |
|---|---|---|---|
| Loki | **3 days** | ~1.5-2.5 GB | up to 4 GB during an incident with chatty logs |
| Tempo | **3 days** | ~0.5-1 GB | up to 2 GB if traffic spikes |
| Prometheus | **15 days** by time, **2 GB** by size (whichever first) | ~750 MB | 2 GB hard cap |
| Grafana | n/a | ~200 MB | bounded |
| **Total** | — | **~3-4 GB** | **~8 GB worst case** |

Why 3-day windows for Loki and Tempo: 80% of debugging happens within 24 h of an incident; beyond a couple of days, traces / logs become noise for the operator. If we ever need a longer retention window for a specific incident, the dev box's 7-day overlay is available for reproduction.

**Dev / prod divergence is intentional.** Dev keeps the 7-day / 5 GB settings already in `docker-compose.dev.yml` (commit `c4668ec9`) because the dev workstation has ~900 GB free. Prod tightens to fit the 10 GB envelope. Both compose files reference the same overlay file shape; only the values differ.

### How to apply

LGTM 0.28.0 exposes `LOKI_EXTRA_ARGS`, `TEMPO_EXTRA_ARGS`,
`PROMETHEUS_EXTRA_ARGS` env vars (verified by inspecting the
`run-*.sh` scripts inside the image). Only Prometheus retention can be
set purely via flags; Loki and Tempo retention are YAML-only, so the
prod compose needs to mount override config files.

**Prometheus — env only (prod values)**

```yaml
environment:
  # Prod — tight envelope. Dev compose uses 5GB; see commit c4668ec9.
  - PROMETHEUS_EXTRA_ARGS=--storage.tsdb.retention.time=15d --storage.tsdb.retention.size=2GB
```

**Loki — mount a retention overlay over the bundled config**

Create `configs/monitoring/loki/loki-retention.yaml` (committed in this
repo) that contains the default LGTM config PLUS a `limits_config` and
`compactor` block:

```yaml
# Copy of /otel-lgtm/loki-config.yaml from the image, with the
# following two blocks added at the bottom:

limits_config:
  retention_period: 72h    # 3 days (prod) — dev keeps 168h, see commit c4668ec9
  reject_old_samples: true
  reject_old_samples_max_age: 72h

compactor:
  working_directory: /data/loki/compactor
  retention_enabled: true
  retention_delete_delay: 2h
  retention_delete_worker_count: 50
  delete_request_store: filesystem
```

Mounted at:

```yaml
volumes:
  - ./monitoring/loki/loki-retention.yaml:/otel-lgtm/loki-config.yaml:ro
```

**Tempo — same overlay pattern**

Create `configs/monitoring/tempo/tempo-retention.yaml` with the bundled
config PLUS:

```yaml
compactor:
  compaction:
    block_retention: 72h             # 3 days (prod) — dev keeps 168h, see commit c4668ec9
    compacted_block_retention: 1h
    retention_concurrency: 10
```

Mounted at:

```yaml
volumes:
  - ./monitoring/tempo/tempo-retention.yaml:/otel-lgtm/tempo-config.yaml:ro
```

### Alerting on disk pressure

The Prometheus instance already collects node-exporter style metrics
when one runs alongside it. Add one Prometheus alert rule (out of scope
for this PR — track in the follow-up):

```yaml
- alert: ObservabilityVolumeNearFull
  expr: |
    (1 - node_filesystem_avail_bytes{mountpoint="/data"}
       / node_filesystem_size_bytes{mountpoint="/data"}) > 0.85
  for: 15m
  labels:
    severity: warning
  annotations:
    summary: "Observability volume >85% full on {{ $labels.instance }}"
    description: "Retention compaction is not keeping up — investigate before logs/traces start dropping."
```

### Risk if we skip this

- **Best case:** dashboards keep working for ~30-60 days then Loki
  evicts oldest logs as disk fills, but Tempo evicts on schedule.
- **Worst case:** observability volume fills the VPS disk, Postgres
  fails to write WAL, API errors with `disk full`. The very thing
  that's supposed to help us debug becomes the cause of the outage.

This is the change we **absolutely must not skip** before flipping the
upgrade live in prod.

## Resource impact

Saved memory ceiling: **1.5 GB RAM / 1.5 CPU per new sidecar** on the 4 vCPU / 8 GB host.

LGTM 0.28 measured on the dev box during this work:

| Metric | LGTM 0.13.0 | LGTM 0.28.0 (idle) | LGTM 0.28.0 (under traffic) |
|---|---|---|---|
| Container RSS | ~750 MB | ~830 MB | ~1.05 GB |
| CPU 1-min avg | ~5 % of 1 core | ~6 % | ~25 % during scrape |

Within budget. Tempo's new metrics-generator does add ~80 MB versus the older release.

## Test plan

- **Dev validation: already done.** Dashboards rendered end-to-end with the new image + the otelzap bridge.
- **CI:** the API binary built from the merged PR includes the otelzap bridge. The release container ships the same binary. No CI changes needed.
- **Smoke post-deploy:** the six checks in Phase 5 step 12-14 of the rollout plan.

## Open questions

| # | Question | Owner | Defer until |
|---|---|---|---|
| Q1 | Should we move `OTEL_EXPORTER_OTLP_ENDPOINT` to the `otel-collector` sidecar instead of the LGTM bundle? Splits write-side from read-side, lets us upgrade Tempo without restarting the receiver. | Ops | Out of scope for this PR. Consider when Tempo upgrades become more frequent. |
| Q2 | Single-sign-on for Grafana via Tailscale identity headers (`X-Tailscale-User`)? | Ops | Phase 2 of the Tailscale rollout — for now, the admin password env var is sufficient since access is already Tailnet-gated. |
| Q3 | Backup Loki/Tempo blocks somewhere off-host (S3, Garage)? | Ops | Separate proposal — observability data is currently lost on host loss, which is fine for non-audit data but worth revisiting. |

## Effort

- Compose-file edits: ~30 minutes.
- Rollout (Phase 1-5): ~20 minutes, mostly waiting on image pull and container health.
- Verification: ~15 minutes (3 dashboards).
- Total: ~1 hour of focused ops work.
