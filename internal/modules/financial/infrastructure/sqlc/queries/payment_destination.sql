-- Track C — Phase 1 reads: payment_destination. RLS on the RunInTenantTx
-- connection scopes every row to the caller's tenant, so these queries carry no
-- tenant_id predicate. SELECT * so all three share the FinancialPaymentDestination
-- model (one mapper).

-- name: GetPaymentDestinationByID :one
-- Mirrors PaymentDestinationRepository.FindByID (id lookup; RLS scopes tenant).
SELECT * FROM financial.payment_destination
WHERE id = $1;

-- name: ListActivePaymentDestinationsByPayee :many
-- Mirrors FindActiveByPayee: all active destinations for a payee, oldest first.
SELECT * FROM financial.payment_destination
WHERE payee_type = $1 AND payee_id = $2 AND active = true
ORDER BY created_at ASC;

-- name: GetPrimaryPaymentDestinationForPayee :one
-- Mirrors FindPrimaryForPayee: the single active primary destination for a payee.
SELECT * FROM financial.payment_destination
WHERE payee_type = $1 AND payee_id = $2 AND is_primary = true AND active = true;

-- Phase B (GORM-exit pilot template, applied here): writes. PaymentDestination
-- has no BeforeCreate/BeforeUpdate GORM hooks, so CreatePaymentDestination mirrors
-- a plain db.Create(d) (all 21 columns always written) and UpdatePaymentDestination /
-- SoftDeletePaymentDestination mirror db.Model(d).Where("id = ? AND tenant_id = ?").Save(d)
-- (same column set; WHERE is id+tenant_id only — see disbursement_sqlc_writer.go
-- for the documented finding that GORM's Save() does NOT actually enforce an
-- updated_at optimistic-lock despite call sites loading the row first).

-- name: CreatePaymentDestination :exec
-- Mirrors PaymentDestinationRepository.Create (plain db.Create(d); no hooks).
INSERT INTO financial.payment_destination (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    payee_type, payee_id, payee_name,
    kind, details,
    is_primary, label, currency,
    active,
    verified, verified_at, verified_by, verification_method,
    deleted_by, deleted_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9,
    $10, $11,
    $12, $13, $14,
    $15,
    $16, $17, $18, $19,
    $20, $21
);

-- name: UpdatePaymentDestination :execrows
-- Mirrors PaymentDestinationRepository.Update's column set exactly (id/tenant_id/
-- created_at/created_by are immutable and excluded from SET). WHERE is
-- id+tenant_id only, matching Update's `Where("id = ? AND tenant_id = ?").Save(d)`.
-- SoftDelete reuses this SAME query: the GORM path's SoftDelete calls the
-- aggregate's in-memory SoftDelete() transition (active=false, deleted_by/
-- deleted_at set, updated_by/updated_at bumped) and then persists via the
-- IDENTICAL Model(existing).Where("id = ? AND tenant_id = ?").Save(existing)
-- call Update uses — there is no separate GORM write path to mirror.
UPDATE financial.payment_destination
SET
    updated_at = $3, updated_by = $4,
    payee_type = $5, payee_id = $6, payee_name = $7,
    kind = $8, details = $9,
    is_primary = $10, label = $11, currency = $12,
    active = $13,
    verified = $14, verified_at = $15, verified_by = $16, verification_method = $17,
    deleted_by = $18, deleted_at = $19
WHERE id = $1 AND tenant_id = $2;
