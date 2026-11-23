-- Migration: DB-first role-template catalog (plans/RBAC S4.1)
-- Purpose: Move the role->permission TEMPLATES off the per-plan configs/roles/*.yaml disk files into a
--   DB catalog in the `config` schema, so provisioning (RoleTemplateService) reads one source of truth.
--   The catalog is keyed by (template_type, plan_type) because same-slug roles carry genuinely different
--   permission sets per plan (verified across the 3 YAMLs) — a globally-deduped shape would change access.
--   See docs/implementation/subscription-plans-rbac/S4-role-template-catalog-design.md.
-- Date: 2026-10-27
--
-- config.* are GLOBAL reference data (no tenant_id) -> NO per-tenant RLS; SELECT to app_user, writes to
-- migration_role/platform-admin. Idempotent; migration_role-runnable (owns the config schema).
-- permission_slug is string-keyed (no FK to user_management.permissions.id) to match how provisioning
-- resolves slug->id today and avoid catalog ordering constraints; a CI check validates slugs exist.

-- +goose Up
CREATE TABLE IF NOT EXISTS config.role_template_catalog (
    id            uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    template_type text NOT NULL,                              -- 'real-estate', 'property-management', ...
    plan_type     text NOT NULL REFERENCES config.plans(code) ON DELETE RESTRICT,
    name          text NOT NULL,
    description   text,
    version       int  NOT NULL DEFAULT 1,
    is_active     boolean NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (template_type, plan_type)
);

CREATE TABLE IF NOT EXISTS config.role_template_roles (
    id                 uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    catalog_id         uuid NOT NULL REFERENCES config.role_template_catalog(id) ON DELETE CASCADE,
    slug               text NOT NULL,
    name               text NOT NULL,
    description        text,
    category           text NOT NULL,                         -- system|agency|external|service (roles.category)
    ui_profile         text NOT NULL,
    organization_level int,
    department         text,
    is_system_role     boolean NOT NULL DEFAULT false,
    metadata           jsonb   NOT NULL DEFAULT '{}'::jsonb,  -- free-form features/restrictions
    UNIQUE (catalog_id, slug)
);
CREATE INDEX IF NOT EXISTS idx_role_template_roles_catalog ON config.role_template_roles(catalog_id);

CREATE TABLE IF NOT EXISTS config.role_template_role_permissions (
    role_template_role_id uuid NOT NULL REFERENCES config.role_template_roles(id) ON DELETE CASCADE,
    permission_slug       text NOT NULL,                      -- references user_management.permissions.slug
    denied                boolean NOT NULL DEFAULT false,     -- deny-override axis, parity with role_permissions
    PRIMARY KEY (role_template_role_id, permission_slug)
);

CREATE TABLE IF NOT EXISTS config.role_template_assignments (
    catalog_id     uuid NOT NULL REFERENCES config.role_template_catalog(id) ON DELETE CASCADE,
    assignment_key text NOT NULL,                             -- tenant_creator_role, default_internal_role, ...
    role_slug      text NOT NULL,
    PRIMARY KEY (catalog_id, assignment_key)
);

GRANT SELECT ON config.role_template_catalog, config.role_template_roles,
    config.role_template_role_permissions, config.role_template_assignments TO app_user;

-- +goose Down
DROP TABLE IF EXISTS config.role_template_assignments;
DROP TABLE IF EXISTS config.role_template_role_permissions;
DROP TABLE IF EXISTS config.role_template_roles;
DROP TABLE IF EXISTS config.role_template_catalog;
