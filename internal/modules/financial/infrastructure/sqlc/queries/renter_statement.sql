-- name: GetRenterStatementByID :one
-- Pilot query for the sqlc financial pilot (Track C).
--
-- Tenant isolation is enforced by Row-Level Security on the connection this
-- query runs on (see database.RunInTenantTx, which SETs app.current_tenant_id
-- and SET LOCAL ROLE). There is deliberately NO `tenant_id = $x` predicate here:
-- the whole point of the pilot is to prove the RLS-tx path carries isolation for
-- generated sqlc code exactly as it does for the GORM path.
SELECT
    id,
    tenant_id,
    statement_number,
    lease_id,
    client_id,
    as_of_date,
    period_start,
    period_end,
    current_charge,
    arrears_total,
    total_due,
    open_invoices,
    created_at,
    updated_at,
    created_by,
    updated_by
FROM financial.renter_statements
WHERE id = $1;

-- name: ListRenterStatementsByLease :many
-- Returns a lease's issued statements, newest first (Track C — Phase 2).
--
-- Fixed-shape read: exactly one bound parameter (lease_id), no optional filters,
-- so it belongs to sqlc's static tier (migration proposal §5.3). As with the
-- other pilot queries there is deliberately NO `tenant_id = $x` predicate — Row-
-- Level Security on the RLS-fenced connection (database.RunInTenantTx) scopes the
-- result to the caller's tenant, matching the GORM path's `tenant_id = ?`.
SELECT
    id,
    tenant_id,
    statement_number,
    lease_id,
    client_id,
    as_of_date,
    period_start,
    period_end,
    current_charge,
    arrears_total,
    total_due,
    open_invoices,
    created_at,
    updated_at,
    created_by,
    updated_by
FROM financial.renter_statements
WHERE lease_id = $1
ORDER BY as_of_date DESC;

-- name: ListRenterStatementsForTenant :many
-- ListForTenant's all-periods page (Track C — Phase 2). Two OPTIONAL equality
-- filters expressed with sqlc.narg + the "NULL OR =" idiom (sqlc's narg tier,
-- migration proposal §5.3): when a narg is nil the branch short-circuits to TRUE
-- and the column is not filtered. No tenant_id predicate — RLS on the
-- RunInTenantTx connection scopes to the caller's tenant. Ordering mirrors the
-- GORM path (period_start DESC, as_of_date DESC) so the two are parity-equal.
SELECT
    id,
    tenant_id,
    statement_number,
    lease_id,
    client_id,
    as_of_date,
    period_start,
    period_end,
    current_charge,
    arrears_total,
    total_due,
    open_invoices,
    created_at,
    updated_at,
    created_by,
    updated_by
FROM financial.renter_statements
WHERE (sqlc.narg('renter_id')::uuid IS NULL OR client_id = sqlc.narg('renter_id'))
  AND (sqlc.narg('lease_id')::uuid IS NULL OR lease_id = sqlc.narg('lease_id'))
ORDER BY period_start DESC, as_of_date DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountRenterStatementsForTenant :one
-- Total for ListRenterStatementsForTenant — same optional filters, no pagination.
SELECT count(*) AS total
FROM financial.renter_statements
WHERE (sqlc.narg('renter_id')::uuid IS NULL OR client_id = sqlc.narg('renter_id'))
  AND (sqlc.narg('lease_id')::uuid IS NULL OR lease_id = sqlc.narg('lease_id'));

-- name: ListLatestRenterStatementsPerLease :many
-- ListForTenant's LatestPerLease page: DISTINCT ON (lease_id) collapses to the
-- single most-recent-period statement per lease (its leftmost ORDER BY must match
-- the DISTINCT ON), wrapped in a subquery so the outer ORDER BY + LIMIT/OFFSET
-- paginate the collapsed set. Same optional narg filters + RLS scoping as above;
-- outer ordering mirrors the GORM path.
SELECT
    t.id,
    t.tenant_id,
    t.statement_number,
    t.lease_id,
    t.client_id,
    t.as_of_date,
    t.period_start,
    t.period_end,
    t.current_charge,
    t.arrears_total,
    t.total_due,
    t.open_invoices,
    t.created_at,
    t.updated_at,
    t.created_by,
    t.updated_by
FROM (
    SELECT DISTINCT ON (lease_id) *
    FROM financial.renter_statements
    WHERE (sqlc.narg('renter_id')::uuid IS NULL OR client_id = sqlc.narg('renter_id'))
      AND (sqlc.narg('lease_id')::uuid IS NULL OR lease_id = sqlc.narg('lease_id'))
    ORDER BY lease_id, period_start DESC
) t
ORDER BY t.period_start DESC, t.as_of_date DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountLatestRenterStatementsPerLease :one
-- Total for ListLatestRenterStatementsPerLease — counts the collapsed (one row
-- per lease) set, same optional filters, no pagination.
SELECT count(*) AS total
FROM (
    SELECT DISTINCT ON (lease_id) lease_id
    FROM financial.renter_statements
    WHERE (sqlc.narg('renter_id')::uuid IS NULL OR client_id = sqlc.narg('renter_id'))
      AND (sqlc.narg('lease_id')::uuid IS NULL OR lease_id = sqlc.narg('lease_id'))
    ORDER BY lease_id, period_start DESC
) t;

-- name: CountRenterStatements :one
-- Companion read used by the RLS spike to prove that a tenant-scoped count only
-- sees the caller's rows (and that a query outside the helpers sees none).
SELECT COUNT(*) AS total
FROM financial.renter_statements;

-- name: CountRenterStatementsForAsOfPeriod :one
-- Financial Control Center "statements status" renter_total (Increment 2,
-- docs/proposals/agency/finance-control-center-and-clearance.md §4). No
-- status/delivery column exists on this table yet, so this is just a period
-- total — see RenterStatementRepository.CountForPeriod. No tenant_id
-- predicate — RLS on the RunInTenantTx connection scopes to the caller's tenant.
SELECT COUNT(*) AS total
FROM financial.renter_statements
WHERE as_of_date >= sqlc.arg('from_date')::timestamptz
  AND as_of_date < sqlc.arg('to_date')::timestamptz;

-- name: FindRenterStatementByLeasePeriod :one
-- The renter-statement issuer's idempotency probe on the sqlc pilot WRITE path
-- (Track C — C-writes). Matches on the period_start MONTH (a period anchored
-- anywhere within the month resolves the same statement), exactly like the GORM
-- FindByLeasePeriod (date_trunc('month', period_start) = date_trunc('month', $period)).
-- No tenant_id predicate — Row-Level Security on the RunInTenantTx connection
-- scopes the row to the caller's tenant, matching the GORM path's `tenant_id = ?`.
-- MUST be bound to the SAME pgx.Tx that reserves the number and persists the row,
-- so probe + reserve + insert commit or roll back together.
SELECT
    id,
    tenant_id,
    statement_number,
    lease_id,
    client_id,
    as_of_date,
    period_start,
    period_end,
    current_charge,
    arrears_total,
    total_due,
    open_invoices,
    created_at,
    updated_at,
    created_by,
    updated_by
FROM financial.renter_statements
WHERE lease_id = sqlc.arg('lease_id')
  AND date_trunc('month', period_start) = date_trunc('month', sqlc.arg('period')::timestamptz)
ORDER BY as_of_date DESC
LIMIT 1;

-- name: CreateRenterStatement :exec
-- Persists an issued renter statement on the sqlc pilot WRITE path (Track C —
-- C-writes). Mirrors the GORM Create field set exactly (incl. the jsonb Money
-- columns and the open_invoices snapshot). MUST run on the SAME pgx.Tx that
-- reserved the statement number, so a rollback releases the reserved sequence
-- value — the official document number stays gap-free on failure. No tenant_id
-- predicate is needed on an INSERT; RLS's WITH CHECK enforces that the row's
-- tenant_id matches the RunInTenantTx GUC.
INSERT INTO financial.renter_statements (
    id,
    tenant_id,
    statement_number,
    lease_id,
    client_id,
    as_of_date,
    period_start,
    period_end,
    current_charge,
    arrears_total,
    total_due,
    open_invoices,
    created_at,
    updated_at,
    created_by,
    updated_by
) VALUES (
    sqlc.arg('id'),
    sqlc.arg('tenant_id'),
    sqlc.arg('statement_number'),
    sqlc.arg('lease_id'),
    sqlc.arg('client_id'),
    sqlc.arg('as_of_date'),
    sqlc.arg('period_start'),
    sqlc.arg('period_end'),
    sqlc.arg('current_charge'),
    sqlc.arg('arrears_total'),
    sqlc.arg('total_due'),
    sqlc.arg('open_invoices'),
    sqlc.arg('created_at'),
    sqlc.arg('updated_at'),
    sqlc.arg('created_by'),
    sqlc.arg('updated_by')
);
