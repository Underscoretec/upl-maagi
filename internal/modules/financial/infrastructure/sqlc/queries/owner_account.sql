-- Track C — Phase 1 reads: owner_accounts. RLS on the RunInTenantTx connection
-- scopes every row to the caller's tenant, so these queries carry no tenant_id
-- predicate. SELECT * so all three point-read queries share the generated
-- FinancialOwnerAccount model (one mapper). FindAll, FindByStatus, FindFiltered
-- (variable WHERE clauses + pagination) stay on GORM — they don't fit the
-- fixed-shape sqlc pattern. GetTotalOwed, CountByStatus, CountAll (the
-- aggregates wave — static SUM/COUNT/GROUP BY, fixed predicates) are migrated
-- below.

-- name: GetOwnerAccountByID :one
-- Mirrors OwnerAccountRepository.GetByID (id lookup; RLS scopes tenant).
SELECT * FROM financial.owner_accounts
WHERE id = $1;

-- name: GetOwnerAccountByOwnerID :one
-- Mirrors OwnerAccountRepository.GetByOwnerID: the owner's most-recently-opened
-- account (Order("opened_at DESC") + First() in GORM — no secondary sort, since
-- an explicit Order() suppresses GORM's implicit primary-key ordering).
SELECT * FROM financial.owner_accounts
WHERE owner_id = $1
ORDER BY opened_at DESC
LIMIT 1;

-- name: GetActiveOwnerAccountByOwnerID :one
-- Mirrors OwnerAccountRepository.GetActiveByOwner: the owner's open account
-- (closed_at IS NULL). No explicit Order() in the GORM path, so First() falls
-- back to GORM's implicit "ORDER BY id" for a deterministic single row.
SELECT * FROM financial.owner_accounts
WHERE owner_id = $1 AND closed_at IS NULL
ORDER BY id
LIMIT 1;

-- name: GetOwnerAccountTotalOwed :one
-- Mirrors OwnerAccountRepository.GetTotalOwed: sum of positive balances
-- (agency owes owner) for open accounts, in minor units. closed_at IS NULL and
-- the positive-balance filter are fixed predicates matching the GORM path.
-- Both aggregates are COALESCEd to a non-null zero value when no rows match —
-- an aggregate with no GROUP BY always returns exactly one row, so with zero
-- matching accounts MAX(currency) would otherwise be SQL NULL, which the Go
-- mapper's "" ⇒ XOF fallback is written to expect (matching the GORM path's
-- intent) but which a raw MAX would scan as an error, not "".
SELECT
    COALESCE(SUM((balance->>'amount')::BIGINT), 0)::BIGINT AS total,
    COALESCE(MAX(currency), '')::TEXT AS currency
FROM financial.owner_accounts
WHERE closed_at IS NULL AND (balance->>'amount')::BIGINT > 0;

-- name: CountOwnerAccountsByStatus :many
-- Mirrors OwnerAccountRepository.CountByStatus (GROUP BY status; RLS scopes tenant).
SELECT status, COUNT(*) AS count
FROM financial.owner_accounts
GROUP BY status;

-- name: CountOwnerAccountsAll :one
-- Mirrors OwnerAccountRepository.CountAll (RLS scopes tenant). Reused as the
-- total for ListOwnerAccountsForTenant (FindAll) below — both are an
-- unfiltered, tenant-scoped COUNT(*) over the same table.
SELECT COUNT(*) AS count FROM financial.owner_accounts;

-- Deferred-reads phase (final): FindAll, FindByStatus (+ FindPendingPayout,
-- which just calls FindByStatus), FindFiltered. RLS on the RunInTenantTx
-- connection scopes every row to the caller's tenant, so none of these carry
-- a tenant_id predicate, matching the other Phase-1 reads in this file.

-- name: ListOwnerAccountsForTenant :many
-- Mirrors OwnerAccountRepository.FindAll: all of the caller's owner accounts,
-- opened_at DESC, paginated. Total ⇒ CountOwnerAccountsAll above.
SELECT
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    owner_id, owner_name, owner_email, owner_phone, status, balance,
    currency, commission_type, commission_rate, payment_schedule_id,
    primary_bank_account_id, tax_management, last_statement_id,
    last_payout_date, opened_at, closed_at, notes, metadata, version, account_state
FROM financial.owner_accounts
ORDER BY opened_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: ListOwnerAccountsByStatus :many
-- Mirrors OwnerAccountRepository.FindByStatus (also backs FindPendingPayout,
-- which calls FindByStatus with a fixed status value).
SELECT
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    owner_id, owner_name, owner_email, owner_phone, status, balance,
    currency, commission_type, commission_rate, payment_schedule_id,
    primary_bank_account_id, tax_management, last_statement_id,
    last_payout_date, opened_at, closed_at, notes, metadata, version, account_state
FROM financial.owner_accounts
WHERE status = sqlc.arg('status')
ORDER BY opened_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountOwnerAccountsWhereStatus :one
-- Total for ListOwnerAccountsByStatus — same fixed status predicate, no pagination.
SELECT COUNT(*) AS count FROM financial.owner_accounts WHERE status = sqlc.arg('status');

-- name: ListOwnerAccountsFiltered :many
-- Mirrors OwnerAccountRepository.FindFiltered (P10b): 8 optional predicates via
-- the sqlc.narg "NULL OR" idiom, all AND-ed together. A nil narg short-circuits
-- its branch to TRUE (no filter applied on that dimension), matching the GORM
-- path's "only append this Where() when the filter pointer is non-nil".
--
--   - status         → exact match
--   - property_id    → EXISTS on property.properties (owner_id → oa.owner_id)
--   - property_code  → EXISTS + ILIKE on property.properties, same join
--   - q              → owner_name ILIKE or owner_email ILIKE
--   - date_from/to   → updated_at range (inclusive)
--   - amount_min/max → abs((balance->>'amount')::numeric), minor units
--
-- Every optional-filter branch here is expressible with sqlc.narg — no
-- predicate needed a squirrel/dynamic-builder fallback.
SELECT
    oa.id, oa.tenant_id, oa.created_at, oa.updated_at, oa.created_by, oa.updated_by,
    oa.owner_id, oa.owner_name, oa.owner_email, oa.owner_phone, oa.status, oa.balance,
    oa.currency, oa.commission_type, oa.commission_rate, oa.payment_schedule_id,
    oa.primary_bank_account_id, oa.tax_management, oa.last_statement_id,
    oa.last_payout_date, oa.opened_at, oa.closed_at, oa.notes, oa.metadata, oa.version, oa.account_state
FROM financial.owner_accounts AS oa
WHERE (sqlc.narg('status')::text IS NULL OR oa.status = sqlc.narg('status'))
  AND (
    sqlc.narg('property_id')::uuid IS NULL
    OR EXISTS (
        SELECT 1 FROM property.properties AS pp
        WHERE pp.owner_id = oa.owner_id AND pp.id = sqlc.narg('property_id')
    )
  )
  AND (
    sqlc.narg('property_code')::text IS NULL
    OR EXISTS (
        SELECT 1 FROM property.properties AS pp
        WHERE pp.owner_id = oa.owner_id
          AND app.search_key(pp.property_code) LIKE '%' || app.search_pattern(sqlc.narg('property_code')) || '%'
    )
  )
  AND (
    sqlc.narg('q')::text IS NULL
    OR app.search_key(oa.owner_name) LIKE '%' || app.search_pattern(sqlc.narg('q')) || '%'
    OR app.search_key(oa.owner_email) LIKE '%' || app.search_pattern(sqlc.narg('q')) || '%'
  )
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR oa.updated_at >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR oa.updated_at <= sqlc.narg('date_to'))
  AND (
    sqlc.narg('amount_min')::bigint IS NULL
    OR ABS((oa.balance->>'amount')::numeric) >= sqlc.narg('amount_min')
  )
  AND (
    sqlc.narg('amount_max')::bigint IS NULL
    OR ABS((oa.balance->>'amount')::numeric) <= sqlc.narg('amount_max')
  )
ORDER BY oa.opened_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountOwnerAccountsFiltered :one
-- Total for ListOwnerAccountsFiltered — identical predicates, no pagination.
SELECT COUNT(*) AS count
FROM financial.owner_accounts AS oa
WHERE (sqlc.narg('status')::text IS NULL OR oa.status = sqlc.narg('status'))
  AND (
    sqlc.narg('property_id')::uuid IS NULL
    OR EXISTS (
        SELECT 1 FROM property.properties AS pp
        WHERE pp.owner_id = oa.owner_id AND pp.id = sqlc.narg('property_id')
    )
  )
  AND (
    sqlc.narg('property_code')::text IS NULL
    OR EXISTS (
        SELECT 1 FROM property.properties AS pp
        WHERE pp.owner_id = oa.owner_id
          AND app.search_key(pp.property_code) LIKE '%' || app.search_pattern(sqlc.narg('property_code')) || '%'
    )
  )
  AND (
    sqlc.narg('q')::text IS NULL
    OR app.search_key(oa.owner_name) LIKE '%' || app.search_pattern(sqlc.narg('q')) || '%'
    OR app.search_key(oa.owner_email) LIKE '%' || app.search_pattern(sqlc.narg('q')) || '%'
  )
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR oa.updated_at >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR oa.updated_at <= sqlc.narg('date_to'))
  AND (
    sqlc.narg('amount_min')::bigint IS NULL
    OR ABS((oa.balance->>'amount')::numeric) >= sqlc.narg('amount_min')
  )
  AND (
    sqlc.narg('amount_max')::bigint IS NULL
    OR ABS((oa.balance->>'amount')::numeric) <= sqlc.narg('amount_max')
  );

-- Bundle 5a-2 (ADDITIVE — no caller flipped yet): owner_accounts writes.
-- CreateOwnerAccount / UpdateOwnerAccount mirror OwnerAccountRepository.Create
-- (plain db.Create(account)) and .Update (db.Save(account), with UpdatedAt
-- stamped by the writer at call time — OwnerAccount's domain methods
-- (UpdateBalance, UpdateStatus, Reopen, RecordPayout) never set UpdatedAt
-- themselves; GORM's autoUpdateTime tag was the sole stamping mechanism on the
-- GORM path). Update excludes id/tenant_id/created_at/created_by from SET —
-- id/tenant_id are the WHERE, and created_at/created_by are treated as
-- immutable, matching the existing invoice/vendor pgx writers.
--
-- GetOwnerAccountByIDForUpdate adds a FOR UPDATE row lock over
-- GetOwnerAccountByID: the deadlock-guard read the LedgerProjector's
-- fetchAccountBalance documents needing (see ledger_projector.go:481) for a
-- future pgx write path. Scoped by id AND tenant_id (RLS also scopes tenant,
-- but the explicit predicate matches the GORM path's Where clause exactly).

-- name: CreateOwnerAccount :exec
INSERT INTO financial.owner_accounts (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    owner_id, owner_name, owner_email, owner_phone, status, balance, currency,
    commission_type, commission_rate, payment_schedule_id, primary_bank_account_id,
    tax_management, last_statement_id, last_payout_date, opened_at, closed_at,
    notes, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12, $13,
    $14, $15, $16, $17,
    $18, $19, $20, $21, $22,
    $23, $24
);

-- name: GetOwnerAccountByIDForUpdate :one
SELECT * FROM financial.owner_accounts
WHERE id = $1 AND tenant_id = $2
FOR UPDATE;

-- name: UpdateOwnerAccount :execrows
UPDATE financial.owner_accounts
SET
    updated_at = $3, updated_by = $4,
    owner_id = $5, owner_name = $6, owner_email = $7, owner_phone = $8, status = $9,
    balance = $10, currency = $11, commission_type = $12, commission_rate = $13,
    payment_schedule_id = $14, primary_bank_account_id = $15, tax_management = $16,
    last_statement_id = $17, last_payout_date = $18, opened_at = $19, closed_at = $20,
    notes = $21, metadata = $22
WHERE id = $1 AND tenant_id = $2;

-- name: ListOwnerNamesByOwnerIDs :many
-- Display names for a page of owners (advance and review lists). Owners without
-- an account are simply absent.
SELECT owner_id, owner_name FROM financial.owner_accounts
WHERE tenant_id = sqlc.arg('tenant_id')
  AND owner_id = ANY(sqlc.arg('owner_ids')::uuid[]);
