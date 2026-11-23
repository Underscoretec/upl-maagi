# Production Resilience Improvements

## Context

The current 2-server Hetzner deployment (App Server + DB Server) has several fragility points exposed during the initial blue-green deployment rollout (March 2026). Multiple incidents required manual intervention to restore production:

- **DB volume name mismatch**: Docker Compose hyphen/underscore normalization created an empty volume on reboot, causing total data loss until manual recovery from the original volume.
- **Stale DB connections**: After postgres restarts, the app holds dead connections in its pool, returning empty/zero data. Requires manual app restart.
- **Vault credential expiry**: Dynamic DB credentials expire during downtime. Lease renewal fails and fresh credential generation returns 500. Requires manual restart.
- **Deploy failures leave partial state**: A mid-deploy failure (missing files, build error) can leave postgres down with no automatic rollback.

---

## Improvement 1: App-Level DB Connection Resilience

**Priority**: High (most frequent issue)
**Effort**: Small (code change)

### Problem
The Go app's `database/sql` connection pool holds stale connections after postgres restarts. Health checks pass (`/health` returns 200) but all DB queries fail silently.

### Solution
1. **Connection pool health checks**: Configure `ConnMaxLifetime`, `ConnMaxIdleTime`, and `ConnMaxOpenConns` to cycle connections regularly.
2. **Deep health check endpoint**: Add `/health/ready` that executes `SELECT 1` against the DB. Wire Docker's `HEALTHCHECK` to use this endpoint instead of the basic `/health`.
3. **Auto-restart on unhealthy**: Docker Compose `restart: unless-stopped` already handles container restarts, but the container must first be marked unhealthy. The deep health check enables this.

### Files to Change
- `cmd/api/main.go` — DB pool configuration
- `internal/shared/infrastructure/database/` — Connection pool settings
- `docker-compose.production-app.yml` — HEALTHCHECK using `/health/ready`
- Backend health handler — Add `/health/ready` with DB ping

### Acceptance Criteria
- App auto-recovers within 60s of postgres coming back online
- No manual restart needed after DB server reboot

---

## Improvement 2: Deploy Rollback on Failure

**Priority**: High (prevents production outages during deploys)
**Effort**: Medium (workflow changes)

### Problem
The deploy workflow has no rollback. If any step fails (missing files, build error, migration failure), services may be left in a broken state. The DB deploy is especially risky — it can restart postgres into an empty volume.

### Solution
1. **DB deploy safety**: Never recreate the postgres container unless explicitly requested. Use `up -d --no-recreate` for postgres by default. Only the backup sidecar should be rebuilt.
2. **Pre-deploy snapshot**: Before any DB compose changes, record the current state (running containers, volume names, image digests).
3. **Automatic rollback**: If any step in deploy-app fails after the new slot is started but before traffic switch, automatically stop the new slot. The old slot remains untouched.
4. **Traffic switch rollback**: If the health check after traffic switch fails, automatically revert the Traefik routing config to the previous slot.

### Files to Change
- `.github/workflows/deploy-production-hetzner.yml` — Add rollback steps, split DB deploy into safe stages
- `scripts/deploy-blue-green.sh` — Add rollback function

### Acceptance Criteria
- Failed deploy leaves production running on the previous slot
- DB server deploy never recreates postgres unless forced
- Traffic switch automatically reverts on health check failure

---

## Improvement 3: Service Watchdog and Alerting

**Priority**: Medium (reduces MTTR for unexpected failures)
**Effort**: Medium (new service + alerting integration)

### Problem
When services fail silently (Vault credential expiry, postgres OOM, network issues), there's no notification. Issues are only discovered when users report problems.

### Solution
1. **Watchdog script**: A lightweight script (run via systemd timer or cron every 2 minutes) on each server that:
   - Checks all expected containers are running and healthy
   - Verifies DB connectivity (pg_isready)
   - Verifies app responds to deep health check
   - Attempts auto-restart of unhealthy services (up to 2 retries)
   - Sends alert if auto-recovery fails

2. **Alerting channels**:
   - Slack webhook for immediate notifications
   - Email fallback for critical failures (DB down, all retries exhausted)

3. **Vault credential pre-renewal**: Monitor Vault lease TTL and trigger renewal before expiry, not after.

> **Update (2026-09-27) — this improvement is NOT sufficient; the incident recurred.**
> The app + River flooded the logs with `password authentication failed for user
> "v-approle-maagi-ap-…-1788750050" … has an expired password` (River's
> `producer: Error fetching jobs`, ~1×/sec). Root cause is **app-side, not
> watchdog-side**: the pgx pools capture the Vault DSN **once at startup** and never
> re-fetch the credential when the lease expires. `NewRiverPool` and the main app
> pool both do `pgxpool.ParseConfig(dsn)` with a static password — there is no
> `BeforeConnect` hook to re-resolve the current Vault credential, and no
> `MaxConnLifetime` short enough to force connections to cycle before the lease TTL.
> Watchdog-level pre-renewal cannot help once `max_ttl` is reached and Vault must
> mint a *new* role. **The real fix (tracked below as Improvement 5) is per-connection
> credential refresh in the pool config.**
> _Immediate remediation:_ `docker restart maagi-api-blue` (re-fetches a fresh
> credential) and run `scripts/cleanup-vault-roles.sh --apply` to drop the accumulated
> expired roles.

### Files to Create
- `scripts/watchdog.sh` — Health check and auto-recovery script
- `configs/deployment/watchdog.service` — Systemd unit file
- `configs/deployment/watchdog.timer` — Systemd timer (every 2 min)

### Acceptance Criteria
- Alert within 5 minutes of any service failure
- Auto-recovery for transient failures (container crash, stale connections)
- Vault credentials renewed proactively before expiry

---

## Improvement 4: Vault Dynamic Credential Cleanup

**Priority**: Low (cosmetic, prevents role bloat)
**Effort**: Small

### Problem
Vault creates a new PostgreSQL role for every credential lease. Expired roles accumulate (100+ observed in production). While they don't cause functional issues, they bloat `pg_roles` and make troubleshooting harder.

### Solution
1. **Vault TTL tuning**: Reduce default lease TTL and max TTL so roles expire and get cleaned up sooner.
2. **Periodic cleanup job**: Add a cron job or script that drops expired `v-approle-*` roles from PostgreSQL.
3. **Vault revocation**: Ensure Vault's lease revocation actually drops the PG role (verify the database secrets engine config).

### Files to Change
- Vault database secrets engine config (role TTL settings)
- `scripts/cleanup-vault-roles.sh` — cleanup script

> **Update (2026-09-27):** `cleanup-vault-roles.sh` originally shelled out to a
> **host `psql`**, which prod/dev servers don't have (postgres runs in a
> docker/podman container). It now **auto-detects a running postgres container**
> (`maagi-postgres` → `maagi-postgres-dev` → any running `*postgres*`) and runs
> psql *inside* it over the local socket, connecting as the container's
> `POSTGRES_USER` superuser; it falls back to host psql when `USE_LOCAL_PSQL=1` or
> no container is found. Also fixed a subshell bug where the piped
> `while` loop reported `dropped=0 failed=0` regardless of what it dropped.

---

## Improvement 5: App-Side Vault Credential Refresh (the real fix for #3's recurrence)

**Priority**: High (recurring production outage)
**Effort**: Small–Medium (pool config change)

### Problem
Every pgx pool (`internal/shared/infrastructure/database` main pool and
`financial/infrastructure/jobs.NewRiverPool`) is built from a Vault DSN captured
once at startup. When the dynamic credential's lease expires, `pgxpool` cannot open
new connections and every worker (notably River's `producer`) fails auth in a tight
retry loop until the process is restarted.

### Solution
1. **`BeforeConnect` credential re-resolution**: set `pgxpool.Config.BeforeConnect`
   to read the *current* Vault credential (from the Vault Agent-rendered file / API)
   on each new physical connection, so a rotated credential is picked up without a
   restart.
2. **Bounded connection lifetime**: set `MaxConnLifetime` (and `MaxConnLifetimeJitter`)
   shorter than the Vault lease TTL so live connections recycle and re-auth *before*
   the credential dies — apply to BOTH the main pool and the River pool.
3. **Proactive lease renewal + re-fetch**: renew the lease up to `max_ttl`, then
   fetch a fresh credential; the `BeforeConnect` hook makes new connections adopt it.

### Files to Change
- `internal/shared/infrastructure/database/` — main pool `BeforeConnect` + lifetimes
- `internal/modules/financial/infrastructure/jobs/river_runtime.go` — same on the
  dedicated River pool (`NewRiverPool`)
- Vault Agent / credential source wiring (so `BeforeConnect` has a fresh value to read)

### Acceptance Criteria
- A Vault credential rotation/expiry no longer requires an app restart
- River's `producer` recovers automatically after a lease roll

---

## Implementation Order

| # | Improvement | Priority | Effort | Dependency |
|---|------------|----------|--------|------------|
| 1 | DB connection resilience | High | Small | None |
| 2 | Deploy rollback | High | Medium | None |
| 3 | Service watchdog + alerting | Medium | Medium | Slack webhook config |
| 4 | Vault role cleanup | Low | Small | None |
| 5 | App-side Vault credential refresh | **High** | Small–Medium | None |

Improvements 1 and 2 can be done in parallel. Improvement 3 depends on deciding alerting channels. Improvement 4 is standalone cleanup. **Improvement 5 is the actual remediation for the recurring Vault-expiry outage — watchdog pre-renewal (3) is a mitigation, not a fix.**

---

## Reference: Incidents That Motivated This Plan

| Date | Incident | Root Cause | Recovery |
|------|----------|------------|----------|
| 2026-03-23 | DB data loss on reboot | Volume name normalization | Manual volume copy |
| 2026-03-23 | App returning zeros after DB recovery | Stale connection pool | Manual app restart |
| 2026-03-23 | Vault credential failure | Lease expired during downtime | Manual app restart |
| 2026-03-23 | Deploy failure — missing backup files | Workflow didn't copy docker/backup/ | Workflow fix |
| 2026-03-21 | Multiple deploy failures | .env parsing, network, Vault DNS | 10+ workflow fixes |
| 2026-09-27 | App + River auth-fail flood (`expired password` for `v-approle-…`) | pgx pools (main + River) capture the Vault DSN once at startup; no per-connection credential refresh, so a lease expiry kills all new connections | Manual `docker restart maagi-api-blue` + `cleanup-vault-roles.sh --apply`; permanent fix tracked as Improvement 5 |
