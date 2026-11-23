-- sales.transactions — FORCE row-level security. Every query is bound to a tx
-- from database.InTenantTx. Mirrors SalesTransactionRepository. commission_rate
-- (numeric) comes back as pgtype.Numeric; the mapper converts to/from float64.

-- name: CreateSalesTransaction :exec
INSERT INTO sales.transactions (
    id, tenant_id, listing_id, offer_id, engagement_id,
    sale_price, commission_amount, commission_rate, status,
    buyer_name, buyer_id, seller_id, closing_date, completed_at, notes,
    created_by, updated_by, created_at, updated_at, version
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9,
    $10, $11, $12, $13, $14, $15,
    $16, $17, $18, $19, $20
);

-- name: UpdateSalesTransaction :execrows
-- Full rewrite of the mutable columns (immutable: id, tenant_id, created_by,
-- created_at).
UPDATE sales.transactions SET
    listing_id = $2,
    offer_id = $3,
    engagement_id = $4,
    sale_price = $5,
    commission_amount = $6,
    commission_rate = $7,
    status = $8,
    buyer_name = $9,
    buyer_id = $10,
    seller_id = $11,
    closing_date = $12,
    completed_at = $13,
    notes = $14,
    updated_by = $15,
    updated_at = $16,
    version = $17
WHERE id = $1;

-- name: GetSalesTransactionByID :one
SELECT * FROM sales.transactions
WHERE id = $1 AND tenant_id = $2
LIMIT 1;

-- name: GetSalesTransactionByListing :one
SELECT * FROM sales.transactions
WHERE listing_id = $1 AND tenant_id = $2
LIMIT 1;

-- name: GetSalesTransactionByOffer :one
SELECT * FROM sales.transactions
WHERE offer_id = $1 AND tenant_id = $2
LIMIT 1;

-- name: ListSalesTransactionsByEngagement :many
SELECT * FROM sales.transactions
WHERE engagement_id = $1 AND tenant_id = $2
ORDER BY created_at DESC;

-- name: ListCompletedSalesTransactions :many
SELECT * FROM sales.transactions
WHERE tenant_id = $1 AND status = 'completed'
ORDER BY completed_at DESC
LIMIT $2 OFFSET $3;

-- name: CountCompletedSalesTransactions :one
SELECT count(*) FROM sales.transactions
WHERE tenant_id = $1 AND status = 'completed';

-- name: ListSalesTransactions :many
SELECT * FROM sales.transactions
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('listing_id')::uuid IS NULL OR listing_id = sqlc.narg('listing_id'))
  AND (sqlc.narg('engagement_id')::uuid IS NULL OR engagement_id = sqlc.narg('engagement_id'))
  AND (sqlc.narg('buyer_id')::uuid IS NULL OR buyer_id = sqlc.narg('buyer_id'))
  AND (sqlc.narg('seller_id')::uuid IS NULL OR seller_id = sqlc.narg('seller_id'))
  AND (sqlc.narg('start_date')::timestamptz IS NULL OR completed_at >= sqlc.narg('start_date'))
  AND (sqlc.narg('end_date')::timestamptz IS NULL OR completed_at <= sqlc.narg('end_date'))
ORDER BY created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountSalesTransactions :one
SELECT count(*) FROM sales.transactions
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('listing_id')::uuid IS NULL OR listing_id = sqlc.narg('listing_id'))
  AND (sqlc.narg('engagement_id')::uuid IS NULL OR engagement_id = sqlc.narg('engagement_id'))
  AND (sqlc.narg('buyer_id')::uuid IS NULL OR buyer_id = sqlc.narg('buyer_id'))
  AND (sqlc.narg('seller_id')::uuid IS NULL OR seller_id = sqlc.narg('seller_id'))
  AND (sqlc.narg('start_date')::timestamptz IS NULL OR completed_at >= sqlc.narg('start_date'))
  AND (sqlc.narg('end_date')::timestamptz IS NULL OR completed_at <= sqlc.narg('end_date'));

-- name: DeleteSalesTransaction :execrows
DELETE FROM sales.transactions
WHERE id = $1 AND tenant_id = $2;

-- name: SumSalesTransactionCommissions :one
SELECT COALESCE(SUM((commission_amount->>'amount')::numeric), 0)::double precision AS total
FROM sales.transactions
WHERE tenant_id = $1 AND status = 'completed' AND completed_at BETWEEN $2 AND $3;
