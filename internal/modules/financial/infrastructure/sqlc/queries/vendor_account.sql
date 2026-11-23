-- Batch 0 reads: vendor_accounts. RLS on the RunInTenantTx connection scopes
-- every row to the caller's tenant, so these queries carry no tenant_id
-- predicate (even though the GORM path adds a redundant tenant_id filter on
-- top for both).

-- name: GetVendorAccountByID :one
-- Mirrors VendorAccountRepository.GetByID (id lookup; RLS scopes tenant).
SELECT * FROM financial.vendor_accounts
WHERE id = $1;

-- name: GetVendorAccountByVendorID :one
-- Mirrors VendorAccountRepository.GetByVendorID. uq_vendor_accounts_tenant_vendor
-- guarantees at most one row per (tenant_id, vendor_id), so no ORDER BY/LIMIT
-- tie-break is needed here.
SELECT * FROM financial.vendor_accounts
WHERE vendor_id = $1;

-- Final deferred-reads phase: List (paginated, no filters). RLS scopes tenant;
-- ORDER BY created_at DESC matches the GORM .Order(...) call.

-- name: ListVendorAccounts :many
SELECT * FROM financial.vendor_accounts
ORDER BY created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountVendorAccounts :one
SELECT count(*) AS total FROM financial.vendor_accounts;

-- name: VendorAccountAgingReport :many
-- Mirrors VendorAccountRepository.AgingReport: outstanding vendor payables
-- (balance > 0) as of the given timestamp, joined to the oldest ledger entry
-- age (in days) per vendor. RLS scopes tenant on vendor_accounts and vendors;
-- the join condition v.tenant_id = va.tenant_id ties the two tables to the
-- same row without a redundant tenant_id predicate. sqlc.arg('as_of') is
-- reused for both the age computation and the ledger cutoff, matching the
-- single `asOf` GORM parameter passed twice.
-- oldest_days is COALESCEd to 0 when a vendor has no ledger entries at all
-- (MIN(le.occurred_at) is SQL NULL via the LEFT JOIN, so EXTRACT(...) is NULL
-- too) — this reproduces the GORM path's `if rw.OldestDays != nil` nil check,
-- which falls back to ageInDays = 0 (bucketed as "Current"), as a non-nullable
-- column instead of a Go pointer.
SELECT v.id                                                                           AS vendor_id,
       v.display_name                                                                 AS vendor_name,
       (va.balance->>'amount')::bigint                                                AS balance_amount,
       COALESCE(va.balance->>'currency', 'XOF')::TEXT                                 AS balance_currency,
       COALESCE(EXTRACT(DAY FROM (sqlc.arg('as_of')::timestamptz - MIN(le.occurred_at)))::int, 0)::int4 AS oldest_days
FROM financial.vendor_accounts va
JOIN financial.vendors v ON v.id = va.vendor_id AND v.tenant_id = va.tenant_id
LEFT JOIN financial.ledger_entries le
       ON le.account_id   = va.id
      AND le.account_type = 'vendor'
      AND le.occurred_at  <= sqlc.arg('as_of')::timestamptz
WHERE (va.balance->>'amount')::bigint > 0
GROUP BY v.id, v.display_name, va.balance
ORDER BY (va.balance->>'amount')::bigint DESC
LIMIT 20;

-- C-writes (Phase B pilot): vendor_accounts. VendorAccountRepository is now
-- GORM-free. VendorAccount's domain methods (Credit, Debit, transitionStatus)
-- do NOT set UpdatedAt themselves — GORM's autoUpdateTime tag was the sole
-- stamping mechanism. The writer stamps updated_at = now() at write time to
-- reproduce that behavior exactly, and mutates the passed-in aggregate's
-- UpdatedAt field to match what was persisted. `version` is gorm:"-" on
-- AggregateRoot (never written by GORM; stays at its DB DEFAULT 1 forever) so
-- it is omitted here too. `updated_by` is written as-is from the aggregate —
-- no domain method ever reassigns it, matching the GORM path exactly.

-- name: CreateVendorAccount :exec
-- Mirrors VendorAccountRepository.Create (plain db.Create(account); no hooks
-- besides GORM's autoCreateTime/autoUpdateTime, both already satisfied by the
-- values NewVendorAccount's NewAggregateRoot sets at construction time).
INSERT INTO financial.vendor_accounts (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    vendor_id, balance, currency, status
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10
);

-- name: UpdateVendorAccount :execrows
-- Mirrors VendorAccountRepository.Update's column set exactly (id/tenant_id/
-- created_at/created_by are immutable and excluded from SET). WHERE is
-- id+tenant_id — no optimistic-lock predicate, matching the GORM path exactly.
UPDATE financial.vendor_accounts
SET
    updated_at = $3, updated_by = $4,
    vendor_id = $5, balance = $6, currency = $7, status = $8
WHERE id = $1 AND tenant_id = $2;

-- Bundle 5a-5 (ADDITIVE — no caller flipped yet): vendor_accounts FOR UPDATE
-- row-locked reads for the pgx *OnTx write path. These copy GetVendorAccountByID
-- / GetVendorAccountByVendorID but add a FOR UPDATE row lock and an explicit
-- id/vendor_id + tenant_id predicate (RLS also scopes tenant, but the explicit
-- predicate matches the owner-account FOR UPDATE template exactly). The lock is
-- released on the caller's tx commit/rollback. buildVendorEntry in
-- ledger_adjustment_service.go reads the vendor account by BOTH account-id and
-- vendor-id (GetByID then GetByVendorID fallback), so both variants exist.

-- name: GetVendorAccountByIDForUpdate :one
SELECT * FROM financial.vendor_accounts
WHERE id = $1 AND tenant_id = $2
FOR UPDATE;

-- name: GetVendorAccountByVendorIDForUpdate :one
SELECT * FROM financial.vendor_accounts
WHERE vendor_id = $1 AND tenant_id = $2
FOR UPDATE;
