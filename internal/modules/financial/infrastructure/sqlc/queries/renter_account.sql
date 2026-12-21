-- Track C reads: renter_accounts. Every read carries an EXPLICIT tenant_id
-- predicate (mirroring the GORM path's `WHERE tenant_id = ?`) in ADDITION to the
-- RLS fence on the RunInTenantTx connection — defense-in-depth: the query is
-- correctly tenant-scoped even on a connection where RLS is bypassed (e.g. a
-- superuser/BYPASSRLS role, or a pool that has not SET ROLE app_user). SELECT *
-- so all four point-read queries share the generated FinancialRenterAccount
-- model (one mapper).

-- name: GetRenterAccountByID :one
-- Mirrors RenterAccountRepository.GetByID (id + tenant scoped).
SELECT * FROM financial.renter_accounts
WHERE id = $1 AND tenant_id = $2;

-- name: GetRenterAccountByRenterID :one
-- Mirrors RenterAccountRepository.GetByRenterID: the renter's most-recently-
-- opened account (Order("opened_at DESC") + First() in GORM — no secondary
-- sort, since an explicit Order() suppresses GORM's implicit primary-key
-- ordering).
SELECT * FROM financial.renter_accounts
WHERE renter_id = $1 AND tenant_id = $2
ORDER BY opened_at DESC
LIMIT 1;

-- name: GetRenterAccountByLeaseID :one
-- Mirrors RenterAccountRepository.GetByLeaseID (lease_id lookup; no explicit
-- Order() in the GORM path, so First() falls back to GORM's implicit
-- "ORDER BY id" for a deterministic single row).
SELECT * FROM financial.renter_accounts
WHERE lease_id = $1 AND tenant_id = $2
ORDER BY id
LIMIT 1;

-- name: GetActiveRenterAccountByRenterID :one
-- Mirrors RenterAccountRepository.GetActiveByRenter: the renter's open account
-- (closed_at IS NULL). No explicit Order() in the GORM path, so First() falls
-- back to GORM's implicit "ORDER BY id" for a deterministic single row.
SELECT * FROM financial.renter_accounts
WHERE renter_id = $1 AND tenant_id = $2 AND closed_at IS NULL
ORDER BY id
LIMIT 1;

-- name: GetRenterAccountTotalOutstanding :one
-- Mirrors RenterAccountRepository.GetTotalOutstanding: sum of positive
-- balances (renter owes) for open accounts, in minor units. closed_at IS NULL
-- and the positive-balance filter are fixed predicates matching the GORM path.
-- Both aggregates are COALESCEd to a non-null zero value when no rows match —
-- an aggregate with no GROUP BY always returns exactly one row, so with zero
-- matching accounts MAX(currency) would otherwise be SQL NULL, which the Go
-- mapper's "" ⇒ XOF fallback is written to expect (matching the GORM path's
-- intent) but which a raw MAX would scan as an error, not "".
SELECT
    COALESCE(SUM((balance->>'amount')::BIGINT), 0)::BIGINT AS total,
    COALESCE(MAX(currency), '')::TEXT AS currency
FROM financial.renter_accounts
WHERE tenant_id = sqlc.arg('tenant_id')
  AND closed_at IS NULL AND (balance->>'amount')::BIGINT > 0;

-- name: CountRenterAccountsByStatus :many
-- Mirrors RenterAccountRepository.CountByStatus (GROUP BY status, tenant scoped).
SELECT status, COUNT(*) AS count
FROM financial.renter_accounts
WHERE tenant_id = sqlc.arg('tenant_id')
GROUP BY status;

-- name: CountRenterAccountsAll :one
-- Mirrors RenterAccountRepository.CountAll (tenant scoped). Reused as the total
-- for ListRenterAccountsForTenant (FindAll) below — both are an unfiltered-but-
-- tenant-scoped COUNT(*) over the same table.
SELECT COUNT(*) AS count FROM financial.renter_accounts
WHERE tenant_id = sqlc.arg('tenant_id');

-- name: ListRenterAccountsForTenant :many
-- Mirrors RenterAccountRepository.FindAll: all of the caller's renter
-- accounts, opened_at DESC, paginated. Total ⇒ CountRenterAccountsAll above.
SELECT
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    renter_id, renter_name, renter_email, renter_phone, lease_id, property_id,
    unit_id, owner_id, status, balance, currency, security_deposit_held,
    settlement_due_date, settlement_invoice_id, opened_at, closed_at, notes,
    metadata, version, engagement_id, billing_mode
FROM financial.renter_accounts
WHERE tenant_id = sqlc.arg('tenant_id')
ORDER BY opened_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: ListRenterAccountsByStatus :many
-- Mirrors RenterAccountRepository.FindByStatus (also backs FindInArrears and
-- FindAwaitingRefund, which each call FindByStatus with a fixed status value).
SELECT
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    renter_id, renter_name, renter_email, renter_phone, lease_id, property_id,
    unit_id, owner_id, status, balance, currency, security_deposit_held,
    settlement_due_date, settlement_invoice_id, opened_at, closed_at, notes,
    metadata, version, engagement_id, billing_mode
FROM financial.renter_accounts
WHERE tenant_id = sqlc.arg('tenant_id') AND status = sqlc.arg('status')
ORDER BY opened_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountRenterAccountsWhereStatus :one
-- Total for ListRenterAccountsByStatus — same predicates, no pagination.
SELECT COUNT(*) AS count FROM financial.renter_accounts
WHERE tenant_id = sqlc.arg('tenant_id') AND status = sqlc.arg('status');

-- name: ListRenterAccountsByProperty :many
-- Mirrors RenterAccountRepository.FindByProperty.
SELECT
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    renter_id, renter_name, renter_email, renter_phone, lease_id, property_id,
    unit_id, owner_id, status, balance, currency, security_deposit_held,
    settlement_due_date, settlement_invoice_id, opened_at, closed_at, notes,
    metadata, version, engagement_id, billing_mode
FROM financial.renter_accounts
WHERE tenant_id = sqlc.arg('tenant_id') AND property_id = sqlc.arg('property_id')
ORDER BY opened_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountRenterAccountsByProperty :one
-- Total for ListRenterAccountsByProperty — same predicates, no pagination.
SELECT COUNT(*) AS count FROM financial.renter_accounts
WHERE tenant_id = sqlc.arg('tenant_id') AND property_id = sqlc.arg('property_id');

-- name: ListRenterAccountsOverdueRefunds :many
-- Mirrors RenterAccountRepository.FindOverdueRefunds: status fixed to
-- 'awaiting_refund' AND settlement_due_date < the caller-supplied "as of"
-- instant (the GORM path binds time.Now().UTC() as a query parameter rather
-- than the SQL now() function — sqlc.arg('as_of') mirrors that exactly, so a
-- test can pin the instant deterministically). ORDER BY settlement_due_date
-- ASC — the most overdue account first, matching the GORM path.
SELECT
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    renter_id, renter_name, renter_email, renter_phone, lease_id, property_id,
    unit_id, owner_id, status, balance, currency, security_deposit_held,
    settlement_due_date, settlement_invoice_id, opened_at, closed_at, notes,
    metadata, version, engagement_id, billing_mode
FROM financial.renter_accounts
WHERE tenant_id = sqlc.arg('tenant_id')
  AND status = 'awaiting_refund' AND settlement_due_date < sqlc.arg('as_of')::timestamptz
ORDER BY settlement_due_date ASC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountRenterAccountsOverdueRefunds :one
-- Total for ListRenterAccountsOverdueRefunds — same predicates, no pagination.
SELECT COUNT(*) AS count
FROM financial.renter_accounts
WHERE tenant_id = sqlc.arg('tenant_id')
  AND status = 'awaiting_refund' AND settlement_due_date < sqlc.arg('as_of')::timestamptz;

-- name: ListRenterAccountsFiltered :many
-- Mirrors RenterAccountRepository.FindFiltered (P10b): optional predicates via
-- the sqlc.narg "NULL OR" idiom, all AND-ed together. A nil narg short-circuits
-- its branch to TRUE (no filter applied on that dimension), matching the GORM
-- path's "only append this Where()/Joins() when the filter pointer is
-- non-nil". The two LEFT JOINs are unconditional (unlike the GORM path, which
-- only adds them when the corresponding filter is set) — both join on a
-- unique-key equality (pp.id / rr.id are primary keys), so an unconditional
-- LEFT JOIN can only ever match 0 or 1 row and cannot fan out result rows;
-- when the corresponding narg is nil the filter branch on the joined column
-- short-circuits to TRUE regardless of whether the join matched.
--
--   - status        → exact match
--   - property_id   → exact match on renter_accounts.property_id
--   - property_code → ILIKE on property.properties.property_code, via LEFT JOIN
--   - renter_code   → ILIKE on rental.renters.renter_code, via LEFT JOIN
--   - q             → renter_name ILIKE or renter_email ILIKE
--   - date_from/to  → updated_at range (inclusive)
--   - amount_min/max → abs((balance->>'amount')::numeric), minor units
--
-- Every optional-filter branch here is expressible with sqlc.narg — no
-- predicate needed a squirrel/dynamic-builder fallback.
SELECT
    ra.id, ra.tenant_id, ra.created_at, ra.updated_at, ra.created_by, ra.updated_by,
    ra.renter_id, ra.renter_name, ra.renter_email, ra.renter_phone, ra.lease_id, ra.property_id,
    ra.unit_id, ra.owner_id, ra.status, ra.balance, ra.currency, ra.security_deposit_held,
    ra.settlement_due_date, ra.settlement_invoice_id, ra.opened_at, ra.closed_at, ra.notes,
    ra.metadata, ra.version, ra.engagement_id, ra.billing_mode
FROM financial.renter_accounts AS ra
LEFT JOIN property.properties AS pp ON pp.id = ra.property_id
LEFT JOIN rental.renters AS rr ON rr.id = ra.renter_id
WHERE ra.tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR ra.status = sqlc.narg('status'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR ra.property_id = sqlc.narg('property_id'))
  AND (
    sqlc.narg('property_code')::text IS NULL
    OR app.search_key(pp.property_code) LIKE '%' || app.search_pattern(sqlc.narg('property_code')) || '%'
  )
  AND (
    sqlc.narg('renter_code')::text IS NULL
    OR app.search_key(rr.renter_code) LIKE '%' || app.search_pattern(sqlc.narg('renter_code')) || '%'
  )
  AND (
    sqlc.narg('q')::text IS NULL
    OR app.search_key(ra.renter_name) LIKE '%' || app.search_pattern(sqlc.narg('q')) || '%'
    OR app.search_key(ra.renter_email) LIKE '%' || app.search_pattern(sqlc.narg('q')) || '%'
  )
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR ra.updated_at >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR ra.updated_at <= sqlc.narg('date_to'))
  AND (
    sqlc.narg('amount_min')::bigint IS NULL
    OR ABS((ra.balance->>'amount')::numeric) >= sqlc.narg('amount_min')
  )
  AND (
    sqlc.narg('amount_max')::bigint IS NULL
    OR ABS((ra.balance->>'amount')::numeric) <= sqlc.narg('amount_max')
  )
ORDER BY ra.opened_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountRenterAccountsFiltered :one
-- Total for ListRenterAccountsFiltered — identical predicates (incl. the two
-- LEFT JOINs, needed for the property_code/renter_code branches), no pagination.
SELECT COUNT(*) AS count
FROM financial.renter_accounts AS ra
LEFT JOIN property.properties AS pp ON pp.id = ra.property_id
LEFT JOIN rental.renters AS rr ON rr.id = ra.renter_id
WHERE ra.tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR ra.status = sqlc.narg('status'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR ra.property_id = sqlc.narg('property_id'))
  AND (
    sqlc.narg('property_code')::text IS NULL
    OR app.search_key(pp.property_code) LIKE '%' || app.search_pattern(sqlc.narg('property_code')) || '%'
  )
  AND (
    sqlc.narg('renter_code')::text IS NULL
    OR app.search_key(rr.renter_code) LIKE '%' || app.search_pattern(sqlc.narg('renter_code')) || '%'
  )
  AND (
    sqlc.narg('q')::text IS NULL
    OR app.search_key(ra.renter_name) LIKE '%' || app.search_pattern(sqlc.narg('q')) || '%'
    OR app.search_key(ra.renter_email) LIKE '%' || app.search_pattern(sqlc.narg('q')) || '%'
  )
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR ra.updated_at >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR ra.updated_at <= sqlc.narg('date_to'))
  AND (
    sqlc.narg('amount_min')::bigint IS NULL
    OR ABS((ra.balance->>'amount')::numeric) >= sqlc.narg('amount_min')
  )
  AND (
    sqlc.narg('amount_max')::bigint IS NULL
    OR ABS((ra.balance->>'amount')::numeric) <= sqlc.narg('amount_max')
  );

-- Bundle 5a-2: renter_accounts writes. CreateRenterAccount / UpdateRenterAccount
-- mirror RenterAccountRepository.Create (plain db.Create(account)) and .Update
-- (db.Save(account), with UpdatedAt stamped by the writer at call time — none of
-- RenterAccount's domain methods (UpdateBalance, UpdateStatus, InitiateSettlement,
-- CompleteSettlement, Close, WriteOff, EscalateToCollections, CheckArrearsStatus)
-- set UpdatedAt themselves; GORM's autoUpdateTime tag was the sole stamping
-- mechanism on the GORM path). Update excludes id/tenant_id/created_at/created_by
-- from SET — id/tenant_id are the WHERE, and created_at/created_by are treated as
-- immutable, matching the existing invoice/vendor pgx writers. NOTE:
-- CheckArrearsStatus() is called by the CALLER before UpdateRenterAccount (as in
-- ledger_projector.go's persistAccountBalances) — the writer never calls it.
--
-- GetRenterAccountByIDForUpdate adds a FOR UPDATE row lock over
-- GetRenterAccountByID: the deadlock-guard read the LedgerProjector's
-- fetchAccountBalance documents needing (see ledger_projector.go:481) for a
-- future pgx write path. Scoped by id AND tenant_id.

-- name: CreateRenterAccount :exec
INSERT INTO financial.renter_accounts (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    renter_id, renter_name, renter_email, renter_phone,
    lease_id, property_id, unit_id, owner_id, engagement_id,
    status, billing_mode, balance, currency, security_deposit_held,
    settlement_due_date, settlement_invoice_id, opened_at, closed_at,
    notes, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10,
    $11, $12, $13, $14, $15,
    $16, $17, $18, $19, $20,
    $21, $22, $23, $24,
    $25, $26
);

-- name: GetRenterAccountByIDForUpdate :one
SELECT * FROM financial.renter_accounts
WHERE id = $1 AND tenant_id = $2
FOR UPDATE;

-- name: UpdateRenterAccount :execrows
UPDATE financial.renter_accounts
SET
    updated_at = $3, updated_by = $4,
    renter_id = $5, renter_name = $6, renter_email = $7, renter_phone = $8,
    lease_id = $9, property_id = $10, unit_id = $11, owner_id = $12, engagement_id = $13,
    status = $14, billing_mode = $15, balance = $16, currency = $17, security_deposit_held = $18,
    settlement_due_date = $19, settlement_invoice_id = $20, opened_at = $21, closed_at = $22,
    notes = $23, metadata = $24
WHERE id = $1 AND tenant_id = $2;
