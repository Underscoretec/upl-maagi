-- Migration: tax:manage permission (changing tax data)
-- Purpose: every /api/v1/tax/* route, writes included, was gated on tax:view, so any role that
--   could see the tax screens could also create, change and delete owner tax accounts,
--   declarations, payments and legal proceedings. Writes now require tax:manage; reads keep
--   tax:view. Per the financial access matrix (Tax = full for owner, admin, finance manager and
--   accountant, view for the others), tax:manage is granted to every existing agency_owner,
--   agency_admin, finance_manager and accountant role, per tenant and in the role-template catalog (seed-once, so existing
--   catalogs need it here; fresh catalogs get it from role_catalog.json). The reference seeder
--   also upserts the catalog permission from permissions.json.
--   agency_owner and agency_admin already hold *:*; the explicit grant keeps tax:manage when
--   agency_admin's temporary *:* is narrowed.
-- Date: 2026-12-13
-- Pure DML, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
INSERT INTO identity.permissions (name, slug, description, category, scope)
VALUES ('Manage Tax', 'tax:manage',
        'Change tax data: owner tax accounts, declarations, payments and legal proceedings',
        'tax', 'tenant')
ON CONFLICT (slug) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO identity.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM identity.roles r
CROSS JOIN identity.permissions p
WHERE r.slug IN ('agency_owner', 'agency_admin', 'finance_manager', 'accountant') AND p.slug = 'tax:manage'
ON CONFLICT (role_id, permission_id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO config.role_template_role_permissions (role_template_role_id, permission_slug, denied)
SELECT rr.id, 'tax:manage', false
FROM config.role_template_roles rr
WHERE rr.slug IN ('agency_owner', 'agency_admin', 'finance_manager', 'accountant')
ON CONFLICT (role_template_role_id, permission_slug) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
