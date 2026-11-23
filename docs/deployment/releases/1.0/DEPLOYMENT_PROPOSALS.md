# Production Deployment Improvement Proposals

**Date:** 2026-03-22
**Status:** Draft — Awaiting Decision
**Budget Constraint:** 2 Hetzner Cloud servers (current allocation)

### Version History

| Version | Date | Changes |
|---------|------|---------|
| 0.1 | 2026-03-22 | Initial draft with 3 proposals (A: Component-Scoped, B: Blue-Green, C: k3s) |
| 0.2 | 2026-03-22 | Corrected to actual Hetzner 2-server architecture; added server attribution |
| 0.3 | 2026-03-22 | Added: server reboot behavior, credential flow diagram, transition plan for blue-green, container placement optimization, RLS/Vault dynamic credentials impact on migrations |
| 0.4 | 2026-03-22 | Added: critical path mitigations, retention window details, deploy sequencing with visual review, local dev testing of migration container |

---

## Current Production Architecture

### 2-Server Topology (Hetzner Cloud, AMD64)

```
┌──────────────────────────────────────────┐     ┌──────────────────────────────┐
│  App Server (Server 1)                   │     │  DB Server (Server 2)        │
│                                          │     │                              │
│  ┌─ Routing ──────────────────────────┐  │     │  ┌─ Secrets ──────────────┐  │
│  │  Traefik v3.6 (TLS, Let's Encrypt) │  │     │  │  Vault Agent           │  │
│  └────────────────────────────────────┘  │     │  │  (AppRole → App Vault) │  │
│                                          │     │  └────────────────────────┘  │
│  ┌─ Application ──────────────────────┐  │     │                              │
│  │  maagi-api (Backend + Migrations)  │  │     │  ┌─ Database ─────────────┐  │
│  │  maagi-frontend (Vue/nginx)        │──────────│  PostgreSQL 17          │  │
│  │  maagi-frontend-final (Vue/nginx)  │  │  ▲  │  │  (private network)     │  │
│  └────────────────────────────────────┘  │  │  │  └────────────────────────┘  │
│                                          │  │  │                              │
│  ┌─ Infrastructure ───────────────────┐  │  │  │  ┌─ Backups ──────────────┐  │
│  │  Redis 7    (cache)                │  │  │  │  │  postgres-backup-s3    │  │
│  │  NATS 2     (events/JetStream)     │  │  │  │  │  (Hetzner Obj Storage) │  │
│  │  Vault 1.21 (secrets, unsealer)    │  │  │  │  └────────────────────────┘  │
│  └────────────────────────────────────┘  │  │  │                              │
│                                          │  │  └──────────────────────────────┘
│  ┌─ Observability ────────────────────┐  │  │
│  │  LGTM (Grafana/Loki/Tempo/Mimir)  │  │  │  Hetzner Private Network
│  │  OTel Collector                    │  │  │
│  └────────────────────────────────────┘  │
│                                          │
└──────────────────────────────────────────┘
```

### Key Files

| File | Purpose |
|------|---------|
| `docker-compose.production-app.yml` | App Server compose — 11 services (Traefik, API, 2 Frontends, Redis, NATS, Vault, Vault-Unseal, LGTM, OTel) |
| `docker-compose.production-db.yml` | DB Server compose — 3 services (Vault Agent, PostgreSQL, Backup) |
| `.github/workflows/build-production-images.yml` | Auto-builds changed images on push to main → GHCR |
| `.github/workflows/deploy-production-hetzner.yml` | Manual deployment — supports `all`, `db-only`, `app-only` targets |

### Auth Flow

```
GitHub Actions OIDC → Vault JWT auth (on App Server)
  → Read deployment config (server IPs, credentials)
  → SSH via Tailscale VPN to both servers
```

---

## Identified Issues

| # | Issue | Impact | Root Cause | Server |
|---|-------|--------|------------|--------|
| 1 | **Every deployment risks downtime** | Users see 2-5 min of errors | `deploy-production-hetzner.yml` line 586: `docker compose down` on App Server tears down all 11 services before starting new ones | App |
| 2 | **Partial deployments fail** | Cannot deploy backend-only or frontend-only | Lines 573-575: all 3 app images are pulled unconditionally. If any pull fails (e.g., frontend image wasn't rebuilt because only backend changed), the whole deploy fails | App |
| 3 | **Unnecessary infra redeployment** | Risk to stateful services, wasted time | The `down` on line 586 stops Redis, NATS, Vault, and Observability even when only app code changed. These services then need to restart, unseal (Vault), and re-establish connections | App |
| 4 | **Migrations at startup block the API** | Extended cold-start; crash = extended downtime | `GooseStartupCoordinator` runs all pending Goose migrations synchronously before the API listens on `:8080`. Health check comment on line 709 acknowledges "cold start with migrations can take 30-60s". A failing migration keeps the API unhealthy indefinitely | App (runs migrations against DB Server) |

### Current Deployment Flow (`deploy-production-hetzner.yml`)

```
Manual trigger (workflow_dispatch)
  │
  ├─ Phase 1: DB Server (if target = all or db-only)
  │   → Tailscale + Vault OIDC auth
  │   → Copy compose + configs + scripts
  │   → Create .env + Vault Agent credentials
  │   → Start Vault Agent → render secrets
  │   → Start PostgreSQL → wait for ready
  │   → Pre-create RLS role (maagi_app)
  │   → Start backup service
  │   → Health check
  │
  └─ Phase 2: App Server (if target = all or app-only)
      → Tailscale + Vault OIDC auth
      → Copy compose + configs
      → Create .env from secrets
      → Login to GHCR
      → Pull ALL 3 app images (unconditional)    ← Issue #2
      → docker compose down                       ← Issue #1 + #3 (kills everything)
      → Start Redis, NATS, Vault + unseal
      → TLS cert setup
      → Start Traefik, API, Frontends             ← Issue #4 (API blocks on migrations)
      → Start Observability
      → Health checks (API retried 12× with 10s backoff = 2 min max wait)
      → On failure: down + up (same-image restart) ← Not a real rollback
```

**Observed downtime window:** 2-5 minutes per app deployment.

### Server Reboot Behavior

All containers on both servers use `restart: unless-stopped`. Docker daemon is enabled via systemd (`systemctl enable docker`). On reboot, Docker restarts all containers automatically — no custom systemd services or cron jobs exist.

#### App Server Reboot Recovery Chain

```
Power-on → systemd starts Docker daemon
  → All containers restart in dependency order:
     1. vault          (file storage, starts sealed)
     2. vault-unseal   (reads /root/.vault-unseal-keys, applies unseal keys)
     3. redis, nats    (no dependencies, start in parallel)
     4. traefik        (no dependencies, starts routing)
     5. maagi-api      (depends_on: redis HEALTHY + nats STARTED + vault HEALTHY)
        └─ Runs GooseStartupCoordinator (migrations) before listening
     6. maagi-frontend, maagi-frontend-final (depends_on: maagi-api HEALTHY)
     7. observability   (no dependencies)
     8. otel-collector  (depends_on: observability STARTED)

Expected recovery: 2-3 minutes from power-on to fully operational
```

**Critical path:** Vault unseal. The `vault-unseal` container reads unseal keys from `/root/.vault-unseal-keys` (host file, not in Compose). If this file is missing or keys are insufficient, Vault stays sealed and the API never starts (it depends on `vault: condition: service_healthy`).

#### DB Server Reboot Recovery Chain

```
Power-on → systemd starts Docker daemon
  → All containers restart:
     1. vault-agent    (AppRole auth to Vault on App Server via private network)
        └─ Renders /opt/maagi-db/secrets/db-secrets.env from Vault secrets
     2. postgres       (depends_on: vault-agent HEALTHY, sources secrets env file)
     3. backup         (depends_on: postgres HEALTHY + vault-agent HEALTHY)

Expected recovery: 1-2 minutes (assuming App Server is already up)
```

**Critical dependency:** Vault Agent on DB Server must reach Vault on App Server over the Hetzner private network. If the App Server hasn't finished its reboot (Vault still sealed), the DB Server's Vault Agent retries until it can authenticate. PostgreSQL waits for Vault Agent's healthcheck (`test -f /vault/secrets/db-secrets.env`), so it won't start with stale or missing credentials.

#### Simultaneous Reboot (Both Servers)

If both servers reboot at the same time (e.g., Hetzner maintenance):

1. App Server: Vault starts sealed → `vault-unseal` unseals → Redis/NATS ready → API waits for migrations
2. DB Server: Vault Agent retries Vault connection → eventually connects after App Server Vault is unsealed → renders secrets → PostgreSQL starts
3. API on App Server: migrations run against PostgreSQL on DB Server (which may not be ready yet) → retries via `GooseStartupCoordinator` retry logic (3 attempts)
4. If PostgreSQL is ready before API exhausts retries: system recovers automatically
5. If not: API fails health check, Docker restarts it (`unless-stopped`), next attempt succeeds

**Risk:** Race condition on simultaneous reboot. The current retry logic (3 attempts) may not be sufficient if the DB Server takes longer than expected. This is a pre-existing risk, not introduced by any proposal.

#### Critical Path Mitigations

| Risk | Mitigation | Effort | Server |
|------|------------|--------|--------|
| **Vault unseal keys missing** (`/root/.vault-unseal-keys` deleted or corrupted) | Add a systemd health check timer that validates the file exists on boot and alerts via a webhook (e.g., Grafana OnCall or a simple curl to a Slack/Discord webhook) if missing. Also store a backup copy in Vault's physical storage or an encrypted file on the DB Server. | 1-2 hours | App |
| **Vault unseal fails (insufficient keys)** | The `vault-unseal` container already sleeps 24h after each attempt. Add a loop: if Vault is still sealed after applying all keys, retry every 60s (handles timing issues where Vault hasn't finished init). Add a health alert if Vault stays sealed >5 min after boot. | 1 hour | App |
| **DB Server Vault Agent can't reach App Server Vault** | Vault Agent already retries indefinitely (built-in). The real risk is if the App Server's Vault is sealed. Mitigation: the `vault-unseal` fix above. Additionally, the Vault Agent `agent.hcl` should have `exit_after_auth = false` (already the case) so it keeps retrying on auth failure. | Already handled | DB |
| **Simultaneous reboot race condition** | Increase `GooseStartupCoordinator` retry count from 3 to 10 with exponential backoff (5s, 10s, 20s, 40s...). Total wait: ~5 min, which covers the worst-case DB Server boot time. This is a one-line config change in the Go code. | 30 min | Backend code |
| **Docker daemon starts before network is ready** | Add `After=network-online.target` to the Docker systemd unit override (if not already present). On Hetzner, the private network interface may take a few seconds after boot. | 15 min | Both |
| **Stale Vault Agent secrets after long outage** | If the App Server was down for longer than the Vault Agent lease TTL, the rendered `db-secrets.env` may contain expired dynamic credentials. Vault Agent handles this: on restart, it re-authenticates and re-renders. PostgreSQL's `depends_on: vault-agent: condition: service_healthy` ensures it waits for fresh secrets. | Already handled | DB |

**Recommended priority:** Fix the simultaneous reboot race condition (increase retry count) and add the Vault seal health alert. These are low-effort, high-impact mitigations. The others are defense-in-depth and can be done alongside the deployment pipeline work.

### Current Credential Flow (RLS + Vault Dynamic DB Credentials)

The application uses a layered credential model deployed in Phases 5 and 8 (see `PROGRESS.md`):

```
┌─ Migration Connection (superuser, used at startup) ──────────────────────┐
│  DSN: maagi_user / static password from .env                             │
│  Used by: GooseStartupCoordinator (schema DDL, role management)          │
│  Privilege: SUPERUSER (full database access)                             │
│  Connection: NewPostgresConnection() in cmd/api/main.go:91              │
└──────────────────────────────────────────────────────────────────────────┘

┌─ Application Connection (RLS-subject, used at runtime) ──────────────────┐
│  DSN: Vault dynamic credentials (v-token-maagi-ap-XXXXX / rotated)      │
│  Requested from: Vault database/creds/maagi-app-dynamic (1h TTL)        │
│  SET ROLE: app_user (NOLOGIN role with table-level CRUD grants)          │
│  RLS: Enforced via app.current_tenant() on all tenant-scoped tables     │
│  Connection: NewAppPostgresConnection() via DynamicDBCredentialProvider  │
│  Feature flag: USE_VAULT_DYNAMIC_DB=true                                │
│                                                                          │
│  Credential lifecycle:                                                   │
│    1. API starts → requests creds from Vault (database/creds/...)       │
│    2. Vault creates a temporary PG role (v-token-maagi-ap-XXXXX)        │
│    3. Temp role has: LOGIN, GRANT app_user, NOINHERIT                   │
│    4. Every request: BEGIN → SET ROLE app_user → set_config(tenant) → …│
│    5. Background goroutine renews lease at 2/3 TTL                      │
│    6. On renewal failure: requests fresh credentials                     │
└──────────────────────────────────────────────────────────────────────────┘

┌─ Backup Connection (DB Server, Vault Agent) ─────────────────────────────┐
│  DSN: Vault dynamic credentials via Vault Agent template rendering       │
│  Rendered to: /opt/maagi-db/secrets/backup-dynamic-creds.env            │
│  Used by: postgres-backup-s3 container (PGUSER/PGPASSWORD)              │
│  Vault Agent auto-renews and re-renders on rotation                     │
└──────────────────────────────────────────────────────────────────────────┘
```

**Key point for proposals:** The `maagi_user` superuser DSN is currently present in the API container's `.env` for the entire container lifetime — even though it's only used during the ~30s migration window at startup. This is the security gap that Phase 8.3 addresses.

---

## Proposal A: Component-Scoped Deployment with Pre-Flight Migrations

### Overview

Keep the existing 2-server topology and compose files. Change the deployment _strategy_ to deploy only what changed, never restart infrastructure, and gate migrations before the API starts.

### Architecture (unchanged topology)

```
DB Server — No changes. Deployed independently via db-only target.

App Server — Same docker-compose.production-app.yml, smarter orchestration:
├── [infra group]    Redis, NATS, Vault, Vault-Unseal    ← Never touched on app deploy
├── [observability]  LGTM, OTel Collector                 ← Never touched on app deploy
├── [routing]        Traefik                              ← Stays running, routes traffic
└── [app group]      API, Frontend, Frontend-Final        ← Deployed individually per change
```

### How It Works

1. **Build workflow** (`build-production-images.yml`) already detects which components changed. The deploy workflow reads these signals instead of pulling all 3 images unconditionally.

2. **`docker compose down` is removed entirely.** Infrastructure services stay running. Only changed application containers are recreated.

3. **Per-service deployment** on App Server:
   ```bash
   # Only if backend changed:
   docker compose pull maagi-api
   docker compose up -d --no-deps --force-recreate maagi-api

   # Only if frontend changed:
   docker compose pull maagi-frontend
   docker compose up -d --no-deps --force-recreate maagi-frontend
   ```

4. **Migrations** decouple from API startup and run as a one-shot pre-flight step on the App Server (connecting to DB Server over private network):
   ```bash
   docker compose run --rm --no-deps \
     -e SKIP_STARTUP_MIGRATION=true \
     maagi-api /home/appuser/main migrate up
   ```

### Deployment Flow (App Server only — DB Server unchanged)

```
Manual trigger (deploy_target = app-only or all)
  → Tailscale + Vault OIDC auth
  → Copy compose + configs (same as today)
  → Create .env (same as today)
  → Login to GHCR
  → Pull ONLY changed images                     ← Fix #2
  → (NO docker compose down)                      ← Fix #1 + #3
  → If backend changed:
  │   → Run migration pre-flight (one-shot)        ← Fix #4
  │   → If migration fails: ABORT (nothing touched)
  │   → Recreate maagi-api only (--no-deps)
  │   → Health check API (direct, not through Traefik)
  │   → If unhealthy: rollback to previous image digest
  → If frontend changed:
  │   → Recreate maagi-frontend only
  │   → Health check
  → If frontend-final changed:
  │   → Recreate maagi-frontend-final only
  │   → Health check
  → Final verification (all services via Traefik)
```

### What Changes

| File | Change | Server |
|------|--------|--------|
| `deploy-production-hetzner.yml` | Remove `docker compose down`; add per-service deploy steps with change detection; add migration pre-flight step | App |
| Backend binary (`cmd/api/main.go`) | Add `migrate` CLI subcommand; add `SKIP_STARTUP_MIGRATION` env flag | App (image) |
| `GooseStartupCoordinator` | Skip migrations when `SKIP_STARTUP_MIGRATION=true` | App |
| New: `scripts/deploy-service.sh` | Per-service deploy with digest tracking + health-gated rollback | App |
| `docker-compose.production-app.yml` | No structural changes (optionally add a `migrate` service profile) | App |
| `docker-compose.production-db.yml` | No changes | DB |

### Service Restart Behavior (App Server)

| Trigger | Services Restarted | Infra Impact | Downtime |
|---------|--------------------|--------------|----------|
| Backend code change | `maagi-api` only | None | 10-30s (health check convergence) |
| Frontend code change | `maagi-frontend` only | None | 3-5s (nginx restart) |
| Frontend-final code change | `maagi-frontend-final` only | None | 3-5s |
| Backend + frontend change | `maagi-api`, then `maagi-frontend` | None | 10-30s |
| Migration only (no code change) | None (one-shot container) | None | 0s |
| Infra config change | Targeted service (manual via `db-only` or SSH) | Targeted only | Depends |

### Pros

- **Minimal disruption** — only the changed service restarts; Redis, NATS, Vault, Observability never touched
- **Fixes all 4 issues** — no full teardown, partial deploys work, infra isolated, migrations gated
- **Smallest change from current** — same compose files, same 2-server topology, same Vault OIDC auth
- **Per-service rollback** — each container can independently roll back to its previous image digest
- **DB Server completely unaffected** — app-only deploys never SSH into DB Server
- **No extra resource cost** — no parallel containers, no new tooling
- **Migration role ready** — pre-flight migration container is the natural fit for Phase 8.3 credential separation

### Cons

- **Brief downtime per service restart** — `--force-recreate` stops old container before starting new one; 10-30s gap for backend where Traefik has no healthy upstream
- **No true zero-downtime** — unlike blue-green, there is a moment where no API is running
- **Migration backward-compatibility required** — new schema must work with old code during the brief window where migration ran but old API is still serving
- **Rollback on failure is still imperfect** — rolling back to the previous digest requires that image to still be in the Docker cache (it will be, unless pruned)

### Estimated Effort

| Task | Effort | Server |
|------|--------|--------|
| Refactor `deploy-production-hetzner.yml` (remove `down`, add per-service logic) | 3-4 hours | App |
| Add `migrate` CLI subcommand + `SKIP_STARTUP_MIGRATION` flag | 2-3 hours | Backend code |
| Create `scripts/deploy-service.sh` with digest rollback | 2-3 hours | App |
| Testing and validation | 3-4 hours | Both |
| **Total** | **~1.5-2 days** | |

---

## Proposal B: Blue-Green Application Layer with Split Compose

### Overview

Split the App Server compose into infrastructure and application layers. Use Traefik's dynamic routing to run two parallel sets of app containers (blue/green), achieving zero-downtime deployments.

### Architecture

```
DB Server — No changes.

App Server:
├── docker-compose.production-infra.yml     ← Deployed rarely, independently
│   ├── Traefik                              (stays running, routes traffic)
│   ├── Redis
│   ├── NATS
│   ├── Vault + Vault-Unseal
│   ├── LGTM Observability
│   └── OTel Collector
│
├── docker-compose.production-app.yml       ← Deployed per code change
│   ├── maagi-api-{blue|green}
│   ├── maagi-frontend-{blue|green}
│   └── maagi-frontend-final-{blue|green}
│
├── scripts/deploy-blue-green.sh            ← Orchestrates slot swap
└── /opt/maagi/active-slot                  ← File tracking current slot (blue|green)
```

### How It Works

1. **Infrastructure compose** on the App Server is deployed once and only updated when infra versions change (manual trigger). Traefik stays running at all times and is the only component with published ports.

2. **Application compose** uses a slot concept:
   - Read `/opt/maagi/active-slot` to determine current slot (e.g., `blue`)
   - Deploy new version to inactive slot (`green`) with different container names
   - Green containers connect to the same Redis/NATS/Vault network and reach PostgreSQL on DB Server via the private network
   - Health-check green containers directly (internal port, no Traefik routing yet)
   - If healthy: update Traefik dynamic config to route traffic to green slot
   - Verify traffic flowing to green
   - Tear down blue containers
   - Write `green` to `/opt/maagi/active-slot`
   - If unhealthy: tear down green, blue remains serving — zero user impact

3. **Migrations** run as a one-shot container before the new API slot starts:
   ```bash
   docker run --rm --network maagi-network \
     -e DB_HOST=${DB_VPS_PRIVATE_IP} \
     ${BACKEND_IMAGE} /home/appuser/main migrate up
   ```
   Migration failure aborts the deploy. Old slot keeps serving with the old schema.

### Deployment Flow (App Server)

```
Manual trigger (workflow_dispatch with inputs: auto_switch=true|false)
  → Tailscale + Vault OIDC auth
  → Copy configs
  → Read active slot (e.g., blue)
  → Pull new app images
  → Run migration pre-flight (one-shot container on App Server → DB Server)
  │   If fails: ABORT, blue keeps serving
  │
  → Start green containers (internal ports only, no public traffic)
  → Automated health checks (API /health, frontend /health)
  │   If unhealthy: tear down green, blue keeps serving
  │
  ┌─ PREVIEW GATE ─────────────────────────────────────────────────┐
  │  Green is running but NOT receiving public traffic.             │
  │  Operator can inspect green directly via SSH tunnel:            │
  │    ssh -L 8081:localhost:8081 deploy@app-server                 │
  │    → http://localhost:8081       (green API)                    │
  │    → http://localhost:8082       (green frontend)               │
  │    → http://localhost:8083       (green frontend-final)         │
  │                                                                 │
  │  The GHA workflow pauses here if auto_switch=false:             │
  │    → Posts preview URLs to workflow summary                     │
  │    → Waits for manual approval (GHA environment protection)    │
  │    → Operator reviews, then approves or rejects                │
  │                                                                 │
  │  If auto_switch=true: proceeds immediately after health checks │
  └─────────────────────────────────────────────────────────────────┘
  │
  → On approval (or auto): Update Traefik dynamic config → route to green
  → Verify green is receiving public traffic
  → Start observation window (RETENTION_MINUTES, default: 15)
  │
  ┌─ RETENTION WINDOW ─────────────────────────────────────────────┐
  │  Both blue and green containers run simultaneously.             │
  │  Public traffic goes to green. Blue is idle but running.        │
  │                                                                 │
  │  If issues are discovered during the window:                    │
  │    → Instant rollback: switch Traefik config back to blue      │
  │    → Green containers torn down                                │
  │    → Blue resumes serving (never stopped)                      │
  │                                                                 │
  │  Duration: configurable, default 15 minutes.                   │
  │  For major releases: set to 30-60 minutes.                     │
  │  Can be extended or shortened via SSH if needed.               │
  └─────────────────────────────────────────────────────────────────┘
  │
  → After retention window: tear down blue containers
  → Write "green" to /opt/maagi/active-slot
  → Clean up old images
```

### Preview Access for Visual Review

The green slot containers are started with fixed internal ports (not published to the host's public interface):

```yaml
# docker-compose.production-app.yml (green slot)
maagi-api-green:
  ports:
    - "127.0.0.1:8081:8080"    # API accessible at localhost:8081
maagi-frontend-green:
  ports:
    - "127.0.0.1:8082:80"     # Frontend at localhost:8082
maagi-frontend-final-green:
  ports:
    - "127.0.0.1:8083:80"     # Frontend-final at localhost:8083
```

These are only accessible via SSH tunnel (Tailscale VPN). The operator can:
1. Open a tunnel: `ssh -L 8081:localhost:8081 -L 8082:localhost:8082 deploy@app-server`
2. Browse `http://localhost:8082` to see the new frontend with the new API
3. Test login, navigation, data loading — full visual review
4. Check API health: `curl http://localhost:8081/health`
5. If satisfied: approve the GHA workflow step (or run a manual switch command)
6. If not: reject the workflow or run `scripts/deploy-blue-green.sh rollback`

The blue slot continues serving all public traffic during this review. No user impact.

### Retention Period and Instant Rollback

**How long to keep the old containers running:** The default retention window is **15 minutes** after the Traefik switch. This can be overridden per deployment:

| Scenario | Retention | Rationale |
|----------|-----------|-----------|
| Routine deploy (bug fix, small feature) | 15 minutes | Enough to detect regressions via monitoring and user reports |
| Major code change (schema migration, new feature) | 30-60 minutes | More observation time; allows a full business workflow test |
| Emergency hotfix | 5 minutes | Quick rollback window, but short enough to free resources |
| Manual hold | Indefinite | Operator extends via `scripts/deploy-blue-green.sh hold` |

**Instant rollback during retention:** Since the old slot is still running (just not receiving traffic), rollback is a single Traefik config swap — no image pull, no container restart. Expected rollback time: **<5 seconds**.

**After retention expires:** The old slot containers are stopped and removed. Rollback after this point requires pulling the previous image and redeploying (same as today, ~1-2 minutes).

**Memory cost of retention:** During the retention window, both slots run simultaneously. Approximate overhead on App Server:
- API container: ~256-512MB
- 2 Frontend containers: ~64MB each
- **Total: ~400-640MB** additional RAM during the window

### What Changes

| File | Change | Server |
|------|--------|--------|
| `docker-compose.production-app.yml` | Split into `-infra.yml` + `-app.yml`; app services use `${SLOT}` variable for container names | App |
| `deploy-production-hetzner.yml` | Replace `down`/`up` with blue-green orchestration | App |
| Backend binary | Add `migrate` CLI subcommand | Backend code |
| `GooseStartupCoordinator` | Skip in production (`SKIP_STARTUP_MIGRATION=true`) | App |
| Traefik config | Add file provider for dynamic routing (slot-based `servers` config) | App |
| New: `scripts/deploy-blue-green.sh` | Slot orchestration: start green → health check → swap Traefik → teardown blue | App |
| New: `docker-compose.production-infra.yml` | Infrastructure services extracted from current app compose | App |
| `docker-compose.production-db.yml` | No changes | DB |

### Migration Strategy

```
┌──────────────────────────────────────────────────┐
│ Current: API starts → runs migrations → listens  │
│   (App Server → DB Server, blocking, crash = ↓)  │
└──────────────────────────────────────────────────┘
                      ↓
┌──────────────────────────────────────────────────┐
│ Proposed: Migration container runs → succeeds    │
│   (App Server → DB Server, one-shot)             │
│   → Green API starts → listens immediately       │
│   (failure = deploy aborted, blue keeps serving)  │
└──────────────────────────────────────────────────┘
```

This is where **Phase 8.3 (migration_role)** fits:
- Migration container uses `migration_role` credentials (connects to DB Server over private network)
- Running API uses `maagi_app` credentials (RLS-subject)
- Clean privilege separation per container

### Pros

- **Zero-downtime deployments** — old containers serve traffic until new ones are verified healthy
- **Infrastructure fully isolated** — infra compose never touched on app deploys; Redis, NATS, Vault stay running
- **Safe migration rollback** — migration failure aborts deploy before any traffic switch
- **Instant rollback** — just keep old slot running, no image rebuild needed
- **DB Server completely unaffected** — only the App Server deploy logic changes
- **Migration role integration** — natural fit for Phase 8.3

### Cons

- **Doubles peak memory during deploy on App Server** — two sets of app containers run briefly in parallel (~512MB extra for API + 2 nginx frontends)
- **Script complexity** — blue-green orchestration needs careful implementation (slot tracking, Traefik config swap, cleanup)
- **Compose file split** — two compose files on App Server instead of one; need shared network definition
- **Database backward-compatibility** — new schema must work with old code during the brief blue↔green transition
- **Traefik dynamic routing** — switching from Docker label-based routing to file-based routing for the app layer adds a routing configuration to manage
- **DB Server still a SPOF** — PostgreSQL on a single server with no replica (mitigated by S3 backups)

### Estimated Effort

| Task | Effort | Server |
|------|--------|--------|
| Split App Server compose (infra + app) | 2-3 hours | App |
| Blue-green deploy script | 4-6 hours | App |
| Traefik dynamic config for slot routing | 2-3 hours | App |
| Add `migrate` CLI subcommand | 2-3 hours | Backend code |
| Update `deploy-production-hetzner.yml` | 3-4 hours | App |
| Testing and validation | 4-6 hours | Both |
| **Total** | **~2.5-3.5 days** | |

---

## Proposal C: k3s (Lightweight Kubernetes) on 2 Servers — Reference Only

> **Note:** This proposal is documented for future reference only. It is not the preferred approach for v1.0 due to its significant implementation effort, learning curve, and operational complexity relative to the current team size and infrastructure budget. It becomes relevant if the platform scales beyond 2 servers or requires multi-environment orchestration.

### Overview

Replace Docker Compose on both servers with k3s, a production-grade lightweight Kubernetes distribution. Use the existing 2-server budget: App Server as k3s server (control plane + app workloads), DB Server as k3s agent (database workloads). Kubernetes rolling deployments provide built-in zero-downtime guarantees.

### Architecture

```
App Server (k3s server — control plane + app workloads)
├── k3s control plane (API server, scheduler, SQLite)
├── Traefik Ingress Controller (bundled with k3s, replaces standalone Traefik container)
├── Deployments (rolling update strategy):
│   ├── maagi-api (1-2 replicas)
│   ├── maagi-frontend (1-2 replicas)
│   └── maagi-frontend-final (1-2 replicas)
├── StatefulSets (local to App Server):
│   ├── Redis (1 replica)
│   ├── NATS (1 replica)
│   └── Vault (1 replica)
├── DaemonSets:
│   ├── LGTM Observability
│   └── OTel Collector
└── Jobs:
    └── maagi-migration (pre-upgrade hook)

DB Server (k3s agent — database workloads, node affinity)
├── k3s agent (joins cluster over Hetzner private network)
├── StatefulSets (pinned to DB Server via nodeSelector):
│   └── PostgreSQL (1 replica, local PV)
└── CronJobs:
    └── postgres-backup-s3 (daily → Hetzner Object Storage)
```

### How It Works

1. **k3s installs in minutes** on both servers. App Server runs `k3s server`, DB Server joins with `k3s agent --server https://<app-private-ip>:6443`.

2. **Application services** are Kubernetes Deployments with `strategy: RollingUpdate`:
   - Kubernetes starts new pods, waits for readiness probe, then terminates old pods
   - Zero-downtime is a built-in, battle-tested guarantee
   - `kubectl set image deployment/maagi-api maagi-api=${NEW_IMAGE}` triggers a rolling update

3. **Infrastructure services** use StatefulSets with appropriate node affinity:
   - PostgreSQL pinned to DB Server (`nodeSelector: kubernetes.io/hostname: db-server`)
   - Redis, NATS, Vault pinned to App Server
   - PersistentVolumes backed by `local-path-provisioner` (included in k3s)
   - Never affected by application deployments

4. **Migrations** run as a Kubernetes Job with a Helm pre-upgrade hook:
   ```yaml
   apiVersion: batch/v1
   kind: Job
   metadata:
     name: maagi-migration-{{ .Release.Revision }}
     annotations:
       "helm.sh/hook": pre-upgrade
       "helm.sh/hook-delete-policy": before-hook-creation
   spec:
     backoffLimit: 1
     template:
       spec:
         nodeSelector:
           role: app    # Runs on App Server, connects to DB via private network
         containers:
         - name: migrate
           image: {{ .Values.backend.image }}
           command: ["/home/appuser/main", "migrate", "up"]
           env:
           - name: DB_HOST
             value: {{ .Values.db.privateIP }}
         restartPolicy: Never
   ```

5. **CI/CD** changes from SSH + docker-compose to kubeconfig-based deployment:
   ```yaml
   # In deploy-production-hetzner.yml
   - name: Deploy backend
     run: |
       kubectl set image deployment/maagi-api \
         maagi-api=${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}/backend:${IMAGE_TAG}
       kubectl rollout status deployment/maagi-api --timeout=120s
   ```

### What Changes

| File | Change | Server |
|------|--------|--------|
| Both servers | Install k3s (~50MB binary); DB Server joins as agent | App + DB |
| `docker-compose.production-app.yml` | Replace with Kubernetes manifests or Helm chart | App |
| `docker-compose.production-db.yml` | Replace with StatefulSet + CronJob manifests | DB |
| `deploy-production-hetzner.yml` | Replace SSH + docker-compose with `kubectl` / `helm upgrade` | Neither (GHA runner only) |
| Traefik | Use k3s-bundled Traefik with IngressRoute CRDs | App |
| Vault | Kubernetes Secret or external-secrets operator (replaces Vault Agent sidecar on DB Server) | Both |
| Backend binary | Add `migrate` CLI subcommand | Backend code |

### Kubernetes Manifest Structure

```
k8s/
├── charts/maagi/                     # Helm chart
│   ├── Chart.yaml
│   ├── values.yaml
│   ├── values-production.yaml
│   ├── templates/
│   │   ├── _helpers.tpl
│   │   ├── app/
│   │   │   ├── api-deployment.yaml
│   │   │   ├── frontend-deployment.yaml
│   │   │   └── frontend-final-deployment.yaml
│   │   ├── infra/
│   │   │   ├── postgres-statefulset.yaml    # nodeSelector: db-server
│   │   │   ├── redis-statefulset.yaml       # nodeSelector: app-server
│   │   │   ├── nats-statefulset.yaml
│   │   │   └── vault-statefulset.yaml
│   │   ├── jobs/
│   │   │   └── migration-job.yaml           # pre-upgrade hook
│   │   ├── ingress/
│   │   │   └── ingressroute.yaml            # Traefik CRD routing
│   │   └── monitoring/
│   │       ├── lgtm-deployment.yaml
│   │       └── otel-daemonset.yaml
│   └── templates/tests/
│       └── api-health.yaml
```

### Pros

- **True zero-downtime** — Kubernetes rolling updates are battle-tested; new pods must pass readiness probes before old pods terminate
- **Preserves 2-server topology** — DB Server as k3s agent with PostgreSQL pinned via nodeSelector; same physical separation as today
- **Native rollback** — `kubectl rollout undo deployment/maagi-api` reverts to previous ReplicaSet instantly
- **Declarative state** — desired state lives in version-controlled manifests; drift is auto-corrected by k3s
- **Health management** — liveness/readiness probes, automatic pod restart on crash, pod disruption budgets
- **Migration as Job** — first-class Kubernetes concept with backoff, timeout, and completion tracking
- **Simpler CI/CD** — no SSH, no shell escaping, no heredocs; just `kubectl apply` or `helm upgrade`
- **Future scalability** — adding a 3rd server is just `k3s agent --server`
- **Ecosystem** — cert-manager for TLS (replaces manual Tailscale cert scripts), external-secrets for Vault integration

### Cons

- **Significant learning curve** — team must learn Kubernetes concepts (pods, services, ingress, PVs, RBAC, Helm)
- **Operational complexity** — k3s is simple _for Kubernetes_, but still more complex than Docker Compose; debugging requires `kubectl` fluency
- **Resource overhead** — k3s control plane uses ~512MB-1GB RAM on App Server; k3s agent uses ~256MB on DB Server. On small Hetzner plans this is significant
- **Migration effort** — all services need Kubernetes manifests; Traefik routing needs IngressRoute CRDs; Vault integration needs rework (Vault Agent sidecar pattern changes to init container or external-secrets)
- **Vault complexity** — current Vault Agent on DB Server renders secrets into env files; in Kubernetes, this becomes an init container or external-secrets operator, which requires re-plumbing the DB secrets flow
- **Persistent storage** — `local-path-provisioner` is not replicated; PostgreSQL data loss on DB Server still requires backup restore (same as today)
- **etcd/SQLite on single node** — k3s control plane on App Server is a SPOF; if App Server dies, the cluster is unmanageable (DB Server pods keep running but can't be updated)
- **No net new HA** — two servers, each a SPOF for its layer (same as today, just with Kubernetes overhead)

### Estimated Effort

| Task | Effort | Server |
|------|--------|--------|
| k3s installation (server + agent) | 2-3 hours | App + DB |
| Write Helm chart (all services) | 8-12 hours | Both |
| Migrate Traefik to IngressRoute CRDs | 2-3 hours | App |
| Rework Vault integration for Kubernetes | 3-4 hours | Both |
| Set up PVs and secrets | 2-3 hours | Both |
| Add `migrate` CLI subcommand + Job | 2-3 hours | Backend code |
| Rewrite CI/CD workflow for kubectl/helm | 3-4 hours | GHA |
| Testing, validation, and cutover | 8-12 hours | Both |
| **Total** | **~5-7 days** | |

---

## Comparison Matrix

| Criteria | Current | A: Component-Scoped | B: Blue-Green | C: k3s |
|----------|---------|---------------------|---------------|--------|
| **Downtime per deploy** | 2-5 min | 10-30s (backend only) | ~0s | ~0s |
| **Partial deploy support** | No | Yes | Yes | Yes |
| **Infra isolation (App Server)** | No | Yes (skip infra) | Yes (split compose) | Yes (separate manifests) |
| **DB Server impact on app deploy** | None already | None | None | None |
| **Migration safety** | Low (blocks startup) | High (pre-flight, gated) | High (pre-flight, gated) | High (Job with backoff) |
| **Rollback speed** | Minutes (full redeploy) | Seconds (digest swap) | Seconds (keep old slot) | Seconds (`rollout undo`) |
| **Memory overhead during deploy** | None | None | ~512MB (parallel containers) | ~1GB (k3s overhead, always) |
| **Implementation effort** | — | 1.5-2 days | 2.5-3.5 days | 5-7 days |
| **Operational complexity** | Low | Low | Low-Medium | Medium-High |
| **Learning curve** | None | Minimal | Minimal | Significant |
| **Changes to DB Server** | — | None | None | k3s agent install + manifest migration |
| **Changes to App Server** | — | Workflow only | Compose split + deploy script | Full k3s migration |
| **Future scalability** | Limited | Limited | Moderate | High |

---

## Transition Plan: Current → Blue-Green (Proposal B)

Proposal B requires migrating from the current single-compose deployment to a split infra/app model. This section details the transition steps and how the two migration credential approaches from `PROGRESS.md` Phase 8.3 integrate.

### Step-by-Step Transition (App Server only — DB Server untouched)

```
Step 1: Implement Proposal A first (prerequisite)
  ├── Add migrate CLI subcommand to backend binary
  ├── Add SKIP_STARTUP_MIGRATION env flag
  ├── Refactor workflow to per-service deploys (no docker compose down)
  └── Validate: app deploys work without infra restarts

Step 2: Split compose files
  ├── Extract infra services → docker-compose.production-infra.yml
  │   (Traefik, Redis, NATS, Vault, Vault-Unseal, LGTM, OTel)
  ├── Keep app services → docker-compose.production-app.yml
  │   (API, Frontend, Frontend-Final — parameterized with ${SLOT})
  ├── Shared network: both compose files use external network "maagi-network"
  │   docker network create maagi-network (created by infra compose)
  └── Validate: infra compose up, then app compose up — system works

Step 3: Add blue-green deploy script
  ├── scripts/deploy-blue-green.sh: slot orchestration
  ├── Traefik dynamic config: file provider with server URLs
  ├── /opt/maagi/active-slot file tracking
  └── Validate: manual blue→green swap works

Step 4: Update GHA workflow
  ├── deploy-production-hetzner.yml calls deploy-blue-green.sh
  ├── Migration pre-flight runs before green slot starts
  └── Validate: full deploy cycle via GHA

Step 5: Integrate migration credentials (Phase 8.3)
  └── See "Migration Credential Options" below
```

### Migration Credential Options for Blue-Green

The pre-flight migration container needs database credentials to run Goose migrations against PostgreSQL on the DB Server. Two approaches were evaluated in `PROGRESS.md` Phase 8.3:

#### Option A: migration_role (Static Credential, Reduced Privilege)

```
Pre-flight migration container (one-shot, App Server):
  ├── Reads DB_MIGRATION_USER + DB_MIGRATION_PASSWORD from .env
  ├── Connects to PostgreSQL on DB Server via private network
  ├── Runs Goose migrations as migration_role (DB owner + CREATEROLE, NOT superuser)
  └── Exits

API container (long-running, App Server):
  ├── USE_VAULT_DYNAMIC_DB=true → Vault dynamic credentials (v-token-maagi-ap-XXXXX)
  ├── SET ROLE app_user for every request
  ├── SKIP_STARTUP_MIGRATION=true → no migration connection needed
  └── .env contains NO superuser or migration credentials
```

**How it integrates with blue-green:**
- The migration container runs once, _before_ the green slot starts
- It uses static `migration_role` credentials from `.env` (or Vault KV)
- The green API containers never see migration credentials
- The `migration_role` password is in `.env` on the App Server, but it's not superuser — it's a reduced-privilege role (can't `ALTER SYSTEM`, can't bypass RLS, can't `COPY FROM PROGRAM`)

**Transition deployment (chicken-and-egg):**
1. First deploy: migration `20260312000006_create_migration_role.sql` runs as `maagi_user` (superuser) — creates `migration_role`, transfers schema ownership
2. Update `.env` template with `DB_MIGRATION_USER=migration_role` + password
3. Subsequent deploys: pre-flight migration container uses `migration_role`
4. Remove `DB_USER`/`DB_PASSWORD` (superuser) from API container `.env`

#### Option B: Init Container with Vault Dynamic Migration Credentials

```
Pre-flight migration container (one-shot, App Server):
  ├── GHA workflow requests short-lived creds from Vault:
  │     vault read database/creds/maagi-migration-dynamic (5-min TTL)
  ├── Passes creds as env vars to the one-shot container
  ├── Runs Goose migrations with temporary Vault-generated PG role
  ├── Container exits → Vault lease expires → PG role auto-dropped
  └── No migration credentials persist anywhere on disk

API container (long-running, App Server):
  ├── USE_VAULT_DYNAMIC_DB=true → Vault dynamic credentials (existing flow)
  ├── SKIP_STARTUP_MIGRATION=true
  └── .env contains NO migration credentials at all
```

**How it integrates with blue-green:**
- The GHA workflow's OIDC token already authenticates to Vault (Phase 6, deployed)
- Before starting the green slot, the workflow requests short-lived migration creds from Vault
- The one-shot migration container receives them as env vars (not written to disk)
- After migration completes (or fails), the Vault lease expires and the temp PG role is dropped
- Neither the blue nor green API containers ever see migration credentials

**Prerequisite:** A new Vault database role `maagi-migration-dynamic` must be created with:
- `CREATEROLE`, `CREATE` privilege on the database
- DB ownership (or the single `GRANT CONNECT` statement handled separately)
- Short TTL (5 minutes) — enough for migrations to complete

**Transition deployment:**
1. Create `maagi-migration-dynamic` Vault role (script: `vault-dynamic-db-setup.sh`)
2. Update GHA workflow to request creds before migration step
3. No `.env` changes needed — creds are passed as runtime env vars
4. Remove `DB_USER`/`DB_PASSWORD` (superuser) from `.env` entirely

#### Recommendation for Blue-Green Transition

**Option A first, Option B later** (same conclusion as PROGRESS.md):

1. **With Proposal A (component-scoped):** Use Option A (migration_role). Static credential in `.env`, minimal pipeline change. This is the quickest path to removing superuser from the API runtime.
2. **When upgrading to Proposal B (blue-green):** Migrate to Option B (Vault dynamic creds). The blue-green deploy script already runs a pre-flight step — swapping static creds for Vault-issued creds is a targeted change. This eliminates migration credentials from disk entirely.
3. **Complete with Phase 5.7 (root rotation):** `vault write -force database/rotate-root-credentials/maagi-postgres` — Vault owns the superuser password, nobody else does.

---

## Container Placement Optimization

The current topology puts all infrastructure on the App Server and only PostgreSQL + backups on the DB Server. This is unbalanced — the App Server runs 11 containers while the DB Server runs 3.

### Current Placement

| App Server (11 containers) | DB Server (3 containers) |
|---------------------------|--------------------------|
| Traefik | Vault Agent |
| maagi-api | PostgreSQL |
| maagi-frontend | Backup |
| maagi-frontend-final | |
| Redis | |
| NATS | |
| Vault + Vault-Unseal | |
| LGTM Observability | |
| OTel Collector | |

### Potential Optimization: Move Observability to DB Server

The LGTM stack (Grafana, Loki, Tempo, Mimir) is the heaviest infrastructure container. It uses ~1-2GB RAM and significant disk I/O for log/trace storage. Moving it to the DB Server would:

```
App Server (9 containers)           DB Server (5 containers)
├── Traefik                         ├── Vault Agent
├── maagi-api                       ├── PostgreSQL
├── maagi-frontend                  ├── Backup
├── maagi-frontend-final            ├── LGTM Observability ← moved
├── Redis                           └── OTel Collector     ← moved
├── NATS
├── Vault + Vault-Unseal
└── OTel Collector (for App host metrics)
```

**Pros:**
- Frees 1-2GB RAM on App Server for application containers
- Observability I/O doesn't compete with API latency
- DB Server has spare capacity (PostgreSQL typically uses 2GB of its allocation)
- Logs/metrics survive App Server failures (can still inspect Grafana even if the app is down)

**Cons:**
- LGTM needs OTLP receivers on ports 4317/4318 — the API must reach it over the private network instead of localhost
- Adds network latency to telemetry export (negligible for async OTLP, but worth noting)
- DB Server becomes busier — disk I/O from Observability + PostgreSQL may conflict
- More services to manage on the DB Server during `db-only` deploys

**Recommendation:** Consider this optimization if the App Server is memory-constrained. It's not required for v1.0 — the current placement works, and moving Observability can be done independently of the deployment strategy change.

### Not Recommended: Moving Redis or NATS to DB Server

Redis and NATS are latency-sensitive services accessed by the API on every request. Moving them to the DB Server would add network round-trip latency (~0.5ms per call over Hetzner private network). Since Redis is used for session/cache and NATS for event streaming, this latency would be noticeable. Keep them co-located with the API on the App Server.

### Not Recommended: Moving Vault to DB Server

Vault on the App Server is the authority for all secrets. The DB Server's Vault Agent authenticates to it via AppRole. Moving Vault to the DB Server would invert this dependency and create a circular boot problem: the App Server's API needs Vault for secrets, but Vault would be on the DB Server which needs Vault Agent to reach... Vault. Keep Vault on the App Server.

---

## Impact of RLS and Vault Dynamic Credentials on Migrations

### How the Current Credential Model Affects Pre-Flight Migrations

The API currently maintains two separate database connections (see `cmd/api/main.go`):

1. **Migration connection** (`NewPostgresConnection()`, line 91): uses `maagi_user` (superuser) from `.env`
2. **Application connection** (`NewAppPostgresConnection()`, line ~120): uses Vault dynamic credentials via `DynamicDBCredentialProvider`

When we extract migrations to a pre-flight container, the credential flow changes:

```
CURRENT (migrations at startup):
┌─────────────────────────────────────────────────────────────────┐
│  maagi-api container                                            │
│  ├── .env: DB_USER=maagi_user, DB_PASSWORD=<superuser_pass>    │
│  ├── .env: VAULT_ROLE_ID, VAULT_SECRET_ID, USE_VAULT_DYNAMIC_DB│
│  │                                                              │
│  │  Startup:                                                    │
│  │   1. Open superuser conn → run Goose migrations              │
│  │   2. Authenticate to Vault (AppRole)                         │
│  │   3. Request dynamic creds (database/creds/maagi-app-dynamic)│
│  │   4. Open app conn with dynamic creds                        │
│  │   5. Listen on :8080                                         │
│  │                                                              │
│  │  RISK: superuser password lives in .env for entire lifetime  │
│  │  RISK: compromised container = access to DB_PASSWORD          │
└─────────────────────────────────────────────────────────────────┘

PROPOSED (pre-flight migration):
┌─────────────────────────────────────────────────────────────────┐
│  migration container (one-shot, runs first)                     │
│  ├── Creds: migration_role (Option A) or Vault dynamic (Option B)│
│  ├── Connects to PostgreSQL on DB Server                        │
│  ├── Runs Goose migrations                                      │
│  └── Exits (credentials gone with container)                    │
└─────────────────────────────────────────────────────────────────┘
                          ↓ success gate
┌─────────────────────────────────────────────────────────────────┐
│  maagi-api container (long-running)                             │
│  ├── .env: VAULT_ROLE_ID, VAULT_SECRET_ID, USE_VAULT_DYNAMIC_DB│
│  ├── .env: SKIP_STARTUP_MIGRATION=true                         │
│  ├── NO DB_USER, NO DB_PASSWORD (superuser creds removed)      │
│  │                                                              │
│  │  Startup:                                                    │
│  │   1. Skip GooseStartupCoordinator                            │
│  │   2. Authenticate to Vault (AppRole)                         │
│  │   3. Request dynamic creds (database/creds/maagi-app-dynamic)│
│  │   4. Open app conn with dynamic creds                        │
│  │   5. Listen on :8080 immediately                             │
│  │                                                              │
│  │  RESULT: container has NO DDL-capable credentials            │
└─────────────────────────────────────────────────────────────────┘
```

### What Does NOT Change

- **Runtime credential flow stays identical:** The API still authenticates to Vault via AppRole, requests `database/creds/maagi-app-dynamic`, gets a temp PG user (`v-token-maagi-ap-XXXXX`), and uses `SET ROLE app_user` for every request. None of this is affected.
- **RLS enforcement stays identical:** `app.current_tenant()`, RLS policies, NOINHERIT on `maagi_app`, `SET ROLE app_user` in `TenantContextMiddleware` — all unchanged.
- **Vault Agent on DB Server stays identical:** Still renders `db-secrets.env` and `backup-dynamic-creds.env`. The migration container doesn't interact with Vault Agent.
- **Dynamic credential renewal stays identical:** Background goroutine renews lease at 2/3 TTL. No change.

### What Changes

| Aspect | Current | After Pre-Flight Extraction |
|--------|---------|----------------------------|
| **Who runs migrations** | `maagi-api` container at startup | Separate one-shot container |
| **Migration credentials** | `maagi_user` (superuser) from `.env` | `migration_role` (Option A) or Vault dynamic (Option B) |
| **Superuser in API .env** | Yes (present for entire container lifetime) | No (removed entirely) |
| **API cold-start time** | 30-60s (migrations + Vault auth + health check) | 5-10s (Vault auth + health check only) |
| **Migration failure impact** | API never becomes healthy → Traefik serves 502 | Deploy aborted → old API keeps serving |

### Migration Container Credential Options (Detail)

#### With Option A (migration_role):

The pre-flight container needs:
```env
DB_HOST=<db-server-private-ip>
DB_PORT=5432
DB_NAME=maagi_db
DB_MIGRATION_USER=migration_role
DB_MIGRATION_PASSWORD=<from-vault-kv-or-env>
```

These are passed via the GHA workflow's `.env` file on the App Server. The `migration_role` password is stored in Vault KV at `secret/maagi/database/migration_password` and read during the "Create App environment file" workflow step (which already reads from Vault via OIDC).

#### With Option B (Vault dynamic credentials):

The GHA workflow requests short-lived migration credentials:
```bash
# In deploy-production-hetzner.yml, before migration step:
VAULT_TOKEN="${{ steps.vault-auth.outputs.VAULT_TOKEN }}"
MIGRATION_CREDS=$(curl -sS \
  -H "X-Vault-Token: ${VAULT_TOKEN}" \
  "http://${{ secrets.APP_VPS_HOST }}:8200/v1/database/creds/maagi-migration-dynamic")
MIGRATION_USER=$(echo "${MIGRATION_CREDS}" | jq -r '.data.username')
MIGRATION_PASS=$(echo "${MIGRATION_CREDS}" | jq -r '.data.password')

# Pass to migration container as runtime env vars (not written to .env):
ssh ... "docker run --rm --network maagi-network \
  -e DB_HOST=${DB_VPS_PRIVATE_IP} \
  -e DB_MIGRATION_USER=${MIGRATION_USER} \
  -e DB_MIGRATION_PASSWORD=${MIGRATION_PASS} \
  ${BACKEND_IMAGE} /home/appuser/main migrate up"
```

The credentials exist only in the GHA runner's memory and the migration container's env. They expire 5 minutes after issuance. Nothing is written to disk on the App Server.

**Prerequisite for Option B:** Create the `maagi-migration-dynamic` Vault database role. This is a one-time setup via the existing `vault-dynamic-db-setup.sh` script, adding a role with `CREATEROLE` + DB ownership grants and a 5-minute TTL.

---

## Recommendation

### Short-term (v1.0 release): Proposal A — Component-Scoped Deployment

**Why:** Lowest effort (1.5-2 days), highest immediate impact. Solves all 4 issues with minimal risk:

- **No `docker compose down`** → infra stays running, no unnecessary restarts (fixes #1, #3)
- **Per-component image pull + deploy** → backend-only and frontend-only deploys work (fixes #2)
- **Pre-flight migration container** → migrations gated before API restart, failure = abort (fixes #4)
- **DB Server untouched** → zero changes to the database server
- **Same compose files** → operational familiarity preserved

The 10-30 second backend restart gap is acceptable for the current user base. Traefik will return 502 briefly, and clients with retry logic will recover.

### Medium-term (post v1.0): Proposal B — Blue-Green Layer on Top of A

Once A is stable, add blue-green slot management for the API container only (the slow-starting, stateful service). This eliminates the remaining 10-30s gap. The infra isolation and migration pre-flight from A carry forward unchanged. The frontends are stateless nginx containers that restart in <5s, so blue-green for them is not necessary.

### Long-term (if scaling demands): Proposal C — k3s (Reference Only)

Not the preferred approach for v1.0. Documented for future reference in case the platform scales beyond 2 servers or requires multi-environment orchestration. The pre-flight migration pattern established by A and B carries forward into Kubernetes Jobs without rework.

### Staged Approach

```
Week 1:  Proposal A → immediate relief from all 4 issues
Post-v1: Proposal B → zero-downtime for API deployments
```

### Migration Role Fit (Phase 8.3)

All 3 proposals decouple migrations from API startup via a pre-flight step. This is the ideal integration point for the migration_role:

```
Pre-flight migration container (runs on App Server → connects to DB Server):
  → Uses migration_role credentials (CREATEROLE, schema ALTER, CREATE EXTENSION)
  → Runs Goose migrations against PostgreSQL on DB Server
  → Exits

Application API container (runs on App Server → connects to DB Server):
  → Uses maagi_app credentials (RLS-subject, DML only)
  → No schema modification privileges
  → SKIP_STARTUP_MIGRATION=true
```

The credential separation is cleaner with pre-flight migrations than startup migrations, because each container has exactly one well-scoped credential.

---

## Implementation Roadmap (Proposal A)

### Phase 1: Decouple Migrations (Day 1)

**Server affected:** App Server (backend code change)

1. Add `migrate` subcommand to backend binary (`cmd/api/main.go`)
2. Add `SKIP_STARTUP_MIGRATION` env flag to `GooseStartupCoordinator`
3. Test locally: run migration one-shot, then start API with flag

### Phase 2: Refactor CI/CD Workflow (Day 1-2)

**Server affected:** App Server (workflow change only)

1. In `deploy-production-hetzner.yml`, remove `docker compose down` (line 586)
2. Add change detection: consume `build-production-images.yml` outputs or add `dorny/paths-filter`
3. Pull only changed images (conditional on change detection)
4. Add migration pre-flight step (before API recreate, after image pull)
5. Replace monolith `docker compose up -d --force-recreate` with per-service deploys
6. Add digest-based rollback: capture `docker inspect --format='{{.Image}}' maagi-api` before deploy, restore on failure

### Phase 3: Validation (Day 2)

**Server affected:** Both (testing)

1. Test backend-only deploy → only `maagi-api` restarts, all infra untouched
2. Test frontend-only deploy → only `maagi-frontend` restarts
3. Test migration failure → deploy aborts, all containers remain on old version
4. Test API health check failure → rollback to previous digest
5. Test `db-only` deploy → App Server untouched
6. Verify Vault remains unsealed through app deploys

### Phase 4: Migration Role Integration (Post Phase 8.3)

**Server affected:** Both (DB role creation on DB Server, credential config on App Server)

1. Create `migration_role` in PostgreSQL on DB Server (per PROGRESS.md plan)
2. Store `migration_role` credentials in Vault
3. Configure pre-flight migration container to use `migration_role` credentials
4. Verify running API uses `maagi_app` credentials only
5. Remove `maagi_user` (superuser) credentials from API runtime environment on App Server

---

## Testing the Migration Container Locally (Dev)

Before deploying the pre-flight migration container to production, it must be validated in the local dev environment. The goal is to simulate the exact `docker run` command that production will execute:

```bash
# Production command (runs on App Server, connects to DB Server):
docker run --rm --network maagi-network \
  -e DB_HOST=${DB_VPS_PRIVATE_IP} \
  ${BACKEND_IMAGE} /home/appuser/main migrate up
```

### Local Dev Equivalents

The local dev environment uses Podman with `docker-compose.dev.yml`. PostgreSQL runs as `maagi-postgres-dev` on the `maagi-network-dev` network. There are two ways to test:

#### Option 1: Run the Go Binary Directly (Fastest Iteration)

No container needed — run the `migrate` subcommand from the compiled binary against the local Podman PostgreSQL:

```bash
# Ensure dev services are running
make dev-services

# Build the backend binary
make build

# Run migration against local PostgreSQL
# Uses the same .env.local that make run-local uses
DB_HOST=localhost DB_PORT=5432 DB_USER=maagi_user DB_PASSWORD=<local_pass> DB_NAME=maagi_db \
  ./bin/api migrate up
```

This is the fastest feedback loop during development of the `migrate` subcommand itself (Phase 1, Day 1).

#### Option 2: Run via Podman Container (Simulates Production)

Build the backend image locally and run it as a one-shot container on the dev network — matching the production `docker run` command exactly:

```bash
# Ensure dev services are running
make dev-services

# Build the local backend image (same Dockerfile as production)
podman build -t maagi-backend:local -f docker/backend/Dockerfile .

# Run migration as a one-shot container on the dev network
podman run --rm --network maagi-network-dev \
  -e DB_HOST=maagi-postgres-dev \
  -e DB_PORT=5432 \
  -e DB_USER=maagi_user \
  -e DB_PASSWORD=<local_pass> \
  -e DB_NAME=maagi_db \
  maagi-backend:local /home/appuser/main migrate up
```

This is the **recommended pre-production validation** because it exercises:
- The exact container image (same Dockerfile, same binary path `/home/appuser/main`)
- Network resolution via container name (like production uses private IP)
- The `migrate up` subcommand in isolation (no API startup, no Vault auth)
- Container exit behavior (should exit 0 on success, non-zero on failure)

#### Option 3: Test via Docker Compose Run (Closest to Proposal A)

If you add a `migrate` profile to `docker-compose.dev.yml`, you can test the exact `docker compose run` pattern that Proposal A uses:

```yaml
# In docker-compose.dev.yml (add under services):
  migrate:
    build:
      context: .
      dockerfile: docker/backend/Dockerfile
    command: ["/home/appuser/main", "migrate", "up"]
    environment:
      - DB_HOST=maagi-postgres-dev
      - DB_PORT=5432
      - DB_USER=maagi_user
      - DB_PASSWORD=${DB_PASSWORD}
      - DB_NAME=maagi_db
    depends_on:
      postgres:
        condition: service_healthy
    profiles:
      - migration
    networks:
      - default
```

Then run:
```bash
podman-compose -f docker-compose.dev.yml run --rm migrate
```

This mirrors Proposal A's `docker compose run --rm --no-deps maagi-api /home/appuser/main migrate up` pattern.

### What to Validate

| Test Case | Expected Result |
|-----------|-----------------|
| `migrate up` with no pending migrations | Exits 0, prints "no pending migrations" |
| `migrate up` with pending migrations | Exits 0, applies migrations, prints applied count |
| `migrate up` with DB unreachable | Exits non-zero, prints connection error |
| `migrate up` with bad credentials | Exits non-zero, prints auth error |
| `migrate up` with a broken migration SQL | Exits non-zero, rolls back failed migration, prints error |
| API starts with `SKIP_STARTUP_MIGRATION=true` | Skips `GooseStartupCoordinator`, listens immediately |
| API starts without the flag | Runs migrations at startup (backward compatible) |

### Integration Test Script

A simple script to validate the full flow locally:

```bash
#!/bin/bash
# scripts/test-migration-preflight.sh
set -euo pipefail

echo "=== Testing pre-flight migration container ==="

# 1. Ensure dev services are running
make dev-services

# 2. Build local backend image
echo "Building backend image..."
podman build -t maagi-backend:local -f docker/backend/Dockerfile .

# 3. Run migration (should succeed)
echo "Running migration..."
podman run --rm --network maagi-network-dev \
  -e DB_HOST=maagi-postgres-dev \
  -e DB_PORT=5432 \
  -e DB_USER=maagi_user \
  -e DB_PASSWORD="${DB_PASSWORD:-maagi_password}" \
  -e DB_NAME=maagi_db \
  maagi-backend:local /home/appuser/main migrate up

echo "Migration exit code: $?"

# 4. Start API with SKIP_STARTUP_MIGRATION (should start without running migrations)
echo "Starting API with SKIP_STARTUP_MIGRATION=true..."
podman run --rm --network maagi-network-dev \
  -e DB_HOST=maagi-postgres-dev \
  -e DB_PORT=5432 \
  -e DB_USER=maagi_user \
  -e DB_PASSWORD="${DB_PASSWORD:-maagi_password}" \
  -e DB_NAME=maagi_db \
  -e SKIP_STARTUP_MIGRATION=true \
  -e NATS_URL=nats://maagi-nats-dev:4222 \
  -e REDIS_HOST=maagi-redis-dev \
  -e REDIS_PORT=6379 \
  -p 8080:8080 \
  -d --name maagi-api-test \
  maagi-backend:local

# 5. Wait for health check
echo "Waiting for API health..."
for i in $(seq 1 10); do
  if curl -sf http://localhost:8080/health > /dev/null 2>&1; then
    echo "API healthy after ${i}s"
    break
  fi
  sleep 1
done

# 6. Cleanup
podman stop maagi-api-test 2>/dev/null || true
podman rm maagi-api-test 2>/dev/null || true

echo "=== Pre-flight migration test complete ==="
```

### Testing with migration_role (Phase 8.3)

Once `migration_role` is created in the local dev database, repeat the tests with reduced-privilege credentials:

```bash
# Create migration_role locally (run once)
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c "
  CREATE ROLE migration_role WITH LOGIN PASSWORD 'migration_dev_pass';
  GRANT CONNECT ON DATABASE maagi_db TO migration_role;
  -- Transfer schema ownership (per PROGRESS.md Phase 8.3 plan)
"

# Test migration with migration_role
podman run --rm --network maagi-network-dev \
  -e DB_HOST=maagi-postgres-dev \
  -e DB_PORT=5432 \
  -e DB_USER=migration_role \
  -e DB_PASSWORD=migration_dev_pass \
  -e DB_NAME=maagi_db \
  maagi-backend:local /home/appuser/main migrate up
```

This validates that the `migration_role` has sufficient privileges to run Goose migrations without superuser access.

---

## Deploying the Pipeline Before Major Code Changes

### Problem

You have major code changes ready to deploy, but you want to deploy them through the new blue-green process rather than the current risky all-or-nothing deploy. How do you sequence this?

### Recommended Sequence

```
Step 1: Deploy Proposal A (component-scoped) via the CURRENT pipeline
  │  This is a low-risk change: it modifies the GHA workflow and adds
  │  a SKIP_STARTUP_MIGRATION flag. No application behavior changes.
  │  Use the existing deploy-production-hetzner.yml to deploy it.
  │
  │  Changes deployed:
  │  ├── Backend image with migrate subcommand + SKIP_STARTUP_MIGRATION
  │  └── Updated deploy-production-hetzner.yml (no more docker compose down)
  │
  │  Validate: trigger a deploy of the same code (no changes).
  │  Confirm: infra stays running, only API restarts, migration pre-flight works.
  │
Step 2: Deploy Proposal B (blue-green) via Proposal A's pipeline
  │  Now that per-service deploys work, add the blue-green layer:
  │  ├── Split compose files (infra + app)
  │  ├── Add deploy-blue-green.sh script
  │  ├── Add Traefik dynamic config for slot routing
  │  └── Update workflow to call deploy-blue-green.sh
  │
  │  Deploy this using Proposal A's per-service deploy (no downtime risk).
  │  The first deploy creates the "blue" slot from the existing containers.
  │
  │  Validate: trigger a no-change deploy through the blue-green flow.
  │  Confirm: green slot starts, health checks pass, Traefik switches,
  │  blue slot retained for 15 min, then cleaned up.
  │
Step 3: Deploy your major code changes via the blue-green pipeline
  │  Now you have the full preview + approval gate + retention window.
  │
  │  Workflow:
  │  ├── Push code changes to main → build-production-images.yml builds new images
  │  ├── Trigger deploy-production-hetzner.yml with auto_switch=false
  │  ├── Green slot starts with your new code
  │  ├── GHA workflow pauses at approval gate
  │  ├── You SSH tunnel in and visually review:
  │  │     ssh -L 8082:localhost:8082 deploy@app-server
  │  │     → Browse http://localhost:8082 — full visual review
  │  │     → Test login, navigation, data loading, new features
  │  │     → Check API health: curl http://localhost:8081/health
  │  ├── Satisfied → approve in GHA UI
  │  ├── Traefik switches to green
  │  ├── 30-60 min retention window (set longer for major changes)
  │  ├── Monitor Grafana, check error rates, user reports
  │  └── If issues: instant rollback via script or GHA re-run
  │
  └── Old blue containers cleaned up after retention window
```

### Why This Order Works

1. **Step 1 is safe to deploy with the old pipeline** — it's a workflow refactor + a backend flag. The worst case is the deploy itself uses the old `docker compose down` one last time. After this deploy, all future deploys use the new per-service approach.

2. **Step 2 is safe to deploy with Proposal A** — it adds the blue-green script and compose split. If anything goes wrong, Proposal A's per-service deploy and rollback still work. The blue-green flow is additive, not replacing.

3. **Step 3 is your major code change** — now deployed through the full blue-green flow with preview, approval gate, and retention window. Maximum safety.

### Quick-Start Alternative (Skip Proposal A)

If the major code changes are urgent, you can go directly to Proposal B:

```
1. Merge Proposal B changes to main (compose split, blue-green script, workflow, migrate subcommand)
2. SSH into App Server manually:
   a. Deploy infra compose: docker compose -f docker-compose.production-infra.yml up -d
   b. Bootstrap blue slot: docker compose -f docker-compose.production-app.yml up -d
   c. Write "blue" to /opt/maagi/active-slot
3. Push major code changes to main → images build
4. Trigger deploy-production-hetzner.yml with auto_switch=false
5. Review green slot via SSH tunnel
6. Approve → switch → retain → clean up
```

**Risk:** The manual bootstrap (step 2) is a one-time migration from the old single-compose model to the split model. It requires brief downtime (~2-3 min, same as current deploys). After this, all future deploys are zero-downtime.

### GHA Workflow Approval Gate (Implementation Detail)

GitHub Actions supports manual approval via **environment protection rules**:

```yaml
# In deploy-production-hetzner.yml
jobs:
  deploy-green:
    # ... start green, health check ...
    outputs:
      preview_urls: "API: localhost:8081, Frontend: localhost:8082"

  approve-switch:
    needs: deploy-green
    if: inputs.auto_switch == false
    runs-on: ubuntu-latest
    environment: production-approval    # ← requires manual approval
    steps:
      - name: Approval received
        run: echo "Switching traffic to green slot"

  switch-traffic:
    needs: [deploy-green, approve-switch]
    if: always() && (needs.approve-switch.result == 'success' || inputs.auto_switch == true)
    # ... update Traefik config, verify, start retention timer ...
```

The `production-approval` environment is configured in GitHub repo settings with:
- Required reviewers: you (or your team)
- No automatic timeout (waits indefinitely for approval)
- The workflow posts preview URLs and health status in the job summary so you can review before approving
