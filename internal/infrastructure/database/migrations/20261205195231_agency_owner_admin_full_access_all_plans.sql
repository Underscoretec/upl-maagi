-- Migration: agency owner and agency admin have full access in every plan
-- Purpose: the Enterprise role template gave agency_owner and agency_admin the
--   full-access permission (*:*); the Starter and Professional templates did
--   not, and listed resource wildcards (users:*, invoices:*, …) that are not in
--   the permission catalogue and so were never granted. An owner or admin of a
--   Starter or Professional agency was refused every route their explicit
--   grants did not cover, owner statements among them (agency_financials:view).
--   The plan limits an agency's features (plan modules), not its admin's rights.
--   1. The role template catalog is seeded once (role_catalog.json changes do
--      not reach an existing database): add *:* to agency_owner and
--      agency_admin in every catalog.
--   2. Grant *:* to the agency_owner and agency_admin roles of every existing
--      agency. The system tenant (the platform's own organisation, id
--      00000000-0000-0000-0000-000000000001; its is_system_tenant flag is not
--      always set) is not an agency, and its roles are left as they are.
-- Date: 2026-12-05
-- Idempotent, migration_role-runnable (migration_role bypasses RLS, so the
-- grant covers every agency). A fresh database has an empty catalog here; the
-- seeder then inserts the corrected role_catalog.json.

-- +goose Up
-- +goose StatementBegin
INSERT INTO config.role_template_role_permissions (role_template_role_id, permission_slug, denied)
SELECT r.id, '*:*', false
FROM config.role_template_roles r
WHERE r.slug IN ('agency_owner', 'agency_admin')
ON CONFLICT (role_template_role_id, permission_slug) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO identity.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM identity.roles r
JOIN tenant.organizations o ON o.id = r.tenant_id
JOIN identity.permissions p ON p.slug = '*:*'
WHERE r.slug IN ('agency_owner', 'agency_admin')
  AND NOT o.is_system_tenant
  AND o.id <> '00000000-0000-0000-0000-000000000001'::uuid
  AND o.deleted_at IS NULL
ON CONFLICT (role_id, permission_id) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- Not reversed: removing *:* would also remove it from Enterprise agencies,
-- which always had it, and lock owners and admins out of their agency.
