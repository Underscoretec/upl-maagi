-- Batch 0 reads: owner_advances. RLS on the RunInTenantTx connection scopes
-- every row to the caller's tenant, so this query carries no tenant_id
-- predicate.

-- name: GetOwnerAdvanceByID :one
-- Mirrors OwnerAdvanceRepository.GetByID (id lookup; RLS scopes tenant, even
-- though the GORM path adds a redundant tenant_id filter on top).
SELECT * FROM financial.owner_advances
WHERE id = $1;

-- Final deferred-reads phase: List's dynamic filter set and GetOpenByOwner's
-- fixed-filter list. Both tenant-scoped (RunInTenantTx) — no tenant_id
-- predicate; RLS scopes them, matching the Batch 0 precedent above.

-- name: ListOwnerAdvancesFiltered :many
-- Mirrors List: five OPTIONAL predicates (status, owner_id, property_id,
-- requested_at >= from, requested_at <= to) via the sqlc.narg("NULL OR")
-- idiom, ORDER BY requested_at DESC matching the GORM .Order(...) call.
SELECT * FROM financial.owner_advances
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('owner_id')::uuid IS NULL OR owner_id = sqlc.narg('owner_id'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('requested_from')::timestamptz IS NULL OR requested_at >= sqlc.narg('requested_from'))
  AND (sqlc.narg('requested_to')::timestamptz IS NULL OR requested_at <= sqlc.narg('requested_to'))
ORDER BY requested_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountOwnerAdvancesFiltered :one
-- Total for ListOwnerAdvancesFiltered — same optional filters, no pagination.
SELECT count(*) AS total FROM financial.owner_advances
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('owner_id')::uuid IS NULL OR owner_id = sqlc.narg('owner_id'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('requested_from')::timestamptz IS NULL OR requested_at >= sqlc.narg('requested_from'))
  AND (sqlc.narg('requested_to')::timestamptz IS NULL OR requested_at <= sqlc.narg('requested_to'));

-- name: ListOpenOwnerAdvancesByOwner :many
-- Mirrors GetOpenByOwner: recoupable advances (disbursed or
-- partially_recouped) for one owner, oldest-first (FIFO drain) — fixed
-- predicates, no optional filters.
SELECT * FROM financial.owner_advances
WHERE owner_id = $1 AND status IN ('disbursed', 'partially_recouped')
ORDER BY requested_at ASC;

-- name: ListOwnerAdvancesForAgingReport :many
-- Mirrors OwnerAdvanceRepository.GetAgingReport's row fetch: every open
-- advance (disbursed or partially_recouped) with its outstanding amount and
-- disbursed_at, bucketed by age in Go exactly as the GORM path does (no SQL-
-- side aggregation here). RLS scopes tenant.
SELECT outstanding_amount, disbursed_at
FROM financial.owner_advances
WHERE status IN ('disbursed', 'partially_recouped');

-- name: GetTopOwnerAdvancesByOutstanding :many
-- Mirrors OwnerAdvanceRepository.GetTopOwnersByOutstanding: the top N owners
-- ranked by total outstanding advance balance (minor units) across open
-- advances (disbursed or partially_recouped). RLS scopes tenant.
SELECT owner_id,
       SUM((outstanding_amount->>'amount')::bigint) AS total,
       COUNT(*) AS cnt,
       MAX(currency)::TEXT AS currency
FROM financial.owner_advances
WHERE status IN ('disbursed', 'partially_recouped')
GROUP BY owner_id
ORDER BY total DESC
LIMIT sqlc.arg('lim');

-- Bundle 5a-4 (additive): pgx write primitives for OwnerAdvanceRepository,
-- alongside the existing GORM writers in owner_advance_repository.go. Nothing
-- is flipped by these queries — see owner_advance_pgx_writer.go. version has
-- a DB DEFAULT 1 and is never populated by the GORM path either
-- (AggregateRoot.Version is gorm:"-", in-memory only), so it is left out of
-- the column list on both Create and Update.

-- name: CreateOwnerAdvance :exec
-- Mirrors OwnerAdvanceRepository.Create (GORM db.Create(advance)).
INSERT INTO financial.owner_advances (
    id, tenant_id, owner_id, property_id,
    principal_amount, fee_amount, outstanding_amount, currency,
    status, requested_at, approved_at, approved_by, disbursed_at, fully_recouped_at,
    recoupment_mode, recoupment_rate, recoupment_fixed,
    disbursement_transaction_id,
    reason, notes, attachment_file_ids, metadata,
    created_at, updated_at, created_by, updated_by,
    kind, funding_source, recovery_start, agreement_note
) VALUES (
    sqlc.arg(id), sqlc.arg(tenant_id), sqlc.arg(owner_id), sqlc.arg(property_id),
    sqlc.arg(principal_amount), sqlc.arg(fee_amount), sqlc.arg(outstanding_amount), sqlc.arg(currency),
    sqlc.arg(status), sqlc.arg(requested_at), sqlc.arg(approved_at), sqlc.arg(approved_by), sqlc.arg(disbursed_at), sqlc.arg(fully_recouped_at),
    sqlc.arg(recoupment_mode), sqlc.arg(recoupment_rate), sqlc.arg(recoupment_fixed),
    sqlc.arg(disbursement_transaction_id),
    sqlc.arg(reason), sqlc.arg(notes), sqlc.arg(attachment_file_ids), sqlc.arg(metadata),
    sqlc.arg(created_at), sqlc.arg(updated_at), sqlc.arg(created_by), sqlc.arg(updated_by),
    sqlc.arg(kind), sqlc.arg(funding_source), sqlc.arg(recovery_start), sqlc.arg(agreement_note)
);

-- name: UpdateOwnerAdvance :execrows
-- Mirrors OwnerAdvanceRepository.Update's GORM
-- `.Where("id = ? AND tenant_id = ?", ...).Save(advance)`, checked for
-- RowsAffected == 0 by the caller (advance_not_found_or_stale, parity with
-- owner_advance_repository.go:48). id/tenant_id/created_at/created_by are
-- immutable (WHERE id + tenant_id).
UPDATE financial.owner_advances SET
    owner_id = sqlc.arg(owner_id),
    property_id = sqlc.arg(property_id),
    principal_amount = sqlc.arg(principal_amount),
    fee_amount = sqlc.arg(fee_amount),
    outstanding_amount = sqlc.arg(outstanding_amount),
    currency = sqlc.arg(currency),
    status = sqlc.arg(status),
    requested_at = sqlc.arg(requested_at),
    approved_at = sqlc.arg(approved_at),
    approved_by = sqlc.arg(approved_by),
    disbursed_at = sqlc.arg(disbursed_at),
    fully_recouped_at = sqlc.arg(fully_recouped_at),
    recoupment_mode = sqlc.arg(recoupment_mode),
    recoupment_rate = sqlc.arg(recoupment_rate),
    recoupment_fixed = sqlc.arg(recoupment_fixed),
    disbursement_transaction_id = sqlc.arg(disbursement_transaction_id),
    reason = sqlc.arg(reason),
    notes = sqlc.arg(notes),
    attachment_file_ids = sqlc.arg(attachment_file_ids),
    metadata = sqlc.arg(metadata),
    updated_at = sqlc.arg(updated_at),
    updated_by = sqlc.arg(updated_by),
    kind = sqlc.arg(kind),
    funding_source = sqlc.arg(funding_source),
    recovery_start = sqlc.arg(recovery_start),
    agreement_note = sqlc.arg(agreement_note)
WHERE id = sqlc.arg(id) AND tenant_id = sqlc.arg(tenant_id);
