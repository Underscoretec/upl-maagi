-- Migration: Scope external property_owner financial read (financial:read -> financial:read:own)
-- Purpose: Existing tenants have external property_owner roles holding the UNSCOPED
--   financial:read (from older role templates), which lets an owner satisfy agency
--   financial-read gates (e.g. ListPayments, ListOwnerAccounts). Owners must only read
--   their OWN financials — the current YAML already grants financial:read:own; this
--   aligns existing tenants to it.
-- Date: 2026-09-28
--
-- Latency note: this is defense-in-depth catalog cleanup, not an active-vuln fix —
--   the owner persona is already narrowed to /owners/me/* by DataAccessMiddleware, and
--   the runtime matcher currently ignores scope (so read vs read:own match identically
--   today). It makes the grant correct so that scope-aware enforcement (a target authz
--   improvement) restricts owners as intended. Behaviour is unchanged today.
--
-- Scope: external-category property_owner only (an unrelated agency-category role also
--   named property_owner is intentionally left untouched). Idempotent.

-- +goose Up
-- Ensure external property_owner roles that hold unscoped financial:read also hold
-- financial:read:own (a pre-seeded global catalog row).
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT rp.role_id, pv.id
FROM user_management.role_permissions rp
JOIN user_management.roles r ON r.id = rp.role_id
JOIN user_management.permissions p ON p.id = rp.permission_id
CROSS JOIN (SELECT id FROM user_management.permissions WHERE slug = 'financial:read:own' AND tenant_id IS NULL) pv
WHERE r.slug = 'property_owner' AND r.category = 'external' AND p.slug = 'financial:read'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Remove the unscoped financial:read grant from external property_owner roles.
DELETE FROM user_management.role_permissions rp
USING user_management.roles r, user_management.permissions p
WHERE rp.role_id = r.id
  AND rp.permission_id = p.id
  AND r.slug = 'property_owner'
  AND r.category = 'external'
  AND p.slug = 'financial:read';

-- +goose Down
-- Best-effort restore: re-grant unscoped financial:read to external property_owner.
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug = 'financial:read' AND p.tenant_id IS NULL
WHERE r.slug = 'property_owner' AND r.category = 'external'
ON CONFLICT (role_id, permission_id) DO NOTHING;
