-- Migration: add roles to lower plans with trimmed permission sets (plans/RBAC S4.7-B)
-- Purpose: Per product, widen role availability: property_manager -> all plans; agency_staff,
--   collections_agent, accountant -> professional. Each added role gets a TRIMMED set = its
--   Enterprise capability minus permissions for modules the target plan disables (keeps the role's
--   meaning, respects plan tiering). owners/renters/leases CRUD is layered on in S4.7-C. YAML
--   templates get the same role blocks (kept in sync for the burn-in + fallback).
-- Date: 2026-10-27
--
-- Idempotent (ON CONFLICT DO NOTHING); migration_role-runnable; config.* is global reference data.

-- +goose Up
INSERT INTO config.role_template_roles
  (catalog_id, slug, name, description, category, ui_profile, organization_level, department, is_system_role, metadata) VALUES
  ((SELECT id FROM config.role_template_catalog WHERE template_type='real-estate' AND plan_type='starter'), 'property_manager', 'Property Manager', 'Manages a property portfolio; view-only financial for own properties', 'agency', 'agency_dashboard', 5, 'Operations', false, '{}'::jsonb),
  ((SELECT id FROM config.role_template_catalog WHERE template_type='real-estate' AND plan_type='professional'), 'property_manager', 'Property Manager', 'Manages a property portfolio; view-only financial for own properties', 'agency', 'agency_dashboard', 5, 'Operations', false, '{}'::jsonb),
  ((SELECT id FROM config.role_template_catalog WHERE template_type='real-estate' AND plan_type='professional'), 'agency_staff', 'Agency Staff', 'Baseline internal staff access (no specialized function)', 'agency', 'agency_dashboard', 8, 'Operations', false, '{}'::jsonb),
  ((SELECT id FROM config.role_template_catalog WHERE template_type='real-estate' AND plan_type='professional'), 'collections_agent', 'Collections Agent', 'Works renter collections and arrears cases', 'agency', 'financial_dashboard', 6, 'Finance', false, '{}'::jsonb),
  ((SELECT id FROM config.role_template_catalog WHERE template_type='real-estate' AND plan_type='professional'), 'accountant', 'Accountant', 'Accounting and bookkeeping operations', 'agency', 'financial_dashboard', 4, 'Finance', false, '{"features": ["invoice_management", "payment_processing", "financial_reporting"]}'::jsonb)
ON CONFLICT (catalog_id, slug) DO NOTHING;

INSERT INTO config.role_template_role_permissions (role_template_role_id, permission_slug) VALUES
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='starter' AND r.slug='property_manager'), 'collections:view'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='starter' AND r.slug='property_manager'), 'financial:read'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='starter' AND r.slug='property_manager'), 'financial:view'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='starter' AND r.slug='property_manager'), 'notifications:*'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='starter' AND r.slug='property_manager'), 'properties:read'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='starter' AND r.slug='property_manager'), 'properties:write:assigned'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='starter' AND r.slug='property_manager'), 'reports:read:own'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='starter' AND r.slug='property_manager'), 'tasks:read'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='starter' AND r.slug='property_manager'), 'tasks:write'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='property_manager'), 'collections:view'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='property_manager'), 'financial:read'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='property_manager'), 'financial:view'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='property_manager'), 'move:manage'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='property_manager'), 'move:view'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='property_manager'), 'notifications:*'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='property_manager'), 'properties:read'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='property_manager'), 'properties:write:assigned'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='property_manager'), 'reports:read:own'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='property_manager'), 'tasks:read'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='property_manager'), 'tasks:write'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='agency_staff'), 'notifications:*'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='agency_staff'), 'properties:read'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='agency_staff'), 'reports:read:own'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='agency_staff'), 'tasks:read'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='agency_staff'), 'tasks:write'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='collections_agent'), 'agency_financials:view'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='collections_agent'), 'collections:manage'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='collections_agent'), 'collections:view'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='collections_agent'), 'financial:read'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='collections_agent'), 'financial:view'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='collections_agent'), 'notifications:*'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='collections_agent'), 'reconciliation:manage'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='collections_agent'), 'tasks:read'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='collections_agent'), 'tasks:write'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'agency_financials:view'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'analytics:read:finance'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'collections:manage'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'collections:view'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'commissions:calculate'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'disbursements:prepare'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'financial:read'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'financial:view'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'financial:write'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'financial_control:view'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'invoices:*'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'payments:process'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'reconciliation:manage'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'reports:*:finance'),
  ((SELECT r.id FROM config.role_template_roles r JOIN config.role_template_catalog c ON c.id=r.catalog_id WHERE c.template_type='real-estate' AND c.plan_type='professional' AND r.slug='accountant'), 'tax:view')
ON CONFLICT (role_template_role_id, permission_slug) DO NOTHING;

-- +goose Down
DELETE FROM config.role_template_roles WHERE slug='property_manager' AND catalog_id=(SELECT id FROM config.role_template_catalog WHERE template_type='real-estate' AND plan_type='starter');
DELETE FROM config.role_template_roles WHERE slug='property_manager' AND catalog_id=(SELECT id FROM config.role_template_catalog WHERE template_type='real-estate' AND plan_type='professional');
DELETE FROM config.role_template_roles WHERE slug='agency_staff' AND catalog_id=(SELECT id FROM config.role_template_catalog WHERE template_type='real-estate' AND plan_type='professional');
DELETE FROM config.role_template_roles WHERE slug='collections_agent' AND catalog_id=(SELECT id FROM config.role_template_catalog WHERE template_type='real-estate' AND plan_type='professional');
DELETE FROM config.role_template_roles WHERE slug='accountant' AND catalog_id=(SELECT id FROM config.role_template_catalog WHERE template_type='real-estate' AND plan_type='professional');
