
## 7. Findings

### OPS-01 | Medium | Migrations / Deploy | Production pre-flight `migrate up` runs as the Postgres superuser; `migration_role` is never used by Goose in prod
**Evidence:** `.github/workflows/deploy-production-hetzner.yml:1052-1089` — the one-shot loads only `DB_(HOST|PORT|NAME|USER|SSLMODE)` from `.env` and the *superuser* password from Vault `secret/maagi/database`:
```
-e DB_USER="${DB_USER:-maagi_user}" -e DB_PASSWORD="${DB_PASSWORD}" … /home/appuser/main migrate up
```
`DB_MIGRATION_USER/PASSWORD` are not passed, and `cmd/api/migrate.go:19-36` reads only env (no Vault). `DB_USER=maagi_user` is `POSTGRES_USER` of the DB container (`docker-compose.production-db.yml:44`) = superuser. The workflow/`env.template` comments and `PHASE5-RUNBOOK.md` say prod Goose runs as `migration_role`.
**Impact:** every post-baseline object (`commission_rules`, `prospect_proformas`, `payment_links`, `renter_payment_preferences`, `lookup_payment_link_by_hash`) is likely owned by `maagi_user`, not `migration_role`: `ALTER DEFAULT PRIVILEGES FOR ROLE migration_role` does not apply, the `migration_role`-based SuperPgxPool (auth/audit/outbox) has no privilege on them, and the first migration ever run as `migration_role` (the stated end state) fails with "must be owner of table". SECURITY DEFINER functions owned by a superuser widen the blast radius of any future definer bug. The `architecture/migration_role_runnable_test.go` guard proves SQL is *runnable*, not that prod *runs* it so.
**Confidence:** Confirmed (workflow code); table ownership on prod Needs verification (`SELECT tableowner FROM pg_tables WHERE tablename IN ('payment_links','commission_rules')`).
**Suggested direction:** pass `DB_MIGRATION_*` (from Vault `secret/maagi/migration`) to the one-shot, fail the step if the connected role is not `migration_role`, and `REASSIGN OWNED`/`ALTER … OWNER` the four new tables once.

### OPS-02 | Medium | Secrets / DB roles | The prod API process holds and uses the Postgres superuser credential
**Evidence:** `config.go:520-531` loads `secret/maagi/database` `password` into `cfg.Database.Password` (user `maagi_user`, superuser); `cmd/api/main.go:353` builds the outbox `LISTEN/NOTIFY` listener from `app.Config.GetDatabaseDSN()` (`UseListenNotify: true`, `processor.go:57,75`); when `secret/maagi/migration` is not provisioned `GetMigrationDSN()` falls back to the same superuser for the SuperPgxPool (`config.go:267-281`). `PROGRESS.md:17`: "Phase 7 — Remove superuser from runtime `.env` — Pending".
**Impact:** any RCE/SSRF/SQL-injection primitive in the API that reaches `database/sql` or the listener DSN (PLT-02 class) can authenticate as superuser (RLS bypass, `COPY … PROGRAM`). It also makes the "runtime is `maagi_app` → `SET ROLE app_user`" model (the RLS defence-in-depth claim in `main.go:171-181`) not true for the whole process.
**Confidence:** Confirmed (code); whether `secret/maagi/migration` exists on prod Needs verification.
**Suggested direction:** run the LISTEN connection with the app role (LISTEN needs no privilege), drop `DB_PASSWORD` from the API's Vault policy, keep the superuser only in the migration one-shot.

### OPS-03 | High | Migrations / DR | A fresh or rebuilt production database cannot be bootstrapped from the repo
**Evidence:** `20261103201816_baseline_schema.sql:3-6` "PREREQ (bootstrap/superuser): the app roles (`migration_role`, `app_user`, `app_readonly`, `maagi_app`), `GRANT CREATE ON DATABASE`, and the extensions … are NOT in this file"; role memberships (`GRANT app_user TO maagi_app WITH INHERIT FALSE, SET TRUE` …) are cluster-level and absent from `pg_dump` output (cutover runbook). `deploy-production-hetzner.yml:262-300` creates **only** `maagi_app`; `docker-compose.production-db.yml` mounts an empty `database/init` (created with `mkdir`, `:148`); `scripts/dev-bootstrap-db.sh:4` says "Production gets them from the deploy workflow" (false); `scripts/docker-init/01-infrastructure.sql` is stale and not mounted; `docs/BACKLOG.md:37` "Fresh-env bootstrap … PENDING". The `SYSADMIN_BOOTSTRAP_PASSWORD` env must also be set or the sysadmin is seeded locked.
**Impact:** a new Hetzner DB server, a DR rebuild, or a restored-into-empty-cluster scenario has no working procedure: the baseline fails (`permission denied`/missing roles), or — if an operator improvises roles — memberships/default privileges differ from the audited ones (RLS defence depends on `SET LOCAL ROLE app_user` working). Combined with OPS-27 this is the real RTO.
**Confidence:** Confirmed.
**Suggested direction:** commit one idempotent superuser bootstrap SQL (the body of `BootstrapRolesExtensionsSQL`/`dev-bootstrap-db.sh`) mounted into `database/init` and run by the deploy workflow; add it to a DR runbook with a periodic dry run.

### OPS-04 | Medium | Migrations | No migration lock; deploy workflows have no `concurrency` group
**Evidence:** `goose_migrator.go:107-114` calls package-level `goose.Up(db, "migrations", opts…)` (goose v3.25; no `WithSessionLocker`/`pg_advisory_lock` anywhere around it — `grep advisory` hits only owner-gate, renter-credit and config-baseline code). `grep -rn concurrency .github/workflows` → only `api-guard`, `ci-pr`, `integration-tests`, `security-scan`; neither deploy workflow has one. `goose_db_version.version_id` has no unique constraint. `AllowMissing: true` (`main.go:111`, `migrate.go:92`) applies out-of-order files, so envs can diverge in apply order. `goose_startup.go:52` does `status["schemas"].([]string)` without a comma-ok (panics if the status query fails).
**Impact:** two overlapping staging deploys (push-to-main triggers `deploy-vps-self-hosted.yml` every merge) or an operator `migrate up` during a deploy race on DDL (loser fails on "already exists"/aborts) and can write duplicate version rows; blue/green itself is safe by design (single pre-flight, serving slots run `SKIP_STARTUP_MIGRATION=true`).
**Confidence:** Confirmed (no lock in code); race outcome Likely.
**Suggested direction:** wrap `Up` in a session advisory lock (goose `Provider` + `WithSessionLocker`) and add `concurrency: deploy-<env>` to both deploy workflows.

### OPS-05 | Medium | DB / Audit | `audit.audit_events` partitions end 2027-01-31 and nothing creates new ones
**Evidence:** baseline creates monthly partitions `audit_events_2026_01 … audit_events_2027_01` (`:2332-2632`), no DEFAULT partition. `audit.create_monthly_partition()` (`:714`) and Go `AuditService.CreateTimePartition` / `PostgresAuditRepository.CreatePartition` (`postgres_audit_repository.go:591`) have **no caller** (no River job, no cron, no workflow). `CleanupOldEvents` is likewise never called.
**Impact:** from 2027-02-01 every audit insert fails (`no partition of relation "audit_events" found for row`); `AuditMiddleware` is fire-and-forget (`audit_middleware.go:94-107` prints the error), so the audit trail silently stops, and the table has no retention.
**Confidence:** Confirmed.
**Suggested direction:** add a monthly River job calling `audit.create_monthly_partition(now()+interval '2 months')` and a DEFAULT partition; alert on insert errors.

### OPS-06 | Medium | Migrations / Money | Ledger write lock-down is a manual, unrecorded step with a wrong runbook; fresh DBs re-grant the writes
**Evidence:** `migrations/manual/20260520000001_revoke_app_user_ledger_writes.sql` (not embedded). `p5-lockdown-runbook.md` connects as `postgres://app_user:…` and runs `goose -dir …/manual postgres "$DB_URL" up`: a role cannot `REVOKE` a privilege it did not grant (owner is `migration_role`, so this is a no-op with a warning); the manual file uses the same `goose_db_version` table with a version older than the baseline, so goose refuses ("missing migration") without `-allow-missing`. Baseline `:29576` `GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE financial.ledger_entries TO app_user`. No trigger makes `ledger_entries` or `audit.audit_events` append-only (comments say "Immutable after creation").
**Impact:** whether production ledger writes are revoked is unknown; a DB built from the baseline (new env, DR) always has them, so the "projector is the sole writer" invariant is enforced only in code (FLED-03/related direct-write paths).
**Confidence:** Likely (runbook semantics); applied-or-not Needs verification (`\dp financial.ledger_entries` on prod).
**Suggested direction:** move the REVOKE into an embedded migration run as `migration_role` (and an `UPDATE/DELETE`-rejecting trigger), and delete the manual file/runbook.

### OPS-07 | Medium | Config / Transport | DB connections are unencrypted in every environment; the deploy passes a variable nothing reads
**Evidence:** `config.go:146` reads `DB_SSL_MODE` (default `disable`); `migrate.go:33` also `DB_SSL_MODE`. `grep DB_SSL` finds it only in `.env*.example` (`disable`) — never in `configs/deployment/env.template`, the Hetzner `.env` heredoc (`:705-714`) or compose. The deploy passes `DB_SSLMODE` (`deploy-production-hetzner.yml:1087`, `deploy-blue-green.sh:235`) which no code reads.
**Impact:** app-server → DB-server traffic (Hetzner private network) carries credentials and all tenant data in clear text; a flip to `require` cannot be done by the deploy's own variable.
**Confidence:** Confirmed (code/config); server-side `ssl=on`/`hostssl` not in the compose (`postgres:17-alpine`, no cert mount) — so enabling needs DB work too.
**Suggested direction:** enable TLS on the Postgres container, set `DB_SSL_MODE=verify-full`, and make the deploy use the name the code reads.

### OPS-08 | Medium | Data / Secrets | A migration encodes that the demo tenant and `admin@maagi-demo.com` exist on production
**Evidence:** `20261105190043_fix_demo_agency_admin_primary_role.sql:1-12` — "Pre-existing on dev/staging/prod (migration-seeded)"; it `UPDATE`s `identity.users` and `DELETE`s `identity.user_roles` by e-mail across all tenants. CLAUDE.md documents `password123` for that account; `scripts/reset-production-passwords.sh` is shipped to the prod DB host.
**Impact:** if the demo tenant/users (known credentials) still exist on prod, they are a login for a tenant with agency-admin rights (and TEN-03 lets any user create tenants anyway); the e-mail-keyed cross-tenant `UPDATE` is also a pattern to avoid in migrations.
**Confidence:** Needs verification (`SELECT id,tenant_id FROM identity.users WHERE email LIKE '%@maagi-demo.com'` on prod).
**Suggested direction:** confirm/remove demo data on prod; key data fixes on tenant UUID.

### OPS-09 | Low | Docs / Scripts | Stale or dangerous migration documentation and tooling
**Evidence:** `migrations-baseline/README.md:7` "baseline file … is NOT committed" (it is: `d52b459c8`); `scripts/migrate.sh` (stops the whole stack, offers to delete volumes, checks pre-rename schemas `auth,user_management…`, user `maagi_user`); CLAUDE.md "Database Migrations" lists archived 2025 files and `goose … up` instructions; `docs/operations/p5-lockdown-runbook.md` (OPS-06); `scripts/dev-bootstrap-db.sh:4` comment (OPS-03).
**Impact:** an operator following CLAUDE.md/`migrate.sh` can take the stack down or apply files that are not embedded.
**Confidence:** Confirmed.
**Suggested direction:** delete/replace the stale script and README, point CLAUDE.md at `cmd/api/migrate.go` and the cutover runbook.

### OPS-10 | Medium | Availability | HTTP server has no timeouts or body limits and is never shut down gracefully
**Evidence:** `cmd/api/bootstrap/server.go:60` `router.Run(cfg.GetServerAddress())` (default `http.Server`: no `ReadHeaderTimeout/ReadTimeout/WriteTimeout/IdleTimeout`); no `MaxBytesReader` outside an unused reporting middleware; `:67-98` on SIGTERM calls `app.Shutdown` (closes pools) and then logs "✅ HTTP server shutdown complete" — `http.Server.Shutdown` is never called.
**Impact:** slow-header/slow-body clients can hold goroutines and connections if Traefik's own limits are the only guard; during every deploy/slot teardown in-flight requests are cut while their pools are closed (500s/partial writes, e.g. mid-payment). The log line is false.
**Confidence:** Confirmed (code); Traefik timeouts Needs verification.
**Suggested direction:** own an `http.Server` with timeouts and `Shutdown(ctx)` before closing pools; add a global body cap.

### OPS-11 | Medium | Performance / Connections | All tenant traffic shares a 5-connection pool; blue+green budget is ≈42 of Postgres' default 100
**Evidence:** `pgx_pilot_pool.go:29` `pilotPoolMaxConns = 5` ("keep it tight until real pilot traffic justifies more"); SuperPgxPool built by the same constructor (`main.go:209`); River host pool 10 (`river_host.go:20`); request tx commits after the handler (`tenant_context.go:42`). No `max_connections` override (`docker-compose.production-db.yml`, `postgres:17-alpine`); Temporal shares the instance; `scripts/ops/reap-orphan-db-connections.sh:9` exists because `53300` was hit.
**Impact:** five concurrent slow requests that hold the request transaction (gateway call, S3, PDF render) stall every tenant; a second API slot kept "for rollback" doubles the standing connections, and Temporal/Vault dynamic sessions can exhaust `max_connections`, producing startup failures (`fatalCleanup` exists for exactly this).
**Confidence:** Likely (numbers Confirmed; handlers holding the tx across outbound calls Needs verification under load).
**Suggested direction:** size pools from a budget (`max_connections − Temporal − ops`), release the tx before outbound calls, set `max_connections` explicitly and stop the old slot after the switch.

### OPS-12 | Medium | Performance / Validation | 36 of 53 ad-hoc list handlers accept an uncapped client `limit`
**Evidence:** `property_handler_crud.go:514-517` (`parsed > 0 → limit = parsed`), `unit_handler.go:212`, `user_activity_handler.go:94,182,209,371`, `statements/http/handler.go:44`, `health_handlers.go:291`, `ledger_adjustment_handler.go:252,678`, `listing_handler.go:257,547,951`, `tenant_schedule_handler.go:218,686`, `search_handler.go:505,587` (service caps at 1 000); repos only check `limit > 0` (`property_repository.go:637`). `query.Parse` ignores bind errors (`query.go:132`) and `page` is unbounded.
**Impact:** any authenticated user (incl. renter/owner tokens on the handlers outside the persona gate) can request `limit=10000000` and pull a whole table into memory in one call (CPU/memory DoS + bulk exfil within tenant).
**Confidence:** Confirmed for the cited sites (a few have service-level clamps — listed above); full list from the script.
**Suggested direction:** one shared `Normalize()` that every handler uses; reject non-numeric/oversized values.

### OPS-13 | Medium | Performance | `GET /statements` without `party_type` loads and sorts every statement in memory
**Evidence:** `internal/shared/statements/reader.go:60-96` — `inner.Limit = 0; inner.Offset = 0`, every source `List`s everything, `sort.SliceStable`, then `applyPaging` in Go; sources are iterated from a map (nondeterministic order, sequential).
**Impact:** cost per page grows with the tenant's lifetime statements (owner + renter, renter rows carry the `open_invoices` JSON snapshot); the default UI call (no `party_type`) hits it every time.
**Confidence:** Confirmed.
**Suggested direction:** push `ORDER BY period_end DESC LIMIT/OFFSET` into a `UNION ALL` query or keyset-paginate per source.

### OPS-14 | Medium | Performance / Correctness | N+1 and silent truncation in hot services
**Evidence:** `owner_statement_aggregator.go:555-590` (leases per property, then renter name + rent payments + schedule attributes per lease; `FindByOwner(…,100,0)` truncation — OWN-09); `property_service.go:985-996` (2 `COUNT`s per managed property in dashboard stats); `account_handler_owner.go:158-166` (2 service calls per owner row, `TODO(perf)`); `financial_tracking_service.go:201` (1 000-row fetch per payment method, filtered in Go); `tax_reports_service.go:285,476`; `reminder_service.go:193,268,304`; `property_handler_crud.go:736`.
**Impact:** latency scales with portfolio size on the owner-statement run (Temporal/River), property dashboard and owner list; payment-method analytics and owner statements return wrong numbers beyond 1 000 payments / 100 properties without error.
**Confidence:** Confirmed (code); latency Likely.
**Suggested direction:** batch by `ANY($1)`/joins, paginate-until-done instead of fixed caps.

### OPS-15 | Medium | Performance / SQL | Unbounded list queries, JSON money aggregates without indexes, leading-wildcard `ILIKE` with one trigram index
**Evidence:** section 2.1/2.2: 315/509 `:many` without LIMIT (208 `SELECT *`), 164 `(…->>'amount')::bigint` lines and zero expression indexes, 79 `ILIKE '%…%'` sites vs one `gin_trgm_ops` index (`idx_vendors_display_name_trgm`), `ledger_entry.sql:57,80,152` per-account sums over an unpartitioned table, e.g. `invoice.sql:586`, `revenue.sql:157`, `transaction.sql:187`.
**Impact:** dashboard/report/search endpoints degrade roughly linearly with tenant history; no early warning exists (no HTTP latency metrics — OPS-25).
**Confidence:** Confirmed (static); real cost Needs verification with `EXPLAIN` on a seeded large tenant.
**Suggested direction:** page the Find*/List* queries, add generated integer columns/indexes for hot amount aggregates, add trigram indexes for the `q` columns.

### OPS-16 | Low | Performance / Schema | Missing tenant-leading and FK indexes
**Evidence:** `idx.py` — 11 tenant tables without a `tenant_id`-leading index (`identity.sessions`, `identity.passkey_sessions`, `owner.owner_adjustments`, `owner.owner_group_members`, `owner.owner_rental_incomes`, `owner.payment_schedules`, `rental.condition_report_signatures`, `rental.lease_settlement_lines`, 3 dead property tables); 49 FKs without a covering index (list in 2.1).
**Impact:** per-request scans on `identity.sessions` (hot, every refresh/logout) and slow parent deletes; low today, grows with data.
**Confidence:** Confirmed (static parse of baseline + 15 files).
**Suggested direction:** add `(tenant_id, …)` indexes for sessions/owner tables and index the transaction/payment/invoice FKs.

### OPS-17 | Low | Reliability | Outbound HTTP calls without a timeout in request paths
**Evidence:** `owner_financial_handler.go:333` and `owner_portal_handler_finance.go:456` `http.Get(presignedURL)`; `alert_channels.go:155` `http.Post(webhookURL…)`; `config.go:785` Vault AppRole login at boot (`http.Post`). All 8 `http.Client{}` literals do set `Timeout`.
**Impact:** a slow S3/webhook endpoint pins a request goroutine and (OPS-11) a DB connection; boot hangs if Vault accepts the TCP connection but stalls.
**Confidence:** Confirmed.
**Suggested direction:** use a shared client with `Timeout` and context.

### OPS-18 | Low | Ingress | Edge rate-limit and resilience middlewares are crude or unattached
**Evidence:** `middlewares.yml:12-17` `api-ratelimit` average 10 rps / burst 20 per client IP, applied to **all** `/api` (`routing.yml.tpl:16`); `circuit-breaker` and `retry` (3 attempts) are defined but attached to no router; no memory limits on API containers (OPS-21); Traefik `healthCheck.path: /health` is static.
**Impact:** users behind carrier-grade NAT (the target markets) share one bucket and get 429s on dashboard loads; the unattached `retry` would be unsafe for non-idempotent POSTs if someone enables it.
**Confidence:** Confirmed (config); user impact Likely.
**Suggested direction:** per-user/per-token limits for authenticated routes, strict limits only on auth endpoints.

### OPS-19 | Info | Observability | OTel sampling is 100 % by default and ignores the parent decision
**Evidence:** `otel.go:78-86` `AlwaysSample` for rate ≥ 1.0 (default `OTEL_SAMPLE_RATE=1.0`, `config.go:192`; not set in prod compose/workflow); not `ParentBased`; `production-go-1.25.yaml:267` "sampling_rate 0.1" is not read.
**Impact:** cost/noise only.
**Confidence:** Confirmed.
**Suggested direction:** `ParentBased(TraceIDRatioBased(0.1))` and set it in the workflow.

### OPS-20 | High | Observability | Effectively no alerting on a payments system
**Evidence:** only provisioned rule: `observability-alerts.yml` "Observability volume above 85 % full" (no contact point in provisioning); Temporal rules referenced by `docs/operations/temporal.md:313` (`configs/monitoring/alerts.yml`) do not exist; `scripts/watchdog.sh:110-137` checks container/HTTP liveness every 2 min and probes `https://$APP_SERVER/api/v1/health/ready`, a route the API does not register (404 → permanent false "API DOWN"), skips Postgres unless the DB is local (never on the Hetzner split), has no disk/backup/queue checks, and the Slack hook is optional (`SLACK_WEBHOOK_URL` default empty).
**Impact:** outbox backlog, DLQ growth, failed/discarded River jobs, failing payment webhooks or reconciliation, 5xx spikes, full disks, failed nightly backups (OPS-26) and an expiring cert all go unnoticed; the watchdog's permanent failure trains operators to ignore it.
**Confidence:** Confirmed.
**Suggested direction:** minimum set — API 5xx/latency, outbox pending age, DLQ depth, River failed jobs, webhook 4xx/5xx, DB connections %, disk on both hosts, backup age; route to one contact point; fix the probe path.

### OPS-21 | Medium | Observability / Deploy | Readiness is a DB ping; the load balancer and staging healthcheck use a static 200
**Evidence:** `register_routes.go:231-262` (`/health` static, `/health/db` and `/health/ready` = `PilotPgxPool.Ping`); Traefik `routing.yml.tpl:59-60` `healthCheck.path: /health`; staging `docker-compose.vps.yml` API healthcheck `curl /health`, `nats: service_started`; prod app compose has no `depends_on`.
**Impact:** a slot with NATS/Redis/Vault/S3 down, a stuck outbox or a failed seed still reports ready and receives traffic after the switch; the DB-down case is caught only by the deploy script, not by Traefik at runtime.
**Confidence:** Confirmed.
**Suggested direction:** `/health/ready` should check NATS, Redis, outbox lag, migration version ≥ binary; point Traefik at it; keep `/health` for liveness.

### OPS-22 | Medium | Observability | Logs are mixed-format, uncontrollable and cannot be correlated
**Evidence:** 363 `log.*` + 383 `fmt.Print*` vs ≈746 zap calls (203 emoji lines; `cmd` 244, `import` 138, `performance` 93, `rental` 55); `logger.go:21-27` console encoder unless `Env == "production"` (ENV-01 → staging); `main.go:81` level fixed to `"info"`; `bootstrap/router.go:21` `gin.Default()` text access log with query strings; `RequestIDMiddleware` (`user/presentation/middleware/auth_middleware.go:345`) has no call site; `domain.Logger` (`interfaces.go:46`) has no ctx so no trace/span IDs.
**Impact:** log search by request/tenant/trace is impractical in Loki; debug level cannot be raised in an incident without a rebuild; secrets in query strings reach access logs (PLT-08).
**Confidence:** Confirmed.
**Suggested direction:** mount a request-ID + zap-with-trace middleware, `LOG_LEVEL` env, ban `fmt.Print*` via lint, JSON everywhere.

### OPS-23 | Medium | Observability / PII | Secrets and personal data written to logs (excluding ENV-03)
**Evidence (worst first):**
| # | file:line | Logged |
|---|---|---|
| 1 | `auth/application/services/otp_service.go:166` | OTP code + session id (Warn) whenever the SMS provider is not configured |
| 2 | `user/infrastructure/events/invitation_email_handler.go:97-99` | invitee e-mail + `invitation_url` (carries the token) on the missing-field path |
| 3 | `tenant/application/services/tenant_service.go:427-433` | admin e-mail, names and the full event payload at Info ("DEBUG: Enhanced tenant created…") |
| 4 | `user/infrastructure/events/user_event_handlers.go:142,155` | entire `tenant.created` payload + marshalled JSON at Info ("📧 DEBUG") |
| 5 | `auth/infrastructure/events/auth_event_handlers.go:43` | UserRegistered payload (Debug) |
| 6 | `auth/application/services/authentication_service.go:165,248,322` | e-mail on every failed login |
| 7 | `import/…/renter_import_processor.go:515` | renter phone + e-mail (`fmt.Printf`, stdout) |
| 8 | `import/…/legacy_combo_entities.go:68,90,138`, `legacy_combo_processing.go:42,76` | owner e-mail + phone per row |
| 9 | `import/…/prospect_import_processor.go:219` | prospect e-mail + phone |
| 10 | `import/…/lease_onboarding_import_processor.go:468` | renter phone per record |
| 11 | `shared/presentation/middleware/audit_middleware.go:89-90` | client IP, UA and **raw query string** stored per auth request in `audit.audit_events` |
| 12 | `grpc/server/auth_server.go:37,51,74` | e-mail on Login/RegisterUser |
| 13 | `errors/error_handler.go:340` | `log.Printf("[DEBUG] %s %v", msg, fields)` — arbitrary field maps |
| 14 | `bootstrap/router.go:21` | `gin.Default()` access log prints `?token=<JWT>` for WS/SSE (PLT-08) |
No log call was found that prints passwords, reset URLs or magic-link URLs directly (the e-mail handlers log only e-mail/language); `console_email_service.go` (prints To/Subject/plain body) is not wired.
**Impact:** OTP/invitation tokens usable by anyone with log access (Loki is browsable by the Grafana basic-auth admin; Docker logs unrotated — ENV-03); bulk renter/owner PII from import runs on stdout.
**Confidence:** Confirmed.
**Suggested direction:** delete the DEBUG payload logs, redact `code`/`*_url`/`token` fields in a logger wrapper, mask e-mail/phone in import logs.

### OPS-24 | High | Audit | Sensitive actions are not audited; the audit table is mutable and covers only auth routes
**Evidence:** `AuditMiddleware` is passed only to `authModule.RegisterRoutes` (`register_routes.go:509-515`, `modules/auth.go:278-292`); it records method+path+status, no before/after, and spawns an unbounded goroutine per request (`audit_middleware.go:94`). `grep -ci 'audit|activity'` = 0 in `role_management_service.go`, `bank_account_service.go`, `ledger_adjustment_service.go`, `owner_payout_service.go`, `payment_service.go`, `user_provisioning_service.go`, `payment_provider_credential_service.go`; 1 in `disbursement_service.go`. Only `invoice_service_audited.go` (6 ops) and `property_service_audited.go` (10 ops) write `identity.user_activities`; `NewAuditedPaymentService` is never constructed. Baseline `:29207` `GRANT SELECT,INSERT,DELETE,UPDATE ON audit.audit_events TO app_user`; no append-only trigger; partitions end Jan 2027 (OPS-05).
**Impact:** role/permission changes (TEN-01 chain), owner bank-account edits (OWN-01), payouts/disbursements, refunds, provider-credential changes and tenant settings leave no tamper-evident record; after an incident (or for a regulator/agency dispute) "who changed what" cannot be answered, and an attacker with `app_user` can edit/delete the little that exists.
**Confidence:** Confirmed.
**Suggested direction:** write audit rows from the application services inside the same tenant tx (actor, action, entity, before/after), make the table INSERT-only for `app_user`.

### OPS-25 | Low | Observability | No HTTP RED metrics; tenant label; `/metrics` public
**Evidence:** ≈31 metric vectors, none for REST requests/latency/status (`internal/shared/infrastructure/events/metrics.go`, `grpc/metrics/metrics.go`, `authz/shadow.go:56`, `sales_offer_service.go:20` label `tenant`); `register_routes.go:271` `/metrics` without auth (PLT-24); `grpc_legacy_vs_grpc_ratio` uses `legacy/grpc/metrics_count` as labels.
**Impact:** no SLI for the API except traces (100 % sampled, so costly) and logs; per-tenant label grows with tenant count.
**Confidence:** Confirmed; whether Tempo span-metrics substitute Needs verification.
**Suggested direction:** add a gin metrics middleware (route template, status class), drop tenant labels.

### OPS-26 | High | Backup | The nightly dump very likely cannot be produced with the credentials the design gives it, and nobody would notice
**Evidence:** `docker-compose.production-db.yml:83-120` backup runs with `POSTGRES_USER/PASSWORD` that must come from `backup-dynamic-creds.env` (Vault role `maagi-backup-dynamic`: `CREATE ROLE … LOGIN NOINHERIT IN ROLE maagi_app; GRANT app_readonly … WITH INHERIT FALSE, SET TRUE; GRANT USAGE ON SCHEMA app`, `scripts/vault-dynamic-db-setup.sh:181-190`). `docker/backup/backup.sh:18-20` runs `pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DATABASE"` with no `SET ROLE`/`--role`; the login role has no table privileges (NOINHERIT) and, even as `app_readonly`, the tables are FORCE-RLS (`tenant_id = app.current_tenant()`) so `pg_dump` (row_security off) aborts on the first policy table. `PROGRESS.md:343,350`: "Full backup + restore cycle with dynamic creds (deferred)", "[ ] Dynamic creds working for backup (full cycle tested)". No exit-status alert, log only in `/var/log/backup.log` inside the container.
**Impact:** possibly **no usable backup of any tenant's money data** on production, with no alarm. Escalate to Critical if the bucket is empty/zero-row.
**Confidence:** Likely (role semantics); Needs verification: `aws s3 ls s3://$S3_BACKUP_BUCKET/backups/` + `gunzip -c latest | grep -c 'COPY financial.payments'`.
**Suggested direction:** dump as a role with `BYPASSRLS` + SELECT on all schemas (or `pg_dumpall`/physical backups), verify the dump (`pg_restore --list`/row counts) in the job and push a heartbeat metric.

### OPS-27 | High | Restore / DR | No documented or tested restore of `maagi_db`; nightly dump format drops owners, ACLs and roles
**Evidence:** `backup.sh:19` `pg_dump … --no-owner --no-acl` (plain SQL: no `ALTER DEFAULT PRIVILEGES`, no grants, no role memberships, no ownership to `migration_role`); restore docs cover only the pre-reboot `-Fc` dump (`server-reboot-runbook.md:313-318`) and Temporal dumps the job does not create (`temporal.md:267-300`); every "verify restorability" item is "deferred to user" (temporal PROGRESS 0.B.4, dynamic-credentials PROGRESS 5.6). `temporal.md:308` claims RPO 24 h / RTO ~15 min with no measurement.
**Impact:** after data loss the first real restore is also the first rehearsal: an SQL restore as `maagi_user` yields tables owned by the superuser with **no grants to `app_user`**, so the app fails `permission denied` until an operator re-derives ~767 GRANTs, default privileges, memberships (OPS-03) and the goose row; RTO is unknown.
**Confidence:** Confirmed (script/docs); behaviour Likely.
**Suggested direction:** switch to `-Fc` dumps with owners/ACLs (or physical backup), write and rehearse a restore runbook (new cluster → bootstrap → restore → grants check → smoke login/pay), schedule a monthly restore test into a scratch DB.

### OPS-28 | Medium | Backup / Consistency | RPO 24 h with no WAL archiving; restore leaves outbox/inbox, NATS, River, Temporal and provider state inconsistent
**Evidence:** no `archive_mode`/WAL-G/pgBackRest anywhere; backups at 02:00 only. Streams are `interest` with 24–48 h `max_age` on a separate volume (`event_streams.json`); inbox retention 7 days (`main.go:329`); River/Temporal rows live in the DB / separate Temporal DBs (OPS-29).
**Impact:** up to a day of payments, receipts, ledger postings and statements vanish; mobile-money payments completed in the gap exist only at the provider; replayed JetStream events or re-fired River schedules can double-apply (idempotency varies — PLT-13, PLT-14); in-flight lease/payment workflows resume against data that no longer matches.
**Confidence:** Likely (design analysis).
**Suggested direction:** continuous WAL archiving to the backup bucket; a post-restore checklist (pause consumers, purge streams, re-run payment reconciliation from provider statements).

### OPS-29 | High | Backup | Vault data, Temporal DBs and JetStream/Redis state are not backed up (docs claim they are)
**Evidence:** `backup.sh` dumps `$POSTGRES_DATABASE` only; `docs/operations/temporal.md:267` and PROGRESS 0.B.4 state the job covers `temporal,temporal_visibility` via `BACKUP_DATABASES` — `grep BACKUP_DATABASES` finds no code or compose (the refactor was lost in `76e1c46ca "replace archived backup image"`). Vault: `docker/vault/config/vault-production.hcl:25` `storage "file"` on volume `vault-data` (production-infra); no snapshot/backup anywhere in `scripts/`, `docs/operations/`, workflows. Field-encryption keys are read from Vault KV `secret/data/maagi/encryption/keys` when `USE_VAULT_ENCRYPTION=true` (`vault_key_provider.go`, prod compose); `encryption-key-management.md:314` says "store key backups securely" without a procedure.
**Impact:** loss of the app-server disk or volume = loss of every secret **and** the keys protecting encrypted columns (owner bank accounts, payment-provider credentials, imported files) — the Postgres dump becomes undecryptable for those fields; Temporal workflow state is unrecoverable.
**Confidence:** Confirmed for "not backed up in the repo"; key placement on prod Needs verification (`ENCRYPTION_KEY` env may also hold a copy).
**Suggested direction:** scheduled `vault operator raft snapshot`/file-storage copy to the backup bucket (encrypted, separate key), add `temporal*` to the dump list, document the key-escrow procedure.

### OPS-30 | Medium | Backup | Dumps are unencrypted, retention is broken and the backup bucket shares the app's S3 endpoint/provider
**Evidence:** no GPG/age in `backup.sh` (design doc §12 requires it; PROGRESS 7.3.1 unchecked); retention loop `backup.sh:41-56` uses `grep -oP` and `date -d "-30 days"` but `docker/backup/Dockerfile` installs no GNU coreutils/grep (Alpine busybox) → prune likely no-ops or aborts non-zero after the upload; endpoint `S3_BACKUP_ENDPOINT=${{ secrets.S3_ENDPOINT }}` (`deploy-production-hetzner.yml:190`) is the same secret the app uses; separate Vault KV (`s3-backup` vs `s3`) but both prompted independently (`vault-init.sh:466-503`); `S3_BUCKET_BACKUPS` is read into env (`config.go:619`) yet unused.
**Impact:** a full all-tenant plaintext dump sits in an object store whose project-wide key may also be the app's (DOC-01: client-supplied `s3://bucket/key` presign → read the dump); backups accumulate indefinitely.
**Confidence:** Likely (busybox behaviour not executed); credential overlap Needs verification on the provider.
**Suggested direction:** client-side encrypt (age) before upload, a dedicated project/key for backups with write-only + no list on the app side, tested retention.

### OPS-31 | Medium | Backup | Staging has no scheduled backup
**Evidence:** `docker-compose.vps.yml:536-557` `backup` service: `profiles: [backup]`, `restart: "no"`, entrypoint `./scripts/backup.sh` — the file does not exist (`ls scripts/backup.sh` → none); no workflow/timer starts the profile.
**Impact:** the staging dataset (the only environment with real-looking pilot data besides prod?) has no backup and the documented command fails.
**Confidence:** Confirmed.
**Suggested direction:** reuse `docker/backup` with a timer or delete the dead service.

### OPS-32 | High | gRPC | Unauthenticated, plaintext, reflection-enabled gRPC API is enabled in production and bypasses the self-signup flag
**Evidence:** `internal/grpc/server/server.go:129-141` interceptor chain = recovery, prometheus, logging with `// TODO: Add authentication interceptor when ready`; no `grpc.Creds`; `:214` `reflection.Register`; `:241` `net.Listen("tcp", ":9090")`. Prod `.env`: `GRPC_SERVER_ENABLED=true` (`deploy-production-hetzner.yml:775`). Handlers trust request fields: `financial_server.go:62-76` `tenantID`/`userID` from the message; `auth_server.go:72-110` `RegisterUser(TenantId, UserType→"system_admin"/"agency_admin" slug, RoleNames)` calls `authService.RegisterUser` directly, whereas the REST gate lives in the handler (`auth_handler.go:168` `IsSelfSignupEnabled`); `Login` is available without the Traefik rate limit.
**Impact:** any process on `maagi-network` (OCR sidecar that parses uploaded documents, frontends, Grafana, Temporal UI, a compromised host container) can: enumerate the API via reflection, brute-force logins without the edge rate limit, register a user in any tenant (AUTH-01 without the flag), initiate payments for arbitrary tenant/user ids, read user data (`UserManagementService`). Port 9090 is not published and Traefik doesn't route it, so exposure is east-west only. Nothing in the app uses this server, so it is attack surface with zero benefit.
**Confidence:** Confirmed (code and prod flag); effective impact under RLS (services called without tenant tx) Needs verification via `grpcurl -plaintext maagi-api-blue:9090 list` from a sibling container.
**Suggested direction:** set `GRPC_SERVER_ENABLED=false` in the workflow now; if kept, add mTLS + the auth interceptor and derive tenant from the token.

### OPS-33 | Low | Dead code / Docs | Large unused gRPC layer and contradictory docs
**Evidence:** section 5: 18.6 k hand-written + 77.4 k generated LOC; 8 services registered, owner_* (3), rental bulk, role/health/audit protos have no server; `use_grpc_*` flags and the rental `IntegrationConfig` client are never consumed; CLAUDE.md says flags default `false`/`0` at `configs/feature_flags.json` (actual: `configs/features/feature_flags.json` `true`/`100`) and lists RoleManagementService as live; `ValidateToken` returns an empty user (`auth_server.go:174-180`).
**Impact:** maintenance cost and review noise; misleading architecture docs.
**Confidence:** Confirmed.
**Suggested direction:** delete or park behind a build tag until a real consumer exists.

### OPS-34 | Low | Dead / duplicate code | Parallel auth middlewares, unwired routes, event-definition drift, TODO debt
**Evidence:** section 5 — four JWT validators; zero-reference files `route_config.go`, `role_routes.go`, `file_serving_routes.go`, `property_file_routes.go`; `user_routes.go` with `"test-jwt-secret"`; `RegisterAllEventTypes` uncalled (runtime authority = `event_streams.json` + Go defaults); 199 TODO/FIXME; 92 leftover `gorm:` tags; `docs/` 1 089 files (11 operational).
**Impact:** the middleware B/A split is the root of several authZ findings; dead files with test secrets invite accidental wiring.
**Confidence:** Confirmed.
**Suggested direction:** delete the zero-reference files; converge on one auth middleware (Phase 5).

### OPS-35 | Low | API lifecycle | Eight deprecation sunsets have passed and the endpoints are still served
**Evidence:** sunsets 27 Apr, 31 Jul, 7 Aug, 11 Aug (×2 sites), 1 Oct 2026 (financial routes, import v2, analytics alias) in `property_routes.go:22`, `rental/presentation/handlers/deprecation.go:24`, `lease_handler_crud.go:532`, `outbox_handler.go:19`, `tenant_handler.go:21`, `financial_routes.go:24`, `import_handler_v2.go:761`, `reporting_routes.go:40`; `rental/presentation/handlers/deprecation.go:10-13` promises 410 on 2026-07-31.
**Impact:** clients keep using verb-style endpoints (several lack the newer authz/validation); API surface never shrinks.
**Confidence:** Confirmed.
**Suggested direction:** read `rental_legacy_action_verb_calls_total`, then flip to 410 or move the dates.

### OPS-36 | Medium | Tests / CI | 131 test files (≈54 k LOC) never run in CI
**Evidence:** `unit_excluded_packages.txt` (42 packages) removes them from `make test`; they are not in `INTEGRATION_TEST_PACKAGES` (`Makefile:39-84`): `rental/application/services` (37 files), `user/application/services` (16), `rental/presentation/handlers` (12), `maintenance/application/services` (6), `files/*` (8), `realtime` (4), `grpc/test` (5), `internal/testing/e2e/api` (6), `auth/integration_tests` (`integration_coverage_test.go:30-34`: "fail against current behavior, never-run drift"), and 18 smaller dirs. The guard `TestIntegrationPackagesComplete` only covers tagged integration dirs.
**Impact:** role management (reserved names), invitation/provisioning, lease/payment services, OTP/registration suites can regress without any red build; the repo's own exclusion list is the only record.
**Confidence:** Confirmed (set arithmetic in `scratch/ops` script).
**Suggested direction:** fix-or-delete each dir within a deadline; make the exclusion list shrink-only in CI.

### OPS-37 | High | Tests | Security- and money-critical paths have no test at the layer where the defect lives
**Evidence:** table 6.3 — no tests for middleware A `RequireAuth`/query-token and middleware B `auth.go`; no schema-level RLS invariant test and no cross-tenant HTTP tests outside financial; no test for `orange_money_gateway.go`/Wave signature verification (mocks only; FPAY-01 stays invisible); `owner_advance_handler.go` and `recurring_expense_schedule_handler.go` (FLED-01/02 ×100) have no `_test.go`; owner bank-account IDOR (OWN-01) has only an "endpoints missing" test.
**Impact:** every Critical in Phase 1 for these areas (AUTH-04, TEN-05, FPAY-01, FLED-01/02, OWN-01) would not have been caught by the suite and can regress after being fixed.
**Confidence:** Confirmed (file listing/grep).
**Suggested direction:** add a pg_policies invariant test, a two-tenant HTTP smoke per module, gateway verifier tests with empty/short secrets, and an XOF/XAF/EUR table test for the money handlers before fixing the findings.

### OPS-38 | Medium | CI | Gaps in what CI verifies
**Evidence:** no `go vet`, golangci-lint, `-race`, coverage or govulncheck in any workflow (`grep` in `.github/workflows`); `ci-pr.yml:56-68` builds both frontends only (no vitest/type-check/lint); `deploy-vps-self-hosted.yml:202,244` `npm run lint || echo "⚠️ …"`; `integration-tests.yml` path filter ignores `configs/**`, `docker/**`, `scripts/**`, `.github/**`; scoped integration may run nothing for modules without a suite (`ci-integration-packages.sh`); `api-guard.yml:53` uses `@redocly/cli@latest`.
**Impact:** role templates/feature flags/event streams (`configs/`), compose and deploy scripts change with no automated check; data races in the many background goroutines are never exercised.
**Confidence:** Confirmed.
**Suggested direction:** add vet+lint+`-race` on the unit lane, vitest + type-check on PR, and widen the path filter.
