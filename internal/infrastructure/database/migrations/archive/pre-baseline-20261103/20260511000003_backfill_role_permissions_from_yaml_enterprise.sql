-- Migration: Backfill role_permissions for tenants broken by Bug #461 (Enterprise plan)
-- Purpose: Repair tenants whose roles were created with empty `role_permissions`
--          due to the RLS-tenant-context interaction in RoleProvisioningHandler.
--          Targets only safelisted tenants known to be broken; uses inline YAML
--          mappings from configs/roles/real-estate-enterprise.yaml as the source
--          of truth (NOT a copy from a reference tenant — see prior bug-461
--          discussion).
--
-- Forward fix: A separate code change in role_template_service.go (bypass-RLS
--          via SECURITY DEFINER function) prevents new tenants from hitting
--          this bug. This migration handles the data already on disk.
--
-- Side fix: also inserts the missing global `owners:approve` permission added
--          to YAML by bug #88 but never seeded — required by enterprise/pro
--          agency_manager role.
--
-- Selection (predicate, not safelist): the bug #461 signature is "tenant has
--   at least one role AND no role on the tenant has any role_permissions."
--   This captures every catastrophically-broken tenant in any environment
--   (AGIRE Group DEMO, KCRA Homes, and any future victim before the forward
--   fix ships) without hardcoding tenant IDs. Tenants with partial empties
--   alongside populated roles (e.g., MAAGI Demo Company's 4 placeholders next
--   to its 19-grant agency_admin) are excluded because some role on those
--   tenants does have grants — that's an intentional state, not the bug.
--
-- Date: 2026-05-11

-- +goose Up
-- +goose StatementBegin

-- Step 1: Ensure missing global permissions exist (bug #88 leftover)
INSERT INTO user_management.permissions (id, name, slug, description, category, scope, tenant_id, created_at, updated_at)
VALUES (gen_random_uuid(), 'Owners Approve', 'owners:approve',
        'Approve or reject owner verification (added by bug #88)',
        'user_management', 'tenant', NULL, NOW(), NOW())
ON CONFLICT (slug) DO NOTHING;

-- Step 2: Backfill role_permissions for safelisted broken tenants on the
--         enterprise plan, using the YAML enterprise template as source.
WITH yaml_mappings (role_slug, perm_slug) AS (VALUES
  -- Agency Owner
  ('agency_owner', '*:*'),

  -- Agency Administrator
  ('agency_admin', '*:*'),

  -- Agency Manager
  ('agency_manager', 'users:read'),
  ('agency_manager', 'users:write'),
  ('agency_manager', 'users:manage:region'),
  ('agency_manager', 'roles:read'),
  ('agency_manager', 'roles:assign:region'),
  ('agency_manager', 'properties:*:region'),
  ('agency_manager', 'listings:*:region'),
  ('agency_manager', 'owners:approve'),
  ('agency_manager', 'financial:*:region'),
  ('agency_manager', 'invoices:*:region'),
  ('agency_manager', 'commissions:*:region'),
  ('agency_manager', 'reports:*:region'),
  ('agency_manager', 'analytics:*:region'),
  ('agency_manager', 'dashboards:*:region'),
  ('agency_manager', 'settings:read'),
  ('agency_manager', 'settings:write:region'),

  -- Office Manager
  ('office_manager', 'users:read:office'),
  ('office_manager', 'users:write:office'),
  ('office_manager', 'roles:read'),
  ('office_manager', 'roles:assign:office'),
  ('office_manager', 'properties:*:office'),
  ('office_manager', 'listings:*:office'),
  ('office_manager', 'financial:*:office'),
  ('office_manager', 'invoices:*:office'),
  ('office_manager', 'commissions:read:office'),
  ('office_manager', 'reports:*:office'),
  ('office_manager', 'analytics:*:office'),

  -- Team Leader
  ('team_leader', 'users:read:team'),
  ('team_leader', 'users:coach:team'),
  ('team_leader', 'properties:read:team'),
  ('team_leader', 'listings:read:team'),
  ('team_leader', 'listings:assign:team'),
  ('team_leader', 'reports:read:team'),
  ('team_leader', 'analytics:read:team'),
  ('team_leader', 'commissions:read:team'),

  -- Senior Property Agent
  ('senior_property_agent', 'properties:*:assigned'),
  ('senior_property_agent', 'listings:*'),
  ('senior_property_agent', 'prospects:*'),
  ('senior_property_agent', 'viewings:*'),
  ('senior_property_agent', 'applications:*'),
  ('senior_property_agent', 'users:coach:junior'),
  ('senior_property_agent', 'training:access'),
  ('senior_property_agent', 'analytics:read'),
  ('senior_property_agent', 'market_data:access'),
  ('senior_property_agent', 'api:read'),

  -- Property Agent
  ('property_agent', 'properties:read'),
  ('property_agent', 'properties:write:assigned'),
  ('property_agent', 'listings:*:own'),
  ('property_agent', 'prospects:*:own'),
  ('property_agent', 'viewings:*:own'),
  ('property_agent', 'applications:*:own'),
  ('property_agent', 'messages:*:clients'),
  ('property_agent', 'notifications:*'),
  ('property_agent', 'commissions:read:own'),
  ('property_agent', 'reports:read:own'),

  -- Leasing Agent
  ('leasing_agent', 'properties:read'),
  ('leasing_agent', 'properties:write:assigned'),
  ('leasing_agent', 'listings:*:own'),
  ('leasing_agent', 'prospects:*:own'),
  ('leasing_agent', 'viewings:*:own'),
  ('leasing_agent', 'applications:*:own'),
  ('leasing_agent', 'messages:*:clients'),
  ('leasing_agent', 'notifications:*'),
  ('leasing_agent', 'reports:read:own'),

  -- Maintenance Coordinator
  ('maintenance_coordinator', 'maintenance:*'),
  ('maintenance_coordinator', 'workorders:*'),
  ('maintenance_coordinator', 'vendors:*'),
  ('maintenance_coordinator', 'properties:read'),
  ('maintenance_coordinator', 'listings:read'),
  ('maintenance_coordinator', 'messages:*:vendors'),
  ('maintenance_coordinator', 'notifications:*'),
  ('maintenance_coordinator', 'reports:read:own'),
  ('maintenance_coordinator', 'reports:generate:maintenance'),

  -- Finance Manager
  ('finance_manager', 'financial:*'),
  ('finance_manager', 'invoices:*'),
  ('finance_manager', 'payments:*'),
  ('finance_manager', 'commissions:*'),
  ('finance_manager', 'revenues:*'),
  ('finance_manager', 'expenses:*'),
  ('finance_manager', 'budgets:*'),
  ('finance_manager', 'audit:*'),
  ('finance_manager', 'compliance:*'),
  ('finance_manager', 'properties:read'),
  ('finance_manager', 'users:read'),
  ('finance_manager', 'reports:*'),
  ('finance_manager', 'analytics:*'),
  ('finance_manager', 'forecasting:*'),

  -- Accountant
  ('accountant', 'financial:read'),
  ('accountant', 'financial:write'),
  ('accountant', 'invoices:*'),
  ('accountant', 'payments:process'),
  ('accountant', 'commissions:calculate'),
  ('accountant', 'reports:*:finance'),
  ('accountant', 'analytics:read:finance'),

  -- Property Owner
  ('property_owner', 'properties:read:own'),
  ('property_owner', 'properties:update:own'),
  ('property_owner', 'listings:read:own'),
  ('property_owner', 'listings:approve'),
  ('property_owner', 'financial:*:own'),
  ('property_owner', 'invoices:*:own'),
  ('property_owner', 'payments:*:own'),
  ('property_owner', 'maintenance:*:own'),
  ('property_owner', 'reports:*:own'),
  ('property_owner', 'analytics:*:own'),
  ('property_owner', 'forecasting:read:own'),
  ('property_owner', 'messages:*:own'),
  ('property_owner', 'api:read:own'),

  -- Vendor
  ('vendor', 'maintenance:read:assigned'),
  ('vendor', 'maintenance:update:assigned'),
  ('vendor', 'maintenance:complete'),
  ('vendor', 'maintenance:schedule'),
  ('vendor', 'properties:read:assigned'),
  ('vendor', 'invoices:*:own'),
  ('vendor', 'payments:read:own'),
  ('vendor', 'messages:*:assigned'),
  ('vendor', 'reports:read:own'),

  -- Tenant
  ('tenant', 'lease:*:own'),
  ('tenant', 'property:read:rented'),
  ('tenant', 'maintenance:*:own'),
  ('tenant', 'payments:*:own'),
  ('tenant', 'messages:*:own'),
  ('tenant', 'documents:*:own'),
  ('tenant', 'amenities:book'),
  ('tenant', 'amenities:manage:bookings'),

  -- Compliance Officer
  ('compliance_officer', 'audit:*'),
  ('compliance_officer', 'compliance:*'),
  ('compliance_officer', 'documents:read'),
  ('compliance_officer', 'documents:verify'),
  ('compliance_officer', 'users:read'),
  ('compliance_officer', 'users:audit'),
  ('compliance_officer', 'properties:read'),
  ('compliance_officer', 'properties:audit'),
  ('compliance_officer', 'financial:read'),
  ('compliance_officer', 'financial:audit'),
  ('compliance_officer', 'reports:*:compliance')
),
broken_tenants AS (
  -- Bug #461 signature: tenant has roles, but ZERO role_permissions across
  -- all of them. Excludes tenants with partial-empty/intentional-empty roles
  -- (which have grants on at least one other role).
  SELECT t.id, t.subscription->>'plan_id' AS plan_id
  FROM tenant.organizations t
  WHERE EXISTS (
      SELECT 1 FROM user_management.roles r WHERE r.tenant_id = t.id
    )
    AND NOT EXISTS (
      SELECT 1
      FROM user_management.roles r
      JOIN user_management.role_permissions rp ON rp.role_id = r.id
      WHERE r.tenant_id = t.id
    )
),
broken_roles AS (
  SELECT r.id AS role_id, r.slug, r.tenant_id
  FROM user_management.roles r
  JOIN broken_tenants bt ON bt.id = r.tenant_id
  -- Only enterprise-plan tenants (this migration is the enterprise mapping;
  -- starter/professional ship in companion migrations if/when needed).
  WHERE bt.plan_id = 'enterprise'
)
INSERT INTO user_management.role_permissions (role_id, permission_id, granted_at)
SELECT br.role_id, p.id, NOW()
FROM broken_roles br
JOIN yaml_mappings ym ON ym.role_slug = br.slug
JOIN user_management.permissions p ON p.slug = ym.perm_slug
ON CONFLICT DO NOTHING;

-- Step 3: Diagnostic — emit per-tenant grant counts for any tenant that still
--         has at least one empty role after the backfill. Pure SELECT, no
--         side effects. Useful in the migration log for sanity-checking what
--         this run actually did, and surfacing remaining empties (e.g.,
--         non-enterprise tenants this migration intentionally skipped, or
--         pre-existing intentional empties on MAAGI tenants).
DO $$
DECLARE
    r RECORD;
BEGIN
    FOR r IN
        SELECT t.name AS tenant_name,
               t.subscription->>'plan_id' AS plan_id,
               COUNT(ro.id) AS role_count,
               SUM(CASE WHEN NOT EXISTS (
                   SELECT 1 FROM user_management.role_permissions rp WHERE rp.role_id = ro.id
               ) THEN 1 ELSE 0 END) AS empty_roles_remaining,
               SUM((SELECT COUNT(*) FROM user_management.role_permissions rp WHERE rp.role_id = ro.id)) AS total_perms
        FROM tenant.organizations t
        JOIN user_management.roles ro ON ro.tenant_id = t.id
        GROUP BY t.id, t.name, t.subscription->>'plan_id'
        HAVING SUM(CASE WHEN NOT EXISTS (
            SELECT 1 FROM user_management.role_permissions rp WHERE rp.role_id = ro.id
        ) THEN 1 ELSE 0 END) > 0
    LOOP
        RAISE NOTICE 'Bug #461 backfill report: tenant=% plan=% roles=% empty_remaining=% total_perms=%',
            r.tenant_name, r.plan_id, r.role_count, r.empty_roles_remaining, r.total_perms;
    END LOOP;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Conservative down: do NOT remove the backfilled permissions. Same rationale
-- as 20260411000021_backfill_empty_role_permissions.sql.
SELECT 1;
-- +goose StatementEnd
