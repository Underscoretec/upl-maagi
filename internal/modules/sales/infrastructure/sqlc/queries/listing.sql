-- sales.listings — FORCE row-level security. Every query is bound to a tx from
-- database.InTenantTx. Mirrors SalesListingRepository. numeric columns
-- (commission_rate, area_sqm) come back as pgtype.Numeric; the mapper converts
-- them to/from float64.

-- name: CreateSalesListing :exec
INSERT INTO sales.listings (
    id, tenant_id, property_id, engagement_id, listing_type, status, title, description,
    asking_price, minimum_offer, commission_rate, commission_type,
    bedrooms, bathrooms, area_sqm, year_built,
    features, photos, published, published_at,
    contact_info, viewing_rules, marketing_channels, featured_until,
    view_count, inquiry_count, viewing_count,
    created_by, updated_by, created_at, updated_at, version
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8,
    $9, $10, $11, $12,
    $13, $14, $15, $16,
    $17, $18, $19, $20,
    $21, $22, $23, $24,
    $25, $26, $27,
    $28, $29, $30, $31, $32
);

-- name: UpdateSalesListing :execrows
-- Full rewrite of the mutable columns (immutable: id, tenant_id, created_by,
-- created_at).
UPDATE sales.listings SET
    property_id = $2,
    engagement_id = $3,
    listing_type = $4,
    status = $5,
    title = $6,
    description = $7,
    asking_price = $8,
    minimum_offer = $9,
    commission_rate = $10,
    commission_type = $11,
    bedrooms = $12,
    bathrooms = $13,
    area_sqm = $14,
    year_built = $15,
    features = $16,
    photos = $17,
    published = $18,
    published_at = $19,
    contact_info = $20,
    viewing_rules = $21,
    marketing_channels = $22,
    featured_until = $23,
    view_count = $24,
    inquiry_count = $25,
    viewing_count = $26,
    updated_by = $27,
    updated_at = $28,
    version = $29
WHERE id = $1;

-- name: GetSalesListingByID :one
SELECT * FROM sales.listings
WHERE id = $1 AND tenant_id = $2
LIMIT 1;

-- name: ListSalesListingsByEngagement :many
SELECT * FROM sales.listings
WHERE engagement_id = $1 AND tenant_id = $2
ORDER BY created_at DESC;

-- name: ListSalesListingsByProperty :many
SELECT * FROM sales.listings
WHERE property_id = $1 AND tenant_id = $2
ORDER BY created_at DESC;

-- name: ListActiveSalesListings :many
SELECT * FROM sales.listings
WHERE tenant_id = $1 AND status = 'active' AND published = true
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountActiveSalesListings :one
SELECT count(*) FROM sales.listings
WHERE tenant_id = $1 AND status = 'active' AND published = true;

-- name: ListSalesListings :many
-- MinPrice/MaxPrice are intentionally NOT filtered here: the price lives in the
-- asking_price jsonb and the retired repo also skipped these.
SELECT * FROM sales.listings
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('engagement_id')::uuid IS NULL OR engagement_id = sqlc.narg('engagement_id'))
  AND (sqlc.narg('published')::boolean IS NULL OR published = sqlc.narg('published'))
  AND (sqlc.narg('bedrooms')::integer IS NULL OR bedrooms >= sqlc.narg('bedrooms'))
  AND (sqlc.narg('bathrooms')::integer IS NULL OR bathrooms >= sqlc.narg('bathrooms'))
ORDER BY created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountSalesListings :one
SELECT count(*) FROM sales.listings
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR property_id = sqlc.narg('property_id'))
  AND (sqlc.narg('engagement_id')::uuid IS NULL OR engagement_id = sqlc.narg('engagement_id'))
  AND (sqlc.narg('published')::boolean IS NULL OR published = sqlc.narg('published'))
  AND (sqlc.narg('bedrooms')::integer IS NULL OR bedrooms >= sqlc.narg('bedrooms'))
  AND (sqlc.narg('bathrooms')::integer IS NULL OR bathrooms >= sqlc.narg('bathrooms'));

-- name: DeleteSalesListing :execrows
DELETE FROM sales.listings
WHERE id = $1 AND tenant_id = $2;
