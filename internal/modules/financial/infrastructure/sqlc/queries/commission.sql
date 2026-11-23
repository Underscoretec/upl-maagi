-- Track C — Phase 1 reads: commissions. RLS on the RunInTenantTx connection
-- scopes every row to the caller's tenant. SELECT * so every query below
-- shares the generated FinancialCommission model (one mapper).
--
-- Track C — aggregates wave: GetCommissionStats/GetAgentCommissionSummary below.
-- Both take a FIXED (tenantID[, agentID], from, to) predicate — no dynamic
-- filters — so they qualify for the sqlc read path. base_amount/
-- commission_amount are plain BIGINT columns (not jsonb Money), so these SUM
-- straight off the column — no ->>'amount' extraction needed, unlike
-- transactions/payments.
--
-- Track C — final deferred-reads wave: the paginated GetByTenant/GetByAgent/
-- GetByStatus/GetByDateRange list methods below (each a fixed WHERE + ORDER BY
-- created_at DESC + LIMIT/OFFSET pair, plus a matching COUNT(*) query) and the
-- two non-paginated fixed-filter list reads (GetUnpaidCommissions,
-- GetPaidCommissions) migrate here too. Like the transaction queries in the
-- equivalent wave, these keep the explicit tenant_id = $n predicate alongside
-- RLS, matching the GORM WHERE clause verbatim.

-- name: GetCommissionByID :one
-- Mirrors CommissionRepository.GetByID (id lookup; RLS scopes tenant).
SELECT * FROM financial.commissions
WHERE id = $1;

-- name: GetCommissionByTransactionID :one
-- Mirrors CommissionRepository.GetByTransaction. GORM's First() with no
-- explicit Order() adds an implicit ORDER BY <primary key> ASC, so this query
-- makes that explicit: transaction_id is indexed but not unique, so a
-- deterministic tie-break matters if more than one commission ever
-- references the same transaction.
SELECT * FROM financial.commissions
WHERE transaction_id = $1
ORDER BY id ASC
LIMIT 1;

-- name: GetCommissionStatsTotals :one
-- Mirrors CommissionRepository.GetCommissionStats' single aggregate query
-- (no GROUP BY — commission_amount/commission_rate are summed/averaged
-- straight off their bigint/numeric columns).
SELECT
    COALESCE(SUM(commission_amount), 0)::bigint AS total_commissions,
    COALESCE(SUM(CASE WHEN status = 'paid' THEN commission_amount ELSE 0 END), 0)::bigint AS paid_commissions,
    COALESCE(SUM(CASE WHEN status IN ('calculated', 'approved') THEN commission_amount ELSE 0 END), 0)::bigint AS unpaid_commissions,
    COUNT(DISTINCT agent_id)::bigint AS agent_count,
    COALESCE(AVG(commission_rate), 0)::float8 AS avg_commission_rate
FROM financial.commissions
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz;

-- name: GetAgentCommissionName :one
-- Mirrors GetAgentCommissionSummary's first query: agent_name off the lowest-id
-- commission for (agent_id, tenant_id) — GORM's First() with no Order() and no
-- date-range filter (deliberately: this query is unscoped by [from, to],
-- matching the GORM path exactly).
SELECT agent_name FROM financial.commissions
WHERE agent_id = sqlc.arg(agent_id) AND tenant_id = sqlc.arg(tenant_id)
ORDER BY id ASC
LIMIT 1;

-- name: GetAgentCommissionSummaryTotals :one
-- Mirrors GetAgentCommissionSummary's aggregate query, scoped to [from, to].
SELECT
    COALESCE(SUM(commission_amount), 0)::bigint AS total_earned,
    COALESCE(SUM(CASE WHEN status = 'paid' THEN commission_amount ELSE 0 END), 0)::bigint AS total_paid,
    COALESCE(SUM(CASE WHEN status IN ('calculated', 'approved') THEN commission_amount ELSE 0 END), 0)::bigint AS outstanding,
    COUNT(*)::bigint AS transaction_count,
    COALESCE(AVG(commission_amount), 0)::bigint AS avg_commission
FROM financial.commissions
WHERE agent_id = sqlc.arg(agent_id) AND tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz;

-- name: GetAgentCommissionLastPaymentDate :one
-- Mirrors GetAgentCommissionSummary's third query: the most recent paid_date
-- for (agent_id, tenant_id, status='paid') — deliberately unscoped by
-- [from, to], matching the GORM path exactly. NULL (no paid commissions) is a
-- valid result, matching lastPaymentDate staying nil in the GORM path.
SELECT MAX(paid_date)::timestamptz AS last_payment_date
FROM financial.commissions
WHERE agent_id = sqlc.arg(agent_id) AND tenant_id = sqlc.arg(tenant_id) AND status = 'paid';

-- name: ListCommissionsByTenant :many
-- Mirrors CommissionRepository.GetByTenant: paginated, newest first.
SELECT * FROM financial.commissions
WHERE tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountCommissionsByTenant :one
-- Total for ListCommissionsByTenant.
SELECT COUNT(*) AS total FROM financial.commissions
WHERE tenant_id = sqlc.arg(tenant_id);

-- name: ListCommissionsByAgent :many
-- Mirrors CommissionRepository.GetByAgent: paginated, newest first.
SELECT * FROM financial.commissions
WHERE agent_id = sqlc.arg(agent_id) AND tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountCommissionsByAgent :one
-- Total for ListCommissionsByAgent.
SELECT COUNT(*) AS total FROM financial.commissions
WHERE agent_id = sqlc.arg(agent_id) AND tenant_id = sqlc.arg(tenant_id);

-- name: ListCommissionsByStatus :many
-- Mirrors CommissionRepository.GetByStatus: paginated, newest first.
SELECT * FROM financial.commissions
WHERE status = sqlc.arg(status) AND tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountCommissionsByStatus :one
-- Total for ListCommissionsByStatus.
SELECT COUNT(*) AS total FROM financial.commissions
WHERE status = sqlc.arg(status) AND tenant_id = sqlc.arg(tenant_id);

-- name: ListCommissionsByDateRange :many
-- Mirrors CommissionRepository.GetByDateRange: paginated, newest first.
SELECT * FROM financial.commissions
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountCommissionsByDateRange :one
-- Total for ListCommissionsByDateRange.
SELECT COUNT(*) AS total FROM financial.commissions
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz;

-- name: ListUnpaidCommissions :many
-- Mirrors CommissionRepository.GetUnpaidCommissions: calculated/approved
-- commissions for an agent, due_date ascending. Not paginated — the domain
-- method returns ([]*Commission, error), no total.
SELECT * FROM financial.commissions
WHERE agent_id = sqlc.arg(agent_id) AND tenant_id = sqlc.arg(tenant_id)
  AND status IN ('calculated', 'approved')
ORDER BY due_date ASC;

-- name: ListPaidCommissions :many
-- Mirrors CommissionRepository.GetPaidCommissions: paid commissions for an
-- agent with paid_date within [from, to], newest first. Not paginated — the
-- domain method returns ([]*Commission, error), no total.
SELECT * FROM financial.commissions
WHERE agent_id = sqlc.arg(agent_id) AND tenant_id = sqlc.arg(tenant_id)
  AND status = 'paid'
  AND paid_date BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz
ORDER BY paid_date DESC;

-- Bundle 5a-4 (additive): pgx write primitives for CommissionRepository,
-- alongside the existing GORM writers in commission_repository.go. Nothing is
-- flipped by these queries — see commission_pgx_writer.go.
--
-- status_history, payment_reference, and version are never populated by the
-- GORM path either (domain.Commission carries none of them — see the SCHEMA/
-- DOMAIN RECONCILIATION note above), so Create/Update leave them out of the
-- column list and let the table defaults apply (NULL, NULL, 0).

-- name: CreateCommission :exec
-- Mirrors CommissionRepository.Create (GORM db.Create(commission)). The
-- Money-hook (Commission.BeforeCreate) is replicated in
-- commissionToCreateParams: base_amount/base_currency/commission_amount/
-- commission_currency are derived from BaseAmount/CommissionAmount there,
-- since GORM hooks do not run on this path.
INSERT INTO financial.commissions (
    id, created_at, updated_at, created_by, updated_by, tenant_id,
    commission_number, agent_id, agent_name, transaction_id,
    base_amount, base_currency, commission_rate, commission_amount, commission_currency,
    status, calculated_at, due_date, paid_date,
    payment_id, notes, metadata
) VALUES (
    sqlc.arg(id), sqlc.arg(created_at), sqlc.arg(updated_at), sqlc.arg(created_by), sqlc.arg(updated_by), sqlc.arg(tenant_id),
    sqlc.arg(commission_number), sqlc.arg(agent_id), sqlc.arg(agent_name), sqlc.arg(transaction_id),
    sqlc.arg(base_amount), sqlc.arg(base_currency), sqlc.arg(commission_rate), sqlc.arg(commission_amount), sqlc.arg(commission_currency),
    sqlc.arg(status), sqlc.arg(calculated_at), sqlc.arg(due_date), sqlc.arg(paid_date),
    sqlc.arg(payment_id), sqlc.arg(notes), sqlc.arg(metadata)
);

-- name: UpdateCommission :execrows
-- Mirrors CommissionRepository.Update's GORM Save(commission) — every mutable
-- column rewritten (same Money-hook as Create). id/tenant_id/created_at/
-- created_by are immutable (WHERE id + tenant_id; tenant_id is
-- defense-in-depth, redundant with RLS on RunInTenantTx, same convention as
-- the other *OnTx writers).
UPDATE financial.commissions SET
    updated_at = sqlc.arg(updated_at),
    updated_by = sqlc.arg(updated_by),
    commission_number = sqlc.arg(commission_number),
    agent_id = sqlc.arg(agent_id),
    agent_name = sqlc.arg(agent_name),
    transaction_id = sqlc.arg(transaction_id),
    base_amount = sqlc.arg(base_amount),
    base_currency = sqlc.arg(base_currency),
    commission_rate = sqlc.arg(commission_rate),
    commission_amount = sqlc.arg(commission_amount),
    commission_currency = sqlc.arg(commission_currency),
    status = sqlc.arg(status),
    calculated_at = sqlc.arg(calculated_at),
    due_date = sqlc.arg(due_date),
    paid_date = sqlc.arg(paid_date),
    payment_id = sqlc.arg(payment_id),
    notes = sqlc.arg(notes),
    metadata = sqlc.arg(metadata)
WHERE id = sqlc.arg(id) AND tenant_id = sqlc.arg(tenant_id);

-- name: DeleteCommission :execrows
-- Mirrors CommissionRepository.Delete: GORM's
-- Delete(&domain.Commission{}, "id = ?", id) carries no tenant_id predicate —
-- RLS on RunInTenantTx scopes it, matching that exactly.
DELETE FROM financial.commissions WHERE id = sqlc.arg(id);

-- name: BulkMarkCommissionsPaid :exec
-- Mirrors CommissionRepository.BulkMarkAsPaid: transitions approved
-- commissions in the given id set to paid, stamping payment_id/paid_date/
-- updated_at. No tenant_id predicate — matches the GORM body exactly (RLS-
-- scoped only).
UPDATE financial.commissions
SET status = 'paid',
    payment_id = sqlc.arg(payment_id),
    paid_date = sqlc.arg(paid_date),
    updated_at = sqlc.arg(updated_at)
WHERE id = ANY(sqlc.arg(ids)::uuid[]) AND status = 'approved';
