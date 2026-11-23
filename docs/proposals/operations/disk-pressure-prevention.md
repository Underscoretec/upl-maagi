# Disk-Pressure Prevention — Dev (Podman) + Prod (Docker)

## Revision History

| Date       | Version | Change |
|------------|---------|--------|
| 2026-05-19 | 1.0     | Initial plan after dev-environment outage (NATS could not create JetStream streams; `/dev/vda4` was 99% full from 1,551 orphaned podman volumes consuming 72 GB). |

---

## 1. Context

### 1.1 What happened

On 2026-05-19, while restarting the dev API to pick up the Transactions↔Ledger redesign, the application failed to boot with:

```
NATS error: code=500 err_code=10047 description=insufficient storage resources available
…
Failed to setup streams after 5 retries: stream not found
Process Exit with Code: 1
```

The root cause was *not* the application change. The Podman storage volume was 99% full (`98.6 GB / 99.1 GB`, 519 MB free). The 1,634 podman local volumes accumulated over months — only 83 were in use; the remaining **1,551 were orphans** consuming **72 GB**. NATS JetStream cannot allocate space for a new stream when the host store is saturated, and once one stream fails to provision, the whole stream-bootstrap loop aborts after 5 retries.

Recovery: `podman system prune --volumes -f` freed **117 GB**, NATS restarted cleanly, streams loaded from the preserved JetStream store.

### 1.2 Why this matters for production

The production VPS has a much tighter resource envelope than the dev machine (4 vCPU / 8 GB RAM, see `memory/project_prod_resource_envelope.md`). A 99% disk-fill there would not just kill NATS — it would block Postgres WAL writes, Vault audit log writes, container image pulls during deploy, and every other I/O-bound service. The recovery window before total system failure is *days*, not weeks.

The dev incident makes it explicit: **no layer of the stack currently prevents, detects, or recovers from disk pressure automatically.** This plan adds that layer in four parts.

### 1.3 Out of scope

- General Prometheus/Grafana onboarding (already exists in `configs/monitoring/`)
- Application-level metrics (handled by other dashboards)
- Vault / Postgres tuning (separate concerns)

---

## 2. Goals & Non-Goals

### Goals

1. **Bound storage** so no single subsystem (NATS, Postgres, Loki, containers) can consume the entire disk.
2. **Alert early** — at 70%/85%/95% thresholds with enough warning to act.
3. **Self-heal** the most common cause (orphaned volumes/images) on a schedule.
4. **One runbook** the on-call follows when an alert fires.

### Non-Goals

- Predicting application growth (separate capacity-planning effort).
- Replacing existing monitoring tooling (extending it, not rebuilding it).
- Cluster-mode JetStream (the current single-node setup fits the resource envelope; HA is a separate proposal).

---

## 3. Environment Differences

The dev incident and the production risk look similar at the surface but the mitigations differ in five ways:

| Concern                | Dev (Podman on macOS)                                                                 | Prod (Docker on Linux VPS)                                                  |
|------------------------|---------------------------------------------------------------------------------------|-----------------------------------------------------------------------------|
| Disk topology          | Podman VM has its own internal `/dev/vda4` (~99 GB allocated to VM); host has its own | Single bare-metal/cloud root filesystem; usually `/var/lib/docker` on `/`   |
| Volume cleanup         | Multiple project iterations leave many orphans (1,500+ seen)                          | Fewer iterations; orphans accumulate from failed deploys + image upgrades   |
| Resource envelope      | Generous (Macs have hundreds of GB free)                                              | Tight (4 vCPU, 8 GB RAM, typically ~100-200 GB disk)                        |
| Cleanup safety         | Can be aggressive (`prune --volumes -f` always OK)                                    | Must preserve in-use volumes; never prune during deploy windows             |
| Restart cost           | Trivial (`podman restart …`)                                                          | Visible: brief 502s, potential lost NATS deliveries until consumers reconnect |
| Storage backend        | overlay on btrfs/xfs inside the VM                                                    | overlay2 on ext4 (typical)                                                  |
| Scheduling tool        | `cron` or manual                                                                      | `systemd timer` (or GitHub Actions self-hosted on the VPS)                  |

These differences drive different mitigation choices in each layer below.

---

## 4. Four-Layer Plan

The same four layers apply to both environments. The implementations differ.

```
┌─────────────────────────────────────────────────────────────┐
│  Layer 1 — Prevention   (caps that can't be breached)       │
├─────────────────────────────────────────────────────────────┤
│  Layer 2 — Detection    (alerts long before crisis)         │
├─────────────────────────────────────────────────────────────┤
│  Layer 3 — Recovery     (automated cleanup on schedule)     │
├─────────────────────────────────────────────────────────────┤
│  Layer 4 — Runbook      (on-call action when alerts fire)   │
└─────────────────────────────────────────────────────────────┘
```

---

### Layer 1 — Prevention

#### What already exists

✅ **Per-stream caps** in `configs/events/event_streams.json`:
```json
"max_messages": 1000000,
"max_bytes": 536870912,        // 512 MB
"max_age_hours": 24,
"discard_policy": "old"
```
17 streams × 512 MB = **8.7 GB hard ceiling on JetStream traffic** regardless of event rate. Good.

✅ **DLQ retention**: 7 d dev / 30 d prod (from P0 / Bug #467). Old dead-lettered events are pruned automatically.

#### Gaps and proposed additions

##### 1.1 Cap the NATS JetStream volume itself

The per-stream caps don't help if the underlying volume isn't bounded; a runaway log or backup could still exhaust the disk while leaving the streams within their per-stream limits.

**Dev (Podman, `docker-compose.dev.yml`):** podman doesn't support `size=` on local-driver volumes reliably. Apply the cap at the JetStream level only (see 1.2).

**Prod (Docker, `docker-compose.production-infra.yml`):** add an explicit volume sizing constraint:

```yaml
volumes:
  nats-data:
    driver: local
    driver_opts:
      type: tmpfs           # NO — use bind mount with size monitoring instead
```

A cleaner approach on Linux is a **bind-mounted directory on a sized LVM logical volume**, or simply documenting a per-service quota and enforcing it via the JetStream cap below (1.2). The proposal recommends 1.2 as the *primary* enforcement and treats volume sizing as documentation-only.

##### 1.2 Cap JetStream `max_file_store`

Both environments. Add to the NATS server config (currently it inherits the default, which is "use whatever the disk has"):

```
# docker/nats/nats-server.conf
jetstream {
  store_dir: /data
  max_file_store: 10GB    # 8.7 GB streams + 30% headroom for indexes
}
```

The server rejects new messages with `insufficient storage resources` *within its own budget* before the underlying disk fills — failure is contained to NATS instead of cascading.

##### 1.3 Cap container log size

Both environments. Add to every service in compose:

```yaml
logging:
  driver: "json-file"
  options:
    max-size: "50m"
    max-file: "5"
```

Without this, container stdout/stderr accumulates indefinitely. A chatty service can easily produce GB-per-day.

##### 1.4 Cap Loki retention (prod only)

`configs/monitoring/archive/loki/loki-config.yml` is currently the archive copy; verify the active config has:

```yaml
limits_config:
  retention_period: 168h    # 7 days
compactor:
  retention_enabled: true
  retention_delete_delay: 2h
```

---

### Layer 2 — Detection

#### What already exists

✅ Prometheus runs in `maagi-observability-dev` (dev) and on the VPS (prod) — `configs/monitoring/prometheus/`.
✅ Grafana dashboards exist for app + NATS metrics.
✅ Alertmanager wiring exists from the P0 DLQ alert (`grafana-dashboard-nats-events.json` panel 11+12).

#### Gaps and proposed additions

##### 2.1 Disk-level alerts (both environments)

Create `configs/monitoring/prometheus/alerts/disk.yml`:

```yaml
groups:
  - name: disk_pressure
    interval: 30s
    rules:
      - alert: HostDiskWarning
        expr: |
          (node_filesystem_avail_bytes{mountpoint="/"}
           / node_filesystem_size_bytes{mountpoint="/"}) < 0.20
        for: 10m
        labels: {severity: warning}
        annotations:
          summary: "Disk <20% free on {{$labels.instance}}"
          runbook: "docs/operations/disk-pressure-runbook.md"

      - alert: HostDiskCritical
        expr: |
          (node_filesystem_avail_bytes{mountpoint="/"}
           / node_filesystem_size_bytes{mountpoint="/"}) < 0.10
        for: 5m
        labels: {severity: critical}
        annotations:
          summary: "Disk <10% free on {{$labels.instance}} — act now"

      - alert: JetStreamStorageHigh
        expr: |
          (nats_jetstream_storage_bytes_used
           / nats_jetstream_storage_bytes_max) > 0.80
        for: 15m
        labels: {severity: warning}
        annotations:
          summary: "NATS JetStream >80% of its storage budget"

      - alert: DockerImagesLargeRecoverable
        expr: docker_images_reclaimable_bytes > 5e9
        for: 1h
        labels: {severity: info}
```

##### 2.2 `node_exporter` sidecar (both environments)

Required for the `node_filesystem_*` metrics. Footprint: ~15 MB RAM, negligible CPU — fits the production resource envelope.

Add to compose:

```yaml
node-exporter:
  image: prom/node-exporter:latest
  command:
    - '--path.rootfs=/host'
    - '--collector.filesystem.mount-points-exclude=^/(sys|proc|dev|host|etc)($|/)'
  volumes:
    - '/:/host:ro,rslave'
  ports:
    - "127.0.0.1:9100:9100"
```

##### 2.3 Routing (prod only)

Alertmanager already wired for DLQ alerts. Add disk alerts to the same `[warning]` and `[critical]` routes (Slack `#maagi-ops`; pager for critical-only).

Dev: alerts surface in Grafana only — no paging.

---

### Layer 3 — Recovery (Automation)

#### Dev (Podman + macOS host)

**Manual prune is fine** — the dev machine has plenty of room, the failure pattern is "once every few months when too many container restarts pile up." A reminder script is enough:

```bash
# scripts/dev/check-podman-disk.sh — run before make dev-services
#!/usr/bin/env bash
USAGE=$(podman system df --format '{{.Reclaimable}}' | grep -oE '^[0-9.]+' | head -1)
if (( $(echo "$USAGE > 10" | bc -l) )); then
  echo "⚠️  Podman has ${USAGE}GB reclaimable — consider 'podman system prune --volumes -f'"
fi
```

Wire into the `make dev-services` target so the warning prints every time the dev stack starts.

#### Prod (Docker + Linux VPS)

**Scheduled automatic cleanup.** Use a systemd timer (cron is fine too but systemd integrates with the existing service supervision).

```ini
# /etc/systemd/system/maagi-docker-prune.service
[Unit]
Description=Weekly Docker resource prune for MAAGI VPS
After=docker.service

[Service]
Type=oneshot
ExecStart=/usr/bin/docker system prune --volumes -f --filter "until=168h"
StandardOutput=journal
StandardError=journal
```

```ini
# /etc/systemd/system/maagi-docker-prune.timer
[Unit]
Description=Run MAAGI Docker prune weekly

[Timer]
OnCalendar=Sun 03:00
Persistent=true
RandomizedDelaySec=900    # spread across 15-min window if multiple VPSes

[Install]
WantedBy=timers.target
```

The `--filter "until=168h"` is the **safety belt**: it only prunes resources untouched in the last 7 days. Active volumes from the running stack are always touched within that window and never deleted.

**Provisioning:** install via the existing `deploy-vps.yml` workflow as a post-deploy step, idempotent:

```yaml
- name: Install disk-prune timer
  run: |
    sudo cp scripts/ops/systemd/maagi-docker-prune.service /etc/systemd/system/
    sudo cp scripts/ops/systemd/maagi-docker-prune.timer /etc/systemd/system/
    sudo systemctl daemon-reload
    sudo systemctl enable --now maagi-docker-prune.timer
```

#### Both environments — DLQ purge (already exists)

P0 already implements a periodic DLQ cleanup goroutine (`docs/operations/dlq-runbook.md`). No work needed here; documented for completeness.

---

### Layer 4 — Runbook

Create `docs/operations/disk-pressure-runbook.md`:

```markdown
# Disk-Pressure Runbook

## When this runbook fires
- Prometheus alert `HostDiskWarning` (≥20% free) or `HostDiskCritical` (<10% free)
- Prometheus alert `JetStreamStorageHigh` (>80% of NATS budget)
- API fails to boot with `insufficient storage resources` from NATS

## Triage (90 seconds)

1. SSH to the host. Confirm `df -h /` shows what Prometheus saw.
2. Check `docker system df` (prod) or `podman system df` (dev). If
   reclaimable > 30%, jump to Quick Recovery.
3. If reclaimable < 30%, check `du -sh /var/lib/docker/volumes/*` for a
   single runaway volume.

## Quick Recovery (5 minutes)

### Prod
```
docker system prune --volumes -f --filter "until=24h"
systemctl restart maagi-nats        # let JetStream re-evaluate quota
```

### Dev
```
podman system prune --volumes -f
podman restart maagi-nats-dev
```

The `--filter "until=24h"` is more aggressive than the weekly cron (24h vs 168h) — only use when in active incident response.

## Postmortem (next day)

1. Check `journalctl -u maagi-docker-prune.timer` — was the weekly job
   running? Did it fail silently?
2. Open Grafana → Disk dashboard. Plot 30-day disk usage. Is the growth
   linear (legitimate) or step-function (one bad deploy)?
3. If linear: capacity-planning ticket. If step-function: identify the
   service that grew and add per-service log/data caps.

## Never do this in prod

- `docker volume rm $(docker volume ls -q)` — kills active volumes
- `rm -rf /var/lib/docker/volumes/*` — destroys Postgres + NATS data
```

---

## 5. Implementation Phases

### Phase D1 — Detection (prod, ~2 hours)

| # | Task                                                                                | Owner | Status |
|---|-------------------------------------------------------------------------------------|-------|--------|
| 1 | Add `node-exporter` service to `docker-compose.production-infra.yml`                | ops   | ☐      |
| 2 | Create `configs/monitoring/prometheus/alerts/disk.yml` (3 alerts)                   | ops   | ☐      |
| 3 | Wire Alertmanager routes for `severity=warning` (Slack) and `severity=critical` (pager) | ops | ☐      |
| 4 | Add Grafana dashboard panel: disk usage % over 30d                                  | ops   | ☐      |
| 5 | Smoke-test by manually filling a test volume to trip the warning alert              | ops   | ☐      |

### Phase D2 — Prevention (prod, ~30 min)

| # | Task                                                                                | Owner | Status |
|---|-------------------------------------------------------------------------------------|-------|--------|
| 1 | Set `max_file_store: 10GB` in NATS server config                                    | ops   | ☐      |
| 2 | Add `logging.options.max-size: 50m / max-file: 5` to every service in prod compose  | ops   | ☐      |
| 3 | Verify Loki retention is 168h in active config (not the archive copy)               | ops   | ☐      |

### Phase D3 — Recovery automation (prod, ~1 hour)

| # | Task                                                                                | Owner | Status |
|---|-------------------------------------------------------------------------------------|-------|--------|
| 1 | Add `scripts/ops/systemd/maagi-docker-prune.service` + `.timer`                     | ops   | ☐      |
| 2 | Update `deploy-vps.yml` (or `.v2`) to install + enable the timer                    | ops   | ☐      |
| 3 | First run: verify journal shows `Removed reclaimed N volumes (XX MB)`               | ops   | ☐      |

### Phase D4 — Dev hygiene (~15 min)

| # | Task                                                                                | Owner | Status |
|---|-------------------------------------------------------------------------------------|-------|--------|
| 1 | Add `scripts/dev/check-podman-disk.sh`                                              | dev   | ☐      |
| 2 | Add a `pre-dev-services` dependency in the Makefile that runs the check            | dev   | ☐      |

### Phase D5 — Runbook (~30 min)

| # | Task                                                                                | Owner | Status |
|---|-------------------------------------------------------------------------------------|-------|--------|
| 1 | Write `docs/operations/disk-pressure-runbook.md`                                    | ops   | ☐      |
| 2 | Link the runbook URL from the alert annotations                                     | ops   | ☐      |
| 3 | On-call walks through it once during a non-incident                                 | ops   | ☐      |

**Total effort:** ~4 hours wall-clock. Best ordering: D1 first (visibility), D2 + D3 second (lockdown), D4 + D5 last (polish).

---

## 6. Definition of Done

Both environments satisfy *all* of:

1. ✅ `df -h /` is captured by Prometheus and visible in Grafana
2. ✅ At least one alert (warning) was successfully triggered and routed in a test
3. ✅ NATS rejects new messages with its own `max_file_store` budget message (not the underlying disk-full error) — verified by temporarily lowering the cap and flooding a stream
4. ✅ Production: weekly prune timer is enabled (`systemctl is-enabled maagi-docker-prune.timer`)
5. ✅ Dev: `make dev-services` prints the reclaimable warning when over 10 GB
6. ✅ Runbook is linked from alert annotations and reviewed by on-call

---

## 7. Open Questions

1. **Single VPS vs HA NATS** — at the current resource envelope, single-node JetStream is the right call. If we ever cluster NATS we revisit storage planning.
2. **Backup volumes** — the proposal doesn't touch Postgres `pg_dump` retention. If automatic backups land on the same volume (currently they go to Garage S3) we add a cap there too.
3. **Image registry caching** — production VPS pulls images from `ghcr.io` on every deploy. Are we caching layers locally? If yes, that's another bounded growth source to add to Layer 1.

---

## 8. Cross-References

- `docs/operations/dlq-runbook.md` — P0 DLQ operational guide (related Prometheus alert lives in the same dashboard)
- `docs/operations/p5-lockdown-runbook.md` — pattern for operator-gated production changes
- `docs/operations/server-reboot-runbook.md` — sibling runbook for reboot recovery
- `memory/project_prod_resource_envelope.md` — the 4 vCPU / 8 GB RAM constraint that drives sizing
- `configs/deployment/README.md` — VPS deployment overview
- `configs/events/event_streams.json` — per-stream caps that already exist
