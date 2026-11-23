-- Track C — Phase 1 reads: ledger_adjustments. RLS on the RunInTenantTx
-- connection scopes every row to the caller's tenant, so these queries carry no
-- tenant_id predicate. SELECT * so all reads share the generated
-- FinancialLedgerAdjustment model (one mapper). Only the fixed-shape reads are
-- migrated here — List() stays on GORM because it builds variable WHERE clauses.

-- name: GetLedgerAdjustmentByID :one
-- Mirrors LedgerAdjustmentRepository.GetByID (id lookup; RLS scopes tenant).
SELECT * FROM financial.ledger_adjustments
WHERE id = $1;

-- name: ListPendingLedgerAdjustments :many
-- Mirrors GetPendingApprovals: pending_approval adjustments, oldest first,
-- paginated. RLS scopes tenant; status is the fixed filter.
SELECT * FROM financial.ledger_adjustments
WHERE status = 'pending_approval'
ORDER BY created_at ASC
LIMIT $1 OFFSET $2;

-- name: CountPendingLedgerAdjustments :one
-- The total count that GetPendingApprovals returns alongside the page.
SELECT COUNT(*) FROM financial.ledger_adjustments
WHERE status = 'pending_approval';

-- Final deferred-reads phase: List's 5 optional predicates, via sqlc.narg.
-- tenant_id stays an explicit fixed predicate (matches the GORM path's
-- `tenant_id = ?`), RLS on RunInTenantTx is the redundant second layer.

-- name: ListLedgerAdjustmentsFiltered :many
-- Mirrors LedgerAdjustmentRepository.List.
SELECT * FROM financial.ledger_adjustments
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('reason')::text IS NULL OR reason = sqlc.narg('reason'))
  AND (sqlc.narg('created_by')::uuid IS NULL OR created_by = sqlc.narg('created_by'))
  AND (sqlc.narg('created_from')::timestamptz IS NULL OR created_at >= sqlc.narg('created_from'))
  AND (sqlc.narg('created_to')::timestamptz IS NULL OR created_at <= sqlc.narg('created_to'))
ORDER BY created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountLedgerAdjustmentsFiltered :one
-- Total for ListLedgerAdjustmentsFiltered — identical predicates, no pagination.
SELECT COUNT(*) FROM financial.ledger_adjustments
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('reason')::text IS NULL OR reason = sqlc.narg('reason'))
  AND (sqlc.narg('created_by')::uuid IS NULL OR created_by = sqlc.narg('created_by'))
  AND (sqlc.narg('created_from')::timestamptz IS NULL OR created_at >= sqlc.narg('created_from'))
  AND (sqlc.narg('created_to')::timestamptz IS NULL OR created_at <= sqlc.narg('created_to'));

-- Bundle 5a-4 (additive): pgx write primitives for LedgerAdjustmentRepository,
-- alongside the existing GORM writers in ledger_adjustment_repository.go.
-- Nothing is flipped by these queries — see ledger_adjustment_pgx_writer.go.
-- version has a DB DEFAULT 1 and is never populated by the GORM path either
-- (AggregateRoot.Version is gorm:"-", in-memory only), so it is left out of
-- the column list on both Create and Update.

-- name: CreateLedgerAdjustment :exec
-- Mirrors LedgerAdjustmentRepository.Create (GORM db.Create(adj)).
INSERT INTO financial.ledger_adjustments (
    id, tenant_id,
    target_account_id, target_account_type, counterparty_account_id, counterparty_account_type,
    amount, entry_type, description,
    reason, referenced_entry_id, supporting_document_ids,
    status, created_by,
    approved_by, approved_at, second_approver_id, second_approved_at,
    rejected_by, rejected_at, rejection_reason,
    posted_at, posted_transaction_id,
    reversed_at, reversed_by, reverses_adjustment_id,
    created_at, updated_at, updated_by
) VALUES (
    sqlc.arg(id), sqlc.arg(tenant_id),
    sqlc.arg(target_account_id), sqlc.arg(target_account_type), sqlc.arg(counterparty_account_id), sqlc.arg(counterparty_account_type),
    sqlc.arg(amount), sqlc.arg(entry_type), sqlc.arg(description),
    sqlc.arg(reason), sqlc.arg(referenced_entry_id), sqlc.arg(supporting_document_ids),
    sqlc.arg(status), sqlc.arg(created_by),
    sqlc.arg(approved_by), sqlc.arg(approved_at), sqlc.arg(second_approver_id), sqlc.arg(second_approved_at),
    sqlc.arg(rejected_by), sqlc.arg(rejected_at), sqlc.arg(rejection_reason),
    sqlc.arg(posted_at), sqlc.arg(posted_transaction_id),
    sqlc.arg(reversed_at), sqlc.arg(reversed_by), sqlc.arg(reverses_adjustment_id),
    sqlc.arg(created_at), sqlc.arg(updated_at), sqlc.arg(updated_by)
);

-- name: UpdateLedgerAdjustment :execrows
-- Mirrors LedgerAdjustmentRepository.Update's GORM
-- `.Where("id = ? AND tenant_id = ?", ...).Save(adj)`, checked for
-- RowsAffected == 0 by the caller (ledger_adjustment_not_found_or_stale,
-- parity with ledger_adjustment_repository.go:47). id/tenant_id/created_at/
-- created_by are immutable (WHERE id + tenant_id).
UPDATE financial.ledger_adjustments SET
    target_account_id = sqlc.arg(target_account_id),
    target_account_type = sqlc.arg(target_account_type),
    counterparty_account_id = sqlc.arg(counterparty_account_id),
    counterparty_account_type = sqlc.arg(counterparty_account_type),
    amount = sqlc.arg(amount),
    entry_type = sqlc.arg(entry_type),
    description = sqlc.arg(description),
    reason = sqlc.arg(reason),
    referenced_entry_id = sqlc.arg(referenced_entry_id),
    supporting_document_ids = sqlc.arg(supporting_document_ids),
    status = sqlc.arg(status),
    approved_by = sqlc.arg(approved_by),
    approved_at = sqlc.arg(approved_at),
    second_approver_id = sqlc.arg(second_approver_id),
    second_approved_at = sqlc.arg(second_approved_at),
    rejected_by = sqlc.arg(rejected_by),
    rejected_at = sqlc.arg(rejected_at),
    rejection_reason = sqlc.arg(rejection_reason),
    posted_at = sqlc.arg(posted_at),
    posted_transaction_id = sqlc.arg(posted_transaction_id),
    reversed_at = sqlc.arg(reversed_at),
    reversed_by = sqlc.arg(reversed_by),
    reverses_adjustment_id = sqlc.arg(reverses_adjustment_id),
    updated_at = sqlc.arg(updated_at),
    updated_by = sqlc.arg(updated_by)
WHERE id = sqlc.arg(id) AND tenant_id = sqlc.arg(tenant_id);
