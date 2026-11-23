-- identity.users — FORCE row-level security (tenant_isolation on
-- tenant_id = app.current_tenant()). Tenant reads/writes are bound to a tx from
-- database.InTenantTx (enlist-or-open) so RLS scopes every row exactly like the
-- retired GORM path; the tenant-less lookups (by-email-global, list) fall back to
-- a system tx (mirroring the ambient super/system connection the loader used).
-- Roles are loaded via the user_roles M2M join; the primary role via
-- primary_role_id. email/phone are value objects reconstructed in the mapper.
-- Mirrors UserRepositoryImpl.

-- name: CreateUser :exec
INSERT INTO identity.users (
    id, tenant_id, email, password_hash, first_name, last_name, phone, status,
    last_login_at, email_verified_at, preferred_language, metadata, version,
    created_at, updated_at, created_by, updated_by, primary_role_id, department_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8,
    $9, $10, $11, $12, $13,
    $14, $15, $16, $17, $18, $19
);

-- name: UpdateUser :execrows
-- Mirrors GORM Save with Omit("Roles","PrimaryRole"): rewrites the user columns
-- only (role associations are managed via AddRole/RemoveRoleAssociation).
UPDATE identity.users SET
    email = $2,
    password_hash = $3,
    first_name = $4,
    last_name = $5,
    phone = $6,
    status = $7,
    last_login_at = $8,
    email_verified_at = $9,
    preferred_language = $10,
    metadata = $11,
    version = $12,
    updated_at = $13,
    updated_by = $14,
    primary_role_id = $15,
    department_id = $16
WHERE id = $1;

-- name: DeleteUser :execrows
DELETE FROM identity.users WHERE id = $1;

-- name: UpdateUserLastLogin :execrows
UPDATE identity.users SET last_login_at = NOW() WHERE id = $1;

-- name: GetUserByID :many
SELECT * FROM identity.users WHERE id = $1 LIMIT 1;

-- name: GetUserByEmailTenant :many
SELECT * FROM identity.users WHERE email = $1 AND tenant_id = $2 LIMIT 1;

-- name: GetUserByEmailGlobal :many
SELECT * FROM identity.users WHERE email = $1 LIMIT 1;

-- name: ListActiveUsersByEmail :many
SELECT * FROM identity.users WHERE email = $1 AND status = 'active';

-- name: ListUsersByEmail :many
-- All users for an email across every tenant, ALL statuses. Bound only via the
-- RLS-bypass (super) repo for auth's pre-tenant-context FindAllByEmail — mirrors
-- the retired auth SuperDB `WHERE email = ?` (no tenant, no status filter).
SELECT * FROM identity.users WHERE email = $1 ORDER BY created_at;

-- name: ListUsersByTenant :many
SELECT * FROM identity.users WHERE tenant_id = $1;

-- name: ListUsersByIDs :many
SELECT * FROM identity.users WHERE id = ANY($1::uuid[]);

-- name: ListUsers :many
SELECT * FROM identity.users ORDER BY created_at LIMIT $1 OFFSET $2;

-- name: CountUsers :one
SELECT count(*) FROM identity.users;

-- name: CountAgencyStaffUsers :one
-- Agency-staff seat count for the plan "users" quota (RLS-scoped to the tenant via
-- the users table). Counts distinct users holding >=1 'agency'-category role,
-- EXCLUDING any user who holds the agency_owner role (the agency owner seat is free
-- and is never counted). External portal users (property_owner/tenant/vendor) are
-- excluded by the category filter, so this never mixes with the owner/renter/vendor
-- entity quotas.
SELECT count(*) FROM (
    SELECT u.id
    FROM identity.users u
    WHERE EXISTS (
        SELECT 1 FROM identity.user_roles ur
        JOIN identity.roles r ON r.id = ur.role_id
        WHERE ur.user_id = u.id AND r.category = 'agency'
    )
    AND NOT EXISTS (
        SELECT 1 FROM identity.user_roles ur2
        JOIN identity.roles r2 ON r2.id = ur2.role_id
        WHERE ur2.user_id = u.id AND r2.slug = 'agency_owner'
    )
) staff;

-- name: ListActiveUsersByRoleSlug :many
SELECT DISTINCT u.* FROM identity.users u
JOIN identity.user_roles ur ON u.id = ur.user_id
JOIN identity.roles r ON ur.role_id = r.id
WHERE r.slug = $1 AND u.status = 'active';

-- name: ListRolesByUserID :many
-- The user's assigned roles via the user_roles M2M (Preload("Roles") parity).
SELECT r.* FROM identity.roles r
JOIN identity.user_roles ur ON r.id = ur.role_id
WHERE ur.user_id = $1
ORDER BY r.created_at;

-- name: AddUserRole :exec
INSERT INTO identity.user_roles (user_id, role_id, assigned_at)
VALUES ($1, $2, NOW())
ON CONFLICT DO NOTHING;

-- name: RemoveUserRole :execrows
DELETE FROM identity.user_roles
WHERE user_id = $1 AND role_id = $2;
