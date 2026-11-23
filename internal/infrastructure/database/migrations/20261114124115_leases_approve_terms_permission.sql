-- Migration: leases:approve_terms permission (agency-owner sign-off on proforma / lease terms)
-- Purpose: a proforma (or direct lease) whose terms differ from the agency defaults needs the agency
--   owner's approval (approvals.lease_terms.mode = any_change). The approve / reject endpoint is gated on
--   this permission. Inserts the catalog permission (the reference seeder also upserts it from
--   permissions.json) and grants it to every existing agency_owner role — per tenant and in the
--   role-template catalog (seed-once, so existing catalogs need it here; fresh catalogs get it from
--   role_catalog.json). agency_owner / agency_admin also hold *:* today; the explicit grant keeps the
--   right visible and survives the planned narrowing of the wildcard.
-- Date: 2026-11-14
-- Pure DML, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
INSERT INTO identity.permissions (name, slug, description, category, scope)
VALUES ('Approve Lease Terms', 'leases:approve_terms',
        'Approve or reject proforma / lease terms that differ from the agency defaults (agency-owner sign-off)',
        'leases', 'tenant')
ON CONFLICT (slug) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO identity.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM identity.roles r
CROSS JOIN identity.permissions p
WHERE r.slug = 'agency_owner' AND p.slug = 'leases:approve_terms'
ON CONFLICT (role_id, permission_id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO config.role_template_role_permissions (role_template_role_id, permission_slug, denied)
SELECT rr.id, 'leases:approve_terms', false
FROM config.role_template_roles rr
WHERE rr.slug = 'agency_owner'
ON CONFLICT (role_template_role_id, permission_slug) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
