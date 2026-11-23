-- tenant.organizations.lease_numbering_confirmed — tenant-level flag read/written
-- by LeaseNumberingConfirmationStore. Cross-schema on purpose (keeps the numbering
-- service driver-free). tenant.organizations is FORCE RLS with tenant_isolation
-- (id = app.current_tenant()), so these run inside runInTenantTx(tenantID) which
-- sets the app.current_tenant_id GUC.

-- name: GetLeaseNumberingConfirmed :one
SELECT COALESCE(lease_numbering_confirmed, false)::boolean
FROM tenant.organizations
WHERE id = $1;

-- name: SetLeaseNumberingConfirmed :exec
UPDATE tenant.organizations
SET lease_numbering_confirmed = $2
WHERE id = $1;
