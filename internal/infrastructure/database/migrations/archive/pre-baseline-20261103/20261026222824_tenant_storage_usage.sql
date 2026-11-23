-- Migration: per-tenant storage usage counter (plans/RBAC S3)
-- Purpose: Step S3 of docs/implementation/subscription-plans-rbac/IMPLEMENTATION-PLAN-AND-TRACKER.md
--   (design: S3-entitlement-storage-design.md). The EntitlementService enforces the per-plan
--   storage_bytes cap via a TRACKED used_bytes counter + an atomic single-statement reserve
--   (race-free), rather than summing S3 per upload. This table is that counter (one row per tenant).
--   Lives in the `files` schema today; moves to `storage` with the files->storage rename (S5).
-- Date: 2026-10-26
--
-- Tenant-scoped -> forced RLS (app.current_tenant()), mirroring files.files. Backfilled from the
-- current live file sizes so the counter starts accurate. Idempotent; migration_role-runnable.

-- +goose Up
CREATE TABLE IF NOT EXISTS files.tenant_storage_usage (
    tenant_id  uuid PRIMARY KEY REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    used_bytes bigint NOT NULL DEFAULT 0 CHECK (used_bytes >= 0),
    updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE files.tenant_storage_usage ENABLE ROW LEVEL SECURITY;
ALTER TABLE files.tenant_storage_usage FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON files.tenant_storage_usage;
CREATE POLICY tenant_isolation ON files.tenant_storage_usage
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());

GRANT SELECT, INSERT, UPDATE, DELETE ON files.tenant_storage_usage TO app_user;

-- Backfill from live (non-deleted) files so the counter reflects real usage at cutover.
INSERT INTO files.tenant_storage_usage (tenant_id, used_bytes)
SELECT f.tenant_id, COALESCE(SUM(f.file_size), 0)
FROM files.files f
WHERE f.file_status <> 'deleted'
GROUP BY f.tenant_id
ON CONFLICT (tenant_id) DO UPDATE SET used_bytes = EXCLUDED.used_bytes, updated_at = now();

-- +goose Down
DROP TABLE IF EXISTS files.tenant_storage_usage;
