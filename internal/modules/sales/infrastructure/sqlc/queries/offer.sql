-- sales.offers — FORCE row-level security. Every query is bound to a tx from
-- database.InTenantTx (SET LOCAL ROLE + app.current_tenant_id), so RLS scopes
-- every row exactly like the retired raw-pgx path. Mirrors SalesOfferRepository.

-- name: CreateSalesOffer :exec
INSERT INTO sales.offers (
    id, tenant_id, listing_id, engagement_id, buyer_name, buyer_phone, buyer_email, buyer_id,
    offer_amount, status, conditions, cash_offer, financing_type, down_payment, counter_amount,
    submitted_at, expires_at, responded_at, agent_notes,
    created_by, updated_by, created_at, updated_at, version
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8,
    $9, $10, $11, $12, $13, $14, $15,
    $16, $17, $18, $19,
    $20, $21, $22, $23, $24
);

-- name: UpdateSalesOffer :execrows
-- Full rewrite of the mutable columns (immutable: id, tenant_id, created_by,
-- created_at), matching the retired repo's load-modify-save Update.
UPDATE sales.offers SET
    listing_id = $2,
    engagement_id = $3,
    buyer_name = $4,
    buyer_phone = $5,
    buyer_email = $6,
    buyer_id = $7,
    offer_amount = $8,
    status = $9,
    conditions = $10,
    cash_offer = $11,
    financing_type = $12,
    down_payment = $13,
    counter_amount = $14,
    submitted_at = $15,
    expires_at = $16,
    responded_at = $17,
    agent_notes = $18,
    updated_by = $19,
    updated_at = $20,
    version = $21
WHERE id = $1;

-- name: GetSalesOfferByID :one
SELECT * FROM sales.offers
WHERE id = $1 AND tenant_id = $2
LIMIT 1;

-- name: ListSalesOffersByListing :many
SELECT * FROM sales.offers
WHERE listing_id = $1 AND tenant_id = $2
ORDER BY created_at DESC;

-- name: ListSalesOffersByEngagement :many
SELECT * FROM sales.offers
WHERE engagement_id = $1 AND tenant_id = $2
ORDER BY created_at DESC;

-- name: ListPendingSalesOffers :many
SELECT * FROM sales.offers
WHERE listing_id = $1 AND tenant_id = $2 AND status = 'pending'
ORDER BY created_at DESC;

-- name: GetAcceptedSalesOffer :one
SELECT * FROM sales.offers
WHERE listing_id = $1 AND tenant_id = $2 AND status = 'accepted'
LIMIT 1;

-- name: ListSalesOffers :many
-- MinAmount/MaxAmount are intentionally NOT filtered here: the amount lives in
-- the offer_amount jsonb and the retired repo also skipped these.
SELECT * FROM sales.offers
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('listing_id')::uuid IS NULL OR listing_id = sqlc.narg('listing_id'))
  AND (sqlc.narg('engagement_id')::uuid IS NULL OR engagement_id = sqlc.narg('engagement_id'))
  AND (sqlc.narg('buyer_id')::uuid IS NULL OR buyer_id = sqlc.narg('buyer_id'))
  AND (sqlc.narg('cash_offer')::boolean IS NULL OR cash_offer = sqlc.narg('cash_offer'))
ORDER BY created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountSalesOffers :one
SELECT count(*) FROM sales.offers
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('listing_id')::uuid IS NULL OR listing_id = sqlc.narg('listing_id'))
  AND (sqlc.narg('engagement_id')::uuid IS NULL OR engagement_id = sqlc.narg('engagement_id'))
  AND (sqlc.narg('buyer_id')::uuid IS NULL OR buyer_id = sqlc.narg('buyer_id'))
  AND (sqlc.narg('cash_offer')::boolean IS NULL OR cash_offer = sqlc.narg('cash_offer'));

-- name: DeleteSalesOffer :execrows
DELETE FROM sales.offers
WHERE id = $1 AND tenant_id = $2;
