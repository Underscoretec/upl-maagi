-- Migration: Align audit_management SECURITY DEFINER search_path to the codebase convention
-- Purpose: Migration 20260923161706 pinned these three functions to `pg_catalog, pg_temp`, but
--   the established convention for SECURITY DEFINER functions in this codebase is
--   `SET search_path = pg_catalog[, <schema-the-function-needs>]` — and `pg_temp` is used nowhere
--   else. It is also unnecessary here: Postgres does NOT search pg_temp for FUNCTION/OPERATOR name
--   resolution unless pg_temp is explicitly listed, and these functions only call pg_catalog
--   built-ins (set_config/current_setting) and touch no tables. So `pg_catalog` alone is both safe
--   against temp-schema shadowing and consistent with the rest of the codebase. Drop the pg_temp.
-- Date: 2026-09-23
-- Ref: docs/implementation/security/dynamic-credentials/security-definer-function-inventory.md

-- +goose Up
ALTER FUNCTION audit_management.set_tenant_context(uuid) SET search_path = pg_catalog;
ALTER FUNCTION audit_management.clear_tenant_context() SET search_path = pg_catalog;
ALTER FUNCTION audit_management.validate_tenant_access(uuid) SET search_path = pg_catalog;

-- +goose Down
ALTER FUNCTION audit_management.set_tenant_context(uuid) SET search_path = pg_catalog, pg_temp;
ALTER FUNCTION audit_management.clear_tenant_context() SET search_path = pg_catalog, pg_temp;
ALTER FUNCTION audit_management.validate_tenant_access(uuid) SET search_path = pg_catalog, pg_temp;
