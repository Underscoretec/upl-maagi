-- sales.viewings — FORCE row-level security. Every query is bound to a tx from
-- database.InTenantTx. Mirrors SalesViewingRepository.

-- name: CreateSalesViewing :exec
INSERT INTO sales.viewings (
    id, tenant_id, listing_id, engagement_id, viewer_name, viewer_phone, viewer_email, viewer_id,
    scheduled_at, duration_minutes, viewing_type, status, feedback, rating, agent_notes,
    created_by, updated_by, created_at, updated_at, version
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8,
    $9, $10, $11, $12, $13, $14, $15,
    $16, $17, $18, $19, $20
);

-- name: UpdateSalesViewing :execrows
-- Full rewrite of the mutable columns (immutable: id, tenant_id, created_by,
-- created_at).
UPDATE sales.viewings SET
    listing_id = $2,
    engagement_id = $3,
    viewer_name = $4,
    viewer_phone = $5,
    viewer_email = $6,
    viewer_id = $7,
    scheduled_at = $8,
    duration_minutes = $9,
    viewing_type = $10,
    status = $11,
    feedback = $12,
    rating = $13,
    agent_notes = $14,
    updated_by = $15,
    updated_at = $16,
    version = $17
WHERE id = $1;

-- name: GetSalesViewingByID :one
SELECT * FROM sales.viewings
WHERE id = $1 AND tenant_id = $2
LIMIT 1;

-- name: ListSalesViewingsByListing :many
SELECT * FROM sales.viewings
WHERE listing_id = $1 AND tenant_id = $2
ORDER BY scheduled_at DESC;

-- name: ListSalesViewingsByEngagement :many
SELECT * FROM sales.viewings
WHERE engagement_id = $1 AND tenant_id = $2
ORDER BY scheduled_at DESC;

-- name: ListUpcomingSalesViewings :many
SELECT * FROM sales.viewings
WHERE listing_id = $1 AND tenant_id = $2 AND scheduled_at > $3
  AND status IN ('scheduled', 'confirmed')
ORDER BY scheduled_at ASC;

-- name: ListSalesViewingsByDateRange :many
SELECT * FROM sales.viewings
WHERE tenant_id = $1 AND scheduled_at BETWEEN $2 AND $3
ORDER BY scheduled_at ASC;

-- name: ListSalesViewings :many
SELECT * FROM sales.viewings
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('viewing_type')::text IS NULL OR viewing_type = sqlc.narg('viewing_type'))
  AND (sqlc.narg('listing_id')::uuid IS NULL OR listing_id = sqlc.narg('listing_id'))
  AND (sqlc.narg('engagement_id')::uuid IS NULL OR engagement_id = sqlc.narg('engagement_id'))
  AND (sqlc.narg('viewer_id')::uuid IS NULL OR viewer_id = sqlc.narg('viewer_id'))
  AND (sqlc.narg('start_date')::timestamptz IS NULL OR scheduled_at >= sqlc.narg('start_date'))
  AND (sqlc.narg('end_date')::timestamptz IS NULL OR scheduled_at <= sqlc.narg('end_date'))
ORDER BY scheduled_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountSalesViewings :one
SELECT count(*) FROM sales.viewings
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('viewing_type')::text IS NULL OR viewing_type = sqlc.narg('viewing_type'))
  AND (sqlc.narg('listing_id')::uuid IS NULL OR listing_id = sqlc.narg('listing_id'))
  AND (sqlc.narg('engagement_id')::uuid IS NULL OR engagement_id = sqlc.narg('engagement_id'))
  AND (sqlc.narg('viewer_id')::uuid IS NULL OR viewer_id = sqlc.narg('viewer_id'))
  AND (sqlc.narg('start_date')::timestamptz IS NULL OR scheduled_at >= sqlc.narg('start_date'))
  AND (sqlc.narg('end_date')::timestamptz IS NULL OR scheduled_at <= sqlc.narg('end_date'));

-- name: DeleteSalesViewing :execrows
DELETE FROM sales.viewings
WHERE id = $1 AND tenant_id = $2;
