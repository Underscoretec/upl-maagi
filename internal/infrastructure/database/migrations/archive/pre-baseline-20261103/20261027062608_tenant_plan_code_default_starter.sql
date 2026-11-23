-- Migration: tenant.organizations.plan_code default -> starter (plans/RBAC S3b)
-- Purpose: Align the DB-level default with the product rule "tenant provisioning accepts an optional
--   plan, defaulting to starter". S2 introduced plan_code with DEFAULT 'professional'; new tenants now
--   always write plan_code from their subscription (tenant_repository.planCodeOrDefault), but the column
--   default is the safety net and must be the cheapest/most-restrictive plan, not professional.
-- Date: 2026-10-27
--
-- Data-only DEFAULT change on an existing column (no row rewrite). Idempotent; migration_role-runnable
-- (owns the tenant schema). Existing rows are untouched — S2 already backfilled them from subscription.

-- +goose Up
ALTER TABLE tenant.organizations ALTER COLUMN plan_code SET DEFAULT 'starter';

-- +goose Down
ALTER TABLE tenant.organizations ALTER COLUMN plan_code SET DEFAULT 'professional';
