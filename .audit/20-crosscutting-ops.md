## Status: complete

# Phase 2 — cross-cutting ops audit: migrations, performance, observability, backup/restore, dead code, test coverage

Finding prefix `OPS-`. Static only (no containers, network, go/npm/make); commit audited `4a1761f32`. Scratch scripts (read-only python) in `.audit/scratch/ops/`: `idx.py`, `q.py`, `n1.py`, `pii.py`, `cov.py`, `post.py`. No secret values printed.

**Counts:** Critical 0 · High 8 · Medium 21 · Low 8 · Info 1 (38 findings). OPS-26 escalates to Critical if the backup bucket turns out to be empty/zero-row.

Sections: 1 Migrations · 2 Performance · 3 Observability · 4 Backup/restore · 5 Dead/parallel code · 6 Test coverage · 7 Findings · 8 Leads, doc mismatches, not verified.

## Summary table

| ID | Severity | Area | Title | Confidence |
|---|---|---|---|---|
| OPS-03 | High | Migrations / DR | A fresh or rebuilt production database cannot be bootstrapped from the repo | Confirmed |
| OPS-20 | High | Observability | Effectively no alerting on a payments system | Confirmed |
| OPS-24 | High | Audit | Sensitive actions are not audited; the audit table is mutable and covers only auth routes | Confirmed |
| OPS-26 | High | Backup | The nightly dump very likely cannot be produced with the credentials the design gives it, and nobody would notice | Likely |
| OPS-27 | High | Restore / DR | No documented or tested restore of `maagi_db`; nightly dump format drops owners, ACLs and roles | Confirmed |
| OPS-29 | High | Backup | Vault data, Temporal DBs and JetStream/Redis state are not backed up (docs claim they are) | Confirmed (repo); key location Needs verification |
| OPS-32 | High | gRPC | Unauthenticated, plaintext, reflection-enabled gRPC API is enabled in production and bypasses the self-signup flag | Confirmed |
| OPS-37 | High | Tests | Security- and money-critical paths have no test at the layer where the defect lives | Confirmed |
| OPS-01 | Medium | Migrations / Deploy | Production pre-flight `migrate up` runs as the Postgres superuser; `migration_role` is never used by Goose in prod | Confirmed |
| OPS-02 | Medium | Secrets / DB roles | The prod API process holds and uses the Postgres superuser credential | Confirmed |
| OPS-04 | Medium | Migrations | No migration lock; deploy workflows have no `concurrency` group | Confirmed |
| OPS-05 | Medium | DB / Audit | `audit.audit_events` partitions end 2027-01-31 and nothing creates new ones | Confirmed |
| OPS-06 | Medium | Migrations / Money | Ledger write lock-down is a manual, unrecorded step with a wrong runbook; fresh DBs re-grant the writes | Likely |
| OPS-07 | Medium | Config / Transport | DB connections are unencrypted in every environment; the deploy passes a variable nothing reads | Confirmed |
| OPS-08 | Medium | Data / Secrets | A migration encodes that the demo tenant and `admin@maagi-demo.com` exist on production | Needs verification |
| OPS-10 | Medium | Availability | HTTP server has no timeouts or body limits and is never shut down gracefully | Confirmed |
| OPS-11 | Medium | Performance / Connections | All tenant traffic shares a 5-connection pool; blue+green budget is ≈42 of Postgres' default 100 | Likely |
| OPS-12 | Medium | Performance / Validation | 36 of 53 ad-hoc list handlers accept an uncapped client `limit` | Confirmed for the cited sites |
| OPS-13 | Medium | Performance | `GET /statements` without `party_type` loads and sorts every statement in memory | Confirmed |
| OPS-14 | Medium | Performance / Correctness | N+1 and silent truncation in hot services | Confirmed |
| OPS-15 | Medium | Performance / SQL | Unbounded list queries, JSON money aggregates without indexes, leading-wildcard `ILIKE` with one trigram index | Confirmed |
| OPS-21 | Medium | Observability / Deploy | Readiness is a DB ping; the load balancer and staging healthcheck use a static 200 | Confirmed |
| OPS-22 | Medium | Observability | Logs are mixed-format, uncontrollable and cannot be correlated | Confirmed |
| OPS-23 | Medium | Observability / PII | Secrets and personal data written to logs (excluding ENV-03) | Confirmed |
| OPS-28 | Medium | Backup / Consistency | RPO 24 h with no WAL archiving; restore leaves outbox/inbox, NATS, River, Temporal and provider state inconsistent | Likely |
| OPS-30 | Medium | Backup | Dumps are unencrypted, retention is broken and the backup bucket shares the app's S3 endpoint/provider | Likely |
| OPS-31 | Medium | Backup | Staging has no scheduled backup | Confirmed |
| OPS-36 | Medium | Tests / CI | 131 test files (≈54 k LOC) never run in CI | Confirmed |
| OPS-38 | Medium | CI | Gaps in what CI verifies | Confirmed |
| OPS-09 | Low | Docs / Scripts | Stale or dangerous migration documentation and tooling | Confirmed |
| OPS-16 | Low | Performance / Schema | Missing tenant-leading and FK indexes | Confirmed |
| OPS-17 | Low | Reliability | Outbound HTTP calls without a timeout in request paths | Confirmed |
| OPS-18 | Low | Ingress | Edge rate-limit and resilience middlewares are crude or unattached | Confirmed |
| OPS-25 | Low | Observability | No HTTP RED metrics; tenant label; `/metrics` public | Confirmed |
| OPS-33 | Low | Dead code / Docs | Large unused gRPC layer and contradictory docs | Confirmed |
| OPS-34 | Low | Dead / duplicate code | Parallel auth middlewares, unwired routes, event-definition drift, TODO debt | Confirmed |
| OPS-35 | Low | API lifecycle | Eight deprecation sunsets have passed and the endpoints are still served | Confirmed |
| OPS-19 | Info | Observability | OTel sampling is 100 % by default and ignores the parent decision | Confirmed |

## 1. Scope covered

Read in full: `goose_migrator.go`, `goose_startup.go`, `cmd/api/main.go` (startup order), `cmd/api/migrate.go`, all 15 post-baseline migrations (read line by line + `scratch/ops/post.py` parse), `migrations/manual/*`, `migrations-baseline/README.md`, baseline header/guard/Down/GRANT/ALTER DEFAULT PRIVILEGES sections, `scripts/migrate.sh`, `scripts/deploy-blue-green.sh`, both deploy workflows (migration / env / health steps), `docker-compose.production-{app,db,infra}.yml`, `docker-compose.vps.yml` (service list), `docker/backup/*`, `configs/vault/agent/*`, `docs/operations/*`, `docs/implementation/security/dev-prod-role-parity/*`, `docs/proposals/architecture/config-schema-consolidation/baseline-cutover-runbook.md`.
Scripts (read-only python over repo files) are in `.audit/scratch/ops/` (`idx.py` index/FK parse, `q.py` sqlc query parse, `post.py` post-baseline RLS/grant parse).

### 1.1 Migration facts (static)

| Check | Result |
|---|---|
| Embedded set | `//go:embed migrations/*.sql` (non-recursive) → baseline + 15 post-baseline files only. `archive/` (543 files), `manual/` and `migrations-baseline/` are **not** embedded and cannot be applied by the binary. |
| Post-baseline idempotency | All 15 are re-runnable: DDL uses `IF NOT EXISTS`/`DROP … IF EXISTS`, DML uses `ON CONFLICT DO NOTHING`/`IS DISTINCT FROM`/`WHERE country_code='CI'`. The 5 CIV catalog `UPDATE`s overwrite the whole L1 `fee_catalog`/`payment_methods` JSON and `version = version + 1` on every re-run (benign, but not strictly idempotent; local edits to the L1 pack are clobbered). |
| Destructive statements in `Up` | None, except a targeted `DELETE FROM identity.user_roles` for `admin@maagi-demo.com` (20261105190043). `Down` of 5 files drops the new tables/columns or `DELETE`s `pispi` credentials; the 6 DML files have `SELECT 1` Down (irreversible by design). `main migrate down` is exposed on the CLI (`migrate.go:112-118`) and rolls back the *last* file only. |
| New tables (4: `commission_rules`, `prospect_proformas`, `payment_links`, `renter_payment_preferences`) | All have `tenant_id`, `ENABLE`+`FORCE` RLS, `tenant_isolation` policy and explicit `GRANT … TO app_user` (`post.py`). `payment_links`/`renter_payment_preferences` get no `app_readonly` grant and no DELETE (intentional). No FKs on any of the four; `prospect_proformas.lease_id`, `payment_links.renter_id/payment_id` unindexed. One new SECURITY DEFINER function `financial.lookup_payment_link_by_hash` (REVOKE PUBLIC, GRANT app_user) → count is now 33, not 32. |
| Baseline | Committed (31 530 lines, 1.16 MB, `Down` = `SELECT 1`); guard refuses to run if `identity.users` exists. `migrations-baseline/README.md` still says "NOT committed" (stale; the cutover commit `d52b459c8` shipped it). Baseline relies on 767 explicit `GRANT`s + `ALTER DEFAULT PRIVILEGES FOR ROLE migration_role`. |
| `financial.ledger_entries` | Baseline grants `SELECT,INSERT,DELETE,UPDATE` to `app_user` (`:29576`); the "P5 lock-down" REVOKE lives only in `migrations/manual/` — a DB built from the baseline (fresh env / DR rebuild) has the writes granted. No immutability trigger on `ledger_entries` or `audit.audit_events`. |

### 1.2 Manual steps production operators must remember (not applied by the binary)

| # | Step | Where documented | Recorded in a runbook? |
|---|---|---|---|
| 1 | `REVOKE INSERT,UPDATE,DELETE ON financial.ledger_entries FROM app_user` (`migrations/manual/20260520000001_*.sql`) | `docs/operations/p5-lockdown-runbook.md` (connects as **`app_user`**, which cannot revoke a grant it does not hold; uses `goose -dir manual up` on the shared `goose_db_version` table with a version *older* than the baseline → goose "missing migration" refusal without `-allow-missing`) | Yes, but wrong; **applied-or-not is unrecorded** |
| 2 | Version-stamp baseline `INSERT INTO public.goose_db_version … 20261103201816` + `baseline-public-hygiene.sql` on every pre-existing env | `baseline-cutover-runbook.md §4` (stated executed on dev/staging/prod 2026-11-05) | Yes (in `docs/proposals/…`, not `docs/operations/`) |
| 3 | `ALTER ROLE migration_role BYPASSRLS NOINHERIT` after role drift | `docs/operations/migration-role-bypassrls-fix.md` | Yes |
| 4 | `GRANT CREATE ON DATABASE … TO migration_role`; `ALTER ROLE migration_role PASSWORD`; Vault `secret/maagi/migration`; GH secret `DB_MIGRATION_PASSWORD` | `dev-prod-role-parity/PHASE5-RUNBOOK.md` | Yes (under `docs/implementation/`) |
| 5 | Fresh-env bootstrap: roles `migration_role/app_user/app_readonly/maagi_app`, memberships, `CREATE`/`USAGE` on `public`, extensions `uuid-ossp,btree_gin,pg_trgm`, `SYSADMIN_BOOTSTRAP_PASSWORD` | `baseline-cutover-runbook.md` "bootstrap layer"; `docs/BACKLOG.md:37` "PENDING"; `scripts/dev-bootstrap-db.sh` (dev only) | **No automation and no prod runbook.** `deploy-production-hetzner.yml:262-300` only creates `maagi_app`; `scripts/dev-bootstrap-db.sh:4` claims "Production gets them from the deploy workflow" — false |
| 6 | Create audit partitions after Jan 2027 (`audit.create_monthly_partition()` exists, nothing calls it) | nowhere | **No** (see OPS-05) |
| 7 | Temporal DB role/databases on staging (`CREATE ROLE temporal_app`, `CREATE DATABASE … OWNER`) | comment in `docker-compose.vps.yml:~428` | No runbook |
| 8 | Postgres superuser `maagi_user` credentials rotated/removed from runtime env ("Phase 7 pending") | `dev-prod-role-parity/PROGRESS.md:17` | Pending |
| 9 | Vault unseal / `vault-init.sh` secrets (`secret/maagi/{database,migration,s3,s3-backup,auth…}`) | `scripts/vault-init.sh`, `docs/operations/vault-integration.md` | Partially |
| 10 | `scripts/migrate.sh` (stops the whole stack, offers to delete volumes, references pre-rename schemas `auth,user_management…` and `maagi_user/podman-compose`) | CLAUDE.md "Migrations" points operators at it indirectly | Dangerous stale script |

### 1.3 Concurrent-startup verdict (2 lines)
No advisory lock anywhere around Goose (legacy package-level `goose.Up`, no `WithSessionLocker`; the only advisory locks in the repo are config-baseline snapshots and owner-gate/renter-credit). Production avoids the race by design (single pre-flight one-shot, serving slots run `SKIP_STARTUP_MIGRATION=true`); staging/dev migrate inside `main()` **before** the HTTP listener starts (so a booting instance never serves while migrating), 3 retries with 5/10 s backoff then `log.Fatalf`; each migration file is one transaction, so a failed file rolls back cleanly and earlier files stay applied. Two concurrent runs (two un-grouped deploy workflow runs — no `concurrency:` key in either deploy workflow — or operator + CI) would race on DDL and can double-insert `goose_db_version` rows (no unique on `version_id`).

## 2. Performance (static)

### 2.1 Index / query scans (scripts `idx.py`, `q.py`, `n1.py`; baseline + 4 new tables = 232 tables, 1 517 indexes, 239 FKs, 1 256 sqlc queries)

| Check | Result |
|---|---|
| (a) tenant-scoped tables with **no index leading on `tenant_id`** | 11 of 185: `identity.sessions`, `identity.passkey_sessions`, `owner.owner_adjustments`, `owner.owner_group_members`, `owner.owner_rental_incomes`, `owner.payment_schedules`, `property.property_viewings`, `property.rental_applications`, `property.sales_offers` (the last three have no non-test Go caller — dead tables), `rental.condition_report_signatures`, `rental.lease_settlement_lines`. RLS adds `tenant_id = app.current_tenant()` to every query, so each of these is filtered by whatever secondary index the planner finds. |
| (b) FK columns with no covering index (leading col, or 2nd after `tenant_id`) | 49 of 239 (32 excluding `created_by/updated_by`): hot ones are `financial.transactions.invoice_id`, `.payment_id`, `financial.revenues.transaction_id`, `financial.commissions.payment_id`, `financial.expenses.vendor_id` (only the partial `(tenant_id, vendor_id)` exists — fine), `identity.refresh_tokens.previous/next_token_id`, `identity.tenant_memberships.role_id`, `identity.passkey_sessions.user_id/tenant_id`, `owner.owner_statements.payment_id`, `owner.renter_payment_status.renter_id`, `sales.transactions.offer_id`, 12 tax FKs. Effect: parent delete/update and joins by that column scan the child table. |
| (c) `:many` queries without `LIMIT` | **315 of 509** (208 are `SELECT *`); per module: financial 68/131, maintenance 68/75, user 53/99, tax 36/41, rental 24/45, owner 19/31. 200 have no non-tenant id predicate (genuinely wide): maintenance 59, financial 38, user 35, tax 29, rental 13. Several are documented as dead (`ListRetryablePayments`, `InvoiceRevenueBy*`) |
| (d) JSON money casts `(x->>'amount')::bigint` | 164 query lines across 20 sqlc files (invoices, payments, ledger, expenses, disbursements, owner, maintenance). **Zero expression indexes** on any money JSON (`CREATE INDEX … amount` → none). Balance reads (`ledger_entry.sql:57,80,152`, `owner_account.sql`, `renter_account.sql:52`) `SUM` over all of an account's `ledger_entries` (unpartitioned, no running-balance read path) |
| (e) `ILIKE '%…%'` | 79 sites (collections, disbursements, renter/owner/lease search, schedules, the generic `query` package `OpLike` + `q`); **one** trigram index in the whole schema (`idx_vendors_display_name_trgm`). `%`/`_` in user input are not escaped |

### 2.2 Worst 15 (by likely cost x reachability)

| # | file:line | table / path | Problem |
|---|---|---|---|
| 1 | `internal/shared/statements/reader.go:60-96` | `owner.owner_statements` + `financial.renter_statements` | `GET /statements` without `party_type` loads **every** statement of every source for the tenant, sorts in Go, then slices (limit/offset applied in memory) |
| 2 | `owner/application/services/aggregator/owner_statement_aggregator.go:555-590` | properties → leases → rent_payments | per property: leases; per lease: renter name + payments + schedule attrs (≈3N+P queries per owner statement); first 100 properties only (OWN-09) |
| 3 | `property/application/services/property_service.go:985-996` | `property.units` | dashboard stats: 2 `COUNT` queries per managed property |
| 4 | `financial/presentation/handlers/account_handler_owner.go:158-166` | owner accounts list | 2 service calls per row (self-documented `TODO(perf)`) |
| 5 | `financial/application/services/financial_tracking_service.go:201` | `financial.payments` | payment-method analytics refetches the 1 000 newest payments **once per method** and filters by date in Go (wrong beyond 1 000 payments) |
| 6 | `financial/infrastructure/sqlc/queries/invoice.sql:586` | `financial.invoices` ⋈ `rental.leases` | `OverdueInvoicesForTenant`: tenant-wide, no LIMIT, JSON cast |
| 7 | `invoice.sql:476` | `financial.invoices` | `DISTINCT ON (lease_id)` over all recurring invoices of the tenant, no LIMIT |
| 8 | `queries/revenue.sql:157` | `financial.revenues` | `SELECT *` by date range, "Not paginated" |
| 9 | `queries/transaction.sql:187` | `financial.transactions` | `SELECT *` unpaged; only a single-column `commission_status` index |
| 10 | `property/presentation/handlers/property_handler_crud.go:514` (+ `property_repository.go:637`) | `property.properties` | client `limit` uncapped; owner enrichment loop (`:736`) one query per distinct owner |
| 11 | `user/infrastructure/sqlc/queries/user_activities.sql:152-177`, `users.sql:66` | `identity.user_activities`, `identity.users` | `GetActivityAuditTrail/GetComplianceReport/GetSuspiciousActivities/ListUsersByTenant` unbounded on an append-only table |
| 12 | `maintenance/infrastructure/sqlc/queries/work_order.sql:118-212`, `maintenance_request.sql:145-219`, `contractor.sql:85-153` | 3 tables | 47 `Find*` queries `SELECT *`, no LIMIT |
| 13 | `rental/infrastructure/sqlc/queries/rent_payment.sql:53-81` | `rental.rent_payments` | `FindOverdue/Pending/Unlinked…` unbounded (lease × month growth) |
| 14 | `tax/application/services/tax_reports_service.go:285,476` | `tax.tax_installments` | per-installment owner-name and overdue-count lookups |
| 15 | `rental/application/services/reminder_service.go:193,268,304` | `rental.rent_payments`/`leases` | per-payment lease fetch in the reminder sweep (River job) |

### 2.3 Pagination / limits
- Standard path `presentation.PaginationParams.Defaults()` caps `page_size` at 100 (`pagination.go:22-32`) but `page` is unbounded and `query.Parse` ignores bind errors (`_ = c.ShouldBindQuery`).
- Ad-hoc `limit`/`page_size` parsing at **53** handler sites; **36 show no cap within 14 lines** (script `grep` + window). Confirmed uncapped examples: `property_handler_crud.go:514`, `unit_handler.go:212` (service caps at 200 only), `user_activity_handler.go:94,182,209,371`, `statements/http/handler.go:44`, `health_handlers.go:291`, `ledger_adjustment_handler.go:252,678`, `search_handler.go:505,587` (service caps at 1 000), `listing_handler.go:257,547,951`, `tenant_schedule_handler.go:218,686`. Repositories guard only `if limit > 0` (e.g. `property_repository.go:637`).
- N+1 scan (`n1.py`: DB/service call inside `for … range`): 53 loops; real hot-path ones in finding OPS-14. Lease list and invoice list use pgx readers with joins (no per-row repo call found); search and analytics: analytics endpoints serve mock data (PLT-15), search paging is in SQL.

### 2.4 Connections, timeouts, goroutines
| Item | Facts |
|---|---|
| Pools per API instance | `PilotPgxPool` 5 (`pgx_pilot_pool.go:29`; **all** RLS tenant traffic), `SuperPgxPool` 5 (same constructor; auth, audit, outbox store, health telemetry), River host pool 10 (`river_host.go:20`), legacy `NewRiverPool` const 4, outbox LISTEN connection 1 (lib/pq/pgx via `GetDatabaseDSN`), lib/pq `migrationDB` `MaxOpen 100` (idle, startup only). ≈ 21 steady per instance; **blue + green both running after a switch ≈ 42**. |
| Postgres | `postgres:17-alpine`, no `max_connections` override anywhere → 100. Temporal server (frontend/history/matching/worker × 2 DBs) shares the instance; the repo carries `scripts/ops/reap-orphan-db-connections.sh` precisely because `SQLSTATE 53300` was hit. Vault dynamic roles (1–4 h TTL) add short-lived sessions. |
| Per-request tx | `TenantContextMiddleware` opens the pgx tx lazily and commits **after** the handler returns, so a handler that calls a payment gateway / S3 / PDF render while holding the tx pins 1 of the 5 connections for the whole call. |
| HTTP server | `router.Run(addr)` (`bootstrap/server.go:60`) = default `http.Server`: no `ReadHeaderTimeout/ReadTimeout/WriteTimeout/IdleTimeout`, no `MaxBytesReader` (only in an unused reporting middleware); only pprof has a header timeout. No `http.Server.Shutdown`: on SIGTERM the process closes pools while handlers run and prints "HTTP server shutdown complete" unconditionally. nginx (staging) `client_max_body_size 50M`; Traefik has no body/timeout limits. |
| Outbound HTTP | all 8 `http.Client{}` literals set `Timeout`; exceptions: `owner_financial_handler.go:333` and `owner_portal_handler_finance.go:456` (`http.Get(presignedURL)` in request path), `alert_channels.go:155`, `config.go:785` (Vault AppRole login at boot). |
| Goroutines / sleeps | 44 `go func()` sites; `AuditMiddleware` spawns one goroutine per request (`audit_middleware.go:100`) with no bound; request-path sleeps only in bulk notification senders (`notification_service.go:228` 100 ms/batch, `email_service_send.go:91`, `push_service.go:108`) and PLT-12 lets any caller trigger them. |
| OTel | sampler `AlwaysSample` unless `OTEL_SAMPLE_RATE` set (default 1.0, `config.go:192`), not `ParentBased`; `production-go-1.25.yaml` "10 %" is not read by code. |

## 3. Observability

| Topic | State (code) |
|---|---|
| Health endpoints | `/health` static 200 + version/commit; `/health/db` and `/health/ready` ping **only** `PilotPgxPool` (3 s timeout on ready) — no NATS, Redis, Vault, S3, Temporal, outbox lag, River, migration version, or SuperPool (`register_routes.go:231-262`). `/api/v1/health/{outbox,inbox}` require auth; **`/api/v1/health/ready` does not exist** (watchdog probes it). |
| What probes rely on | Docker (prod API): `curl /health/ready`, 15 s/3 retries/60 s start; staging API: `curl /health` (always 200). Traefik upstream `healthCheck.path: /health` (always 200, never DB). Blue/green workflow gate: `/health/ready` ×12 then frontends `/health`; `deploy-blue-green.sh` uses `/health`. Prod app compose has no `depends_on`; staging uses `postgres/redis/vault: service_healthy`, `nats/garage: service_started`. Compose resource limits exist only for postgres (2 G, DB server) and the OCR sidecar (1.5 G); the API containers (two per switchover), Temporal, LGTM and NATS have none (Redis only sets `--maxmemory 256mb`). |
| Log format | Domain logger = zap (+ otelzap tee). JSON only when `Server.Env == "production"` (staging resolves to "development" — ENV-01 → coloured console lines); level hard-coded `"info"` (`main.go:81`), no `LOG_LEVEL`. Raw prints: 363 `log.*` + 383 `fmt.Print*` vs ~746 zap calls; 203 carry emoji. Top modules: `cmd` 244, `import` 138 (`fmt.Printf`), `performance` 93, `rental` 55, `infrastructure` 48, `auth` 43 (`fmt.Printf`), `property` 28. `gin.Default()` access logger prints full URL incl. query (WS/SSE `?token=` — PLT-08). |
| Correlation | No request-ID middleware is mounted: `RequestIDMiddleware` exists (`user/presentation/middleware/auth_middleware.go:345`) but has **zero call sites**; `AuditMiddleware` reads a `request_id` nobody sets. `domain.Logger` has no `ctx` parameter, so otelzap cannot attach trace/span IDs → logs and traces cannot be joined. |
| OTel | otelgin wired (filters `/health*`, `/metrics`); traces+metrics OTLP/gRPC to `observability:4317` (LGTM); 100 % sampling by default (`otel.go:78-86`). |
| Prometheus | ≈31 metric vectors in code, **no HTTP request/latency/status metrics for the REST API** (only gRPC, NATS, authz shadow, sales, a deprecation counter). `event_type` label bounded (≈237); `tenant` label on `sales_offer_alt_b_transactions_total` is the only tenant label; `grpc_legacy_vs_grpc_ratio` abuses labels for values. `/metrics` is served by the API engine without auth (PLT-24). |
| Alert rules | Grafana provisioning has **one** rule (`Observability volume above 85 % full`) and no contact point; the Temporal rules file named in docs (`configs/monitoring/alerts.yml`) does not exist; `configs/monitoring/archive/prometheus/*` rules are archived. The only active alerting is `scripts/watchdog.sh` (systemd timer, 2 min, Slack webhook optional): container up, HTTP 200 on 4 URLs, Vault, and Postgres **only when DB is local** (never on the Hetzner split). |
| Alerted on? | outbox backlog / DLQ / failed River jobs / webhook failures / payment-reconciliation failures / 5xx rate / latency / disk on app+db hosts / backup success / cert expiry / Vault sealed: **none**. |
| Audit trail | `audit.audit_events` is fed only by `AuditMiddleware`, which is passed solely to `authModule.RegisterRoutes` (`register_routes.go:509-515`, `modules/auth.go:278-292`) — auth routes only. Service-level audit wrappers write `identity.user_activities` for **invoices (6 ops) and properties (10 ops)**; `AuditedPaymentService` is never constructed. No audit write found in role management, bank accounts, disbursements/payouts, ledger adjustments, payment credentials, lease/tenant settings, user provisioning (`grep -ci 'audit\|activity'` = 0 in those services). |

## 4. Backup / restore

| Question | Answer |
|---|---|
| What is backed up | `docker/backup/backup.sh`: **one** logical `pg_dump` of `maagi_db` (plain SQL, gzip, `--no-owner --no-acl`) to S3 prefix `backups/`. Not backed up by anything in the repo: `temporal` + `temporal_visibility` DBs, Vault (`vault-data`, file backend — holds all secrets and the field-encryption keys when `USE_VAULT_ENCRYPTION=true`), NATS JetStream (`nats-data`), Redis, Garage objects (staging; prod uses an external S3), Traefik ACME. |
| Schedule / retention | cron `0 2 * * *` (`BACKUP_SCHEDULE`), `BACKUP_KEEP_DAYS` 30 (prod) / 7 (template). Retention loop uses `grep -oP` and `date -d "-30 days"` on Alpine/busybox (not in the image's package list) → prune likely never works / script exits non-zero after upload. |
| Encryption / integrity | none in script (design doc `secure_saas_vault_postgres_oidc_backups.md` §12 says GPG AES-256 and 14/8/12 tiered retention; PROGRESS Phase 7.3 "backup encryption" unchecked). No checksum, no `pg_restore --list`/test-restore step, no success/failure signal (log in container only). |
| Where it goes | Hetzner Object Storage bucket `S3_BACKUP_BUCKET` (default `maagi-db-backups`) at `S3_BACKUP_ENDPOINT = secrets.S3_ENDPOINT` — **the same endpoint secret the app's S3 uses**. Keys: Vault KV `secret/maagi/s3-backup` rendered by Vault Agent into `db-secrets.env` (separate KV path from the app's `secret/maagi/s3`, but `vault-init.sh` asks for each independently — nothing stops the same key pair being entered twice, and Hetzner Object Storage keys are, to my knowledge, project-wide rather than per-bucket (unverified); whether the app key can read/presign the backup bucket (DOC-01) must be checked on the provider). The app reads `bucket_backups` into `S3_BUCKET_BACKUPS` but nothing consumes it. |
| DB credentials for the dump | prod: Vault dynamic role `maagi-backup-dynamic` = `LOGIN NOINHERIT IN ROLE maagi_app` + `GRANT app_readonly … WITH INHERIT FALSE, SET TRUE` (`scripts/vault-dynamic-db-setup.sh:181-190`); `backup.sh` neither `SET ROLE`s (`pg_dump --role` unused) nor has BYPASSRLS; tables are FORCE-RLS with `app.current_tenant()` policies. See OPS-26. Staging: compose `backup` service is a profile (`profiles: [backup]`), `restart: "no"`, entrypoint `./scripts/backup.sh` — **that file does not exist**. |
| Restore procedure | Only `server-reboot-runbook.md:313-318` (`pg_restore -c` of a *pre-reboot* `-Fc` dump) and `temporal.md:267-300` (restores `temporal*` dumps the job does not produce). Nothing documents restoring a nightly `maagi_db.sql.gz`: roles/memberships/extensions, ownership to `migration_role`, `ALTER DEFAULT PRIVILEGES`, grants, goose version row, sysadmin bootstrap. Restore test: PROGRESS 5.6 "Full backup + restore cycle … deferred", temporal PROGRESS "Verify restorability … deferred to user". |
| PITR / WAL | none (`archive_mode` not configured; no pgBackRest/WAL-G/barman). RPO = up to 24 h (`temporal.md:308` states RPO 24 h / RTO ~15 min for "KCRA pilot scale"; no basis for the RTO). |
| After a restore | Outbox rows newer than the dump are gone while NATS (24–48 h `interest` streams, separate volume) may still hold/redeliver their events; inbox dedup (7-day) is restored to the dump time → handlers re-run for events that were already applied after it; River job rows/`next_run_at` rewind (recurring invoice, reminders re-fire; idempotency per job unverified); Temporal state (lease activation, payment cycles, owner statements) lives in separate DBs that are neither backed up nor consistent with the restored data; mobile-money providers hold payments completed after the dump that the DB no longer knows (reconciliation job only handles pending ones). No runbook covers any of this. |

## 5. Dead / parallel code

- **gRPC** (`internal/grpc`: 18 570 hand-written + 77 388 generated LOC; 6 test files, excluded from CI). `server.go:167-214` registers 8 services: Payment, Auth, Authorization, UserManagement, Notification, RenterManagement, Property, Listing (+ reflection). Not registered: Invoice (TODO), the three `owner_*_service.go` servers (~610 LOC), `rental_bulk_*` handlers (~1.4 k LOC), role/health/audit protos. Interceptor chain is recovery + prometheus + logging; `interceptors/auth.go` and `audit.go` are never wired (`// TODO: Add authentication interceptor when ready`, `server.go:133,141`); no `grpc.Creds` (plaintext). Prod `.env` sets `GRPC_SERVER_ENABLED=true`, `USE_GRPC_{PROPERTY,NOTIFICATION,AUTH,LISTING}=true`, traffic 100 % (`deploy-production-hetzner.yml:775-782`) but **no code consumes those flags** (grep: no caller outside `config/`); the only in-repo client wiring, `rental/infrastructure/config/integration_config.go:203` (`NewGRPCPaymentServiceClient("localhost:9090")`), is never constructed; the health module's `GRPCHealthServiceClient` targets a `HealthService` that is not registered. Port 9090 is not published in any compose file and Traefik does not route it, so it is reachable only from containers on `maagi-network` (OCR sidecar, frontends, Vault, Grafana/LGTM, Temporal UI…).
- **Unwired route/handler files** (map §2.3), re-checked by symbol grep: `shared/presentation/middleware/route_config.go` (244 LOC), `user/interfaces/http/routes/role_routes.go`, `files/presentation/routes/file_serving_routes.go`, `property/presentation/routes/property_file_routes.go` have **zero** external references; `user/presentation/routes/user_routes.go` uses `TenantMiddleware("test-jwt-secret")`.
- **Auth middlewares**: four JWT validators — A (`auth/interfaces/http/middleware`), B (`shared/presentation/middleware/auth.go`), `reporting/api/middleware/auth.go`, `user/presentation/middleware/auth_middleware.go` (`TenantMiddleware`, plus the unused `RequestIDMiddleware`).
- **Event definitions**: runtime-authoritative = `configs/events/event_streams.json`, loaded at `nats_event_bus.go:136` via `StreamConfigLoader` and merged over the hard-coded defaults in `nats_event_bus_streams.go`; prod compose bind-mounts the JSON read-only. `RegisterAllEventTypes`/`RegisterEventTypesAtStartup` (`event_type_registrar.go`) have no caller. A stream/type missing from the JSON silently falls back to the Go defaults (so drift between them is masked, not fatal).
- **Legacy GORM**: no `gorm.io` dependency in `go.mod`; 92 `gorm:"…"` struct tags remain (Info).
- **TODO/FIXME/HACK/XXX**: 199 comment hits outside tests/generated — rental 41, owner 41, grpc 25, maintenance 18, cmd 12, files 9, shared/infrastructure 8, messaging 8, financial 6, property 6. Security/money-relevant: `grpc/server/server.go:133,141` (no auth interceptor), `grpc/server/auth_server.go:174-180` (`ValidateToken` returns empty user/roles/expiry), `rental/application/handlers/background_check_handler.go:371,467,481` (`tenantID := domain.ID{} // TODO`), `files/presentation/handlers/file_serving_handler.go:324,435` and `secure_file_serving_handler.go:437,445` ("implement proper authentication / JWT-HMAC token", L13 public files), `tax/presentation/handlers/property_tax_account_handler.go:133` (no permission check for sensitive data), `owner/application/services/owner_payout_service.go:576`, `rental/domain/rent_payment.go:234,290,367` (payment events never published from domain), `user/application/services/tenant_context_service.go:158` (refresh token empty).
- **Deprecated endpoints, sunset passed** (today 2026-11-19): 27 Apr 2026 (property), 31 Jul 2026 (rental payment verbs; counter comment says "flip to 410 on 2026-07-31"), 7 Aug 2026 (lease CRUD), 11 Aug 2026 (outbox + tenant action verbs), 1 Oct 2026 (financial routes, import v2, analytics alias) — all still served. Upcoming: 31 Dec 2026, 15 Mar 2027 (7 route files).
- **`frontend/maagi-ui-final`**: built (`docker/frontend-final`), deployed as a third container per slot (`docker-compose.production-app.yml:118-131`), Traefik `frontend-v2` router + nginx `/v2/` (staging); 331 `.vue` / 507 ts+vue files, 16 unit test files (72 cases), no e2e, `npm run lint` failures swallowed in the staging workflow. Phase 3 reviews the code.
- **Docs volume**: 1 089 `.md` files; 517 in `docs/implementation`, 360 `docs/proposals`, 55 `docs/archive`, only 11 in `docs/operations` (the actual runbooks; several are wrong — OPS-06, OPS-29). Stale-by-construction examples: `docs/implementation/grpc-full-migration-plan.md` (describes a migration the code never consumes), `docs/implementation/comprehensive-api-integration-plan.md`, `docs/archive/BULK_IMPORT_DEPLOYMENT_GUIDE.md`; `docs/BACKLOG.md` is 115 KB.

## 6. Test coverage

### 6.1 What CI runs
- `integration-tests.yml` (PR on `internal/**`, `cmd/**`, `go.mod`, `go.sum`, `Makefile`; push to main = unit only; dispatch = full): `make test` = `go test -vet=off -short` over every package **except the 42 in `internal/architecture/testdata/unit_excluded_packages.txt`**, then `make test-integration PKGS=<scoped>` (`-tags integration -timeout 15m`, testcontainers against one shared migrated template; list = 44 packages in `Makefile:39-84`; PRs touching a module without an integration package run **no** integration tests; any change outside one module runs the full list). No `-race`, no coverage, no `go vet`/golangci-lint/govulncheck step in any workflow (`make lint` is local only); PRs that change only `configs/**`, `docker/**`, `scripts/**` or `.github/**` run nothing. The staging deploy workflow has its own full `make test` + `make test-integration-docker` gate (`deploy-vps-self-hosted.yml:117-148`).
- `ci-pr.yml` (frontend paths): `npm ci && npm run build-only` for both UIs — **no vitest (207 files / ≈2 844 cases in `maagi-ui`, 16 / 72 in `-final`), no type-check, no lint, no Playwright (111 specs)**.
- **Never run anywhere in CI: 131 test files / ≈54 k LOC (19 % of all test LOC)** — 27 directories that are excluded from the unit lane and absent from `INTEGRATION_TEST_PACKAGES`, plus `auth/integration_tests` and `financial/application/services` (one integration-tagged file). The biggest: `rental/application/services` (37 files), `user/application/services` (16: role management, invitations, provisioning, tenant context), `rental/presentation/handlers` (12), `maintenance/application/services` (6), `files/*` (8), `realtime` (4), `grpc/test` (5), `auth/integration_tests` (OTP/registration/discovery — "fail against current behaviour, never-run drift", `integration_coverage_test.go:30-34`), `internal/testing/e2e/api` (6). The architecture guard `TestIntegrationPackagesComplete` documents two of these exclusions but not the unit-lane ones.
- 237 `t.Skip` calls; all but two are `-short`/Docker guards. Critical skips: `workflows/lease/activation_integration_test.go:54,118` (Temporal not reachable; end-to-end "requires PaymentRepo wiring").

### 6.2 Per-module (src LOC / test files / test LOC / integration-flavoured test files; `scratch/ops/cov.py`)
Lowest test-LOC ratios: audit 2 662 / 1 / 198 (0.07), cmd 24 524 / 18 / 2 233 (0.09), grpc 16 105 / 6 / 2 505 (0.16), sales 5 945 / 5 / 1 056 (0.18), maintenance 22 206 / 9 / 4 113 (0.19), tax 15 791 / 18 / 3 094 (0.20), shared/config 1 660 / 2 / 332, health 7 372 / 5 / 2 476 (0.34), shared/infrastructure 17 725 / 25 / 6 008 (0.34), documents 15 131 / 24 / 5 733 (0.38); zero tests: `shared/events`, `shared/repositories`, `shared/utils` (898 LOC). Largest: financial 93 040 / 231 / 58 057 (0.62; 78 integration-style files — the best-covered area), rental 68 186 / 115 / 36 842 (0.54), owner 38 375 / 43 / 19 240 (0.50), import 30 548 / 38 / 21 658. Ratios say little about the critical paths below.

### 6.3 Critical paths
| Area | Tests that exist | Gap |
|---|---|---|
| Auth middleware A (`RequireAuth`, session revocation, query-token), middleware B (`auth.go`: JWT, secret fallback, claims logging) | `auth/interfaces/http/middleware/require_permission_test.go` only; `shared/presentation/middleware` has data_access/tenant_context/plan_module/change_reason tests, none for `auth.go` | JWT validation, expiry, revocation (RLEA-16), hard-coded secret fallback, WS/SSE query token: **no test** |
| Tenant isolation / RLS | `sqlc_pilot` (39 files, financial tables), `financial_rls`, `import_skipped_rows_rls`, `role_parity`, per-repo tenant tests in tax/rental | **No schema-level invariant test** (nothing queries `pg_policies/relforcerowsecurity`, so the 3 tables without RLS and 4 without FORCE slipped through); no cross-tenant HTTP test for owner/rental/tenant/user/documents/messaging; `platform_admin_*` policies, `USING (true)` policies, SECURITY DEFINER lookups untested |
| Webhook signature verification | `webhook_test.go` (14, mock verifier incl. `InvalidSignature_NoStateChange`), `webhook_pispi_test.go`, `pispi_gateway_test.go` | **No test for `orange_money_gateway.go` / Wave verifiers** (only mocks) — FPAY-01 empty-secret HMAC would pass unnoticed |
| Payment allocation / ledger invariants | `payment_allocation_read_test`, `ledger_read_test`, `ledger_projector_test`, `invoice_settlement_clearance_test` (integration) | no property/invariant test that debits = credits or that stored balances equal entry sums (FLED-03) |
| ×100 money conversion handlers (FLED-01/02) | none: `owner_advance_handler.go`, `recurring_expense_schedule_handler.go` have **no `_test.go`**; `owner_financial_*` minor/major mix untested | zero-exponent currencies (XOF/XAF) never exercised in handlers |
| Invoice numbering concurrency | `numbering/pgx_repository_integration_test.go:106` (goroutine + WaitGroup), `service_test.go` | covered (positive) |
| Role creation reserved names / invitation accept | `user/application/services/role_management_service_test.go`, `team_invitation_service_test.go`, `domain/user_role_validator_test.go`, `agency_admin_role_test.go` | the service-level ones sit in a directory **excluded from CI**; renter-invitation accept (RLEA-01) has handler tests only in the excluded `rental/*` dirs |
| gRPC | 6 files, excluded | no auth/tenant test because there is none to test |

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
**Evidence:** `goose_migrator.go:106-108` calls package-level `goose.Up(db, "migrations", opts…)` (goose v3.25; no `WithSessionLocker`/`pg_advisory_lock` anywhere around it — `grep advisory` hits only owner-gate, renter-credit and config-baseline code). `grep -rn concurrency .github/workflows` → only `api-guard`, `ci-pr`, `integration-tests`, `security-scan`; neither deploy workflow has one. `goose_db_version.version_id` has no unique constraint. `AllowMissing: true` (`main.go:111`, `migrate.go:92`) applies out-of-order files, so envs can diverge in apply order. `goose_startup.go:52` does `status["schemas"].([]string)` without a comma-ok (panics if the status query fails).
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
**Evidence:** no `archive_mode`/WAL-G/pgBackRest anywhere; backups at 02:00 only. Streams are `interest` with 24–48 h `max_age` on a separate volume (`event_streams.json`); published outbox rows are cleaned after 7 days (`main.go:331-332`) and inbox dedup keeps 7 days (map §4); River/Temporal rows live in the DB / separate Temporal DBs (OPS-29).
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

## 8. Cross-module leads, doc-vs-code mismatches, not verified

### 8.1 Cross-module leads (one line each)
- **AUTH/PLT**: gRPC `RegisterUser` reaches `authService.RegisterUser` without the REST `SELF_SIGNUP_ENABLED` check → AUTH-01 is reachable east-west whatever the flag says (OPS-32).
- **SEC/ENV**: `configs/deployment/traefik/dynamic/middlewares.yml:51-54` commits the `dashboard-auth` bcrypt hash at **cost 5** (`$2y$05$…`) protecting `/traefik`, `/grafana`, `/temporal`; the `sed -i 's|__X__|${secret}|'` env templating in both deploy workflows breaks on secrets containing `|`/`&` (and ENV-04 covers argv exposure).
- **DOC-01**: the app reads `bucket_backups` into `S3_BUCKET_BACKUPS` and shares `S3_ENDPOINT` with the backup job; whether the app S3 key can presign `s3://maagi-db-backups/…` is a provider-side fact (OPS-30).
- **OWN-09/FLED**: owner statements and payment-method analytics silently truncate at 100 properties / 1 000 payments (OPS-14).
- **TEN/IMP**: `identity.sessions` has no `tenant_id`-leading index and hot refresh paths scan by `user_id` only (OPS-16); `messaging.event_outbox/inbox` stay RLS-free (L6) and are written via the SuperPgxPool whose role ownership is uncertain after OPS-01.
- **PLT-12/OPS-22**: bulk notification endpoints sleep per batch in the request path and log PII; combine with the open mail relay.
- **FRONTEND (Phase 3)**: `maagi-ui` vitest suite (207 files) is not run by any workflow; `maagi-ui-final` has 16 test files and is deployed.
- **L8**: manual ledger REVOKE: state unknown (OPS-06).

### 8.2 Doc vs code mismatches found (this pass)
1. `docs/operations/p5-lockdown-runbook.md` — executes the REVOKE as `app_user` via `goose -dir manual up` (OPS-06).
2. `docs/operations/temporal.md:267` and Temporal PROGRESS 0.B.4 — "backup covers `temporal*` via `BACKUP_DATABASES`": no such code (OPS-29); `temporal.md:313` references a non-existent `configs/monitoring/alerts.yml` (OPS-20).
3. Workflow/env.template/PHASE5 runbook — "Goose runs as `migration_role`": prod one-shot runs as `maagi_user` (OPS-01).
4. `scripts/dev-bootstrap-db.sh:4` — "Production gets them from the deploy workflow": it only creates `maagi_app` (OPS-03).
5. `migrations-baseline/README.md` — baseline "NOT committed" (it is); CLAUDE.md migration list/`goose up` instructions (OPS-09).
6. `deploy-production-hetzner.yml:705-714` comment — "If the KV path is absent, Phase 2's fallback engages": with `DB_MIGRATION_USER=migration_role` set in env the fallback (`config.go:267-281`, user empty) never engages; the API fails to start instead of falling back.
7. `secure_saas_vault_postgres_oidc_backups.md` §12-13 (GPG, 14/8/12 retention) vs `backup.sh` (OPS-30).
8. Dynamic-credentials/temporal PROGRESS "[x] backup refactor / restorability" vs `76e1c46ca` (OPS-29, OPS-27).
9. `production-go-1.25.yaml` OTel `sampling_rate: 0.1` vs code default 100 % (OPS-19).
10. `watchdog.sh` probes `/api/v1/health/ready` (not registered) (OPS-20).
11. `internal/modules/rental/.../deprecation.go` and `outbox_handler.go` "410 after 2026-07-31 / 11 Aug" vs routes still live (OPS-35).
12. CLAUDE.md gRPC section (flag defaults `false`/`0`, RoleManagementService "live", `configs/feature_flags.json`) vs code (OPS-33).
13. `server.go` logs "HTTP server shutdown complete" although `http.Server.Shutdown` is never called (OPS-10).

### 8.3 Not verified statically (and what would verify it)
- Prod table ownership / `\dp` on `financial.ledger_entries` / existence of the demo users (OPS-01/06/08): one `psql` session on the DB host.
- Backup bucket contents and whether a dump restores (OPS-26/27/30): `aws s3 ls`, `gunzip -c | grep -c COPY financial.payments`, restore into scratch DB.
- Busybox behaviour of the retention loop (OPS-30): run `backup.sh` once in the sidecar image.
- `grpcurl -plaintext` from a sibling container; whether gRPC services work without a tenant tx (OPS-32).
- Traefik default entrypoint timeouts (OPS-10) and Hetzner Object Storage key scoping (OPS-30).
- Actual latency of the worst-15 list: `EXPLAIN (ANALYZE, BUFFERS)` on a seeded large tenant; connection counts under load (`pg_stat_activity`) for OPS-11.
- Whether handlers hold the request tx across outbound calls (OPS-11): trace spans under load.
- Vault storage backend/backups on the prod app host; where the field-encryption key actually lives (OPS-29).
