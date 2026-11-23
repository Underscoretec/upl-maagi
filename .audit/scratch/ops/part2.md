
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
