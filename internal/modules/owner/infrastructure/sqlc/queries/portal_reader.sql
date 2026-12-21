-- Cross-schema portal reads for OwnerPortalService (sqlc). Bound via InTenantTx so
-- the tenant RLS GUC is set (tenant.organizations + identity.* are RLS-fenced).

-- name: GetTenantAdminUserID :one
SELECT admin_user_id FROM tenant.organizations WHERE id = $1;

-- name: FindActiveAdminUser :one
SELECT u.id
FROM identity.users u
JOIN identity.user_roles ur ON u.id = ur.user_id
JOIN identity.roles r ON ur.role_id = r.id
WHERE u.tenant_id = $1
  AND (r.name ILIKE '%admin%' OR r.slug ILIKE '%admin%')
  AND u.status = 'active'
LIMIT 1;

-- name: ListOwnerPortalEngagements :many
-- The owner's engagements with the agency (rental, sales and tax), newest first, for the owner portal.
-- Drafts are the agency's work in progress and are left out. Optional filters: engagement_type and status.
SELECT e.id,
       e.engagement_type,
       e.status,
       COALESCE(e.start_date, e.created_at::date)::date AS start_date,
       e.end_date,
       COALESCE(NULLIF(e.commission_type, ''), 'percent')::text AS fee_type,
       COALESCE(CASE WHEN e.commission_type = 'fixed' THEN e.commission_amount ELSE e.commission_rate END, 0)::float8 AS fee_value,
       e.property_id,
       COALESCE(p.title, '')::text AS property_title,
       COALESCE(e.reference, '')::text AS reference,
       e.created_at,
       e.updated_at
FROM engagement.engagements e
LEFT JOIN property.properties p ON p.id = e.property_id AND p.tenant_id = e.tenant_id
WHERE e.tenant_id = sqlc.arg('tenant_id')
  AND e.owner_id = sqlc.arg('owner_id')
  AND e.status <> 'draft'
  AND (sqlc.narg('engagement_type')::text IS NULL OR e.engagement_type = sqlc.narg('engagement_type')::text)
  AND (sqlc.narg('status')::text IS NULL OR e.status = sqlc.narg('status')::text)
ORDER BY COALESCE(e.start_date, e.created_at::date) DESC, e.created_at DESC;
