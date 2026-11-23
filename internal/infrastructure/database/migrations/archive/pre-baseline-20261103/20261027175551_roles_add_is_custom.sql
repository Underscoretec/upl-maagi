-- Migration: user_management.roles.is_custom marker (plans/RBAC S4.2)
-- Purpose: Distinguish template-provisioned roles from tenant-added CUSTOM roles so the
--   config.plan_quotas `custom_roles` cap is countable (unblocks S3b.4 / S4.5). No existing column
--   carries this: is_system_role is a different axis (e.g. property_agent is a template role but
--   is_system_role=false). Provisioning will set is_custom=false; the role-create API sets it true.
--   See docs/implementation/subscription-plans-rbac/S4-role-template-catalog-design.md (D4, §8.2).
-- Date: 2026-10-27
--
-- Backfill heuristic: a role is CUSTOM iff it is tenant-scoped (tenant_id NOT NULL), belongs to a real
-- customer tenant (NOT the system/platform tenant 00000000-0000-0000-0000-000000000001), is not a system
-- role, and its slug is not one of the known template slugs (the union across configs/roles/*.yaml as of
-- this migration — the superset is the enterprise template's 19 roles). Everything else
-- (template-provisioned tenant roles, global/system roles, and all system-tenant roles) is is_custom=false.
-- The system-tenant exclusion correctly leaves platform roles like system_admin (which lives in the system
-- tenant, mis-flagged is_system_role=false) out of the customer custom-role count. migration_role-runnable.

-- +goose Up
ALTER TABLE user_management.roles
    ADD COLUMN IF NOT EXISTS is_custom boolean NOT NULL DEFAULT false;

UPDATE user_management.roles
SET is_custom = true
WHERE tenant_id IS NOT NULL
  AND tenant_id <> '00000000-0000-0000-0000-000000000001'
  AND is_system_role = false
  AND slug NOT IN (
    'accountant', 'agency_admin', 'agency_manager', 'agency_owner', 'agency_staff',
    'collections_agent', 'compliance_officer', 'finance_manager', 'leasing_agent', 'legal_manager',
    'maintenance_coordinator', 'office_manager', 'property_agent', 'property_manager', 'property_owner',
    'senior_property_agent', 'team_leader', 'tenant', 'vendor'
  );

-- +goose Down
ALTER TABLE user_management.roles DROP COLUMN IF EXISTS is_custom;
