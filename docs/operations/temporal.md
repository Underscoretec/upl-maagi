# Temporal.io — Operator Runbook

**Last updated:** 2026-06-09

Architecture: [docs/architecture/temporal-workflow-orchestration.md](../architecture/temporal-workflow-orchestration.md) — the single design reference. Read it before changing any of the rollout phases or gate ordering below.

Implementation plan: [docs/implementation/agency/workflows/temporal-io-pilot/](../implementation/agency/workflows/temporal-io-pilot/IMPLEMENTATION_PLAN.md)
Proposals (all under `docs/proposals/agency/workflows/temporal/`):
[integration](../proposals/agency/workflows/temporal/integration.md) · [multi-tenancy](../proposals/agency/workflows/temporal/multi-tenancy.md) · [roadmap](../proposals/agency/workflows/temporal/roadmap.md) · [PMS architecture](../proposals/agency/workflows/temporal/pms-architecture-ddd-nats-jetstream-temporal.md)

> **CLI note.** `tctl` was removed from `temporalio/admin-tools:1.31.0+`. Every operator command in this runbook uses the new `temporal` CLI. The Temporal server image (`temporalio/server`) is minimal — no CLI ships with it, so all commands run from a one-shot `admin-tools` sidecar joined to the same Docker network as the server. The dev Makefile (`make temporal-status`, `make temporal-bootstrap`) follows the same pattern.

> **Where to run each command.** Every shell block in this runbook is prefixed with a host tag — `[App Server]`, `[DB Server]`, or `[any laptop]` — indicating which host the command is meant for. Production has **no PostgreSQL client on either host**; all `psql` invocations route through `docker exec maagi-postgres ...` on the DB Server. The dev environment runs everything on a single laptop with Podman, so the tags don't apply; use the `make` shortcuts there instead.

---

## Topology recap

- **App Server**: `temporal` (server, all 4 services in one process), `temporal-ui` (Web UI behind Traefik), `temporal-schema` (one-shot init container).
- **DB Server**: PostgreSQL hosts two new databases: `temporal` (workflow event history) and `temporal_visibility` (search index).
- **Network**: gRPC (`temporal:7233`) is internal-only on the compose network. Web UI (`temporal.maagi.app`) is the only public surface, behind basicAuth.
- **Worker**: co-located in the API binary (`maagi-api`) on the App Server. No separate `cmd/worker/main.go` binary in Phase 0.

---

## Web UI access

**URL**

| Env | URL | Auth |
|---|---|---|
| Dev | http://localhost:8088 | none |
| Prod | https://temporal.maagi.app | basicAuth via Traefik (`temporal-auth` middleware) |

**Prod credentials** are NOT committed in cleartext. The `temporal-auth` basicAuth block lives in `configs/deployment/traefik/dynamic/middlewares.yml.tpl` with a `${TEMPORAL_AUTH_USERS}` placeholder; the deploy workflow renders it server-side using the GHA secret `TEMPORAL_AUTH_USERS`. Traefik's file provider hot-reloads the resulting `middlewares.yml` — no Traefik restart needed.

**To rotate** (works for first-time setup too):

```bash
# [any laptop] — generate a fresh htpasswd entry. bcrypt (-B) preferred
# over the legacy apr1 hash for new credentials.
htpasswd -nbB ops <strong-password>
# → ops:$2y$05$JdK0...

# Paste the whole `ops:$2y$...` line into:
# GitHub → Settings → Secrets and variables → Actions → New / update
#   repository secret → Name: TEMPORAL_AUTH_USERS, Value: <paste>
# Then re-run the "Deploy to Production (Hetzner AMD64 - 2 Servers)"
# workflow. The render step fails fast if the secret is unset.
```

The static file `configs/deployment/traefik/dynamic/middlewares.yml` retains the placeholder hash for legacy single-server workflows; the Hetzner production workflow uses the `.tpl` path and overwrites whatever was in `middlewares.yml` on the App Server with the rendered version.

**What to look at first when investigating a stuck flow**

1. Web UI → Workflows tab → filter by status `Running`. Sort by start time.
2. Click into a workflow → Event History tab. Look for the most recent `ActivityTaskFailed` or `WorkflowTaskFailed`.
3. If the failure is a domain error (e.g. `ErrLeaseFirstPaymentNotCollected`), check the matching DB state via `docker exec maagi-postgres psql -U maagi_user -d maagi_db` on the DB Server.
4. If the failure is a worker error (panic, deserialization), check `maagi-api` logs around the failure timestamp.

---

## Common operations

All CLI commands below use a one-shot `admin-tools` sidecar joined to the same network as the running server. The server image has no CLI of its own. Anywhere you see `<NETWORK>` substitute the actual Docker network name:

| Env | Network |
|---|---|
| Dev | `maagi-network-dev` (use `podman run` instead of `docker run`) |
| Prod | `maagi-network` |

To save typing, the dev Makefile wraps these as `make temporal-status` and `make temporal-bootstrap`.

### Read workflow event history

```bash
docker run --rm --network <NETWORK> temporalio/admin-tools:1.31.0 \
  temporal workflow show -w <workflow-id> --address temporal:7233
```

Workflow IDs for the lease activation pilot follow the pattern `lease-activation:<lease-id>`.

For a one-line summary (status, start time, last event) use `describe` instead of `show`:

```bash
docker run --rm --network <NETWORK> temporalio/admin-tools:1.31.0 \
  temporal workflow describe -w <workflow-id> --address temporal:7233
```

### List recent workflows

```bash
docker run --rm --network <NETWORK> temporalio/admin-tools:1.31.0 \
  temporal workflow list --address temporal:7233 \
  --query "WorkflowType='ActivationWorkflow' AND StartTime > '2026-06-01T00:00:00Z'"
```

### Signal a workflow

```bash
docker run --rm --network <NETWORK> temporalio/admin-tools:1.31.0 \
  temporal workflow signal -w lease-activation:<lease-id> \
  --name <signal-name> --input '<json-payload>' \
  --address temporal:7233
```

### Cancel a workflow

```bash
docker run --rm --network <NETWORK> temporalio/admin-tools:1.31.0 \
  temporal workflow cancel -w lease-activation:<lease-id> \
  --address temporal:7233
```

Cancellation is cooperative — the workflow runs its cancellation handler if defined. Use `temporal workflow terminate` for hard stop (data lost in flight).

### Reset a workflow (replay from a specific event)

Useful when a workflow has accumulated bad state from a buggy activity. Reset to before the bad event; Temporal replays history from that point.

```bash
docker run --rm --network <NETWORK> temporalio/admin-tools:1.31.0 \
  temporal workflow reset -w lease-activation:<lease-id> \
  --event-id <event-id> --reason "<why you're resetting>" \
  --address temporal:7233
```

`--event-id` comes from the Web UI's Event History tab (the integer in the leftmost column).

### Check cluster + namespace health

```bash
docker run --rm --network <NETWORK> temporalio/admin-tools:1.31.0 \
  temporal operator cluster health --address temporal:7233

docker run --rm --network <NETWORK> temporalio/admin-tools:1.31.0 \
  temporal operator namespace describe -n default --address temporal:7233
```

Or in dev: `make temporal-status`.

---

## First-time prod deploy

This is a one-shot bootstrap per environment. Once done, normal deploys (image bumps, app code changes) just rebuild and roll the blue/green slot — no extra steps. Run the steps in order; each block lists its target host.

```bash
# ─── 1. Grant CREATEDB to the app DB user ──────────────────────────────
# [DB Server] — runs psql inside the maagi-postgres container (no host
# psql is installed). Without CREATEDB, the temporal-schema init
# container can't create the `temporal` + `temporal_visibility` databases.
# The postgres superuser is whatever was set in docker-compose.production-db.yml
# (POSTGRES_USER on the postgres image — defaults to `postgres`).
docker exec maagi-postgres psql -U postgres -d postgres \
  -c "ALTER USER maagi_user WITH CREATEDB;"
```

```bash
# ─── 2. Set the temporal-ui basicAuth credentials ──────────────────────
# [any laptop] — generate the hash locally, then store it in the GHA
# secret TEMPORAL_AUTH_USERS (see "Web UI access" above for the full
# procedure). The deploy workflow envsubst's the secret into
# middlewares.yml server-side; nothing committed in cleartext. Re-run
# the deploy workflow afterwards so Traefik picks up the new file.
htpasswd -nbB ops <strong-password>
```

```bash
# ─── 3. Bring infra up if not already running ──────────────────────────
# [App Server] — Vault, Vault-unseal, Traefik, Redis, NATS, OCR,
# observability. Idempotent; skip if `docker ps` already shows them.
docker compose -f docker-compose.production-infra.yml up -d
```

```bash
# ─── 4. Roll a slot ────────────────────────────────────────────────────
# [App Server] — temporal-schema init runs first (creates DBs +
# migrations against the DB Server over the private network), then
# temporal server starts, then UI starts after server reports healthy.
SLOT=blue docker compose -f docker-compose.production-app.yml -p maagi-blue up -d
```

```bash
# ─── 5. Register the default namespace ─────────────────────────────────
# [App Server] — chicken-egg with the schema init container (namespace
# registration is an RPC against the live server, not a DB op). Prod
# hosts don't ship the project Makefile — use the ops script.
bash /opt/maagi/scripts/ops/temporal-prod.sh bootstrap
```

```bash
# ─── 6. Smoke ──────────────────────────────────────────────────────────
# [App Server] — cluster health + namespace describe.
bash /opt/maagi/scripts/ops/temporal-prod.sh status

# [any laptop] — UI reachable behind basicAuth.
curl -u ops:<password> https://temporal.maagi.app/ -o /dev/null -w "%{http_code}\n"
```

```bash
# ─── 7. Pilot tenant opt-in ────────────────────────────────────────────
# [any laptop] — system-admin token required (PATCH /:id/feature-flags
# is gated behind the platform-admin route group). Flip the flag for
# ONE tenant (KCRA), then watch the Web UI for the first
# rental.lease.activated workflow to materialise.
curl -X PATCH "https://api.maagi.app/api/v1/tenants/<tenant-id>/feature-flags" \
  -H "Authorization: Bearer <system-admin-token>" \
  -H "Content-Type: application/json" \
  -d '{"temporal_enabled": true}'
```

---

## Upgrade procedure

The `temporal-schema` init container runs `temporal-sql-tool update-schema` on every deploy; schema migrations are idempotent. Procedure:

1. Bump image tags in `docker-compose.production-app.yml`:
   - `temporalio/admin-tools:<new-version>`
   - `temporalio/server:<new-version>`
   - `temporalio/ui:<new-version>` (UI versions are independent — check compatibility matrix at https://docs.temporal.io/clusters)
2. Verify locally first: bump dev (`docker-compose.dev.yml`), `make temporal-reset && make temporal-start && make temporal-bootstrap`. Confirm `make temporal-status` returns OK and existing dev workflows still run.
3. Deploy to prod. The `temporal-schema` init container runs first; it executes `update-schema` against both `temporal` and `temporal_visibility` databases. Schema migrations are forward-only and idempotent.
4. Monitor the alert rules in `configs/monitoring/alerts.yml` for 30 minutes post-deploy (`TemporalPersistenceFailures`, `TemporalWorkerStarvation`).

**Watch for breaking-change releases** — Temporal 1.x is API-stable but occasional minor versions deprecate dynamic config keys (and as of 1.31, `tctl` is gone — every operator script needs the `temporal` CLI). Read the upstream changelog before bumping by more than 2 minor versions.

---

## Rollback procedure

If a deploy goes wrong AND no schema migration ran (e.g. broken workflow code, not a Temporal version bump):

```bash
# [any laptop] — revert the image tag in compose, push, let CI redeploy.
git revert <bad-commit> && git push
```

```bash
# [App Server] — or, faster, restart the current slot's temporal pair
# without waiting for CI (image already pulled).
SLOT=<slot> docker compose -f docker-compose.production-app.yml -p maagi-<slot> up -d temporal temporal-ui
```

If a deploy ran a schema migration AND you need to downgrade Temporal versions:

```bash
# [App Server] — schema downgrade. Only do this if absolutely necessary;
# can lose unflushed workflow state. Coordinate with ops first. SQL_HOST
# is the DB Server's private IP (same value as DB_HOST in /opt/maagi/.env).
docker run --rm \
  -e SQL_PLUGIN=postgres12_pgx \
  -e SQL_HOST="$(grep ^DB_HOST /opt/maagi/.env | cut -d= -f2)" \
  -e SQL_USER=maagi_user \
  -e SQL_PASSWORD="$(grep ^POSTGRES_PASSWORD /opt/maagi/.env | cut -d= -f2)" \
  temporalio/admin-tools:<old-version> \
  temporal-sql-tool --db temporal update-schema -version <previous-version>
```

In practice, Temporal's schema upgrades are designed to be backward-compatible within a minor-version range; you should rarely need to downgrade the schema itself.

---

## Disaster recovery

Temporal state lives entirely in PostgreSQL. The nightly backup at `docker/backup/backup.sh` covers `temporal` and `temporal_visibility` via the `BACKUP_DATABASES` env (`maagi_db,temporal,temporal_visibility`). Backups land in S3 (Garage) at `s3://<bucket>/backups/<dbname>_<timestamp>.sql.gz`.

**Restore procedure:**

```bash
# ─── 1. Drop and recreate the target databases ────────────────────────
# [DB Server] — no psql on host; route through the postgres container.
docker exec maagi-postgres psql -U maagi_user -d postgres \
  -c "DROP DATABASE IF EXISTS temporal;"
docker exec maagi-postgres psql -U maagi_user -d postgres \
  -c "DROP DATABASE IF EXISTS temporal_visibility;"
docker exec maagi-postgres psql -U maagi_user -d postgres \
  -c "CREATE DATABASE temporal OWNER maagi_user;"
docker exec maagi-postgres psql -U maagi_user -d postgres \
  -c "CREATE DATABASE temporal_visibility OWNER maagi_user;"
```

```bash
# ─── 2. Restore from S3 ────────────────────────────────────────────────
# [DB Server] — stream the gz dump through gunzip into psql inside the
# postgres container. `aws` runs on the host (mc / s3cmd work too).
aws s3 cp s3://<bucket>/backups/temporal_<timestamp>.sql.gz - | gunzip | \
  docker exec -i maagi-postgres psql -U maagi_user -d temporal

aws s3 cp s3://<bucket>/backups/temporal_visibility_<timestamp>.sql.gz - | gunzip | \
  docker exec -i maagi-postgres psql -U maagi_user -d temporal_visibility
```

```bash
# ─── 3. Restart the Temporal server ────────────────────────────────────
# [App Server] — schema-init container will no-op since schema matches
# the backed-up version.
SLOT=<slot> docker compose -f docker-compose.production-app.yml -p maagi-<slot> up -d temporal temporal-ui
```

```bash
# ─── 4. Verify ─────────────────────────────────────────────────────────
# [App Server]
bash /opt/maagi/scripts/ops/temporal-prod.sh status
```

**RPO**: 24h (nightly pg_dump). **RTO**: ~15 minutes (size-dependent; KCRA pilot scale is tiny).

In-flight workflows at the time of the backup will resume from their last persisted event. Workflows that started AFTER the backup are lost — operators need to manually re-create them or rely on the Workflow Starter Consumer's JetStream redelivery (if the trigger event is still in the stream's retention window — currently 24-48h).

---

## Monitoring follow-ups (Phase 0 stretch)

The alert rules at `configs/monitoring/alerts.yml` (`TemporalWorkerStarvation`, `TemporalPersistenceFailures`, `TemporalBackpressure`) are defined but **not yet wired into an active alerting pipeline**. To activate:

- Mimir's ruler API: load the file via `mimirtool rules sync` (see Mimir docs)
- OR: Grafana managed alerts — import the rule group via Grafana UI → Alerting → New rule → Import

Grafana dashboards from `temporalio/dashboards` are not yet imported. Suggested first three:
- Temporal Server (high-level latency + throughput)
- Persistence (DB-layer health)
- Worker (task queue + activity latency)

Both follow-ups are tracked as Phase 0.B.3 stretch in the implementation plan.

---

## Rollout phases (cluster-wide model)

> Replaces the earlier per-tenant "KCRA pilot" framing. KCRA is a dev-only test tenant; the production rollout doesn't pivot on a single tenant flag. See [architecture doc §9](../architecture/temporal-workflow-orchestration.md#9-rollout-plan) for the full rationale.

### Phase A — Deploy infra with global kill switch ON

```bash
# [App Server] — set the cluster-wide kill switch BEFORE bringing the API up
echo "TEMPORAL_GLOBAL_DISABLED=true" >> /opt/maagi/.env

# [App Server] — first-time deploy (see "First-time prod deploy" above)
docker compose -f docker-compose.production-infra.yml up -d
SLOT=blue docker compose -f docker-compose.production-app.yml -p maagi-blue up -d
bash /opt/maagi/scripts/ops/temporal-prod.sh bootstrap
bash /opt/maagi/scripts/ops/temporal-prod.sh status
```

What's running: Temporal server, Web UI behind Traefik basicAuth, in-process worker on `maagi-api`, all task queues registered (lease-activation / heartbeat / payment-cycle / owner-statement), namespace + `TenantId` search attribute bootstrapped. **No workflows fire** for any tenant because the global kill switch is engaged.

Exit criteria: Web UI reachable; `temporal-prod.sh status` green; no warnings in `maagi-api` logs about Temporal initialisation.

### Phase B — Synthetic heartbeat live (~1 week observation)

The `HeartbeatWorkflow` runs unconditionally — the global kill switch only gates the Workflow Starter Consumer, not Schedule-triggered workflows. So as soon as Phase A is complete, the `heartbeat` Schedule (registered by the API at startup) fires hourly.

Verify the Schedule + recent runs from the Web UI:

```
https://temporal.maagi.app/namespaces/default/schedules → click "heartbeat"
```

The "Recent Workflows" list shows green completions every hour. The `TemporalHeartbeatStalled` alert (in `configs/monitoring/alerts.yml`) fires if no completion is observed for >90 minutes.

Exit criteria: 7×24=168 consecutive completions with no alert. Validates the full chain in prod (Schedule → worker → activity → Postgres) without any tenant-data side effects.

### Phase C — Cluster-wide enable (kill switch OFF)

```bash
# [App Server] — flip the kill switch off; redeploy the API slot
sed -i 's/^TEMPORAL_GLOBAL_DISABLED=true/TEMPORAL_GLOBAL_DISABLED=false/' /opt/maagi/.env
SLOT=$(cat /opt/maagi/active-slot 2>/dev/null || echo blue)
docker compose --env-file /opt/maagi/.env -f /opt/maagi/docker-compose.production-app.yml -p maagi-${SLOT} up -d maagi-api
```

What's running: every tenant's lease.activated / payment.scheduled / payment.received events now flow through the Workflow Starter Consumer. Per-tenant `temporal_enabled` flag is **default ON** (`true`) — see migration `20260609133526_flip_temporal_enabled_default.sql`. The workflow's activities are still observation-only (Phase-0 stubs); the legacy fire-and-forget handlers continue to do the actual work in parallel.

Verify:

```
https://temporal.maagi.app/namespaces/default/workflows?query=TenantId%3D%22<tenant-id>%22
```

You should see workflows materialising for every event the tenant generates. Filter by `TenantId="<id>"` to scope.

Exit criteria: 4 weeks of clean operation. Every event seen by the legacy handlers is also seen by a workflow. No double-effects (the workflow's no-op stubs log "no-op (parallel handler covers)" while the handler logs "did the work").

### Phase D — Per-workflow cutover

For each workflow, replace its activity stubs with calls to the real services AND add a `skip-if-temporal-on` guard to the corresponding legacy handler. Order recommended in the architecture doc:

1. **ActivationWorkflow** first — smallest scope, already running in shadow mode
2. **HeartbeatWorkflow** — already cutover by definition (no legacy equivalent)
3. **StatementWorkflow** — monthly cadence means each cutover has a long observation window before the next firing
4. **PaymentCycleWorkflow** — most state, longest-running, most consequential if it misbehaves

Cutover commit = activity stub → real service call + legacy-handler guard, deployed in one slot. Reversible: re-deploy with the guard removed and the legacy handler resumes authority.

---

## Per-tenant opt-out (gate 3)

The `temporal_enabled` tenant-settings flag (now default **true**) is the per-tenant opt-OUT — flip to false to fall back to legacy handlers for a single tenant without affecting others.

```bash
# [any laptop] — opt a specific tenant OUT (back to legacy handlers)
curl -X PATCH "https://api.maagi.app/api/v1/tenants/<tenant-id>/feature-flags" \
  -H "Authorization: Bearer <system-admin-token>" \
  -H "Content-Type: application/json" \
  -d '{"temporal_enabled": false}'
```

In-flight workflows for that tenant continue to completion; no new workflows start. The flag-provider cache TTL is 15 seconds, so the change takes effect within 15s of the API call.

```bash
# [any laptop] — re-enable
curl -X PATCH "https://api.maagi.app/api/v1/tenants/<tenant-id>/feature-flags" \
  -H "Authorization: Bearer <system-admin-token>" \
  -H "Content-Type: application/json" \
  -d '{"temporal_enabled": true}'
```

## Emergency: global kill switch (gate 1)

Mute the entire cluster in one redeploy:

```bash
# [App Server] — engage
sed -i 's/^TEMPORAL_GLOBAL_DISABLED=false/TEMPORAL_GLOBAL_DISABLED=true/' /opt/maagi/.env
SLOT=$(cat /opt/maagi/active-slot 2>/dev/null || echo blue)
docker compose --env-file /opt/maagi/.env -f /opt/maagi/docker-compose.production-app.yml -p maagi-${SLOT} up -d maagi-api
```

The `envKillSwitch` reads the env var on every event — no API restart needed beyond the redeploy that picks up the new `.env`. Legacy handlers continue to do the work. The heartbeat keeps firing (Schedules bypass the starter), so monitoring stays meaningful.

To disengage, flip the value back to `false` and re-deploy.

---

## Common failure modes

### Worker starvation
**Symptom**: `TemporalWorkerStarvation` alert firing; `temporal workflow describe` shows tasks queued but not picked up.
**Cause**: `maagi-api` is down, not running the worker, or task queue name mismatch.
**Fix**: Verify `maagi-api` is healthy; check logs for `Started Worker Namespace default TaskQueue lease-activation-task-queue`; verify `TEMPORAL_ENABLED=true` env on the API container.

### Persistence failures
**Symptom**: `TemporalPersistenceFailures` alert critical; workflows pause.
**Cause**: DB Server unreachable, Postgres connection limit hit, schema corruption.
**Fix**: All commands [DB Server]:
  - Container health: `docker exec maagi-postgres pg_isready -U maagi_user`
  - Connection saturation: `docker exec maagi-postgres psql -U maagi_user -d postgres -c "SELECT count(*) FROM pg_stat_activity"` and compare to `SHOW max_connections;` in the same psql session.
  - If schema corruption: restore from backup (see Disaster recovery above).

### Determinism violation
**Symptom**: Worker logs `non-deterministic workflow detected` and the affected workflow shows `WorkflowTaskFailed` repeatedly.
**Cause**: Workflow code called `time.Now()`/`rand`/external API directly (must use `workflow.Now(ctx)` / `workflow.SideEffect` / activities).
**Fix**: Identify the offending workflow file. Wrap the non-deterministic call. Use `workflow.GetVersion` to gate the fix so existing in-flight workflows continue with the old branch. Document the change in `internal/workflows/VERSIONING.md`.

### Backpressure
**Symptom**: `TemporalBackpressure` warning; activity latency rising.
**Cause**: Worker overloaded — too many concurrent activities for the API container's resources.
**Fix**: Short-term: lower `MaxConcurrentActivityExecutionSize` in `cmd/api/bootstrap/modules/temporal.go`. Long-term: split workers into a sidecar binary (proposal §3 Option B).

### Heartbeat stalled

**Symptom**: `TemporalHeartbeatStalled` alert firing; the synthetic `HeartbeatWorkflow` hasn't completed for >90 minutes.
**Cause**: One of the chain links is down — most commonly `maagi-api` (the in-process worker) or the Temporal server.
**Fix**:
  1. [App Server] `docker ps --filter name=maagi-api-` — slot up?
  2. [App Server] `bash /opt/maagi/scripts/ops/temporal-prod.sh status` — server reachable, namespace OK?
  3. Web UI → Schedules → `heartbeat` — present? "Recent Workflows" showing recent attempts?
  4. Web UI → Workers — is the `temporal-heartbeat-task-queue` worker connected?
  5. If everything's green and the heartbeat is firing but the metric isn't incrementing, the issue is in `cmd/api/bootstrap/modules/temporal.go::OnHeartbeat` — check API logs around the heartbeat tick times.

### Flag flip didn't take effect
**Symptom**: PATCHed `temporal_enabled=true` but the Workflow Starter Consumer still skips events for the tenant.
**Cause**: The flag provider has a 15-second TTL cache (`cmd/api/bootstrap/modules/temporal.go:tenantFlagProvider.ttl`). New value is visible after the cache expires.
**Fix**: Wait 15 seconds, retry. If still not firing, check the starter's logs for `workflow-starter: flag lookup failed` (would indicate the RLS-scoped lookup in `IsTemporalEnabled` is erroring — see the F-fix that added `RunInBackgroundRLSContext` wrapping).
