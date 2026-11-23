-- Role-template catalog reads (plans/RBAC S4). The DB source of truth for the
-- per-(template_type, plan_type) role templates that provisioning materialises, replacing the
-- configs/roles/*.yaml disk files. All tables are GLOBAL reference data in the `config` schema
-- (no tenant_id, SELECT granted to app_user); the querier is bound to whatever pgx tx the caller
-- supplies (reading global config.* inside a tenant tx is fine — no RLS on these tables).

-- name: GetRoleTemplateCatalog :one
SELECT id, template_type, plan_type, name, description, version, is_active
FROM config.role_template_catalog
WHERE template_type = $1 AND plan_type = $2 AND is_active;

-- name: ListRoleTemplateRoles :many
SELECT id, catalog_id, slug, name, description, category, ui_profile,
       organization_level, department, is_system_role, metadata
FROM config.role_template_roles
WHERE catalog_id = $1
ORDER BY slug;

-- name: ListRoleTemplateRolePermissions :many
SELECT rtp.role_template_role_id, rtp.permission_slug, rtp.denied
FROM config.role_template_role_permissions rtp
JOIN config.role_template_roles r ON r.id = rtp.role_template_role_id
WHERE r.catalog_id = $1
ORDER BY rtp.permission_slug;

-- name: ListRoleTemplateAssignments :many
SELECT catalog_id, assignment_key, role_slug
FROM config.role_template_assignments
WHERE catalog_id = $1
ORDER BY assignment_key;

-- name: CountActiveRoleTemplateCatalogs :one
SELECT COUNT(*) FROM config.role_template_catalog WHERE is_active;
