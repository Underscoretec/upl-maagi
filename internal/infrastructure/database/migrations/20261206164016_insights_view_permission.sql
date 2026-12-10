-- Migration: insights:view permission (the Insights menu)
-- Purpose: the Insights menu (portfolio and financial performance, reports) gets its own
--   permission instead of agency_financials:view, which also guards the statements that
--   operational roles (collections agent, agency manager, office manager, legal manager)
--   need every day. Inserts the catalog permission (the reference seeder also upserts it
--   from permissions.json) and grants it to every existing agency_owner, finance_manager and
--   accountant role, per tenant and in the role-template catalog (seed-once, so existing
--   catalogs need it here; fresh catalogs get it from role_catalog.json). agency_admin sees
--   Insights only through its temporary *:*, to be removed before go-live.
-- Date: 2026-12-06
-- Pure DML, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
INSERT INTO identity.permissions (name, slug, description, category, scope)
VALUES ('View Insights', 'insights:view',
        'See the Insights menu: portfolio and financial performance, reports',
        'financial', 'tenant')
ON CONFLICT (slug) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO identity.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM identity.roles r
CROSS JOIN identity.permissions p
WHERE r.slug IN ('agency_owner', 'finance_manager', 'accountant') AND p.slug = 'insights:view'
ON CONFLICT (role_id, permission_id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO config.role_template_role_permissions (role_template_role_id, permission_slug, denied)
SELECT rr.id, 'insights:view', false
FROM config.role_template_roles rr
WHERE rr.slug IN ('agency_owner', 'finance_manager', 'accountant')
ON CONFLICT (role_template_role_id, permission_slug) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
