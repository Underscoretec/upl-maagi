-- Track C — Phase 1 reads: ledger_entries. RLS on the RunInTenantTx connection
-- scopes every row to the caller's tenant, but both queries below still carry
-- the same account_id/tenant_id (and transaction_id/tenant_id) predicates the
-- GORM path uses — see ledger_repository.go's GetLatestEntry and
-- GetEntriesByTransactionID. SELECT * so both reads share the generated
-- FinancialLedgerEntry model (one mapper). Only these two fixed-shape reads are
-- migrated here — every paginated/dynamic-filter method (GetEntries,
-- GetEntriesByDateRange, GetEntriesByProperty, GetEntriesByCategory,
-- GetEntriesFiltered) stays on GORM.
--
-- Aggregates wave (static SUM/COUNT/GROUP BY, below): SumBySource,
-- SumOwnerExpensesByPeriod, GetUnbalancedTransactions. amount/balance are
-- Money-shaped jsonb ({amount,currency}) — SUM((amount->>'amount')::bigint)
-- mirrors the GORM Raw() bodies exactly, cast back to ::bigint so sqlc emits
-- a plain int64 instead of pgtype.Numeric. GetUnbalancedTransactions reads the
-- financial.transaction_reconciliation VIEW (defined in schema.sql as a plain
-- GROUP BY over ledger_entries), with a fixed LIMIT/OFFSET pair — no dynamic
-- filters, so it fits the sqlc static-query model.

-- name: GetLatestLedgerEntry :one
-- Mirrors LedgerRepository.GetLatestEntry: the most recently posted entry for
-- an account, tenant-scoped.
SELECT * FROM financial.ledger_entries
WHERE account_id = $1 AND tenant_id = $2
ORDER BY posted_at DESC
LIMIT 1;

-- name: ListLedgerEntriesByTransactionID :many
-- Mirrors LedgerRepository.GetEntriesByTransactionID: every leg of a single
-- transaction, tenant-scoped, ordered leg_index ASC (NULLs last) then
-- posted_at ASC as a stable tiebreaker for legacy entries.
SELECT * FROM financial.ledger_entries
WHERE transaction_id = $1 AND tenant_id = $2
ORDER BY leg_index ASC NULLS LAST, posted_at ASC;

-- name: LedgerEntriesExistForTransaction :one
-- True when this transaction already has at least one projected ledger leg.
-- Used by the projector to short-circuit a re-projection (async redelivery of a
-- transaction already projected inline, or vice-versa) BEFORE it recomputes and
-- re-applies account balances — the per-leg unique index only dedups the leg
-- rows, not the balance deltas.
SELECT EXISTS (
    SELECT 1 FROM financial.ledger_entries
    WHERE transaction_id = $1 AND tenant_id = $2
);

-- name: SumLedgerEntriesBySource :one
-- Mirrors LedgerRepository.SumBySource. COALESCE both aggregates so a
-- no-match result reads as (0, "") — matching the GORM Raw() body's
-- nil-pointer-to-zero-value handling — in SQL rather than in Go. This also
-- sidesteps sqlc's nullability inference for MAX() of a jsonb->>text
-- expression, which (confirmed empirically) does NOT flag the bare
-- MAX(...)::text form as nullable even though Postgres returns NULL for it
-- over zero matching rows — scanning that NULL into the non-pointer `string`
-- field sqlc emits would panic at runtime.
SELECT
  COALESCE(SUM((amount->>'amount')::bigint), 0)::bigint AS total,
  COALESCE(MAX(amount->>'currency'), '')::text AS currency
FROM financial.ledger_entries
WHERE tenant_id = $1 AND source_type = $2 AND source_id = $3;

-- name: LedgerEntryExistsBySource :one
-- Mirrors LedgerRepository.ExistsBySource: true when at least one ledger entry
-- has been posted for the given (source_type, source_id) within the tenant.
-- Used as the idempotency guard on the ledger-posting paths.
SELECT EXISTS (
    SELECT 1 FROM financial.ledger_entries
    WHERE source_type = $1 AND source_id = $2 AND tenant_id = $3
);

-- name: SumOwnerExpensesByPeriod :one
-- Mirrors LedgerRepository.SumOwnerExpensesByPeriod's bearer-aware filter
-- exactly (see the Go doc comment on that method for the accrual/void sign
-- convention). The sign flip to a non-negative magnitude stays in Go. The
-- "XOF" default — used when no rows match OR the stored currency is an empty
-- string, exactly like the GORM body's `raw.Currency != nil && *raw.Currency
-- != ""` check — is folded into the query via NULLIF/COALESCE, for the same
-- nullability-inference reason documented on SumLedgerEntriesBySource above.
SELECT
  COALESCE(SUM((amount->>'amount')::bigint), 0)::bigint AS total,
  COALESCE(NULLIF(MAX(amount->>'currency'), ''), 'XOF')::text AS currency
FROM financial.ledger_entries
WHERE tenant_id = $1
  AND account_id = $2
  AND account_type = 'owner'
  AND (
        (source_type = 'expense_accrual' AND entry_type = 'debit')
     OR (source_type = 'expense_void'    AND entry_type = 'credit')
     -- agency fees charged to the owner (e.g. the yearly tax management fee)
     OR (category = 'agency_fee'         AND entry_type = 'debit')
      )
  AND occurred_at >= sqlc.arg(period_start)::timestamptz
  AND occurred_at <= sqlc.arg(period_end)::timestamptz;

-- name: SumOwnerClearedFunds :one
-- F2b-B/F2b-A: derived per-owner "cleared funds" balance over the existing
-- append-only ledger_entries (no new table). Owner-leg categories that make
-- up "rent collected from renters but not yet paid out to the owner":
--   rent_income      — entry_type='credit', amount stored POSITIVE. The
--                      owner's net-of-commission share, posted by the
--                      INVOICE-FIRST path (LedgerService.PostRentCollectionSplit,
--                      called from invoice_ledger_poster.go). This is the
--                      dominant/only collection category on invoice-first
--                      tenants — e.g. KCRA has 1626 rent_income legs and ZERO
--                      rent_collection legs. The original scaffold summed only
--                      'rent_collection' here and so computed ~0 collected (a
--                      hugely negative "available") for every invoice-first
--                      owner — corrected to include rent_income.
--   rent_collection  — entry_type='credit', amount stored POSITIVE. The
--                      SCHEDULE-MODE equivalent (ledger_service_rent.go's
--                      CategoryRentCollection ownerEntry). Kept so legacy
--                      schedule-mode owners are covered too.
--   owner_period_payout — entry_type='payment', amount stored NEGATIVE: the
--                      posting paths (ledger_projector_derive.go's
--                      deriveOwnerPayout and ledger_service.go's
--                      postPaymentToOwnerAltB) Negate() the payout before
--                      posting — confirmed empirically against
--                      financial.ledger_entries. "paid_out" below re-negates
--                      to a non-negative magnitude; the caller computes
--                      available = collected - paid_out.
-- NOTE: credit_application is intentionally EXCLUDED (applied prepaid renter
-- credit is a separate flow, not collected rent).
-- ::bigint cast mirrors SumOwnerExpensesByPeriod exactly — no ×100, no
-- numeric intermediate. Multi-currency is out of scope: a single owner
-- account is assumed to post in one currency; MAX(amount->>'currency') with
-- the same NULLIF/COALESCE-to-'XOF' default used elsewhere in this file
-- covers the (no rows) case.
SELECT
  COALESCE(SUM(CASE WHEN category IN ('rent_income', 'rent_collection') THEN (amount->>'amount')::bigint ELSE 0 END), 0)::bigint AS collected,
  COALESCE(SUM(CASE WHEN category = 'owner_period_payout' THEN -(amount->>'amount')::bigint ELSE 0 END), 0)::bigint AS paid_out,
  COALESCE(NULLIF(MAX(amount->>'currency'), ''), 'XOF')::text AS currency
FROM financial.ledger_entries
WHERE tenant_id = $1
  AND account_id = $2
  AND account_type = 'owner'
  AND category IN ('rent_income', 'rent_collection', 'owner_period_payout');

-- name: SumOwnerLedgerBalance :one
-- Ledger-derived projection of an owner account's TOTAL balance:
-- unconditionally sums EVERY leg ever posted against this owner account
-- (any category/entry_type — rent_income, owner_period_payout,
-- credit_application, manual adjustments, ...), signed amounts as stored.
-- This is the authoritative recompute financial.owner_accounts.balance is
-- kept in sync with (see LedgerService.applyRentCollectionSplit and
-- OwnerAccountRepository.RecomputeOwnerBalanceFromLedger), replacing the
-- fragile incremental ownerAccount.Balance.Add(...) arithmetic that silently
-- dropped prior rent_income legs when read back inside the SAME ambient
-- import transaction (GetByID opened its own fresh RunInTenantTx and could
-- not see this tx's own uncommitted prior writes).
-- ::bigint cast + NULLIF/COALESCE-to-'XOF' default mirror
-- SumOwnerExpensesByPeriod / SumOwnerClearedFunds exactly — no ×100, no
-- numeric intermediate.
SELECT
  COALESCE(SUM((amount->>'amount')::bigint), 0)::bigint AS total,
  COALESCE(NULLIF(MAX(amount->>'currency'), ''), 'XOF')::text AS currency
FROM financial.ledger_entries
WHERE tenant_id = $1
  AND account_id = $2
  AND account_type = 'owner';

-- name: SumOwnerTaxReserved :one
-- The owner's tax reserve: the sum of the legs in the tax_reserve owner bucket. There is no stored
-- balance; set-asides add to it, releases and payments of the tax take from it.
SELECT
  COALESCE(SUM((amount->>'amount')::bigint), 0)::bigint AS total,
  COALESCE(NULLIF(MAX(amount->>'currency'), ''), 'XOF')::text AS currency
FROM financial.ledger_entries
WHERE tenant_id = $1
  AND account_id = $2
  AND account_type = 'owner'
  AND owner_bucket = 'tax_reserve';

-- name: CountUnbalancedTransactions :one
-- The total count GetUnbalancedTransactions returns alongside the page.
SELECT COUNT(*) FROM financial.transaction_reconciliation
WHERE tenant_id = $1 AND status = 'unbalanced';

-- name: ListUnbalancedTransactions :many
-- Mirrors GetUnbalancedTransactions' data page: net_amount is cast back to
-- bigint (the view defines it as numeric) to match domain.UnbalancedTransaction.NetAmount
-- (int64) directly, with no float/Numeric intermediate.
SELECT transaction_id, entry_count, net_amount::bigint AS net_amount
FROM financial.transaction_reconciliation
WHERE tenant_id = $1 AND status = 'unbalanced'
ORDER BY first_posted_at DESC
LIMIT $2 OFFSET $3;

-- Final deferred-reads phase (dynamic-filter-heavy cluster): the four
-- fixed-shape paginated reads (GetEntries, GetEntriesByDateRange,
-- GetEntriesByProperty, GetEntriesByCategory) plus GetEntriesFiltered — the
-- 16-predicate dynamic filter, the hardest read in the whole migration.
-- account_id/tenant_id stay explicit fixed predicates (a security invariant
-- per the GORM comment), matching the GORM path exactly even though RLS on
-- the RunInTenantTx connection is a redundant second layer.

-- name: ListLedgerEntriesByAccount :many
-- Mirrors LedgerRepository.GetEntries: a plain account+tenant scoped page.
SELECT * FROM financial.ledger_entries
WHERE account_id = $1 AND tenant_id = $2
ORDER BY occurred_at DESC, posted_at DESC
LIMIT $3 OFFSET $4;

-- name: CountLedgerEntriesByAccount :one
SELECT COUNT(*) FROM financial.ledger_entries
WHERE account_id = $1 AND tenant_id = $2;

-- name: ListLedgerEntriesByDateRange :many
-- Mirrors LedgerRepository.GetEntriesByDateRange: occurred_at range, inclusive both ends.
SELECT * FROM financial.ledger_entries
WHERE account_id = $1 AND tenant_id = $2
  AND occurred_at >= $3 AND occurred_at <= $4
ORDER BY occurred_at DESC
LIMIT $5 OFFSET $6;

-- name: CountLedgerEntriesByDateRange :one
SELECT COUNT(*) FROM financial.ledger_entries
WHERE account_id = $1 AND tenant_id = $2
  AND occurred_at >= $3 AND occurred_at <= $4;

-- name: ListLedgerEntriesByPropertyRange :many
-- Mirrors LedgerRepository.GetEntriesByProperty: account + property + occurred_at range.
SELECT * FROM financial.ledger_entries
WHERE account_id = $1 AND tenant_id = $2 AND property_id = $3
  AND occurred_at >= $4 AND occurred_at <= $5
ORDER BY occurred_at DESC
LIMIT $6 OFFSET $7;

-- name: CountLedgerEntriesByPropertyRange :one
SELECT COUNT(*) FROM financial.ledger_entries
WHERE account_id = $1 AND tenant_id = $2 AND property_id = $3
  AND occurred_at >= $4 AND occurred_at <= $5;

-- name: ListLedgerEntriesByCategoryFilter :many
-- Mirrors LedgerRepository.GetEntriesByCategory: account + fixed category equality.
SELECT * FROM financial.ledger_entries
WHERE account_id = $1 AND tenant_id = $2 AND category = $3
ORDER BY occurred_at DESC
LIMIT $4 OFFSET $5;

-- name: CountLedgerEntriesByCategoryFilter :one
SELECT COUNT(*) FROM financial.ledger_entries
WHERE account_id = $1 AND tenant_id = $2 AND category = $3;

-- name: ListLedgerEntriesFiltered :many
-- Mirrors LedgerRepository.GetEntriesFiltered exactly (see the Go doc comment
-- on that method for the full P10 column mapping). All 16 optional predicates
-- use the sqlc.narg("NULL OR =") idiom: a nil narg short-circuits its branch
-- to TRUE, so the column is not filtered — no query-building library needed
-- even at this predicate count. The four LEFT JOINs are all safe to leave
-- unconditional (never fan-out, so COUNT(*)/pagination stay correct whether
-- or not their filter is active):
--   - pp (property.properties)   1:1 on property_id
--   - rl (rental.leases)         1:1 on id = source_id (a lease id when the
--                                 entry's source_id happens to be one; NULL
--                                 join otherwise)
--   - rr (rental.renters)        1:1 on id = rl.renter_id
--   - ra (financial.renter_accounts), oa (financial.owner_accounts)
--                                 1:1 on account_id (an entry's account_id
--                                 can match at most one row in each table)
-- le.* keeps the alias resolvable in ORDER BY while still emitting the
-- shared FinancialLedgerEntry model (same columns/order as the bare
-- `SELECT *` queries above).
SELECT le.id, le.tenant_id, le.created_at, le.updated_at, le.created_by, le.updated_by,
       le.account_id, le.account_type, le.entry_type, le.category, le.description,
       le.amount, le.balance, le.counterparty_account_id, le.counterparty_account_type,
       le.source_type, le.source_id, le.transaction_id, le.property_id, le.occurred_at,
       le.posted_at, le.posted_by, le.notes, le.version, le.engagement_id, le.leg_index,
       le.metadata, le.agency_bucket, le.owner_bucket
FROM financial.ledger_entries le
LEFT JOIN property.properties pp ON pp.id = le.property_id AND pp.tenant_id = le.tenant_id
LEFT JOIN rental.leases rl ON rl.id = le.source_id AND rl.tenant_id = le.tenant_id
LEFT JOIN rental.renters rr ON rr.id = rl.renter_id AND rr.tenant_id = le.tenant_id
LEFT JOIN financial.renter_accounts ra ON ra.id = le.account_id AND ra.tenant_id = le.tenant_id
LEFT JOIN financial.owner_accounts oa ON oa.id = le.account_id AND oa.tenant_id = le.tenant_id
WHERE le.account_id = sqlc.arg('account_id')
  AND le.tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR le.occurred_at >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR le.occurred_at <= sqlc.narg('date_to'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR le.property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('property_code')::text IS NULL OR app.search_key(pp.property_code) LIKE '%' || app.search_pattern(sqlc.narg('property_code')::text) || '%')
  AND (sqlc.narg('renter_code')::text IS NULL OR app.search_key(rr.renter_code) LIKE '%' || app.search_pattern(sqlc.narg('renter_code')::text) || '%')
  AND (sqlc.narg('category')::text IS NULL OR le.category = sqlc.narg('category'))
  AND (sqlc.narg('entry_type')::text IS NULL OR le.entry_type = sqlc.narg('entry_type'))
  AND (sqlc.narg('source_type')::text IS NULL OR le.source_type = sqlc.narg('source_type'))
  AND (sqlc.narg('source_id')::uuid IS NULL OR le.source_id = sqlc.narg('source_id'))
  AND (sqlc.narg('counterparty_account_id')::uuid IS NULL OR le.counterparty_account_id = sqlc.narg('counterparty_account_id'))
  AND (sqlc.narg('counterparty_owner_id')::uuid IS NULL OR le.counterparty_account_id IN (
        SELECT id FROM financial.owner_accounts WHERE owner_id = sqlc.narg('counterparty_owner_id') AND tenant_id = sqlc.arg('tenant_id')
      ))
  AND (sqlc.narg('q')::text IS NULL OR (
        app.search_key(le.description) LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
        OR app.search_key(le.notes) LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
        OR app.search_key(le.metadata::text) LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
      ))
  AND (sqlc.narg('amount_min')::bigint IS NULL OR abs((le.amount->>'amount')::numeric) >= sqlc.narg('amount_min'))
  AND (sqlc.narg('amount_max')::bigint IS NULL OR abs((le.amount->>'amount')::numeric) <= sqlc.narg('amount_max'))
  AND (sqlc.narg('status')::text IS NULL OR ra.status = sqlc.narg('status') OR oa.status = sqlc.narg('status'))
  AND (sqlc.narg('counterparty')::text IS NULL OR le.counterparty_account_type = sqlc.narg('counterparty'))
ORDER BY le.occurred_at DESC, le.posted_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountLedgerEntriesFiltered :one
-- Total for ListLedgerEntriesFiltered — identical joins/predicates, no pagination.
SELECT COUNT(*)
FROM financial.ledger_entries le
LEFT JOIN property.properties pp ON pp.id = le.property_id AND pp.tenant_id = le.tenant_id
LEFT JOIN rental.leases rl ON rl.id = le.source_id AND rl.tenant_id = le.tenant_id
LEFT JOIN rental.renters rr ON rr.id = rl.renter_id AND rr.tenant_id = le.tenant_id
LEFT JOIN financial.renter_accounts ra ON ra.id = le.account_id AND ra.tenant_id = le.tenant_id
LEFT JOIN financial.owner_accounts oa ON oa.id = le.account_id AND oa.tenant_id = le.tenant_id
WHERE le.account_id = sqlc.arg('account_id')
  AND le.tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR le.occurred_at >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR le.occurred_at <= sqlc.narg('date_to'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR le.property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('property_code')::text IS NULL OR app.search_key(pp.property_code) LIKE '%' || app.search_pattern(sqlc.narg('property_code')::text) || '%')
  AND (sqlc.narg('renter_code')::text IS NULL OR app.search_key(rr.renter_code) LIKE '%' || app.search_pattern(sqlc.narg('renter_code')::text) || '%')
  AND (sqlc.narg('category')::text IS NULL OR le.category = sqlc.narg('category'))
  AND (sqlc.narg('entry_type')::text IS NULL OR le.entry_type = sqlc.narg('entry_type'))
  AND (sqlc.narg('source_type')::text IS NULL OR le.source_type = sqlc.narg('source_type'))
  AND (sqlc.narg('source_id')::uuid IS NULL OR le.source_id = sqlc.narg('source_id'))
  AND (sqlc.narg('counterparty_account_id')::uuid IS NULL OR le.counterparty_account_id = sqlc.narg('counterparty_account_id'))
  AND (sqlc.narg('counterparty_owner_id')::uuid IS NULL OR le.counterparty_account_id IN (
        SELECT id FROM financial.owner_accounts WHERE owner_id = sqlc.narg('counterparty_owner_id') AND tenant_id = sqlc.arg('tenant_id')
      ))
  AND (sqlc.narg('q')::text IS NULL OR (
        app.search_key(le.description) LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
        OR app.search_key(le.notes) LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
        OR app.search_key(le.metadata::text) LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
      ))
  AND (sqlc.narg('amount_min')::bigint IS NULL OR abs((le.amount->>'amount')::numeric) >= sqlc.narg('amount_min'))
  AND (sqlc.narg('amount_max')::bigint IS NULL OR abs((le.amount->>'amount')::numeric) <= sqlc.narg('amount_max'))
  AND (sqlc.narg('status')::text IS NULL OR ra.status = sqlc.narg('status') OR oa.status = sqlc.narg('status'))
  AND (sqlc.narg('counterparty')::text IS NULL OR le.counterparty_account_type = sqlc.narg('counterparty'));

-- Phase B (Bundle 5a-1) — additive pgx WRITE primitive for LedgerRepository
-- (PostEntryOnTx/PostEntriesOnTx). Not wired to any caller yet; the GORM
-- PostEntry/PostEntries methods stay the only live write path. See
-- ledger_pgx_writer.go for the parity + idempotency notes.

-- name: CreateLedgerEntry :exec
-- Replicates LedgerRepository.PostEntry's GORM INSERT column set exactly (see
-- NewLedgerEntry/domain.LedgerEntry). "version" has no matching domain field
-- (AggregateRoot.Version is gorm:"-") and is left to its DB default (1),
-- exactly as GORM's Create leaves it.
INSERT INTO financial.ledger_entries (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    account_id, account_type, entry_type, category, description, amount, balance,
    counterparty_account_id, counterparty_account_type,
    source_type, source_id,
    transaction_id, property_id,
    occurred_at, posted_at, posted_by,
    notes, engagement_id, leg_index, metadata, agency_bucket, owner_bucket
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12, $13,
    $14, $15,
    $16, $17,
    $18, $19,
    $20, $21, $22,
    $23, $24, $25, $26, $27, $28
);

-- Phase B (ledger rebuild) — additive pgx primitives for LedgerRebuildService.
-- The rebuild DELETEs projector-owned legs (transaction_id IS NOT NULL), then
-- re-projects every transaction chronologically. Legacy rows written before the
-- projector existed (transaction_id IS NULL) are preserved.

-- name: CountProjectionLegsByTenant :one
-- Count projector-owned ledger legs for a tenant (reported as LedgerRowsDeleted).
SELECT COUNT(*) FROM financial.ledger_entries
WHERE tenant_id = $1 AND transaction_id IS NOT NULL;

-- name: DeleteProjectionLegsByTenant :execrows
-- Delete projector-owned ledger legs for a tenant before re-projection.
DELETE FROM financial.ledger_entries
WHERE tenant_id = $1 AND transaction_id IS NOT NULL;

-- name: CountLedgerEntriesByTransaction :one
-- Per-transaction leg count for the rebuild's before/after tally.
SELECT COUNT(*) FROM financial.ledger_entries
WHERE transaction_id = $1 AND tenant_id = $2;
