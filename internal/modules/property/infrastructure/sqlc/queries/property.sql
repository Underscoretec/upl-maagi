-- property.properties — FORCE RLS; bound via propertysqlc.NewQuerier to an
-- InTenantTx pgx tx on the pilot pool. sqlc is used for the wide (66-column) row
-- scan (safer than a hand-scanner); dynamic search / preloads / aggregates stay
-- hand-rolled in property_repository.go. Enum columns are cast to ::text in
-- predicates so plain-string params bind (and work under the AutoMigrate test
-- schema where they are varchar). Property has NO soft-delete.

-- name: GetPropertyByID :many
SELECT * FROM property.properties WHERE id = $1 LIMIT 1;

-- name: GetPropertyByIDTenant :many
SELECT * FROM property.properties WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: GetPropertyByCode :many
SELECT * FROM property.properties WHERE UPPER(property_code) = UPPER($1) LIMIT 1;

-- name: CountPropertyCode :one
SELECT count(*) FROM property.properties WHERE UPPER(property_code) = UPPER($1);

-- name: FindPropertiesByOwner :many
SELECT * FROM property.properties
WHERE owner_id = $1 AND tenant_id = $2
ORDER BY created_at DESC
LIMIT NULLIF($3, 0) OFFSET $4;

-- name: CountPropertiesByOwner :one
SELECT count(*) FROM property.properties WHERE owner_id = $1 AND tenant_id = $2;

-- name: FindPropertyIDsByManager :many
-- Portfolio scoping anchor for Home/My Work (Phase 3,
-- docs/proposals/agency/home-and-leasing/home-and-leasing-consolidation-proposal.md §2):
-- the set of properties a manager oversees.
SELECT id FROM property.properties WHERE manager_id = $1 AND tenant_id = $2;

-- name: FindPropertiesByTenant :many
SELECT * FROM property.properties
WHERE tenant_id = $1
ORDER BY created_at DESC
LIMIT NULLIF($2, 0) OFFSET $3;

-- name: CountPropertiesByTenant :one
SELECT count(*) FROM property.properties WHERE tenant_id = $1;

-- name: FindPropertiesByStatus :many
SELECT * FROM property.properties
WHERE property_status::text = $1 AND tenant_id = $2
ORDER BY created_at DESC
LIMIT NULLIF($3, 0) OFFSET $4;

-- name: CountPropertiesByStatus :one
SELECT count(*) FROM property.properties WHERE property_status::text = $1 AND tenant_id = $2;

-- name: FindPropertiesByType :many
SELECT * FROM property.properties
WHERE property_type::text = $1 AND tenant_id = $2
ORDER BY created_at DESC
LIMIT NULLIF($3, 0) OFFSET $4;

-- name: CountPropertiesByType :one
SELECT count(*) FROM property.properties WHERE property_type::text = $1 AND tenant_id = $2;

-- name: FindPropertiesByTenantPrefix :many
SELECT * FROM property.properties
WHERE tenant_id = $1 AND property_code LIKE $2
ORDER BY created_at DESC
LIMIT NULLIF($3, 0) OFFSET $4;

-- name: CountPropertiesByTenantPrefix :one
SELECT count(*) FROM property.properties WHERE tenant_id = $1 AND property_code LIKE $2;
