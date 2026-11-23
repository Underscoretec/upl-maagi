-- EntitlementService queries (plans/RBAC S3). Bound only to a tx from
-- database.RunInTenantTx (SET LOCAL ROLE + app.current_tenant_id), so app.current_tenant()
-- resolves to the request tenant and RLS on storage.tenant_storage_usage is enforced.

-- name: ModuleEnabled :one
-- Whether a module is enabled for the current tenant's plan (absent row = disabled).
SELECT COALESCE((
    SELECT pm.enabled
    FROM config.plan_modules pm
    JOIN tenant.organizations o ON o.plan_code = pm.plan_code
    WHERE o.id = app.current_tenant() AND pm.module_code = $1
), false)::boolean;

-- name: GetQuotaLimit :one
-- The plan's cap for a quota key (NULL = unlimited; no row = unlimited, ErrNoRows).
SELECT q.limit_value
FROM config.plan_quotas q
JOIN tenant.organizations o ON o.plan_code = q.plan_code
WHERE o.id = app.current_tenant() AND q.quota_key = $1;

-- name: EnsureStorageUsageRow :exec
INSERT INTO storage.tenant_storage_usage (tenant_id, used_bytes)
VALUES (app.current_tenant(), 0)
ON CONFLICT (tenant_id) DO NOTHING;

-- name: ReserveStorage :execrows
-- Atomic reserve: the check-and-increment is one row-locked statement, so concurrent
-- reservations can never exceed the cap. 0 rows affected => would exceed. NULL cap = unlimited.
UPDATE storage.tenant_storage_usage u
SET used_bytes = u.used_bytes + $1, updated_at = now()
FROM tenant.organizations o
LEFT JOIN config.plan_quotas q
  ON q.plan_code = o.plan_code AND q.quota_key = 'storage_bytes'
WHERE u.tenant_id = app.current_tenant()
  AND o.id = app.current_tenant()
  AND (q.limit_value IS NULL OR u.used_bytes + $1 <= q.limit_value);

-- name: ReleaseStorage :exec
UPDATE storage.tenant_storage_usage
SET used_bytes = GREATEST(used_bytes - $1, 0), updated_at = now()
WHERE tenant_id = app.current_tenant();

-- name: GetStorageUsed :one
SELECT COALESCE((
    SELECT used_bytes FROM storage.tenant_storage_usage WHERE tenant_id = app.current_tenant()
), 0)::bigint;

-- name: ReconcileStorageUsage :exec
-- Safety-net: recompute the current tenant's used_bytes from the authoritative
-- storage.files rows (RLS-scoped to app.current_tenant() in the tenant tx), truing up
-- any drift from a lost reserve/release. Zeroes the counter when no live files remain.
UPDATE storage.tenant_storage_usage
SET used_bytes = COALESCE((
        SELECT SUM(f.file_size) FROM storage.files f WHERE f.file_status <> 'deleted'
    ), 0),
    updated_at = now()
WHERE tenant_id = app.current_tenant();
