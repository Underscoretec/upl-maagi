# Audit module — database/sql → sqlc migration (COMPLETE)

## Revision history
| Date | Change |
|------|--------|
| 2026-10-02 | Scoping written. Audit is the lone `database/sql` repo (never GORM); its connection became pgx-driven in #1093 (`stdlib.OpenDBFromPool(SuperPgxPool)`). User wants it on sqlc for codebase consistency. |
| 2026-10-02 | **Phase 1 DONE.** sqlc block `auditdb` stood up (pgx/v5; `event_data` jsonb → `[]byte` no override). Converted the context-free methods to the pgx pool: **GetEventByID** + **DeleteOldEvents** → sqlc (`GetAuditEventData` / `DeleteAuditEventsBefore`); **HealthCheck** → `pool.Ping`. Repo gained `pool *pgxpool.Pool` + `q *auditdb.Queries`, keeping the transitional `db *sql.DB` (same SuperPgxPool via stdlib) for the Phase-2 methods. Wiring passes both. Integration test `postgres_audit_repository_sqlc_integration_test.go` (seed → GetEventByID round-trip, not-found, HealthCheck, DeleteOldEvents) + registered in INTEGRATION_TEST_PACKAGES. **Findings for Phase 2:** `audit_events` has RLS ENABLED but the superuser pool bypasses it, so `set_tenant_context` (a SESSION GUC via `set_config(..., false)`) is belt-and-suspenders for writes; the current code does NOT pin the connection across set-context+insert (relies on the bypass). When converting **RecordEvent**, acquire ONE pool conn and run set_context + insert + clear on it (correct + parity). Table is RANGE-partitioned by `timestamp` → tests must target an existing monthly partition. |
| 2026-10-02 | **Phase 3 DONE — audit module fully off `database/sql`.** **RecordEvents** (batch) → pgx `pool.Begin` tx + `auditdb.New(tx)` loop reusing `buildRecordAuditEventParams` (per-event continue-on-error preserved); **CreatePartition** (DDL) → `pool.Exec`. Deleted the dead `validateTenantAccess`. Dropped the transitional `db *sql.DB` field + constructor param → `NewPostgresAuditRepository(pool, logger)`; removed the `database/sql` import. Wiring: `register_routes.go` passes `SuperPgxPool` only (dropped the `app.DB.DB()` fallback); **`app.SuperSQLDB` + the `stdlib.OpenDBFromPool` shim removed** from `main.go`/`bootstrap/application.go` (incl. `database/sql` import). Integration test adds a batch + CreatePartition round-trip (new 2027_03 partition). Full unit lane + arch ratchets green. The repo is now 100% pgx/sqlc; §3 is closed. |
| 2026-10-02 | **Phase 2 DONE.** **RecordEvent** → sqlc `RecordAuditEvent :exec` on a **pinned connection** (`pool.Acquire` → set_tenant_context → insert → clear → release), fixing the latent session-GUC-on-a-pooled-handle gap. **QueryEvents / GetAuditTrail / GetAuditStats** → raw pgx on the pool (dynamic WHERE); `pq.Array` dropped (pgx `= ANY($n::uuid[])` natively) so **`lib/pq` is gone**; scalar tenant filters cast `$n::uuid`. Fixed **two pre-existing GetAuditTrail bugs**: the `event_data->>…->>…` chain (invalid — `->>` on text) → `->`-then-`->>`, and snake_case jsonb keys → protojson camelCase (`resourceContext`/`resourceType`/`resourceId`) — the method could never have matched a row before. Removed the `*sql.DB` tenant-context helpers; `db` now only backs RecordEvents + CreatePartition + (dead) validateTenantAccess → Phase 3. Integration test extended with a full RecordEvent→GetEventByID/QueryEvents/GetAuditTrail/GetAuditStats round-trip (nil `db`). |

## Context
`internal/modules/audit/infrastructure/repositories/postgres_audit_repository.go`
(682 lines) is the single remaining raw `database/sql` repository. It is **not**
in the GORM ratchet (it was never GORM), so this is a consistency conversion, not
a GORM-exit blocker. It is **security/compliance-sensitive**: it writes audit
records for unauthenticated requests and relies on `audit_management.*` SECURITY
DEFINER functions for tenant context — so it must be converted carefully, with an
integration test, NOT rushed.

Today it runs on `app.SuperSQLDB` — a `*sql.DB` produced from the pgx `SuperPgxPool`
via `stdlib.OpenDBFromPool` (#1093). End-state drops that shim and takes the
`*pgxpool.Pool` directly.

## Target
- Repo takes `*pgxpool.Pool` (SuperPgxPool). Drop `app.SuperSQLDB` + the
  `stdlib.OpenDBFromPool` shim in `main.go`; `register_routes.go` passes the pool.
- New sqlc block in `sqlc.yaml`: `schema: internal/infrastructure/database/sqlc/schema.sql`
  (ensure it covers `audit_management.audit_events`), `queries:
  internal/modules/audit/infrastructure/sqlc/queries`, `out: .../sqlc/gen`,
  `package: auditdb`, `sql_package: pgx/v5`.
- **sqlc-first, then raw-pgx for dynamic** (project convention).

## Method-by-method
| Method | Approach |
|--------|----------|
| `setTenantContext` / `clearTenantContext` / `validateTenantAccess` | sqlc `:exec`/`:one` over the `audit_management.*` SECURITY DEFINER funcs |
| `RecordEvent` | sqlc `:exec` — single INSERT (15 cols; `event_data` = protojson.Marshal) |
| `GetEventByID` | sqlc `:one` — SELECT, unmarshal `event_data` → protobuf |
| `DeleteOldEvents` | sqlc `:execrows` |
| `HealthCheck` | sqlc `:one` (`SELECT 1`) or `pool.Ping` |
| `GetAuditStats` | sqlc `:many` — time-bucketed aggregation by granularity (fixed buckets) |
| `RecordEvents` (batch) | **raw pgx** `CopyFrom` (or batched `Exec`) — replaces the prepared-stmt loop |
| `QueryEvents` | **raw pgx** — dynamic WHERE (service/method/user/tenant/status/time filters) + cursor pagination + count. (sqlc can't express the conditional filter set cleanly; `sqlc.narg` for a few, raw for the rest.) |
| `GetAuditTrail` | **raw pgx** — resource-type/id + optional time range + count |
| `CreatePartition` | **raw pgx** — DDL (`CREATE TABLE … PARTITION OF`); table name can't be parameterized |

Protobuf mapping is simple: `event_data` is one JSON column (protojson marshal on
write, unmarshal on read); the other columns are extracted/indexed for filtering.

## Phases
1. **Scaffolding + static** — add the sqlc block; ensure schema coverage; convert the
   context funcs + RecordEvent + GetEventByID + DeleteOldEvents + HealthCheck. Repo
   gains `*pgxpool.Pool`; these methods use sqlc; the rest stay on the existing handle
   transitionally (hold both briefly) OR convert all at once (preferred, cleaner).
2. **DONE** — RecordEvent (sqlc, pinned conn) + QueryEvents + GetAuditTrail +
   GetAuditStats (raw pgx); `lib/pq` dropped; GetAuditTrail jsonb-path bugs fixed.
3. **DONE** — RecordEvents (pgx tx + sqlc) + CreatePartition (pgx DDL); deleted dead
   `validateTenantAccess`; dropped `app.SuperSQLDB` + the stdlib shim + the
   transitional `db *sql.DB`; `register_routes.go` → pool only. Module 100% pgx/sqlc.

## Test plan (REQUIRED — security path)
Integration test on a migrated clone: RecordEvent → GetEventByID round-trips the
protobuf; QueryEvents filters + cursor paginate; GetAuditTrail by resource;
tenant-context set/clear works under the SECURITY DEFINER funcs. Run the full unit
lane before each push.

## Risks
- Security/compliance path — convert carefully, keep the SECURITY DEFINER tenant
  context semantics identical.
- Dynamic WHERE parity (QueryEvents) — mirror the exact filter precedence.
- Not a prod blocker — can land post-prod; do it phased, not one-shot.
