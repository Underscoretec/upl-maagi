-- Migration: enable the `vendors` module for the starter plan (plans/RBAC S4.0)
-- Purpose: The `config.plan_modules` toggle gates the AGENCY FEATURE (staff managing vendor records at
--   /api/v1/vendors, guarded by financial:*), NOT external vendor-portal access. Vendor management is a
--   feature available on every plan; the S2 seed disabled it on starter, which (via S3b.5's
--   RequireModule("vendors") gate) wrongly 403'd agency staff on starter and left starter's
--   maintenance_coordinator template holding vendors:* that the plan denied. External vendor-PORTAL
--   access stays off on starter via a separate axis — starter's role template provisions no external
--   `vendor` role. See docs/implementation/subscription-plans-rbac/S4-role-template-catalog-design.md (D6, Q1).
-- Date: 2026-10-27
--
-- Data-only UPDATE on global reference data (config.plan_modules, no RLS). Idempotent; the row exists
-- (S2 seeded every plan x module). migration_role owns the config schema. Down reverts to disabled.

-- +goose Up
UPDATE config.plan_modules SET enabled = true
WHERE plan_code = 'starter' AND module_code = 'vendors';

-- +goose Down
UPDATE config.plan_modules SET enabled = false
WHERE plan_code = 'starter' AND module_code = 'vendors';
