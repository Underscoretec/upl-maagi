-- Payment links + renter payment preferences. RLS on the RunInTenantTx
-- connection scopes every row to the caller's tenant; INSERTs set tenant_id
-- explicitly so the row satisfies the tenant_isolation policy. The pre-tenant
-- SECURITY DEFINER lookup (financial.lookup_payment_link_by_hash) is called
-- with plain pgx in payment_link_repository.go: sqlc cannot see the columns of
-- a function's result table.

-- name: GetPaymentLink :one
SELECT * FROM financial.payment_links WHERE id = $1;

-- name: RevokeActivePaymentLinksForLease :exec
-- A renter holds one live link per lease: issuing a new one revokes the others.
UPDATE financial.payment_links
SET status = 'revoked', updated_at = $2
WHERE lease_id = $1 AND status = 'active';

-- name: CreatePaymentLink :exec
INSERT INTO financial.payment_links (
    id, tenant_id, lease_id, renter_id, token_hash, status, expires_at,
    payment_id, channel, used_at, created_by, created_at, updated_at, sent_to,
    statement_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12, $13, $14,
    $15
);

-- name: UpdatePaymentLink :exec
UPDATE financial.payment_links
SET status = $2, payment_id = $3, used_at = $4, updated_at = $5, sent_to = $6
WHERE id = $1;

-- name: MarkPaymentLinkOpened :exec
-- First open only: later opens keep the first time.
UPDATE financial.payment_links
SET opened_at = COALESCE(opened_at, $2)
WHERE id = $1;

-- name: ListPaymentLinksForLease :many
-- The agency's view of a lease's links, newest first.
SELECT * FROM financial.payment_links
WHERE lease_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: GetPaymentLinkByPayment :one
-- The link a payment was made through (its latest one).
SELECT * FROM financial.payment_links
WHERE payment_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: PaymentLinkExistsForStatement :one
-- A rent notice sends at most one link.
SELECT EXISTS (SELECT 1 FROM financial.payment_links WHERE statement_id = $1);

-- name: GetRenterPaymentPreference :one
SELECT * FROM financial.renter_payment_preferences WHERE renter_id = $1;

-- name: UpsertRenterPaymentPreference :exec
INSERT INTO financial.renter_payment_preferences (tenant_id, renter_id, provider, phone, pispi_alias, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (tenant_id, renter_id) DO UPDATE SET
    provider    = EXCLUDED.provider,
    phone       = CASE WHEN EXCLUDED.phone <> '' THEN EXCLUDED.phone ELSE financial.renter_payment_preferences.phone END,
    pispi_alias = CASE WHEN EXCLUDED.pispi_alias <> '' THEN EXCLUDED.pispi_alias ELSE financial.renter_payment_preferences.pispi_alias END,
    updated_at  = EXCLUDED.updated_at;
