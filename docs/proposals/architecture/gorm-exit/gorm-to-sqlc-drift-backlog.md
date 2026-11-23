# GORM→sqlc migration — schema/domain drift backlog

Consolidated list of the domain/schema drift and RLS caveats surfaced while
migrating the financial read repositories from GORM to sqlc/pgx (Phase 1 of
[gorm-to-sqlc-migration.md](./gorm-to-sqlc-migration.md)). Each item is a
**pre-existing** condition the migration exposed — none were introduced by the
sqlc work. They are collected here so they can be reconciled deliberately,
separately from the read migration.

Goose is the schema authority: where a domain struct disagrees with the table,
trust the table (`internal/infrastructure/database/sqlc/schema.sql`, generated
from the migrations), not the GORM tag.

## Revision History

| Date       | Change                                                        |
|------------|---------------------------------------------------------------|
| 2026-09-07 | Initial consolidation from Phase-1 read batches 2–4.          |
| 2026-09-07 | Item 4 fixed — `financial.list_due_recurring_expense_schedules` SECURITY DEFINER function (migration `20260907185609`); both sqlc and GORM read paths routed through it. |
| 2026-09-07 | Items 1–3 reconciled (#772): revenue columns added + Amount/collision fixed; commission struct reconciled; payment `GetByReference` removed + tags aligned. |
| 2026-09-07 | Item 3 corrected: `payment_reference` is a designed-but-unwired optional column, not an orphan — "drop it" withdrawn; queued a field rename (`PaymentReference`→`PaymentNumber`) instead. |

## Summary

| # | Table | Repo | Kind | Migration impact | Live caller? |
|---|-------|------|------|------------------|--------------|
| 1 | `financial.revenues` | revenue | Missing columns + type + duplicate mapping | **Fixed (#772)** — columns added, Amount/collision reconciled | No (write path) |
| 2 | `financial.commissions` | commission | Money-over-BIGINT + phantom/renamed columns | **Fixed (#772)** — struct reconciled to real columns | No |
| 3 | `financial.payments` | payment | Phantom `reference` column + nullable tags + misnamed field | **Fixed (#772)** — dead method removed, tags aligned; field rename **queued** | No (for `GetByReference`) |
| 4 | `financial.recurring_expense_schedules` | recurring_expense_schedule | RLS caveat (not schema drift) — cross-tenant sweep | **Fixed** — SECURITY DEFINER function, both read paths | Sweep (periodic) |

## Details

### 1. `financial.revenues` — domain struct declares columns the table lacks

`domain.Revenue` (`internal/modules/financial/domain/transaction.go`) is
structurally out of sync with the table (`20250902002545_add_commissions_table.sql`):

- Declares `Period string`, `StartDate time.Time`, `EndDate time.Time` — all
  `NOT NULL`, none tagged `gorm:"-"`, so GORM includes them in every generated
  `SELECT`. **The table has none of these columns.** A real GORM read
  (`GetByID`) fails with `column "period" does not exist`.
- `Amount` is `sharedDomain.Money` (`gorm:"type:json"`) but the physical
  `amount` column is `bigint` — `Money.Scan` rejects a raw int64.
- `RevenueType` (`gorm:"column:category"`) and a separate `Category` field (no
  tag) both resolve to the `category` column.

`GetByID` has no real callers (only `t.Skip`'d tests + a hand-rolled mock);
`RevenueService` only calls `Create` + the aggregate reads. **Revenue was
excluded from the sqlc migration** — all reads remain on GORM.

**Fix:** decide whether `period`/`start_date`/`end_date` are needed (add via
migration) or strip them from the struct; reconcile `Amount`'s type and the
`Category`/`RevenueType` collision. This is a domain-model change, not a read
port.

### 2. `financial.commissions` — Money over BIGINT, plus phantom/renamed columns

`domain.Commission` tags `BaseAmount`/`CommissionAmount` as `gorm:"type:json"`
(jsonb `Money`), but the table (`20250902002545`) stores them as plain `BIGINT`
paired with separate `base_currency`/`commission_currency` `CHAR(3)` columns —
there is no jsonb Money column. `Money.Scan` rejects a raw int64, so the GORM
read errors (`cannot scan int64 into Money`) on any row with data. It never
fires today because `CommissionRepository.Create` has no production caller (grep
confirms test/mock only), so the table holds no rows.

Additional mismatches on the same struct:
- `TransactionType`, `PropertyID`, `ClientID` — no matching columns in the table.
- `PaidAt`, `PaymentMethod` — don't match the actual `paid_date` /
  `payment_reference` column names.

`GetByID` + `GetByTransaction` were migrated; the sqlc mapper builds `Money`
correctly from the real `bigint`+`currency` columns (i.e. the sqlc path is more
correct than GORM here). See `commission_sqlc_reader.go` for the inline note.

**Fix:** reconcile the domain struct with the real columns (money shape, column
names, drop phantom fields) before any write-side migration.

### 3. `financial.payments` — phantom `reference` column + nullability drift

- `PaymentRepository.GetByReference` queries `WHERE reference = ?`, but
  `financial.payments` has **no `reference` column** (real columns:
  `payment_number`, `payment_reference`, `reference_number`,
  `external_reference`, `processor_reference`). sqlc won't generate the query;
  the GORM path already throws `column "reference" does not exist` at runtime.
  Its only caller (`PaymentService.GetPaymentByReference` /
  `AuditedPaymentService`) is **not wired to any HTTP handler**. Left entirely on
  GORM, excluded from the migration.
- `Currency`, `Description`, `PayerID`, `PayeeID`, `PaymentMethod`, `Provider`,
  `InitiatedAt` are tagged `gorm:"not null"` but the columns are actually
  nullable (sqlc surfaces them as nullable pgx types; the reader unwraps them).
- The Go field `PaymentReference` is **misnamed**: it is tagged
  `gorm:"column:payment_number"` and holds the system-generated `PAY-…` code in
  the NOT NULL UNIQUE `payment_number` column — i.e. it is the payment *number*,
  not a free-form reference. The nullable `payment_reference` column is unused
  but **intended** as the optional reference: the tax module states the
  convention explicitly (`tax_entities.go`: "DB has both payment_number
  (required) and payment_reference (optional)"). So `payment_reference` is a
  designed-but-unwired slot, **not** an orphan to drop.

`GetByID`, `GetByExternalReference`, `FindManualPaymentByReceiptRef` migrated.

**Done (#772):** removed the dead `GetByReference` chain; aligned the inert
`not null` tags with the real nullability.

**Queued follow-up (own coordinated BE+FE change, not the sqlc waves):** rename
the Go field `PaymentReference` → `PaymentNumber` (keep `column:payment_number`)
so the name matches what it stores, and expose JSON `payment_number`. This is
API-breaking — the frontend reads the JSON key `payment_reference`
(`frontend/maagi-ui/src/types/payments.ts` + tax views), so it needs a
coordinated frontend update (or a transition exposing both keys). **Keep** the
`payment_reference` column for its intended optional use; wire a real
`PaymentReference` field to it if/when an optional-reference feature lands. No
prod migration needed (both columns already exist). The earlier "drop the
orphan `payment_reference` column" idea is **withdrawn**.

### 4. `financial.recurring_expense_schedules` — cross-tenant sweep RLS caveat

Not a schema drift — a runtime RLS limitation. `GetDueForGeneration` runs
cross-tenant under `RunInSystemTx` (SET LOCAL ROLE, no tenant GUC). The table
has `FORCE ROW LEVEL SECURITY` with a strict `tenant_isolation` policy and no
NULL-tenant escape, so with `app.current_tenant_id` unset the policy returns
**zero rows** unless the execution role bypasses RLS. Dev runs as a superuser
(bypasses RLS) so the sweep works; a prod execution role without `BYPASSRLS` is
subject to the same limitation — and so is the GORM path
(`RunInSystemContext`, whose bare `maagi_app` pool cannot reach the table after
the direct-grant revoke). The migration preserves behaviour exactly; it does not
regress.

**Fixed** (2026-09-07): `financial.list_due_recurring_expense_schedules(p_as_of,
p_limit)`, a `SECURITY DEFINER` function mirroring
`tenant.list_tenants_for_workflow_reconciler` / `app.list_role_permissions`
(migration `20260907185609`). It returns `SETOF financial.recurring_expense_schedules`
and bypasses RLS at the function-call boundary regardless of the caller's role
or `BYPASSRLS` attribute. Both `GetDueForGeneration` read paths are routed
through it:

- sqlc: `ListDueRecurringExpenseSchedules` now calls the function instead of
  querying the table directly (same row shape, same mapper).
- GORM: `getDueForGenerationGORM` calls the function via raw SQL on `r.db`
  (the pre-existing bare-pool pattern this file is already an allowed
  exception for in `rls_bypass_lint_test.go`).

Proven under a `NOBYPASSRLS` execution role in
`internal/shared/integration_tests/sqlc_pilot/recurring_expense_schedule_read_test.go`,
including a GORM-path variant where the connecting role holds **no** direct
table grant at all (reproducing prod's revoked-grants posture) — the function
still returns cross-tenant rows while a bare `SELECT` against the table from
the same role is denied.

## Not drift, but related deferrals

- **List / dynamic-filter / paginated / aggregate reads** across every migrated
  repo were intentionally left on GORM — they need a query-builder path (or
  per-shape sqlc queries) that is out of scope for the point-read migration.

## Audit module — database/sql → sqlc (added 2026-10-02)

`internal/modules/audit/infrastructure/repositories/postgres_audit_repository.go` (682 lines) is the lone `database/sql` repo (never GORM). Its connection is now pgx-driven via `stdlib.OpenDBFromPool(SuperPgxPool)` (#412). Convert its raw queries to sqlc for codebase consistency. Uses `audit_management.*` SECURITY DEFINER functions + dynamic filter queries (QueryEvents/GetAuditTrail) — scope accordingly.

**SCOPED 2026-10-02:** see [`audit-sqlc-migration.md`](./audit-sqlc-migration.md) — method-by-method plan (static→sqlc, dynamic/DDL→raw pgx), 3 phases, repo → `*pgxpool.Pool` (drops the stdlib shim), integration-test plan. Security-sensitive; phased, not one-shot; not a prod blocker.
