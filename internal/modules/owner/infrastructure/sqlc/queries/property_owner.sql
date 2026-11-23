-- Owner property_owners — static CRUD (sqlc). owner.property_owners is RLS-forced;
-- the querier is bound to database.RunInTenantTx. ownership_percentage is numeric
-- (mapped to/from float64 in Go via pgconv). Soft-delete = is_active=false.

-- name: GetPropertyOwnerByID :one
SELECT id, tenant_id, created_by, updated_by, created_at, updated_at,
       owner_id, property_id, ownership_type, ownership_percentage, start_date,
       is_primary, is_active, notes
FROM owner.property_owners
WHERE id = $1;

-- name: GetPropertyOwnerByPropertyAndOwner :one
SELECT id, tenant_id, created_by, updated_by, created_at, updated_at,
       owner_id, property_id, ownership_type, ownership_percentage, start_date,
       is_primary, is_active, notes
FROM owner.property_owners
WHERE property_id = $1 AND owner_id = $2 AND is_active = true;

-- name: ListPropertyOwnersByProperty :many
SELECT id, tenant_id, created_by, updated_by, created_at, updated_at,
       owner_id, property_id, ownership_type, ownership_percentage, start_date,
       is_primary, is_active, notes
FROM owner.property_owners
WHERE property_id = $1 AND is_active = true
ORDER BY ownership_percentage DESC;

-- name: ListPropertyOwnersByOwner :many
SELECT id, tenant_id, created_by, updated_by, created_at, updated_at,
       owner_id, property_id, ownership_type, ownership_percentage, start_date,
       is_primary, is_active, notes
FROM owner.property_owners
WHERE owner_id = $1 AND is_active = true
ORDER BY created_at DESC;

-- name: CreatePropertyOwner :exec
INSERT INTO owner.property_owners (
    id, tenant_id, created_by, updated_by, created_at, updated_at,
    owner_id, property_id, ownership_type, ownership_percentage,
    start_date, is_primary, is_active, notes
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14);

-- name: UpdatePropertyOwner :exec
UPDATE owner.property_owners SET
    updated_by = $2, updated_at = $3, owner_id = $4, property_id = $5,
    ownership_type = $6, ownership_percentage = $7, start_date = $8,
    is_primary = $9, is_active = $10, notes = $11
WHERE id = $1;

-- name: SoftDeletePropertyOwner :exec
UPDATE owner.property_owners SET is_active = false, updated_at = now() WHERE id = $1;

-- name: SumActiveOwnershipPercentage :one
SELECT COALESCE(SUM(ownership_percentage), 0)::numeric AS total
FROM owner.property_owners
WHERE property_id = $1 AND is_active = true;
