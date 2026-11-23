-- Migration: Tighten property_owner financial grant (financial:*:own -> financial:read:own)
-- Purpose: Phase-2 prerequisite for enforcing financial:view on the Home Overview.
--   The permission matcher ignores scope and treats action '*' as any-action, so the
--   enterprise property_owner grant financial:*:own BLEEDS THROUGH a bare
--   financial:view check — an owner would see agency-wide financials on the Overview.
--   Phase 1 already fixed the YAML template (new tenants use financial:read:own); this
--   migration fixes EXISTING tenants by swapping the granted permission. Owners read,
--   not write, their own financials, so financial:read:own is the correct grant.
-- Date: 2026-09-28
--
-- Scope: financial:*:own is held ONLY by property_owner roles (verified). Idempotent:
--   ON CONFLICT DO NOTHING on the read:own grant; the delete is naturally idempotent.
--   Touches only role_permissions (no catalog rows). No SECURITY DEFINER objects.

-- +goose Up
-- 1. Ensure every property_owner role that holds financial:*:own also holds
--    financial:read:own (both are pre-seeded global catalog rows).
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT rp.role_id, pv.id
FROM user_management.role_permissions rp
JOIN user_management.roles r ON r.id = rp.role_id
JOIN user_management.permissions p ON p.id = rp.permission_id
CROSS JOIN (SELECT id FROM user_management.permissions WHERE slug = 'financial:read:own' AND tenant_id IS NULL) pv
WHERE r.slug = 'property_owner' AND p.slug = 'financial:*:own'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- 2. Revoke the action-wildcard grant from property_owner roles.
DELETE FROM user_management.role_permissions rp
USING user_management.roles r, user_management.permissions p
WHERE rp.role_id = r.id
  AND rp.permission_id = p.id
  AND r.slug = 'property_owner'
  AND p.slug = 'financial:*:own';

-- +goose Down
-- Best-effort restore: re-grant financial:*:own to property_owner roles (restores the
-- prior, broader grant). financial:read:own is left in place (harmless superset member).
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug = 'financial:*:own' AND p.tenant_id IS NULL
WHERE r.slug = 'property_owner'
ON CONFLICT (role_id, permission_id) DO NOTHING;
