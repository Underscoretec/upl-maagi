-- Migration: Harden audit_management SECURITY DEFINER functions with a pinned search_path
-- Purpose: The three SECURITY DEFINER functions in audit_management (set_tenant_context,
--   clear_tenant_context, validate_tenant_access) had no `SET search_path`. A SECURITY DEFINER
--   function without a pinned search_path is a privilege-escalation vector: a caller who controls
--   their session search_path could shadow an unqualified name the function resolves, and have it
--   execute with the function owner's (elevated) rights. These functions only call the pg_catalog
--   built-ins set_config()/current_setting() and touch no tables, so pinning to `pg_catalog, pg_temp`
--   (pg_temp last, so a malicious temp object can never take precedence) is safe and behavior-neutral.
-- Date: 2026-09-23
-- Ref: docs/implementation/security/dynamic-credentials/security-definer-function-inventory.md

-- +goose Up
ALTER FUNCTION audit_management.set_tenant_context(uuid) SET search_path = pg_catalog, pg_temp;
ALTER FUNCTION audit_management.clear_tenant_context() SET search_path = pg_catalog, pg_temp;
ALTER FUNCTION audit_management.validate_tenant_access(uuid) SET search_path = pg_catalog, pg_temp;

-- +goose Down
ALTER FUNCTION audit_management.set_tenant_context(uuid) RESET search_path;
ALTER FUNCTION audit_management.clear_tenant_context() RESET search_path;
ALTER FUNCTION audit_management.validate_tenant_access(uuid) RESET search_path;
