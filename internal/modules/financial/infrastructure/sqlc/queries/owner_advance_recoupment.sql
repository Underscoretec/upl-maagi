-- Track C — Phase 1 reads: owner_advance_recoupments. RLS scopes tenant.

-- name: ListAdvanceRecoupmentsByAdvance :many
-- Mirrors AdvanceRecoupmentEntryRepository.ListByAdvance: a lease's recoupment
-- entries for an advance, oldest first.
SELECT * FROM financial.owner_advance_recoupments
WHERE advance_id = $1
ORDER BY recouped_at ASC;

-- Phase B (GORM-exit): write. AdvanceRecoupmentEntry has no BeforeCreate hook and
-- is append-only (no Update/Delete in the domain interface) — NewAdvanceRecoupmentEntry
-- sets id/created_at/updated_at/created_by/updated_by/tenant_id via
-- sharedDomain.NewEntity at construction time, so this mirrors a plain
-- db.Create(entry) with all 10 columns always written.

-- name: CreateAdvanceRecoupmentEntry :exec
-- Mirrors AdvanceRecoupmentEntryRepository.Create (plain db.Create(entry); no hooks).
INSERT INTO financial.owner_advance_recoupments (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    advance_id, payment_id, transaction_id,
    amount, remaining_after, recouped_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9,
    $10, $11, $12
);
