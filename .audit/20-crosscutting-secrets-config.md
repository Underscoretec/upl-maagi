# Phase 2 — Cross-cutting: secrets, seed data, config, edge, containers/CI, dependencies, docs-vs-code (static)
## Status: complete

Commit audited: `4a1761f32` (main). Static only; no containers, no network, no go/npm. Secret values are never shown (first 4 chars + `…`). The default JWT literal is `<DEFAULT_JWT>` (as in `10-backend-l1l2-env.md`). ENV-01..05 are not repeated; ENV-04 is extended in SEC-10.
History note: `main` was rewritten on 2026-11-16 (`docs/operations/git-history-large-blob-purge-runbook.md`, `--strip-blobs-bigger-than 5M` only), so every history probe below ran against the rewritten history; the rewrite did not remove secrets, and old clones / GitHub `refs/pull/*` may still hold pre-rewrite objects.

## 1. Scope covered
- Secrets: working tree `git grep` + history probes (`git log --all -S/-G`, `--diff-filter=A/D`, `git show <rev>:<path>`) for private keys, AKIA, Garage `GK…`, GitHub/Slack/Stripe/Vault/Tailscale/npm/OpenAI tokens, JWTs, `.env*`, pem/key files, DB passwords, Vault tokens, test-user passwords (Playwright, `bruno/`, `docs/postman`, scripts).
- Seed data: `internal/infrastructure/seed/**`, `configs/reference/system_tenant.json`, `cmd/api/main.go:120-140`, baseline + 15 post-baseline migrations, archived pre-baseline seed migrations, `scripts/reset-production-passwords.sh`.
- Config: `configs/app/*.yaml`, `.env*.example`, `configs/deployment/env.template`, all `docker-compose*.yml`, `cmd/api/bootstrap/router.go`, `internal/shared/config/config.go`, auth/user password code, gRPC server, pprof, Swagger.
- Edge: `configs/deployment/{nginx.conf,nginx-static-only.conf,traefik/**}`, `docker/frontend{,-final}/nginx.conf`.
- Containers/CI: `docker/*/Dockerfile`, `.dockerignore`, all 10 `.github/workflows/*.yml` (production + staging deploy read in the relevant parts, not every line of the ~1,500-line files).
- Dependencies (manual): `go.mod`, both `package.json`. Docs: `README.md`, `CLAUDE.md`, `CLAUDE-STORAGE.md`, `docs/security/**`, `docs/operations/**`, `docs/release-readiness.md`.
- Skipped: gitleaks / govulncheck / npm audit (orchestrator runs them); every `docs/implementation/**` file individually (pattern-scanned only).

## 2. Summary table

| ID | Severity | Area | Title | Confidence |
|---|---|---|---|---|
| SEC-01 | High (latent Critical) | Seed/Auth | `sysadmin@maagi.com` (Platform Administrator) and the demo agency accounts were created by migrations with the `password123` hash in every environment incl. production; nothing forces rotation | Confirmed (code); Needs verification (was the manual reset run?) |
| SEC-02 | High | gRPC | gRPC server enabled in every deployed env: no authentication, no TLS, `tenant_id` from the request body, reflection on; the auth interceptor is dead code | Confirmed |
| SEC-03 | High | Deploy/Vault | Production Vault: TLS disabled, published on `0.0.0.0:8200`, unseal keys + root token stored on the host and mounted into a sidecar | Confirmed (config); Likely (public reachability depends on an out-of-repo firewall) |
| SEC-04 | Medium | Deploy/DB | Production Postgres published on `0.0.0.0:5432`, app↔DB link unencrypted (`sslmode=disable`), the in-repo UFW script does not cover Docker-published ports | Confirmed (config); Needs verification (Hetzner firewall) |
| SEC-05 | Medium | Auth | No login brute-force defence (no lockout, no per-account/IP limit on `/auth/login`), password minimum 6, bcrypt cost 10; configs advertise lockout/cost 12 that nothing reads | Confirmed |
| SEC-06 | Medium | Vault | API AppRole policy reads all of `secret/data/maagi/*` (DB superuser password, backup S3 key, JWT) and can overwrite encryption keys | Confirmed |
| SEC-07 | Medium | Backup | DB backups are plain `pg_dump | gzip` uploaded to S3 without client-side or server-side encryption; backup key may be project-wide | Confirmed (no encryption); Needs verification (key scope) |
| SEC-08 | Medium | CI | No Go vet/lint/govulncheck on PRs; Trivy never fails the build; 42 packages excluded from CI unit tests; frontend lint/type-check non-blocking; no Playwright/npm audit | Confirmed |
| SEC-09 | Medium | CI/Supply chain | Actions pinned by tag, `trivy-action@master`, `tailscale … version: latest`, `npx @redocly/cli@latest`, mutable `latest-amd64` deploy tag, `ocr:latest`, no image signing/provenance | Confirmed |
| SEC-10 | Medium | CI/Secrets | Deploy secrets on SSH command lines (also production Vault AppRole IDs, `GITHUB_TOKEN`), `StrictHostKeyChecking=no` ×75, staging secrets echoed to the job log, rendered DB secrets `chmod 644` | Confirmed |
| SEC-11 | Medium | CI/Gating | Production workflow: `environment` input lets a dispatcher pick `staging` for a production deploy; `ensure-images` job has no environment gate and dispatches a build from `main`; `inputs.*` interpolated into shell | Confirmed (YAML); Needs verification (environment rules) |
| SEC-12 | Medium | Container | Chromium runs `--no-sandbox` inside the API container that holds the process secrets and renders tenant-authored HTML | Confirmed (flags) |
| SEC-13 | Medium | Edge | No effective CSP/Permissions-Policy anywhere; nginx security headers are silently dropped by nested `add_header`; legacy `nginx.conf` is HTTP-only | Confirmed |
| SEC-14 | Medium | Logging | One-time tokens (`?token=`) land in Gin request logs and the frontend nginx access log (unrotated volume) | Confirmed (code/config) |
| SEC-15 | Medium | Staging | Staging Vault runs `-dev` with a known default root token committed in compose; the API gets it as `VAULT_TOKEN` | Confirmed |
| SEC-16 | Medium | Docs/Config | `configs/app/*.yaml` is loaded by no code yet advertises lockout, bcrypt 12, `ssl_mode: require`, SSE AES256, pprof ports | Confirmed |
| SEC-17 | Medium | Docs | Security claims contradicted by code (AES-256 at rest, "all endpoints require JWT", Vault bound to 127.0.0.1, temporal creds "not committed", brute-force detection rules, JWT_EXPIRES_IN=3600) | Confirmed |
| SEC-18 | Low | Config | `Config.validate()` is nearly a no-op (default DB password makes the empty check dead; no JWT length/ENCRYPTION_KEY checks) | Confirmed |
| SEC-19 | Low | Secrets | Garage key pair (two key ids over time) committed in 15 files incl. `.env.example` since 2025-11-15; dev-only per all evidence | Confirmed (present); Likely dev-only |
| SEC-20 | Low | Secrets | Playwright `storageState` `frontend/maagi-ui-final/e2e/fixtures/.auth/agency.json` is tracked (6 commits) with an access + refresh JWT and user profile; tokens expired; `.gitignore` gap | Confirmed |
| SEC-21 | Low | Secrets/History | A pg_dump (`docs/implementation/backup_pre_migration_20250825_152042.sql`) and a real `.env` were committed in 2025 and remain in history | Confirmed |
| SEC-22 | Low | Edge | Traefik `dashboard-auth` bcrypt hash committed (cost 5); comment says "public-safe" | Confirmed |
| SEC-23 | Low | Edge | `SetTrustedProxies` trusts all RFC1918 + 100.64/10: `X-Forwarded-For` spoofable by clients whose real IP is in those ranges (all staging users) | Confirmed (logic); Likely (impact) |
| SEC-24 | Low | Realtime | WebSocket `CheckOrigin` uses substring/suffix matching (`localhost`, `10.89.0`, `.ts.net`) | Confirmed |
| SEC-25 | Low | Config | Dev compose publishes Postgres/Redis/NATS/Vault/Garage/Temporal/Grafana on all interfaces with default credentials; Garage admin token placeholder committed and used as script default | Confirmed |
| SEC-26 | Low | Dependencies | `aws-sdk-go` v1 (EOL), `gofpdf` (archived), `lib/pq`, `jspdf ^2.5.2`, `playwright` in prod dependencies, no DOMPurify | Likely (needs govulncheck / npm audit) |
| SEC-27 | Low | Edge | Edge hygiene: 50M nginx body limit vs 200M import handler, 7d WS timeouts, `server_tokens`, `/ws` unthrottled, API rate limit only 10 rps/IP | Confirmed |
| SEC-28 | Info | Secrets | Hard-coded secrets/credentials in helper code and scripts (`cmd/generate-token`, smoke scripts default `password123`) | Confirmed |
| SEC-29 | Info | Auth | Token lifetimes: access 24h, refresh 7d, no server-side revocation (already RLEA-16) | Confirmed |
| SEC-30 | Info | Positive | Controls observed that hold up | Confirmed |

Counts: Critical 0 (SEC-01 is a latent Critical), High 3, Medium 14, Low 10, Info 3.

## 3. Secrets inventory (no values)

### 3.1 Garage key pair (verdict)
- **Verdict: example / local-dev output, not live on any deployed system as far as the repo shows.** The key id (`GK92…`, 26 chars) and a 64-char secret appear in `CLAUDE-STORAGE.md:57-58` under "Development (Garage) `.env.local`", in `.env.example:103-104`, and in 13 files under `docs/implementation/s3-support/` (`CLAUDE_MD_UPDATE_SUMMARY, FILES_MODULE_S3_FIX, GARAGE_QUICKSTART, IMPLEMENTATION_COMPLETE, IMPORT_MODULE_S3_ISSUE, MIGRATION_QUICK_START, OPERATIONS_QUICK_REFERENCE, PHASE_4_COMPLETION, PHASE_5_MIGRATION_UTILITIES, PHASE_6_TESTING_VALIDATION, SETUP_COMPLETE, TEST_BUCKET_FIX, TEST_QUICK_FIX, UPGRADE_v2.1.0`). Same pair in all 15 working-tree files.
- **First appearance:** an earlier key id `GKd3…` in `56ac104c9` (2025-11-15, "initial implementation of Garage", `docs/.../GARAGE_QUICKSTART.md`, `SETUP_COMPLETE.md`); replaced by `GK92…` in `d04956745` (2025-11-15, "upgrade to latest version of Garage" — the docs) and `c2ec36b9d` (2025-11-15, `.env.example`); later copies in `ba104602f`, `26125cc65`, `e1ab406ad` (CLAUDE.md), `6c8fe4756`, `acaa0fe7e` (2025-11-22, `CLAUDE-STORAGE.md`). All author `sdeby`. It never appeared in `docker/garage/garage.toml`, any compose file, `configs/deployment/*`, workflows or scripts in any commit (`git log -S` + diff-line filter).
- **Deployed configs use placeholders / secrets:** `configs/deployment/env.template:111-112` (`__S3_ACCESS_KEY_ID__`), `deploy-vps-self-hosted.yml:612-613,654-655` (GitHub secrets), prod = Vault `secret/data/maagi/s3` (`scripts/vault-init.sh:472`). Garage keys are random per `garage key create` (`scripts/init-garage.sh:99`, `docs/implementation/s3-support/VPS_GARAGE_CONFIGURATION.md:159` uses `maagi-app`), so staging holds different ids unless the operator imported this one. Not verifiable statically: whether the GitHub secret `S3_ACCESS_KEY_ID` equals the documented key. Recommendation unchanged: delete from docs, rotate if ever used on staging.

### 3.2 `<DEFAULT_JWT>` locations
Working tree (3 files): `internal/shared/config/config.go:150,229`, `internal/shared/presentation/middleware/auth.go:172`, `.env.example:39`. History: 5 commits contain it; first `bc51072bc` (2025-08-10 "implement complete authentication system with JWT"), also `58944aee1`, `075428d9b`, `ff5902597`, `0a094f3d0`. A second, different weak literal ("your-sup…", 46 chars) is hard-coded in `cmd/generate-token/main.go:22` (SEC-28).

### 3.3 Other findings from the pattern sweeps (all classified)
| Item | Where | Class |
|---|---|---|
| `BEGIN PRIVATE KEY` | `payment_provider_credential_service_test.go:241`, `payment_provider_credential_repository_integration_test.go:22` (commit `19f90b05f`) | placeholder (`MII…` stubs) |
| `AKIAXXXXXXXXXXXXXXXX` | `CLAUDE-STORAGE.md:70` + 5 docs | placeholder |
| Stripe `pk_test_/sk_test_/whsec_` | `configs/app/.env.example:125-127`, 2 history commits (`secret_key: "sk_test_develo…"`) | placeholder |
| GitHub/Slack/Vault `hvs.`/Tailscale/npm/OpenAI/SendGrid/Google tokens | none in history | clean |
| Real `.env` (56 lines) | commit `a57dcb39c` 2025-08-09, deleted `58944aee1` 2025-08-15; values are `dev-…`/`maggi…`/`loca…` dev values | dev, historical (SEC-21) |
| `docs/implementation/backup_pre_migration_20250825_152042.sql` | added `91ff7e971` 2025-08-25, deleted `0b2b239ea` 2026-11-15; 4,345 lines; 7 users (4 `maagi-demo.com`, 3 `example.com`, `$2a$10$` bcrypt), 14 owners (fictional), 93+4 session rows (refresh tokens, expired), 5 properties | dev data, historical (SEC-21) |
| `frontend/maagi-ui-final/e2e/fixtures/.auth/agency.json` | tracked, 6 commits (`9ebe291d0`…`6a1f8c950`, 2026-05-03…22) | expired tokens, tenant `3be8…` "PrimeAxis Properties" (SEC-20) |
| `frontend/maagi-ui-final/e2e/fixtures.ts:5-6` | default `admin@primeaxisproperties.com` / `password123` | test credential (a real-looking agency domain; confirm it is a local tenant) |
| `frontend/maagi-ui/tests/fixtures/users.ts` | `*@test.maagi.com` / `Test<Role>123!` | test fixtures; match no seed (known mismatch) |
| `frontend/maagi-ui/tests/e2e/owner-*.spec.ts` | `admin123` typed into login forms | test credential |
| `bruno/**` | passwords via `{{process.env…}}`/vars; `bruno/environments/default.bru` uses `process.env.BRUNO_BASE_URL` | clean |
| `docs/postman/environments/maagi-local.postman_environment.json` | `token` = `REPL…` placeholder | clean |
| `king@kcra.com` login in docs | `reimport-live-smoke-checklist.md:33` password `<pw>…` placeholder | clean |
| `maagi_password` (DB) | `internal/shared/config/config.go:140`, `cmd/api/migrate.go:28`, compose dev default, `README.md:200`, `.env*.example`, many tests | default dev credential; the code default is also what an unset prod `DB_PASSWORD` would silently use (SEC-18) |
| `maagi_app` role created by migration with a default password | archived `20260201160000_enable_rls_tenant_isolation.sql:20` ("CI/CD overrides … via ALTER ROLE") | historical; both deploy workflows pre-create/ALTER the role with the real password (`deploy-production-hetzner.yml:288-299`, `deploy-vps-self-hosted.yml:1021-1024,1207`) |
| `staging-root-token` Vault dev token | `docker-compose.vps.yml:104,584` (SEC-15) | plausibly live on staging |
| `admin_token_change_me_in_production` | `docker/garage/garage.toml:47` (+`metrics_token` :48), `scripts/check-garage.sh:15`, `deploy-vps-self-hosted.yml:868`, `docker-compose.dev.yml:350` | placeholder used as a fallback (SEC-25) |
| Traefik basic-auth bcrypt hash | `configs/deployment/traefik/dynamic/middlewares.yml:54` (`admin:$2y$05$UVcR…`) | live-class (SEC-22); 9 obvious defaults tried offline, none matched |
| Vault unseal keys / root token | not in the repo; written to `/root/.vault-unseal-keys` and `/root/.vault-root-token` on the host (`scripts/vault-init.sh:30-31,155-175`) | design issue (SEC-03) |

## 4. Seed data / default users verdict
- **Fresh environments (post-baseline) are safe by construction.** The baseline inserts no users/tenants (only `rental.prospect_lifecycle_events` / `messaging.event_outbox` INSERTs). On every start the reference seeder runs (`cmd/api/main.go:136` on app startup, `cmd/api/migrate.go:143` for the prod `migrate up` one-shot): it upserts the system tenant and `sysadmin@maagi.com` seed-once (`internal/infrastructure/seed/system_tenant.go:37-45,148-165`). With `SYSADMIN_BOOTSTRAP_PASSWORD` unset (it is set only in `.env.local.example:182` and integration-test bootstraps) the account is seeded **locked (`!` hash) + status `pending`**; the demo company is not seeded (`20261105190043_…sql:6-8` says so). No deploy workflow or `env.template` sets the bootstrap variable.
- **Existing dev/staging/prod databases are not safe.** The 543 archived pre-baseline migrations ran in every environment and created `sysadmin@maagi.com` (system tenant `0000…0001`, metadata role "Platform Administrator") with a `$2a$10$` hash that I verified offline equals `password123` (`archive/pre-baseline-20261103/20251021000001_fix_admin_user_tenant_and_roles.sql:~100-125`, hash line 116), plus `admin@maagi-demo.com`, `manager@`, `finance@`, `renter01@`, `amadou.diop@example.com`, … in tenant `550e8400-…-0001` (`20250828120011_seed_comprehensive_data.sql:118-135`, `20251003000001/2`, `20260307000001`). `20261105190043_fix_demo_agency_admin_primary_role.sql:5-6` states the demo agency is "pre-existing on dev/staging/prod (migration-seeded)"; the cutover runbook says the seeders were "verified pre-cutover on dev + staging + prod"; `scripts/reset-production-passwords.sh` (header "Resets seeded user passwords on the production database") exists precisely because prod holds these users.
- **No guard.** No "must change password on first login" flag exists in code or schema; the reset script is copied to the DB host by `deploy-production-hetzner.yml:174-181` but never executed by any workflow; nothing checks the hash at startup. `CLAUDE.md` publishes `sysadmin@maagi.com` / `password123`. See SEC-01.
- CLAUDE.md claim "password123 for all test users" is true for dev seeds and for any env that was never reset; it is false for fresh baseline envs (sysadmin locked) and for the Playwright fixtures (`Test<Role>123!`).

## 5. Findings

### SEC-01 | High (latent Critical) | Seed/Auth | Platform-admin and demo accounts with a known default password exist in every environment that predates the baseline, including production
**Evidence:** `internal/infrastructure/database/migrations/archive/pre-baseline-20261103/20251021000001_fix_admin_user_tenant_and_roles.sql:116` (`'$2a$10$…', -- password123` for `sysadmin@maagi.com`, tenant `00000000-0000-0000-0000-000000000001`); `…/20250828120011_seed_comprehensive_data.sql:118-135` (demo users, same hash family); `internal/infrastructure/database/migrations/20261105190043_fix_demo_agency_admin_primary_role.sql:5-6` ("Pre-existing on dev/staging/prod (migration-seeded)"); `scripts/reset-production-passwords.sh:3-4,90-104` (manual; resets `sysadmin@maagi.com` and every user of tenant `550e8400-…-0001`); `.github/workflows/deploy-production-hetzner.yml:174-181` (script only copied); `CLAUDE.md` ("Default credentials: `password123`").
**Impact:** If the manual reset was never run on a given environment, anyone who has read `CLAUDE.md`/the repo can log into the production UI as the Platform Administrator (system tenant, platform-wide access; the `platform_admin_*` RLS policies and system-only routes key on that role — see L1) and as the demo agency admin. Login has no lockout (SEC-05). Cross-tenant takeover and data access for every agency.
**Confidence:** Confirmed (accounts, hash = `password123`, absence of any guard); Needs verification whether `reset-production-passwords.sh` was executed on prod/staging (the 2026-03-08 commit `a0eec05d3` "scripts for resetting default passwords" suggests it was meant to be) — verify by attempting login with the default password on staging/prod or inspecting `identity.users.updated_at`.
**Suggested direction:** Make rotation part of the deploy (a migration/startup check that refuses or locks accounts whose hash still matches the known default), delete or disable the demo tenant in production, and add a first-login password-change requirement for provisioned accounts.

### SEC-02 | High | gRPC | gRPC server is on in every deployed environment and has no authentication, TLS or tenant binding
**Evidence:** `configs/features/feature_flags.json:9-10` (`grpc_server_enabled: true`, `grpc_traffic_percent: 100`); `GRPC_SERVER_ENABLED=true` in `configs/deployment/env.template` and the production `.env` (`deploy-production-hetzner.yml:775`); `internal/grpc/server/server.go:129-141` (interceptor chain = recovery, prometheus, logging, `// TODO: Add authentication interceptor when ready`, twice); `:145` no `grpc.Creds`; `:214` `reflection.Register(s.server)` unconditionally; `:240-241` `net.Listen("tcp", ":9090")` (all interfaces); `internal/grpc/interceptors/auth.go:46-47` `NewAuthInterceptor` has no caller (`grep` over `cmd`, `internal`); services registered `:170-210`: Payment, Auth, Authorization, UserManagement, Notification, RenterManagement, Property, Listing; handlers take `tenant_id` from the request (`owner_payout_service.go:37-38`, same pattern across servers).
**Impact:** Port 9090 is not published in any compose file (prod app compose publishes only `127.0.0.1:8081`), so reachability is the Docker network `maagi-network` (Traefik, Vault, Redis, NATS, Temporal, Grafana/LGTM, OCR sidecar `ghcr.io/…/ocr:latest`) plus any host-network exposure on a developer machine (`make run-local` binds all interfaces). Any compromised or SSRF-able neighbour gets unauthenticated Auth/UserManagement/Payment/Property RPCs against any tenant, with server reflection to enumerate them. FLED-23 reached the same conclusion for the financial side; this is the whole server.
**Confidence:** Confirmed (no interceptor wired, no TLS, reflection on); reachability beyond the Docker network Needs verification (host firewall/network policy).
**Suggested direction:** Default `grpc_server_enabled` to false in committed flags/templates until an auth + tenant interceptor and TLS exist; disable reflection outside development; bind to loopback or an internal interface.

### SEC-03 | High | Deploy/Vault | Production Vault speaks plaintext HTTP on all interfaces and keeps its unseal keys and root token on the same host
**Evidence:** `configs/vault/vault.hcl:7-9` (`address = "0.0.0.0:8200"`, `tls_disable = true`; comment `:3-4` claims "bound to 127.0.0.1 on the host"); `deploy-production-hetzner.yml:699` (`VAULT_LISTEN_ADDR=0.0.0.0`) → `docker-compose.production-infra.yml:118` publishes `0.0.0.0:8200`; the TLS-enabled `docker/vault/config/vault-production.hcl` is not what the workflow deploys (`:594`); `docker-compose.production-infra.yml:140-189` auto-unseal sidecar reads `/root/.vault-unseal-keys` (3 shares, threshold 2, both created by `scripts/vault-init.sh:136-175`, root token saved at `/root/.vault-root-token`); the DB host's Vault Agent and the CI runner reach Vault over `http://` (`deploy-production-hetzner.yml:98-100,1284`).
**Impact:** AppRole `role_id/secret_id` logins, tokens and every KV secret (JWT secret, encryption keys, DB superuser password, S3 keys) cross the private network (and, if 8200 is reachable on the public interface, the Internet) unencrypted; Shamir splitting gives no protection because all shares sit next to Vault. `ufw` rules in `scripts/vps-setup.sh:92-118` do not filter Docker-published ports.
**Confidence:** Confirmed (config); Likely for public reachability — depends on a Hetzner Cloud firewall not in the repo.
**Suggested direction:** Bind to the private/Tailscale interface only, enable TLS on the deployed listener, and keep unseal shares off the application host (cloud auto-unseal or operator-held shares).

### SEC-04 | Medium | Deploy/DB | Production database port is published on all interfaces and the app↔DB link is unencrypted
**Evidence:** `docker-compose.production-db.yml:56-60` (`"5432:5432"`, comment "IMPORTANT: Firewall port 5432 on the public interface"); `internal/shared/config/config.go:146` (`DB_SSL_MODE` default `disable`; the production `.env` built in `deploy-production-hetzner.yml:700-756` never sets it; `:1087` `DB_SSLMODE:-disable`); `scripts/vault-dynamic-db-setup.sh:117` (`sslmode=disable` in the Vault connection URL); the `postgres:17-alpine` container has no TLS configured.
**Impact:** Protection is entirely an unverifiable external firewall (Docker's published ports bypass the host's UFW rules, so `scripts/vps-setup.sh:112` is moot); credentials and tenant data cross the Hetzner private network in cleartext. `--auth-host=scram-sha-256` and Vault-generated passwords reduce but do not remove the exposure.
**Confidence:** Confirmed (compose + code defaults); Needs verification of the Hetzner firewall rules.
**Suggested direction:** Publish on the private IP only, enable Postgres TLS and set `sslmode=verify-full`, and add a deploy-time check of what actually listens publicly.

### SEC-05 | Medium | Auth | Password login has no brute-force protection and a weak password policy; the YAML that claims otherwise is dead
**Evidence:** `internal/modules/auth/interfaces/http/routes.go:20-22` (login/register/refresh with only the audit middleware); `grep` for lockout/failed-attempt counters in `internal/modules/auth` finds only OTP attempts (`otp_service.go:203-239`) and health telemetry; `IPRateLimit` is applied only to public payment links (`financial_routes.go:227`); edge limit is Traefik `api-ratelimit` 10 rps/burst 20 per IP (`configs/deployment/traefik/dynamic/middlewares.yml:12-18`); password minimum 6 (`internal/modules/user/domain/user.go:59`, `password_reset_handler.go:136`, `user_service.go:46,65`, `user_handler.go:179`; 8 at registration `types.go:42`), no complexity/breach check; bcrypt `DefaultCost` (10) everywhere (`user/domain/user.go:64,180,205`) while `configs/app/production.yaml:52-58` says `bcrypt_cost: 12`, `max_login_attempts: 5`, `lockout_duration: 15m`.
**Impact:** Credential stuffing/guessing against any tenant account at ~36,000 attempts/hour/IP (more with distributed sources), with 6-character passwords allowed, and no alerting beyond telemetry. Combines with SEC-01 (known default passwords).
**Confidence:** Confirmed.
**Suggested direction:** Per-account and per-IP throttling plus temporary lockout on `/auth/login`, `/auth/refresh`, `/auth/discover`, tenant registration; raise the minimum length and enforce one policy in one place; raise the bcrypt cost.

### SEC-06 | Medium | Vault | The API's Vault policy is a wildcard over every secret, including those the API has no reason to read
**Evidence:** `docker/vault/policies/maagi-api.hcl` (`secret/data/maagi/*` read; `secret/data/maagi/encryption/*` create/update/read); secrets stored under that prefix by `scripts/vault-init.sh:385-515` (`database` = DB superuser + app password, `auth` = JWT secret, `redis`, `smtp`, `s3`, `s3-backup`, `deployment/servers` = server hosts); `docker/vault/policies/deploy-policy.hcl` (CI token reads `secret/data/maagi/database`).
**Impact:** Any code execution in the API process (e.g. SEC-12 chain, a deserialization or template bug) yields the database superuser password, the DB-backup bucket credential and the ability to overwrite the encryption key versions (data loss). The CI OIDC role can read the production DB password.
**Confidence:** Confirmed.
**Suggested direction:** One narrow policy per consumer (API: its own secrets + dynamic DB creds only; no write on encryption keys at runtime; CI: deployment paths only).

### SEC-07 | Medium | Backup | Database backups are unencrypted dumps in object storage
**Evidence:** `docker/backup/backup.sh:16-19,32` (`pg_dump … | gzip` → `aws s3 cp`, no gpg/age/openssl, no `--sse`); credentials from Vault path `secret/data/maagi/s3-backup` (`configs/vault/agent/db-secrets.env.tpl:6-11`); bucket `maagi-db-backups` (`docker-compose.production-db.yml`).
**Impact:** One object read = every tenant's data (password hashes, ciphertext of encrypted fields, PII). The DOC-01 lead (client-chosen bucket/key presigned by the API) makes this the prize; whether the app's S3 key can read it depends on key scoping — to my knowledge Hetzner Object Storage credentials are project-wide, so two keys from one project would both reach the backups bucket (Needs verification).
**Confidence:** Confirmed (no encryption); Needs verification (key scoping).
**Suggested direction:** Encrypt dumps client-side with a key kept outside the bucket's credential domain, give backups a separate project/account, and restrict delete rights.

### SEC-08 | Medium | CI | The Go merge gate has no vet/lint/vuln scan and the security scanner cannot fail
**Evidence:** `integration-tests.yml:42-136` (PR: `make test` + scoped `make test-integration`; no `go vet`, `golangci-lint`, `govulncheck`, `gosec`); `Makefile:11,27` (`test-unit` runs `-vet=off -short`; `vet` is a separate target CI never calls); `internal/architecture/testdata/unit_excluded_packages.txt` excludes 42 packages from the unit lane, including `internal/modules/files/infrastructure/storage` (S3 + `ValidateTenantAccess`), `internal/modules/files/application/services`, `internal/modules/user/application/services`, `…/user/infrastructure/repositories`, `internal/modules/owner*`, `internal/modules/rental/presentation/handlers`, `internal/modules/tenant/application/services`, `cmd/api/bootstrap/modules`; `security-scan.yml:15` `continue-on-error: true`, no `exit-code`, `skip-files: "go.sum"`, `skip-dirs: …docs…`, `@master` (SEC-09); `deploy-vps-self-hosted.yml:202,205,244-245` frontend `npm run lint || echo` and `type-check || echo`; `ci-pr.yml` builds only; no Playwright and no `npm audit` in any workflow. Whether a status check is *required* for merge is a branch-protection setting not visible in YAML.
**Impact:** Security-relevant packages ship with no CI signal; a vulnerable dependency or a lint-detectable bug never blocks a merge; Trivy findings are advisory only.
**Confidence:** Confirmed (YAML); Needs verification for branch-protection.
**Suggested direction:** Add `go vet` + `golangci-lint` + `govulncheck` (blocking on fixable HIGH) to the PR workflow, fix or delete the 42 excluded packages, and make Trivy gate on exit-code.

### SEC-09 | Medium | CI/Supply chain | Mutable references everywhere in the build/deploy path
**Evidence:** third-party actions by tag only (`tailscale/github-action@v4`, `dorny/paths-filter@v4`, `docker/*@v3-v7`, `actions/github-script@v7`; none pinned to a SHA: 0 of 16 active distinct references); `security-scan.yml:21` `aquasecurity/trivy-action@master`; `deploy-production-hetzner.yml:83,482,1275` `tailscale … version: latest`; `api-guard.yml:53` `npx --yes @redocly/cli@latest`; production deploy default tag `latest-amd64` (`deploy-production-hetzner.yml:41-43,341,661`) while `build-production-images.yml:181-182` also pushes immutable short-sha tags; `docker-compose.production-infra.yml:532` `ghcr.io/ethoscloud/maagi/ocr:latest`; Dockerfile bases by tag (`golang:1.27-alpine`, `alpine:3.22`, `nginx:alpine`, `node:22-alpine`, `python:3.11-slim`); `provenance: false` on every build, no cosign/SBOM/attestation, no scan of built images.
**Impact:** A compromised tag of any action or base image runs with the deploy job's Vault token / SSH access; a force-moved `latest-amd64` deploys unreviewed code to production.
**Confidence:** Confirmed.
**Suggested direction:** Pin actions and bases to digests, deploy by immutable tag/digest, sign images, scan them in the build job.

### SEC-10 | Medium | CI/Secrets | Deploy secrets travel on command lines, host keys are never verified, and staging echoes its secrets (extends ENV-04)
**Evidence:** production: `deploy-production-hetzner.yml:199-200` (`echo '${{ secrets.VAULT_DB_ROLE_ID }}' > …`, `…SECRET_ID…` inside the SSH command string), `:838` (`echo ${{ secrets.GITHUB_TOKEN }} | docker login …` expanded into the remote command), `:288-299` (`maagi_app` password interpolated into a `psql -c` on the DB host; failure swallowed by `|| echo "RLS role configuration failed"`), `:240` `sudo chmod 644 /opt/maagi-db/secrets/*.env` (Vault-rendered DB + backup credentials made world-readable on the DB host); `StrictHostKeyChecking=no` 49× in the production and 26× in the staging workflow; staging `deploy-vps-self-hosted.yml:639-676`: the closing quote of the ssh command string precedes `DB_PASS="$DB_PASS" … S3_SECRET_ACCESS_KEY="$S3_SECRET_ACCESS_KEY"` — ssh appends those words to the remote command, so the final `echo '✓ Environment file created from template'` prints every secret value into the job log (masked by GitHub only because they are registered secrets).
**Impact:** Secrets in remote process lists/audit logs, no protection against a swapped SSH host, one failed masking turns the Actions log into a secret store, local users on the DB server can read the DB and backup credentials.
**Confidence:** Confirmed.
**Suggested direction:** Stream secrets over stdin/`scp` of a 0600 file, pin the host key, drop the stray arguments, rendered secret files 0600 owned by the consumer.

### SEC-11 | Medium | CI/Gating | The production workflow's gates can be sidestepped and its inputs reach shell unquoted
**Evidence:** `deploy-production-hetzner.yml:27-33` input `environment` offers `staging|production`, applied at `:71,464,1264` (a third environment `production-preview` exists at `:1241`) while the target servers come from Vault (`:117-146`) and the repo-level secret `APP_VPS_HOST`; job `ensure-images` (`:320-329`) has no `environment:` and uses `actions: write` to `createWorkflowDispatch` of `build-production-images.yml` on `ref: main` (`:379-386`); `${{ inputs.image_tag }}` / `${{ inputs.retention_minutes }}` interpolated into `run:` (`:341,433,661,1032,1042,1421`); Vault OIDC role bound only to `sub = repo:<repo>:ref:refs/heads/main` (`scripts/vault-oidc-setup.sh:157-159`), not to an environment; header comment `:21` says server details are "not GitHub secrets" but `APP_VPS_HOST` is one. `build-multiarch.yml:52` runs a `workflow_dispatch`-able job on the `self-hosted` runner from any ref.
**Impact:** Anyone allowed to dispatch can run the production deployment under the (possibly weaker) `staging` environment rules, and a crafted `image_tag` executes in the deploy job that holds the Vault token and SSH access. Required reviewers cannot be seen in YAML.
**Confidence:** Confirmed (YAML); Needs verification of the `production`/`staging` environment protection rules, and of the org's OIDC `sub` template (jobs with `environment:` normally get `…:environment:<name>`, which would not match the bound claim — verify what is actually configured).
**Suggested direction:** Derive the environment from the target, validate inputs against a strict pattern (pass via `env:`, quote), gate every job that touches production with the production environment, bind the Vault role to the environment claim.

### SEC-12 | Medium | Container | Headless Chromium runs without its sandbox inside the API container
**Evidence:** `docker/backend/Dockerfile:50-54` (`chromium`, `ENV CHROMEDP_NO_SANDBOX=true`); `internal/modules/documents/infrastructure/rendering/pdf_converter_chromedp.go:36-41` (`no-sandbox`), `pdf_converter.go:321-325` (`--no-sandbox … file://<html>`); template HTML is tenant-authored (documents module; sanitizer exists: `rendering/sanitizer.go`, `security_validator.go:111`).
**Impact:** A renderer exploit or a sanitizer bypass runs as `appuser` next to the API process whose environment holds `VAULT_SECRET_ID`/`ENCRYPTION_KEY` (`.env` via `env_file`) and with network access to Vault, Redis, NATS and the unauthenticated gRPC port (SEC-02). Defense in depth only; no direct exploit shown.
**Confidence:** Confirmed (flags); exploitation Needs verification (documents agent owns the sanitizer review).
**Suggested direction:** Run the renderer in its own container/user namespace with no secrets and no network, keep the sandbox on.

### SEC-13 | Medium | Edge | No effective Content-Security-Policy; nginx's own security headers are dropped; the legacy VPS nginx is HTTP-only
**Evidence:** Traefik `security-headers` (`middlewares.yml:24-38`) sets nosniff, frameDeny, HSTS (1y, subdomains, preload), `Referrer-Policy` — no CSP, no Permissions-Policy, deprecated `browserXssFilter`; it is not attached to the `ws` router (`routing.yml.tpl:25-31`). `docker/frontend/nginx.conf:11` CSP is `default-src 'self' http: https: data: blob: 'unsafe-inline'` (allows any http(s) source and inline script) and that file is not used in production because the container mounts `nginx-static-only.conf` over `/etc/nginx/nginx.conf` (`docker-compose.production-app.yml:106`, `docker-compose.vps.yml:166`) which sets no headers; `docker/frontend-final/nginx.conf:11-14` server-level `add_header` lines are not inherited by `location /` / static locations that define their own `add_header` (nginx rule), so X-Frame-Options/nosniff/Referrer-Policy are not emitted by that container at all; `configs/deployment/nginx.conf:97-100,246` HTTP only, redirect and TLS server commented out, `ssl_ciphers HIGH:!aNULL:!MD5` in the commented block; no TLS options (min version/ciphers) in Traefik `tls.yml` (Traefik defaults apply: TLS 1.2+).
**Impact:** No CSP means any XSS (e.g. unsanitised `v-html`, template preview, Tiptap content — Phase 3) runs unrestricted and tokens are in localStorage; tokens exfiltrate freely.
**Confidence:** Confirmed.
**Suggested direction:** Add a real CSP (script-src self, no inline) at Traefik, remove dead nginx configs, set Permissions-Policy.

### SEC-14 | Medium | Logging | One-time tokens in URLs are written to request logs
**Evidence:** reset/magic-link/invitation links carry the token in the query string (`password_reset_service.go:159`, `magic_link_service.go:168`, `team_invitation_service.go:359`, `renter_invitation_service.go:227`, `portal_invite_event_handler.go:161`); API uses `gin.Default()` (`cmd/api/bootstrap/router.go:19`) whose logger prints `path?rawquery` (affects `GET /api/v1/users/invitations/validate?token=`, `/ws?token=`, SSE query tokens); the frontend nginx logs `"$request"` for all statuses (`nginx-static-only.conf:24-26`; `configs/deployment/nginx.conf:20-22` also logs `$http_x_forwarded_for`) into the unrotated `nginx-logs` volume (`docker-compose.production-app.yml:107,134`); Traefik's access log only records 400-599 (`traefik.yml:96-101`) and so mostly misses these.
**Impact:** Live reset/magic-link/invitation tokens and WebSocket/SSE JWTs sit in plain-text logs on the app host for as long as the logs live (prod API container has no log rotation — ENV-03). Anyone with host/log access can take over a pending account within the token's validity.
**Confidence:** Confirmed for the Gin logger and nginx; Likely for Traefik (depends on `RequestPath` content for 4xx/5xx).
**Suggested direction:** Move tokens to POST bodies or URL fragments, redact queries in the Gin/nginx log format, rotate the nginx log volume.

### SEC-15 | Medium | Staging | Staging Vault runs in dev mode with a default root token that is in the repo
**Evidence:** `docker-compose.vps.yml:584` (`server -dev -dev-root-token-id=${VAULT_DEV_ROOT_TOKEN:-staging-root-token}`), `:104` API `VAULT_TOKEN=${VAULT_TOKEN:-staging-…}`, `:572-573` dev listener `0.0.0.0:8200`, comment `:411-413`; port published to `127.0.0.1` only (`:579`), `USE_VAULT_ENCRYPTION` defaults true (`:105`).
**Impact:** Any container on `maagi-network` (Grafana/LGTM, Temporal UI, OCR…) can use a public root token; dev-mode Vault is in-memory, so keys/secrets stored there are lost on restart — Needs verification whether staging encryption keys live only there (`ENCRYPTION_KEY` is also in `.env`, `env.template:46`).
**Confidence:** Confirmed (config); data-loss aspect Needs verification.
**Suggested direction:** Do not run dev-mode Vault on a shared host; use a generated token from secrets if it must stay.

### SEC-16 | Medium | Docs/Config | `configs/app/*.yaml` is dead configuration that advertises security controls
**Evidence:** no Go code references `configs/app`/`production.yaml` (`grep` over `cmd`, `internal`; the only YAML loaders are authz templates, persona routes, payment catalog, role templates); `configs/app/production.yaml:21,52-58,89` (`ssl_mode: require`, `bcrypt_cost: 12`, `session_timeout: 2h`, `max_login_attempts: 5`, `lockout_duration: 15m`, `server_side_encryption: AES256`), `staging-go-1.25.yaml:35,90,115-118` (`pprof_port: 6060`, `tls_enabled: false`); `CLAUDE.md:520` and `configs/README.md:125` say these are loaded.
**Impact:** Reviewers and operators assume lockout, TLS to Postgres and SSE exist; none does (SEC-04, SEC-05, SEC-17).
**Confidence:** Confirmed.
**Suggested direction:** Delete or wire them; never keep unenforced security settings in config.

### SEC-17 | Medium | Docs | Security claims contradicted by code (consolidated)
| Claim (where) | Reality |
|---|---|
| "AES-256 at rest" for storage (`CLAUDE.md:33`, `CLAUDE-STORAGE.md:144`, `configs/app/production.yaml:89`) | no SSE parameters anywhere in Go (`grep ServerSideEncryption` = 0); `files/application/services/encrypted_file_service.go` is never constructed; staging Garage is plain HTTP (`env.template:113,117`); only field-level encryption of selected columns exists |
| "All API endpoints (except registration/login) require JWT" (`README.md:99`) | public: payment links, `POST /payments/webhooks/:provider`, `/health*`, `/metrics`, `/public/files/*`, wizard-status, invitations, passkey login, WS/SSE query tokens |
| Vault "bound to 127.0.0.1 on the host" (`configs/vault/vault.hcl:3-4`) | production publishes `0.0.0.0:8200` (SEC-03) |
| Temporal basic-auth credentials "NOT committed … `middlewares.yml.tpl`" and UI public at `temporal.maagi.app` (`docs/operations/temporal.md:21,35`) | no `.tpl` exists; a bcrypt hash is committed in `middlewares.yml:54`; UI routes at `/temporal` behind Tailnet cert + `dashboard-auth` |
| Brute-force detection / lockout rules (`docs/security/SECURITY_MONITORING_SETUP.md:240-281`, `AUDIT_LOGGING_SYSTEM.md:552`) | no rule engine in code; only a unit-test string |
| `JWT_EXPIRES_IN=3600` (`README.md:205`) | `time.ParseDuration("3600")` fails (no unit) → silently falls back to 24h (`config.go:422-432`) |
| CLAUDE.md "Default credentials `password123` for all test users" | see §4 |
| "Server connection details are read from Vault, not GitHub secrets" (`deploy-production-hetzner.yml:21`) | `APP_VPS_HOST` is a GitHub secret (`:99,118,544…`) |
| Frontend/Playwright E2E in CI (CLAUDE.md testing strategy) | no workflow runs Playwright or vitest |
**Confidence:** Confirmed. **Suggested direction:** Correct the docs or implement the control; for AES-256 at rest decide between provider SSE, SSE-C/KMS, or app-level file encryption.

### SEC-18 | Low | Config | Startup validation barely validates
**Evidence:** `internal/shared/config/config.go:228-237` (`validate()`: only `JWT.Secret == <DEFAULT_JWT> && Env == "production"` and `Database.Password == ""`); `:140` `DB_PASSWORD` defaults to `maagi_pa…` so the empty check can never fire; `:132` `SERVER_ENV` is free text; no minimum JWT secret length, no `ENCRYPTION_KEY`/Redis/NATS checks, `:355-385` dev origins always allowed (ENV-05).
**Impact:** A mistyped `SERVER_ENV` or a missing `DB_PASSWORD`/`JWT_SECRET` silently runs with defaults (see ENV-01/02).
**Confidence:** Confirmed. **Suggested direction:** Fail closed on empty/short/default secrets and unknown environment names.

### SEC-19 | Low | Secrets | Garage key pair committed in docs and `.env.example`
**Evidence:** see §3.1 (`CLAUDE-STORAGE.md:57-58`, `.env.example:103-104`, 13 docs; first `c2ec36b9d`/`d04956745`, 2025-11-15; earlier id `GKd3…` in `56ac104c9`).
**Impact:** None demonstrated (dev Garage on `localhost:3902`); becomes Critical only if the same pair was imported into staging/prod Garage or the GitHub secret.
**Confidence:** Confirmed present; Likely dev-only. **Suggested direction:** Replace with `<…>` placeholders (as `.env.local.example` already does) and rotate if ever reused.

### SEC-20 | Low | Secrets | Playwright storage state with JWTs is tracked in git
**Evidence:** `frontend/maagi-ui-final/e2e/fixtures/.auth/agency.json` (13 KB: `maagi_access_token`, `maagi_refresh_token`, `maagi_user_data` for `admin@primeaxisproperties.com`, role agency_owner, tenant `3be8…`; access exp 2026-05-22, refresh exp 2026-05-29, both expired); added/updated in 6 commits (`9ebe291d0`, `7405c7357`, `1478d533e`, `e86f6cfaa`, `6a1f8c950`…); `.gitignore` has no `.auth` rule; `frontend/maagi-ui/tests/fixtures/.auth/{admin,user}.json` also tracked (28-byte stubs); default password `password123` in `e2e/fixtures.ts:6`.
**Impact:** Expired now, but the file is regenerated by every e2e login (`auth.setup.ts`) and will be re-committed with live tokens by any `git add -A`; with the staging fail-open JWT secret (ENV-01) a token is also forgeable anyway.
**Confidence:** Confirmed. **Suggested direction:** `git rm --cached` + ignore `**/.auth/`; confirm "PrimeAxis Properties" is a local test tenant and not a customer.

### SEC-21 | Low | Secrets/History | A database dump and a real `.env` remain in history
**Evidence:** `91ff7e971:docs/implementation/backup_pre_migration_20250825_152042.sql` (pg_dump 17.6 with `COPY` data: `public.users`/`user_management.users` 7 rows, bcrypt `$2a$10$`, 14 owners, `auth.sessions` 93 rows + `public.sessions` 4 rows incl. refresh tokens); deleted by `0b2b239ea` (2026-11-15) but not purged (the 2026-11-16 rewrite only removed blobs >5 MB); `a57dcb39c:.env` (dev values) deleted `58944aee1`.
**Impact:** Dev/demo data and expired tokens only; hashes are the `password123` family (SEC-01). Pre-rewrite objects may persist in forks/clones and GitHub PR refs.
**Confidence:** Confirmed. **Suggested direction:** Treat as public; no rotation needed beyond SEC-01.

### SEC-22 | Low | Edge | Dashboard basic-auth hash committed with a low bcrypt cost
**Evidence:** `configs/deployment/traefik/dynamic/middlewares.yml:46-54` (`admin:$2y$05$…`, comment "bcrypt is one-way so the hash is public-safe"); guards `/traefik` (`docker-compose.production-infra.yml:53`) and the Temporal UI (`:512`).
**Impact:** Offline guessing at cost 5 (~32 iterations) is cheap; gated by Tailnet reachability. Nine common defaults did not match.
**Confidence:** Confirmed. **Suggested direction:** Render the hash from a secret at deploy time and use cost ≥ 12.

### SEC-23 | Low | Edge | Trusted-proxy list lets Tailnet/private clients spoof their IP
**Evidence:** `cmd/api/bootstrap/router.go:25` trusts `10/8, 172.16/12, 192.168/16, 100.64/10, loopback`; `IPRateLimit` and audit logging use `c.ClientIP()` (`ip_rate_limit.go:27`); `configs/deployment/nginx.conf:75-76` uses `$proxy_add_x_forwarded_for`.
**Impact:** Gin returns the right-most untrusted XFF entry, or the left-most when every hop is trusted — so a client whose real address is Tailscale/RFC1918 (all staging users; any Docker-network peer) can set `X-Forwarded-For` to dodge the 60/min public-link limiter and falsify the audit IP. Production behind Traefik is not affected for public clients because Traefik overwrites inbound XFF (no `forwardedHeaders.trustedIPs` in `traefik.yml`).
**Confidence:** Confirmed (logic); Likely (impact). **Suggested direction:** Trust only the proxy's actual address(es).

### SEC-24 | Low | Realtime | WebSocket origin check is a substring match
**Evidence:** `internal/modules/realtime/handlers/websocket_handler.go:57-90` (`strings.Contains(origin, "localhost")`, `"127.0.0.1"`, `"10.89.0"`, `HasSuffix .ts.net/.tailscale.com`, empty Origin accepted).
**Impact:** `https://localhost.evil.test` passes; any tailnet owner can serve from `*.ts.net`. Low because the socket authenticates with a query-string token, not ambient cookies — but see PLT-01 for what the hub then relays.
**Confidence:** Confirmed. **Suggested direction:** Exact-match the configured origins.

### SEC-25 | Low | Config | Dev stack exposes everything on all interfaces with default credentials
**Evidence:** `docker-compose.dev.yml:17-18,42-44,69-70,96-99,221-222,343-347,508-509,541-542` (Postgres `maagi_password`, NATS client+monitor, Redis without password unless set, Grafana `admin`/`admin123` `:101`, Vault 8200, Garage admin/S3/K2V/web, Temporal 7233 + UI, mailhog); Garage `admin_token`/`metrics_token` placeholders committed in `docker/garage/garage.toml:47-48` and shipped to staging (`deploy-vps-self-hosted.yml:460`) while `check-garage.sh:15` and `:868` fall back to the same placeholder token; whether Garage prefers the `GARAGE_ADMIN_TOKEN` env var over the TOML value is Needs verification.
**Impact:** Any host on a developer's network; on staging the Garage admin API is loopback-only but reachable from containers.
**Confidence:** Confirmed. **Suggested direction:** Bind dev ports to `127.0.0.1`; remove the placeholder tokens from the shipped TOML.

### SEC-26 | Low | Dependencies | Libraries worth a closer look (needs govulncheck / npm audit confirmation)
- Go (`go.mod`, `go 1.27`/`toolchain go1.27.3`, `x/crypto 0.53.0`, `x/net 0.56.0`, `grpc 1.81.1`, `gin 1.12.0`, `pgx 5.10.0`, `jwt/v5 5.3.0` — current-looking; tokens are parsed with an HMAC-method check in all four parsers): `github.com/aws/aws-sdk-go v1.55.8` (v1 reached end-of-support in July 2025; used by `files/infrastructure/storage/{s3_storage,bucket_manager,s3_utils}.go`, alongside `minio-go`) — replace; `jung-kurt/gofpdf/v2` (archived upstream); `lib/pq` (maintenance mode, used next to pgx); indirect `robfig/cron v1.2.0` (abandoned); `go-webauthn v0.15.0` (library behaviour is the AUTH-03 residual unknown).
- Frontend: `maagi-ui-final` `jspdf ^2.5.2` (older 2.x had DoS/ReDoS advisories fixed in 3.x — confirm), `html2pdf.js`, `marked ^17`, Tiptap, `playwright` listed under `dependencies` (not devDependencies); `maagi-ui` keeps `axios ^1.15` and `vue-i18n` under devDependencies (works, mislabeled). Neither package depends on DOMPurify/sanitize-html; `v-html` appears in 9 files of `maagi-ui` (mostly static SVG icon strings; `AdaptiveDashboard.vue:124,154` bind `content`) and 2 in `maagi-ui-final` (`TemplatePreview.vue:204` fallback, plus `ShadowPreview.vue:63`/`TemplatePreview.vue:158` `shadowRoot.innerHTML`) — Phase 3 to check sources.
**Confidence:** Likely. **Suggested direction:** Act on the scanner output; plan the aws-sdk-go v1 → v2 migration.

### SEC-27 | Low | Edge | Smaller hygiene items
**Evidence:** `configs/deployment/nginx.conf:30` `client_max_body_size 50M` vs the import handler's 200M limit (uploads over 50M fail with 413 at this edge — functional, and the reason an IMP upload may work on one environment but not another); `:103-118` WebSocket timeouts 7d (comment says 24h) and no `limit_req` on `/ws`; no `server_tokens off`; `docker/frontend-final/nginx.conf:67` 10M body limit; Traefik `/api` limiter 10 rps/20 burst (`middlewares.yml:12-18`) applies to all `/api` routes alike (webhooks, public links, login); HTTP/3 advertised (`traefik.yml:49-51`) without UDP/443 being published (`ports: 80, 443` TCP only).
**Confidence:** Confirmed.

### SEC-28 | Info | Secrets | Hard-coded credentials in helpers
`cmd/generate-token/main.go:22` hard-codes a JWT secret and the demo tenant/user (token minter for `agency_admin`); ~45 `scripts/ops/smoke-e2e-*.sh` default `USER_PASSWORD=password123` against `admin@maagi-demo.com`/`sysadmin@maagi.com` ("dev/staging seed" — implies staging still carries the demo accounts); `scripts/add-finance-manager-role.sql:94` contains a bcrypt hash of `password123`.

### SEC-29 | Info | Auth | Token lifetimes and revocation
Access token 24h (`config.go:151`, `JWT_EXPIRES_IN=86400s` in `.env.example:40`, `env.template`, prod workflow `:725`), refresh JWT 7d (`authentication_service.go:457,539`); no session check in either middleware (RLEA-16). Pprof is opt-in on a separate loopback-intended listener (`cmd/api/main.go:276-293`, `MAAGI_PPROF_ADDR` set in no deploy file); `internal/performance/http.go:418 EnableHTTPProfiling` (gin `/debug/pprof`) has no caller. Swagger/`/test` mounted only when `Server.Env != production` (`router.go:82`; staging is "development" per ENV-01).

### SEC-30 | Info | Positive | Controls that hold up
- Prod `.env` sets `SERVER_ENV=production`, `SELF_SIGNUP_ENABLED=false`, JWT secret and DB/S3 secrets from Vault (`deploy-production-hetzner.yml:725-775`); production DB uses `scram-sha-256`; Redis/NATS/Postgres(staging)/Grafana/OTLP bound to `127.0.0.1` in prod/staging composes; the API is published only on `127.0.0.1:8081` and Traefik routes only `PathPrefix(/api)` and `/ws` to it, so `/metrics`, `/health*`, Swagger and gRPC are not reachable from the Internet through the edge.
- Vault OIDC `deploy` role is bound to `repo:<repo>:ref:refs/heads/main` with 30-minute max TTL (`vault-oidc-setup.sh:152-163`); no `pull_request_target`, no `pull_request` on self-hosted runners; `permissions:` are set on `api-guard`, `build-ocr-image`, and the id-token jobs of the production workflow; staging `.env` is mode 600 and production `.env` is `scp`'d as a file; DB role pre-creation uses Vault passwords.
- Backend image runs as non-root `appuser`; `frontend-final` runs as `nginx`; `.dockerignore` excludes `.env*`, `.git`, `scripts/`, `bruno/`, tests.
- Fresh-environment sysadmin is seeded locked (§4); `bruno/` and Postman files carry no credentials; no Stripe/GitHub/Vault/Slack/AWS tokens anywhere in history.

## 6. Cross-module leads
- Documents (Phase 1): confirm the HTML sanitizer/`security_validator` blocks `<iframe>`, `<img src=http://internal>`, `<link>`, `<script>`, `@import` and `file:` before Chromium (SEC-12); PDF render runs next to secrets.
- Auth (Phase 1): SEC-01 + SEC-05 make `platform_admin_*` policy abuse (L1) trivially reachable if the default sysadmin password survives; check forgot-password for locked/`pending` sysadmin accounts.
- Files/DOC-01: backups bucket reachable from the app credential? (SEC-07); `S3_USE_SSL=false` on staging.
- Realtime (PLT-01): origin check weak (SEC-24); logs record `?token=` (SEC-14).
- gRPC (FLED-23): the whole server is unauthenticated (SEC-02), not only the financial service; owner payout/statement services are *not* registered (`server.go:170-210`).
- Frontend (Phase 3): no CSP (SEC-13), `v-html` + Tiptap/template preview sources, committed `.auth` state (SEC-20), E2E default `password123`.
- Import (IMP lead): nginx `client_max_body_size 50M` vs 200M ZIP handler (SEC-27).
- Platform/health: `/metrics` is unauthenticated on the API port but not routed at the edge; internal reachability only.

## 7. Not verified statically and why
- Whether `reset-production-passwords.sh` ran on prod/staging, and whether the GitHub secret `S3_ACCESS_KEY_ID` equals the documented Garage key (needs login attempt / GitHub settings).
- Hetzner Cloud firewall rules for 5432/8200, host `daemon.json` log options (ENV-03), UFW state on VPS hosts.
- GitHub environment protection (required reviewers, branch restrictions), branch protection/required checks, repo default `GITHUB_TOKEN` permission, org OIDC `sub` template, whether Dependabot/secret scanning/push protection is enabled.
- Garage precedence of `GARAGE_ADMIN_TOKEN` env over `garage.toml` `admin_token`; Hetzner Object Storage credential scoping.
- Traefik `RequestPath` content in access logs; actual TLS protocol/cipher negotiation (no live probe).
- Dependency CVEs (aws-sdk-go v1, jspdf, x/* versions): need govulncheck / npm audit output.

## Status: complete
