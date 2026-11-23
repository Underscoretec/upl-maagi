-- Migration: Seed tenant:bulk_import global permission
-- Purpose: Bug #461 Step C — replace LeaseHandler.hasBulkImportSlug allowlist
--          with a real RBAC permission check. The allowlist was a known hack
--          (TODO at lease_handler.go:390-392) that gated bulk-import access
--          on role slug names rather than role permissions, causing the
--          half-broken state for AGIRE Group DEMO (bulk import worked, but
--          permission-checked features failed).
--
--          This migration adds the global tenant:bulk_import permission row
--          to user_management.permissions so role templates can grant it via
--          the standard RBAC path. The companion YAML changes
--          (configs/roles/real-estate-{enterprise,professional,starter}.yaml)
--          add this slug to agency_owner and agency_admin roles. Existing
--          tenants pick it up the next time RoleTemplateService runs against
--          them (idempotent re-attach via Bug #461 Step B4).
-- Date: 2026-05-12

-- +goose Up
-- +goose StatementBegin

INSERT INTO user_management.permissions (id, name, slug, description, category, scope, tenant_id, created_at, updated_at)
VALUES (
    gen_random_uuid(),
    'Tenant Bulk Import',
    'tenant:bulk_import',
    'Perform bulk-import operations against tenant-scoped resources (renters, leases, payments, properties).',
    'system_admin',
    'tenant',
    NULL,
    NOW(),
    NOW()
)
ON CONFLICT (slug) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Conservative down: do not delete the permission row (other systems may
-- already reference it). If you truly need to remove it, do so manually
-- after verifying no role_permissions rows still depend on it.
SELECT 1;
-- +goose StatementEnd
