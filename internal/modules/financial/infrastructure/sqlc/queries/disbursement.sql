-- Phase 1 reads (below) + C-writes (bottom of file): disbursement. RLS on the
-- RunInTenantTx connection scopes every row to the caller's tenant, so
-- GetDisbursementByID carries no tenant_id predicate. SELECT * so the read
-- shares the FinancialDisbursement model (one mapper).

-- name: GetDisbursementByID :one
-- Mirrors DisbursementRepository.FindByID (id lookup; RLS scopes tenant).
SELECT * FROM financial.disbursement
WHERE id = $1;

-- name: GetDisbursementByIDForUpdate :one
-- Row-locked read for the pgx tx-composable Transition path: locks the
-- disbursement row (FOR UPDATE) so its read-modify-write (status transition +
-- ledger projection) is serialized on the caller's tx. Explicit id+tenant_id
-- predicate (RLS is a redundant second layer under RunInTenantTx).
SELECT * FROM financial.disbursement
WHERE id = $1 AND tenant_id = $2
FOR UPDATE;

-- Final deferred-reads phase: List's 8 optional predicates (WaveID is
-- reserved/ignored by the GORM path too — no wave_id column exists yet) via
-- sqlc.narg. tenant_id stays an explicit fixed predicate (matches the GORM
-- path's `tenant_id = ?`); RLS on RunInTenantTx is a redundant second layer.

-- name: ListDisbursementsFiltered :many
-- Mirrors DisbursementRepository.List.
SELECT * FROM financial.disbursement
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('payee_type')::text IS NULL OR payee_type = sqlc.narg('payee_type'))
  AND (sqlc.narg('payee_id')::uuid IS NULL OR payee_id = sqlc.narg('payee_id'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('statuses')::text[] IS NULL OR status = ANY(sqlc.narg('statuses')::text[]))
  AND (sqlc.narg('left_from')::timestamptz IS NULL
       OR COALESCE(deposited_at, confirmed_at, validated_at, cancelled_at, failed_at) >= sqlc.narg('left_from')::timestamptz)
  AND (sqlc.narg('left_to')::timestamptz IS NULL
       OR COALESCE(deposited_at, confirmed_at, validated_at, cancelled_at, failed_at) <= sqlc.narg('left_to')::timestamptz)
  AND (sqlc.narg('method')::text IS NULL OR method = sqlc.narg('method'))
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR created_at >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR created_at <= sqlc.narg('date_to'))
  AND (sqlc.narg('amount_min')::bigint IS NULL OR (amount->>'amount')::bigint >= sqlc.narg('amount_min'))
  AND (sqlc.narg('amount_max')::bigint IS NULL OR (amount->>'amount')::bigint <= sqlc.narg('amount_max'))
  AND (sqlc.narg('q')::text IS NULL OR (
        app.search_key(notes) LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
        OR app.search_key(reference) LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
        OR app.search_key(payee_snapshot->>'name') LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
        OR app.search_key(payee_snapshot->>'code') LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
      ))
ORDER BY created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountDisbursementsFiltered :one
-- Total for ListDisbursementsFiltered — identical predicates, no pagination.
SELECT COUNT(*) FROM financial.disbursement
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('payee_type')::text IS NULL OR payee_type = sqlc.narg('payee_type'))
  AND (sqlc.narg('payee_id')::uuid IS NULL OR payee_id = sqlc.narg('payee_id'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('statuses')::text[] IS NULL OR status = ANY(sqlc.narg('statuses')::text[]))
  AND (sqlc.narg('left_from')::timestamptz IS NULL
       OR COALESCE(deposited_at, confirmed_at, validated_at, cancelled_at, failed_at) >= sqlc.narg('left_from')::timestamptz)
  AND (sqlc.narg('left_to')::timestamptz IS NULL
       OR COALESCE(deposited_at, confirmed_at, validated_at, cancelled_at, failed_at) <= sqlc.narg('left_to')::timestamptz)
  AND (sqlc.narg('method')::text IS NULL OR method = sqlc.narg('method'))
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR created_at >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR created_at <= sqlc.narg('date_to'))
  AND (sqlc.narg('amount_min')::bigint IS NULL OR (amount->>'amount')::bigint >= sqlc.narg('amount_min'))
  AND (sqlc.narg('amount_max')::bigint IS NULL OR (amount->>'amount')::bigint <= sqlc.narg('amount_max'))
  AND (sqlc.narg('q')::text IS NULL OR (
        app.search_key(notes) LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
        OR app.search_key(reference) LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
        OR app.search_key(payee_snapshot->>'name') LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
        OR app.search_key(payee_snapshot->>'code') LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
      ));

-- name: SumPendingOwnerDisbursements :one
-- F2b-A reservation-aware ceiling: sums this owner's disbursements that have
-- NOT yet posted a ledger leg (status draft / pending_signature only —
-- deposited+ disbursements already posted their owner_period_payout leg,
-- which OwnerClearedFundsReader/SumOwnerClearedFunds already reflects, so
-- including them here would double-count). ::bigint cast + MAX(currency)
-- mirror SumOwnerClearedFunds's established pattern in ledger_entry.sql; a
-- single owner is assumed to post disbursements in one currency.
SELECT
  COALESCE(SUM((amount->>'amount')::bigint), 0)::bigint AS total,
  COALESCE(NULLIF(MAX(amount->>'currency'), ''), '')::text AS currency
FROM financial.disbursement
WHERE tenant_id = $1
  AND payee_type = 'owner'
  AND payee_id = $2
  AND status IN ('draft', 'pending_signature');

-- C-writes (Phase B pilot): disbursement. Disbursement has no BeforeCreate/
-- BeforeUpdate GORM hooks, so these mirror a plain db.Create(d) / the
-- Model(d).Where(...).Save(d) column set exactly — see disbursement_sqlc_writer.go
-- for the full parity notes (in particular why UpdateDisbursement's WHERE does
-- NOT include updated_at, unlike the documented GORM intent).

-- name: CreateDisbursement :exec
-- Mirrors DisbursementRepository.Create (plain db.Create(d); no hooks). All 36
-- columns are always written — GORM writes every field's Go zero-value as-is
-- (empty string ⇒ '', not NULL; nil datatypes.JSON ⇒ NULL via its Valuer).
INSERT INTO financial.disbursement (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    payee_type, payee_id, payee_snapshot,
    amount, method,
    destination_id, destination_snapshot,
    status,
    signature_requested_at, signature_requested_by,
    deposited_at, deposited_by, deposit_document_id,
    confirmed_at, confirmed_by, confirmation_document_id,
    validated_at, validated_by,
    cancelled_at, cancelled_by, cancellation_reason,
    failed_at, failed_by, failure_reason,
    source_type, source_id, ledger_transaction_id,
    notes, reference, metadata,
    deposit_reference, confirmation_reference
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9,
    $10, $11,
    $12, $13,
    $14,
    $15, $16,
    $17, $18, $19,
    $20, $21, $22,
    $23, $24,
    $25, $26, $27,
    $28, $29, $30,
    $31, $32, $33,
    $34, $35, $36,
    $37, $38
);

-- name: UpdateDisbursement :execrows
-- Mirrors DisbursementRepository.Update's column set exactly (id/tenant_id/
-- created_at/created_by are immutable and excluded from SET). WHERE is
-- id+tenant_id ONLY — NOT id+tenant_id+updated_at, even though the GORM
-- implementation's godoc documents an updated_at optimistic-lock. Verified
-- empirically against a live Postgres (disbursement_lifecycle_test.go):
-- GORM's `Model(d).Where("...AND updated_at = ?", loadedUpdatedAt).Save(d)`
-- returns RowsAffected=1 even when the row's stored updated_at does NOT match
-- the bound value, i.e. the WHERE predicate on updated_at is not actually
-- enforced by that call shape — GORM effectively updates by id+tenant_id
-- alone. `loadedUpdatedAt` is captured from `d.UpdatedAt` INSIDE Update(),
-- which by then already holds the value the calling transition method just
-- set (e.g. RequestSignature sets d.UpdatedAt=now() before Update is called),
-- not the value FindByID originally loaded — so a literal, WORKING
-- translation of "WHERE updated_at = $bound" would reject every legitimate
-- update (the bound value never matches the stored one), a regression, not
-- parity. This is a pre-existing bug (ErrDisbursementConcurrentUpdate is
-- effectively dead code on the GORM path); fixing it needs an interface
-- change (Update would need the pre-mutation snapshot) and is out of this
-- pilot's scope — flagged for a follow-up ticket.
UPDATE financial.disbursement
SET
    updated_at = $3, updated_by = $4,
    payee_type = $5, payee_id = $6, payee_snapshot = $7,
    amount = $8, method = $9,
    destination_id = $10, destination_snapshot = $11,
    status = $12,
    signature_requested_at = $13, signature_requested_by = $14,
    deposited_at = $15, deposited_by = $16, deposit_document_id = $17,
    confirmed_at = $18, confirmed_by = $19, confirmation_document_id = $20,
    validated_at = $21, validated_by = $22,
    cancelled_at = $23, cancelled_by = $24, cancellation_reason = $25,
    failed_at = $26, failed_by = $27, failure_reason = $28,
    source_type = $29, source_id = $30, ledger_transaction_id = $31,
    notes = $32, reference = $33, metadata = $34,
    deposit_reference = $35, confirmation_reference = $36
WHERE id = $1 AND tenant_id = $2;

-- name: SummarizeDisbursementsFiltered :many
-- Count and total per status and payee type for the same filters as ListDisbursementsFiltered:
-- the Payment Center step cards and the History total. Exact, whatever the number of rows.
SELECT status::text AS status,
       payee_type::text AS payee_type,
       COUNT(*)::bigint AS n,
       COALESCE(SUM((amount->>'amount')::bigint), 0)::bigint AS total,
       COALESCE(MAX(amount->>'currency'), '')::text AS currency
FROM financial.disbursement
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('payee_type')::text IS NULL OR payee_type = sqlc.narg('payee_type'))
  AND (sqlc.narg('payee_id')::uuid IS NULL OR payee_id = sqlc.narg('payee_id'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('statuses')::text[] IS NULL OR status = ANY(sqlc.narg('statuses')::text[]))
  AND (sqlc.narg('left_from')::timestamptz IS NULL
       OR COALESCE(deposited_at, confirmed_at, validated_at, cancelled_at, failed_at) >= sqlc.narg('left_from')::timestamptz)
  AND (sqlc.narg('left_to')::timestamptz IS NULL
       OR COALESCE(deposited_at, confirmed_at, validated_at, cancelled_at, failed_at) <= sqlc.narg('left_to')::timestamptz)
  AND (sqlc.narg('method')::text IS NULL OR method = sqlc.narg('method'))
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR created_at >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR created_at <= sqlc.narg('date_to'))
  AND (sqlc.narg('amount_min')::bigint IS NULL OR (amount->>'amount')::bigint >= sqlc.narg('amount_min'))
  AND (sqlc.narg('amount_max')::bigint IS NULL OR (amount->>'amount')::bigint <= sqlc.narg('amount_max'))
  AND (sqlc.narg('q')::text IS NULL OR (
        app.search_key(notes) LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
        OR app.search_key(reference) LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
        OR app.search_key(payee_snapshot->>'name') LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
        OR app.search_key(payee_snapshot->>'code') LIKE '%' || app.search_pattern(sqlc.narg('q')::text) || '%'
      ))
GROUP BY status, payee_type;
