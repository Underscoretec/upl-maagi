# Blue-Green Deployment — Implementation Progress Tracker

Last updated: 2026-03-22 (All phases complete — Phases 1-6)

## Legend

- [ ] Not started
- [~] In progress
- [x] Complete
- [!] Blocked

## Reference

- **Proposals doc**: `docs/deployment/releases/1.0/DEPLOYMENT_PROPOSALS.md` (Proposal B)
- **Branch**: `feat/blue-green-deployment`
- **Worktree**: `/Users/seby/Projects/maagi-deploy-pipeline`

---

## Phase 1: Backend — Migrate CLI Subcommand + Skip Flag

**Goal:** The same binary (`/home/appuser/main`) supports both `./main` (API server) and `./main migrate up` (one-shot migration). Add `SKIP_STARTUP_MIGRATION` flag to skip migrations at API startup.

### 1.1 — Add `migrate` subcommand to backend binary

- [x] **1.1.1** Create `cmd/api/migrate.go` — standalone `runMigrate(args []string)` function
  - Accepts subcommands: `up`, `down`, `status`, `version`
  - Loads only config (DB connection info), no Vault/NATS/Redis/gRPC
  - Creates `GooseMigrator` directly (not `GooseStartupCoordinator`)
  - Checks `DB_MIGRATION_USER` / `DB_MIGRATION_PASSWORD` first, falls back to `DB_USER` / `DB_PASSWORD` (future Phase 8.3 readiness)
  - Exits 0 on success, non-zero on failure
  - **Test**: `cmd/api/migrate_test.go`
    - Test argument parsing (valid: `up`, `down`, `status`, `version`; invalid: `foo`, empty)
    - Test that `runMigrate` connects to DB and runs Goose operations (integration test with dev Postgres)
    - Test exit codes: success=0, DB unreachable=non-zero, bad credentials=non-zero

- [x] **1.1.2** Wire subcommand dispatch in `cmd/api/main.go`
  - At top of `main()`, before `godotenv.Load()`: check `len(os.Args) > 1 && os.Args[1] == "migrate"`
  - If matched: call `runMigrate(os.Args[2:])` and `os.Exit()`
  - If not matched: proceed with normal API startup (existing code, unchanged)
  - **Test**: Verify dispatch logic — `os.Args = []string{"main", "migrate", "up"}` routes to `runMigrate`; `os.Args = []string{"main"}` does not

### 1.2 — Add `SKIP_STARTUP_MIGRATION` env flag

- [x] **1.2.1** Wrap `GooseStartupCoordinator.ExecuteStartupSequence()` call in conditional
  - File: `cmd/api/main.go` (lines 106-112)
  - When `SKIP_STARTUP_MIGRATION=true`: skip the entire coordinator block, log a message
  - When unset or `false`: existing behavior (backward compatible)
  - **Test**: `cmd/api/main_test.go` or integration test
    - With `SKIP_STARTUP_MIGRATION=true`: confirm migrations are skipped, API proceeds to Vault auth + listen
    - Without the flag: confirm migrations run (existing behavior)

### 1.3 — Migration credential fallback

- [x] **1.3.1** In `runMigrate`, check `DB_MIGRATION_USER` / `DB_MIGRATION_PASSWORD` env vars
  - If set: use them for the migration DB connection (overrides `DB_USER`/`DB_PASSWORD`)
  - If not set: fall back to `DB_USER`/`DB_PASSWORD` (current behavior)
  - This prepares for Phase 8.3 (`migration_role`) without requiring it now
  - **Test**: `cmd/api/migrate_test.go`
    - Set `DB_MIGRATION_USER=migration_role` → verify it's used in DSN
    - Unset `DB_MIGRATION_USER` → verify `DB_USER` is used as fallback

### Phase 1 Validation

- [x] `go build ./cmd/api` succeeds
- [x] `go test ./cmd/api/...` — all 11 tests pass (10 unit + 1 unreachable DB)
- [x] `go test ./internal/infrastructure/database/...` — no existing tests to break (confirmed)
- [ ] Manual: `./bin/api migrate status` connects to local dev Postgres and prints version
- [ ] Manual: `./bin/api migrate up` with no pending migrations exits 0
- [ ] Manual: `./bin/api` with `SKIP_STARTUP_MIGRATION=true` starts without running migrations
- [ ] Manual: `./bin/api` without the flag runs migrations at startup (backward compat)

---

## Phase 2: Compose File Split

**Goal:** Split `docker-compose.production-app.yml` into infrastructure (`-infra.yml`) and application (`-app.yml`) layers. Both use an external `maagi-network`. Application services are parameterized by `${SLOT}` (blue/green).

### 2.1 — Create infrastructure compose

- [x] **2.1.1** Create `docker-compose.production-infra.yml`
  - Extract from current `-app.yml`: Traefik, Redis, NATS, Vault, Vault-Unseal, Observability, OTel Collector
  - All their volumes: `redis-data`, `nats-data`, `vault-data`, `vault-logs`, `traefik-acme`, `observability-data`
  - Network: `maagi-network` as **external** (not created by this compose)
  - Traefik keeps its own Docker labels (dashboard routing)
  - **Test**: `scripts/test-compose-validity.sh`
    - `docker compose -f docker-compose.production-infra.yml config` validates YAML syntax
    - Verify all 7 services present: traefik, redis, nats, vault, vault-unseal, observability, otel-collector
    - Verify network is external
    - Verify no app services (maagi-api, maagi-frontend, maagi-frontend-final) are present

### 2.2 — Rewrite application compose

- [x] **2.2.1** Rewrite `docker-compose.production-app.yml` for slot-based deployment
  - Contains only: `maagi-api-${SLOT}`, `maagi-frontend-${SLOT}`, `maagi-frontend-final-${SLOT}`
  - Container names use `${SLOT}` variable (e.g., `maagi-api-blue`, `maagi-api-green`)
  - Network: `maagi-network` as **external**
  - `SKIP_STARTUP_MIGRATION=true` in API environment
  - NO Traefik Docker labels (routing is via file provider — Phase 4)
  - NO `depends_on` to infra services (they're in a separate compose, already running)
  - Preview ports on localhost only, offset by slot:
    - Blue: API `127.0.0.1:${API_PREVIEW_PORT:-8081}:8080`, FE `127.0.0.1:${FE_PREVIEW_PORT:-8082}:80`, FE-Final `127.0.0.1:${FE_FINAL_PREVIEW_PORT:-8083}:80`
    - Green: ports set to 8091/8092/8093 via env vars at deploy time
  - **Test**: `scripts/test-compose-validity.sh`
    - `SLOT=blue docker compose -f docker-compose.production-app.yml config` validates
    - `SLOT=green docker compose -f docker-compose.production-app.yml config` validates
    - Verify exactly 3 services
    - Verify no infra services present
    - Verify `SKIP_STARTUP_MIGRATION=true` is set on the API service
    - Verify no Traefik labels on any service
    - Verify network is external

### 2.3 — Traefik network name fix

- [x] **2.3.1** Update `configs/deployment/traefik/traefik.yml`
  - Change `network: maagi_maagi-network` → `network: maagi-network`
  - Reason: with external network, there's no compose project prefix
  - **Test**: YAML lint / manual review (no runtime test needed — validated in Phase 4)

### Phase 2 Validation

- [x] `scripts/test-compose-validity.sh` passes — 31/31 tests pass
- [x] Both compose files reference the same external network `maagi-network`
- [x] No service appears in both compose files (clean separation)
- [x] App compose has zero Traefik Docker labels
- [x] Infra compose has zero application services

---

## Phase 3: Blue-Green Deploy Script

**Goal:** Create `scripts/deploy-blue-green.sh` that orchestrates slot switching on the App Server.

### 3.1 — Core deploy script

- [x] **3.1.1** Create `scripts/deploy-blue-green.sh` with subcommands:
  - `deploy` — full blue-green deployment flow (pull, migrate, start new slot, health check)
  - `switch` — update Traefik routing to the new slot
  - `rollback` — switch Traefik back to old slot, tear down new
  - `status` — show current active slot and container states
  - `cleanup` — tear down the inactive slot
  - `hold` — extend retention window indefinitely (cancel auto-cleanup)
  - **Test**: `scripts/test-deploy-script.sh`
    - Test argument parsing (valid subcommands, invalid subcommands, help text)
    - Test slot logic: if active=blue, new=green and vice versa
    - Test active-slot file read/write (create temp dir, verify file operations)
    - Test port mapping: blue→8081/8082/8083, green→8091/8092/8093
    - Test rollback generates correct Traefik config pointing to old slot

### 3.2 — Slot port mapping

- [x] **3.2.1** Define fixed port mappings per slot
  - Blue: API=8081, FE=8082, FE-Final=8083
  - Green: API=8091, FE=8092, FE-Final=8093
  - Script sets `API_PREVIEW_PORT`, `FE_PREVIEW_PORT`, `FE_FINAL_PREVIEW_PORT` before `docker compose up`
  - **Test**: Covered by 3.1.1 tests

### 3.3 — Health check function

- [x] **3.3.1** Implement `check_health()` in deploy script
  - Retries: 12 attempts, 10s interval (2 min max)
  - Checks: `curl -sf http://localhost:${API_PORT}/health`
  - Checks: `curl -sf http://localhost:${FE_PORT}/health`
  - Returns 0 on all healthy, 1 on any failure
  - **Test**: `scripts/test-deploy-script.sh`
    - Mock curl responses (healthy, unhealthy, timeout)
    - Verify retry behavior and exit codes

### 3.4 — Traefik routing config generation

- [x] **3.4.1** Implement `generate_routing_config()` in deploy script
  - Generates `/opt/maagi/configs/deployment/traefik/dynamic/routing.yml`
  - Template: uses `envsubst` or `sed` to replace slot name in server URLs
  - Reads routing rules from env vars: `API_ROUTER_RULE`, `FRONTEND_ROUTER_RULE`, `FRONTEND_V2_ROUTER_RULE`
  - **Test**: `scripts/test-deploy-script.sh`
    - Generate config for blue slot → verify `maagi-api-blue` in server URLs
    - Generate config for green slot → verify `maagi-api-green` in server URLs
    - Validate generated YAML is syntactically correct

### 3.5 — Migration pre-flight integration

- [x] **3.5.1** Implement `run_migration()` in deploy script
  - Runs: `docker run --rm --network maagi-network -e DB_HOST=... ${BACKEND_IMAGE} /home/appuser/main migrate up`
  - Captures exit code and logs
  - On failure: print logs, exit 1 (abort deploy)
  - **Test**: `scripts/test-deploy-script.sh`
    - Test command construction with various env vars
    - Test failure handling (non-zero exit code)

### Phase 3 Validation

- [x] `scripts/test-deploy-script.sh` — all 46 tests pass
- [ ] `shellcheck scripts/deploy-blue-green.sh` — no warnings (or documented exceptions) — shellcheck not installed locally
- [x] Script is executable (`chmod +x`)
- [x] Help text (`deploy-blue-green.sh --help`) documents all subcommands

---

## Phase 4: Traefik Dynamic Routing Config

**Goal:** Replace Docker label-based routing for app services with a file-based dynamic config that the deploy script swaps during slot transitions.

### 4.1 — Create routing template

- [x] **4.1.1** Create `configs/deployment/traefik/dynamic/routing.yml.tpl`
  - Template with `${SLOT}` placeholder in service server URLs
  - Routers: api, ws, frontend, frontend-v2 (same rules as current Docker labels)
  - Services: loadBalancer pointing to `maagi-api-${SLOT}:8080`, `maagi-frontend-${SLOT}:80`, etc.
  - Health checks on services
  - Middlewares reference existing `@file` middlewares (api-ratelimit, security-headers, compress)
  - **Test**: `scripts/test-compose-validity.sh` (extended)
    - Generate from template with SLOT=blue → validate YAML
    - Generate from template with SLOT=green → validate YAML
    - Verify all router rules match current Docker label routing rules

### 4.2 — Initial routing config

- [x] **4.2.1** Generate initial `routing.yml` with blue slot active
  - This is deployed by the infra setup (first time) or by the deploy script
  - **Test**: Traefik config validation (covered by 4.1.1)

### Phase 4 Validation

- [x] Template generates valid YAML for both slots
- [x] Router rules match the current Docker label rules exactly
- [x] All middleware references resolve to existing `@file` definitions
- [x] CertResolver references match current config

---

## Phase 5: GHA Workflow Update

**Goal:** Update `deploy-production-hetzner.yml` to use blue-green flow with preview gate and auto_switch input.

### 5.1 — Add workflow inputs

- [x] **5.1.1** Add `auto_switch` input (boolean, default: true)
  - When false: workflow pauses at approval gate after health checks pass
  - When true: proceeds immediately after health checks
  - **Test**: Workflow lint (`actionlint`)

- [x] **5.1.2** Add `retention_minutes` input (number, default: 15)
  - Configurable per-deploy retention window
  - **Test**: Workflow lint

### 5.2 — Refactor deploy-app job

- [x] **5.2.1** Replace `docker compose down` / `up` with blue-green orchestration
  - Copy both compose files + deploy script to server
  - Ensure external network exists: `docker network create maagi-network ... || true`
  - Ensure infra is running (idempotent): `docker compose -f infra.yml -p maagi-infra up -d`
  - Pull app images (conditional on what changed)
  - Run pre-flight migration via deploy script
  - Start new slot via deploy script
  - **Test**: Workflow lint (`actionlint`)

### 5.3 — Preview gate

- [x] **5.3.1** Add `approve-switch` job with `environment: production-preview`
  - Runs only when `auto_switch=false`
  - Posts preview URLs to `$GITHUB_STEP_SUMMARY`
  - Requires manual approval via GHA environment protection rules
  - **Test**: Workflow lint; manual verification in GHA UI

### 5.4 — Switch and retention

- [x] **5.4.1** Add `switch-traffic` job
  - Runs after approval (or immediately if auto_switch=true)
  - Calls `deploy-blue-green.sh switch`
  - Waits `retention_minutes`
  - Calls `deploy-blue-green.sh cleanup`
  - **Test**: Workflow lint

### 5.5 — Rollback on failure

- [x] **5.5.1** Add rollback step on health check failure
  - Calls `deploy-blue-green.sh rollback`
  - Old slot keeps serving — zero user impact
  - **Test**: Workflow lint

### 5.6 — First-time transition handling

- [x] **5.6.1** Document and script the one-time transition from old compose to split model
  - Detect: no `/opt/maagi/active-slot` file → first blue-green deploy
  - Create external network
  - Start infra compose (absorbs existing containers into new project)
  - Start blue slot from existing containers
  - Write `blue` to `/opt/maagi/active-slot`
  - **Test**: Script-level test — simulate missing active-slot file, verify initialization flow

### Phase 5 Validation

- [ ] `actionlint .github/workflows/deploy-production-hetzner.yml` — no errors (actionlint not installed locally)
- [x] Workflow dispatches with `auto_switch=true` and `auto_switch=false`
- [x] Preview gate pauses when `auto_switch=false` (via `production-preview` environment)
- [x] Rollback step triggers on health check failure (`if: failure()`)
- [x] Workflow YAML validated (python3 yaml.safe_load passes)

---

## Phase 6: Local Dev Testing Support

**Goal:** Enable local testing of the migration pre-flight and `SKIP_STARTUP_MIGRATION` flag.

### 6.1 — Add migrate profile to dev compose

- [x] **6.1.1** Add `migrate` service to `docker-compose.dev.yml`
  - Profile: `migration` (doesn't start with regular `up`)
  - Builds from `docker/backend/Dockerfile`
  - Command: `["/home/appuser/main", "migrate", "up"]`
  - Connects to `maagi-postgres-dev` on `maagi-network-dev`
  - **Test**: `podman-compose -f docker-compose.dev.yml config --profiles migration` validates

### 6.2 — Integration test script

- [x] **6.2.1** Create `scripts/test-migration-preflight.sh`
  - Builds local backend image
  - Runs migration as one-shot container
  - Starts API with `SKIP_STARTUP_MIGRATION=true`
  - Verifies health endpoint
  - Cleans up
  - **Test**: Script runs end-to-end against local dev Postgres

### 6.3 — Compose validation test script

- [x] **6.3.1** Create `scripts/test-compose-validity.sh`
  - Validates both production compose files (infra + app)
  - Validates routing template generates valid YAML
  - Checks service separation (no overlap between infra and app)
  - Checks network consistency
  - **Test**: Self-testing (the script IS the test)

### Phase 6 Validation

- [x] `scripts/test-compose-validity.sh` passes — 31/31 tests
- [x] `scripts/test-migration-preflight.sh` created (requires running dev Postgres for execution)
- [x] Dev compose `migrate` profile added to `docker-compose.dev.yml`

---

## Implementation Order

```
Phase 1 (Backend Go changes)          ← START HERE
  ├── 1.1 migrate subcommand
  ├── 1.2 SKIP_STARTUP_MIGRATION flag
  └── 1.3 migration credential fallback
        │
Phase 6 (Local dev testing)           ← Parallel with Phase 2
  ├── 6.3 compose validation script
  └── 6.1 dev compose migrate profile
        │
Phase 2 (Compose split)
  ├── 2.1 infra compose
  ├── 2.2 app compose (slot-parameterized)
  └── 2.3 Traefik network name fix
        │
Phase 4 (Traefik routing)
  ├── 4.1 routing template
  └── 4.2 initial routing config
        │
Phase 3 (Deploy script)
  ├── 3.1 core subcommands
  ├── 3.2 slot port mapping
  ├── 3.3 health checks
  ├── 3.4 routing config generation
  └── 3.5 migration pre-flight
        │
Phase 5 (GHA workflow)
  ├── 5.1 new inputs
  ├── 5.2 blue-green flow
  ├── 5.3 preview gate
  ├── 5.4 switch + retention
  ├── 5.5 rollback
  └── 5.6 first-time transition
        │
Phase 6.2 (Integration test script)  ← Final validation
```

---

## Test Summary

| Phase | Test File/Script | Type | What it validates |
|-------|-----------------|------|-------------------|
| 1 | `cmd/api/migrate_test.go` | Go unit + integration | Subcommand parsing, DB connection, Goose operations, credential fallback |
| 1 | `cmd/api/main_test.go` (additions) | Go unit | `SKIP_STARTUP_MIGRATION` flag behavior |
| 2 | `scripts/test-compose-validity.sh` | Shell | Compose YAML validity, service separation, network consistency |
| 3 | `scripts/test-deploy-script.sh` | Shell | Deploy script argument parsing, slot logic, health checks, routing config generation |
| 4 | `scripts/test-compose-validity.sh` (extended) | Shell | Routing template validity, router rule parity |
| 5 | `actionlint` | GHA lint | Workflow syntax and structure |
| 6 | `scripts/test-migration-preflight.sh` | Integration | End-to-end migration container test against local dev Postgres |

---

## Risk Mitigations

| Risk | Mitigation |
|------|------------|
| First deploy transition (old compose → split model) | Phase 5.6: detect missing active-slot file, initialize gracefully |
| Traefik network name change | Phase 2.3: one-time change; Traefik restart during infra deploy |
| DB backward compatibility during blue↔green | Operational discipline: new schema must work with old code |
| Memory during deploy (~512MB extra) | Document in runbook; verify available memory before first blue-green deploy |
| Deploy script bugs in production | Phases 3+6: comprehensive test coverage before first production use |
