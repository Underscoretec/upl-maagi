-- Track C — Phase 1 reads: transactions. RLS on the RunInTenantTx connection
-- scopes every row to the caller's tenant. SELECT * so every query below shares
-- the generated FinancialTransaction model (one mapper).
--
-- Track C — aggregates wave: GetTransactionStats/GetAgentPerformance below. Both
-- take a FIXED (tenant_id, from, to) predicate — no dynamic filters — so they
-- qualify for the sqlc read path even though they're SUM/AVG/GROUP BY shapes
-- rather than point reads.
--
-- Track C — final deferred-reads wave: the paginated GetByTenant/GetByProperty/
-- GetByAgent/GetByClient/GetByType/GetByDateRange list methods below (each a
-- fixed WHERE + ORDER BY created_at DESC + LIMIT/OFFSET pair, plus a matching
-- COUNT(*) query for the total) and the two non-paginated fixed-filter list
-- reads (GetCommissionTransactions, GetUnpaidCommissions) migrate here too.
-- Unlike the other Phase-1 queries above, these keep the explicit
-- tenant_id = $n predicate alongside RLS, matching the GORM WHERE clause
-- verbatim — GORM combines tenant_id with another equality/range filter on
-- these methods, so dropping it would diverge from "match GORM WHERE exactly"
-- for no benefit (RLS already makes it redundant defense-in-depth, same as the
-- GORM path).

-- name: GetTransactionByID :one
-- Mirrors TransactionRepository.GetByID (id lookup; RLS scopes tenant).
SELECT * FROM financial.transactions
WHERE id = $1;

-- name: FindTransactionByPropertyOwnerDate :one
-- Mirrors FindByPropertyOwnerDate: the first owner_disbursement transaction for a
-- property/owner on a given day. transaction_date is a DATE column; the GORM path
-- passes a time.Time day-start/day-end bound (not a bare date), so the bounds are
-- cast to timestamptz here too — mirroring FindHistoricalCommissionRateAt's
-- date-vs-timestamptz comparison — instead of truncating to a date. ORDER BY id
-- ASC LIMIT 1 matches GORM's First(), which orders by primary key when no
-- explicit Order() is set.
SELECT * FROM financial.transactions
WHERE property_id = sqlc.arg(property_id)
  AND client_id = sqlc.arg(owner_id)
  AND transaction_type = 'owner_disbursement'
  AND transaction_date >= sqlc.arg(day_start)::timestamptz
  AND transaction_date < sqlc.arg(day_end)::timestamptz
ORDER BY id ASC
LIMIT 1;

-- name: FindTransactionByIdempotencyKey :one
-- Mirrors FindByIdempotencyKey: the first transaction for the tenant matching
-- idempotency_key. RLS scopes tenant. ORDER BY id ASC LIMIT 1 matches GORM's
-- First().
SELECT * FROM financial.transactions
WHERE idempotency_key = sqlc.arg(idempotency_key)::text
ORDER BY id ASC
LIMIT 1;

-- name: GetTransactionStatsTotals :one
-- Mirrors GetTransactionStats' first aggregate query: total count/value/
-- commission for the tenant across [from, to]. amount/commission_amount are
-- Money-shaped jsonb columns; extracting ->>'amount' and casting to bigint
-- matches the GORM raw-SQL cast exactly. tenant_id is an explicit predicate
-- here (not RLS-only) because GetTransactionStats takes tenantID as a function
-- argument, matching the GORM path's explicit Where("tenant_id = ?", ...).
SELECT
    COUNT(*)::bigint AS total_transactions,
    COALESCE(SUM((amount->>'amount')::bigint), 0)::bigint AS total_value,
    COALESCE(SUM((commission_amount->>'amount')::bigint), 0)::bigint AS total_commissions
FROM financial.transactions
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz;

-- name: GetTransactionStatsByType :many
-- Mirrors GetTransactionStats' by-type breakdown query: completed transactions
-- only, grouped by transaction_type.
SELECT
    transaction_type,
    COALESCE(SUM((amount->>'amount')::bigint), 0)::bigint AS amount
FROM financial.transactions
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz
  AND status = 'completed'
GROUP BY transaction_type;

-- name: GetAgentPerformance :many
-- Mirrors TransactionRepository.GetAgentPerformance: per-agent totals across
-- completed transactions in [from, to], ordered by total_value DESC (matching
-- the GORM Order("total_value DESC")). AVG is cast to bigint the same way the
-- SUM columns are — Postgres computes the true (possibly fractional) average
-- and the cast truncates towards zero, which only differs from the GORM path
-- when the average is non-integral (GORM's raw-SQL AVG scan into an int64
-- struct field errors on a fractional NUMERIC in that rare case rather than
-- truncating; see transaction_sqlc_reader.go for the full note).
SELECT
    agent_id,
    agent_name,
    COUNT(*)::bigint AS transaction_count,
    COALESCE(SUM((amount->>'amount')::bigint), 0)::bigint AS total_value,
    COALESCE(SUM((commission_amount->>'amount')::bigint), 0)::bigint AS total_commission,
    COALESCE(AVG((amount->>'amount')::bigint), 0)::bigint AS avg_transaction_value
FROM financial.transactions
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz
  AND status = 'completed'
GROUP BY agent_id, agent_name
ORDER BY total_value DESC;

-- name: ListTransactionsByTenant :many
-- Mirrors TransactionRepository.GetByTenant: paginated, newest first.
SELECT * FROM financial.transactions
WHERE tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountTransactionsByTenant :one
-- Total for ListTransactionsByTenant.
SELECT COUNT(*) AS total FROM financial.transactions
WHERE tenant_id = sqlc.arg(tenant_id);

-- name: ListTransactionsByProperty :many
-- Mirrors TransactionRepository.GetByProperty: paginated, newest first.
SELECT * FROM financial.transactions
WHERE property_id = sqlc.arg(property_id) AND tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountTransactionsByProperty :one
-- Total for ListTransactionsByProperty.
SELECT COUNT(*) AS total FROM financial.transactions
WHERE property_id = sqlc.arg(property_id) AND tenant_id = sqlc.arg(tenant_id);

-- name: ListTransactionsByAgent :many
-- Mirrors TransactionRepository.GetByAgent: paginated, newest first.
SELECT * FROM financial.transactions
WHERE agent_id = sqlc.arg(agent_id) AND tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountTransactionsByAgent :one
-- Total for ListTransactionsByAgent.
SELECT COUNT(*) AS total FROM financial.transactions
WHERE agent_id = sqlc.arg(agent_id) AND tenant_id = sqlc.arg(tenant_id);

-- name: ListTransactionsByClient :many
-- Mirrors TransactionRepository.GetByClient: paginated, newest first.
SELECT * FROM financial.transactions
WHERE client_id = sqlc.arg(client_id) AND tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountTransactionsByClient :one
-- Total for ListTransactionsByClient.
SELECT COUNT(*) AS total FROM financial.transactions
WHERE client_id = sqlc.arg(client_id) AND tenant_id = sqlc.arg(tenant_id);

-- name: ListTransactionsByType :many
-- Mirrors TransactionRepository.GetByType: paginated, newest first.
SELECT * FROM financial.transactions
WHERE transaction_type = sqlc.arg(transaction_type) AND tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountTransactionsByType :one
-- Total for ListTransactionsByType.
SELECT COUNT(*) AS total FROM financial.transactions
WHERE transaction_type = sqlc.arg(transaction_type) AND tenant_id = sqlc.arg(tenant_id);

-- name: ListTransactionsByDateRange :many
-- Mirrors TransactionRepository.GetByDateRange: paginated, newest first.
SELECT * FROM financial.transactions
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountTransactionsByDateRange :one
-- Total for ListTransactionsByDateRange.
SELECT COUNT(*) AS total FROM financial.transactions
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz;

-- name: ListCommissionTransactions :many
-- Mirrors TransactionRepository.GetCommissionTransactions: completed
-- transactions for an agent within [from, to], newest first. Not paginated —
-- the domain method returns ([]*Transaction, error), no total.
SELECT * FROM financial.transactions
WHERE agent_id = sqlc.arg(agent_id) AND tenant_id = sqlc.arg(tenant_id)
  AND status = 'completed'
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz
ORDER BY created_at DESC;

-- name: ListUnpaidCommissionTransactions :many
-- Mirrors TransactionRepository.GetUnpaidCommissions: completed transactions
-- with a pending commission_status, oldest first. Not paginated — the domain
-- method returns ([]*Transaction, error), no total.
SELECT * FROM financial.transactions
WHERE tenant_id = sqlc.arg(tenant_id)
  AND status = 'completed'
  AND commission_status = 'pending'
ORDER BY created_at ASC;

-- Phase B (Bundle 5a-1) — additive pgx WRITE primitives for TransactionRepository
-- (CreateTransactionOnTx/UpdateTransactionOnTx/DeleteTransactionOnTx). Not wired
-- to any caller yet; the GORM Create/Update/Delete methods above stay the only
-- live write path. See transaction_pgx_writer.go for the parity notes.

-- name: CreateTransaction :exec
-- Replicates TransactionRepository.Create's GORM INSERT column set exactly
-- (see NewTransaction/CreateTransactionInTx in transaction_service.go and
-- transactionRowToDomain's read-side mirror). "version" has no matching
-- domain field (AggregateRoot.Version is gorm:"-") and subcategory/reference/
-- posted_at/reconciled_at/debit_account/credit_account have no matching
-- domain field either (DebitAccount/CreditAccount are gorm:"-" transient
-- routing hints) — all six are left to their DB defaults/NULL, exactly as
-- GORM's Create leaves them.
INSERT INTO financial.transactions (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    transaction_number, external_reference, transaction_type, description, category,
    source_type, source_id, idempotency_key,
    amount, currency,
    commission_amount, commission_rate,
    client_id, client_name, agent_id, agent_name,
    property_id, property_title, contract_id, invoice_id, payment_id,
    status, status_history,
    transaction_date, effective_date, completed_at, cancelled_at,
    tax_amount, tax_rate, net_amount,
    commission_status, commission_due_date, commission_paid_date, commission_payment_id,
    notes, tags, metadata,
    source, ledger_status, import_job_id, approved_by, approved_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11,
    $12, $13, $14,
    $15, $16,
    $17, $18,
    $19, $20, $21, $22,
    $23, $24, $25, $26, $27,
    $28, $29,
    $30, $31, $32, $33,
    $34, $35, $36,
    $37, $38, $39, $40,
    $41, $42, $43,
    $44, $45, $46, $47, $48
);

-- name: UpdateTransaction :execrows
-- Mirrors TransactionRepository.Update's GORM Save(): Save() sends the WHOLE
-- struct on every call (autoUpdateTime stamps updated_at unconditionally via
-- the Entity.UpdatedAt gorm tag), so every mutable column is rewritten here
-- too — same column set as CreateTransaction, minus the immutable
-- id/tenant_id/created_at/created_by. updated_at MUST be stamped by the
-- caller (transactionToUpdateParams) before this runs, exactly mirroring
-- GORM's autoUpdateTime tag. WHERE is id+tenant_id (RLS also scopes the
-- connection; the explicit tenant_id predicate matches the Invoice/Vendor/
-- Disbursement Update convention and surfaces a rows-affected not-found/stale
-- signal the GORM Save() call site never had).
UPDATE financial.transactions
SET
    updated_at = sqlc.arg('updated_at'), updated_by = sqlc.arg('updated_by'),
    transaction_number = sqlc.arg('transaction_number'), external_reference = sqlc.arg('external_reference'),
    transaction_type = sqlc.arg('transaction_type'), description = sqlc.arg('description'),
    category = sqlc.arg('category'),
    source_type = sqlc.arg('source_type'), source_id = sqlc.arg('source_id'),
    idempotency_key = sqlc.arg('idempotency_key'),
    amount = sqlc.arg('amount'), currency = sqlc.arg('currency'),
    commission_amount = sqlc.arg('commission_amount'), commission_rate = sqlc.arg('commission_rate'),
    client_id = sqlc.arg('client_id'), client_name = sqlc.arg('client_name'),
    agent_id = sqlc.arg('agent_id'), agent_name = sqlc.arg('agent_name'),
    property_id = sqlc.arg('property_id'), property_title = sqlc.arg('property_title'),
    contract_id = sqlc.arg('contract_id'), invoice_id = sqlc.arg('invoice_id'), payment_id = sqlc.arg('payment_id'),
    status = sqlc.arg('status'), status_history = sqlc.arg('status_history'),
    transaction_date = sqlc.arg('transaction_date'), effective_date = sqlc.arg('effective_date'),
    completed_at = sqlc.arg('completed_at'), cancelled_at = sqlc.arg('cancelled_at'),
    tax_amount = sqlc.arg('tax_amount'), tax_rate = sqlc.arg('tax_rate'), net_amount = sqlc.arg('net_amount'),
    commission_status = sqlc.arg('commission_status'),
    commission_due_date = sqlc.arg('commission_due_date'), commission_paid_date = sqlc.arg('commission_paid_date'),
    commission_payment_id = sqlc.arg('commission_payment_id'),
    notes = sqlc.arg('notes'), tags = sqlc.arg('tags'), metadata = sqlc.arg('metadata'),
    source = sqlc.arg('source'), ledger_status = sqlc.arg('ledger_status'),
    import_job_id = sqlc.arg('import_job_id'),
    approved_by = sqlc.arg('approved_by'), approved_at = sqlc.arg('approved_at')
WHERE id = sqlc.arg('id') AND tenant_id = sqlc.arg('tenant_id');

-- name: DeleteTransaction :execrows
-- Mirrors TransactionRepository.Delete: domain.Transaction has no deleted_at
-- column, so GORM's Delete(&domain.Transaction{}, "id = ?", id) is already a
-- hard DELETE. No tenant_id predicate — the domain interface's Delete(ctx, id)
-- carries no tenantID parameter (relies solely on RLS), same as GetByID.
DELETE FROM financial.transactions WHERE id = sqlc.arg('id');

-- Phase B (ledger rebuild) — additive pgx READ primitive for LedgerRebuildService.
-- Chronological pagination for the rebuild replay: ORDER BY transaction_date ASC
-- is REQUIRED so the projector re-derives running balances in occurred_at order
-- (ListTransactionsByTenant orders created_at DESC — wrong for a rebuild).

-- name: ListTransactionsByTenantChronological :many
-- Mirrors LedgerRebuildService.RebuildForTenant's paginated replay query:
-- all transactions for a tenant, OLDEST first (transaction_date ASC), paged.
SELECT * FROM financial.transactions
WHERE tenant_id = sqlc.arg(tenant_id)
ORDER BY transaction_date ASC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: ListOrphanedImportPayouts :many
-- Owner-period-payout transactions imported by a job that have NO matching
-- disbursement row yet — the mirror-retry worklist (replaces a raw GORM JOIN in
-- cmd/api/bootstrap/modules/import.go). Returns full transaction columns so the
-- row maps via transactionRowToDomain. "Orphan" = no disbursement references it.
SELECT t.* FROM financial.transactions t
WHERE t.tenant_id = sqlc.arg(tenant_id)
  AND t.category = 'owner_period_payout'
  AND t.source_type = 'import_job'
  AND t.source_id = sqlc.arg(source_id)
  AND t.id NOT IN (
    SELECT d.ledger_transaction_id FROM financial.disbursement d
    WHERE d.tenant_id = sqlc.arg(tenant_id) AND d.ledger_transaction_id IS NOT NULL
  );
