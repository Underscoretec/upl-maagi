-- Migration: grant the CFG.6-country platform-admin L1 write path on config.country_profiles
-- Purpose: The original config.country_profiles migration (20261030181435) granted app_user SELECT only,
--   deferring writes to "migration_role + platform-admin". CFG.6-country now ships the L1 write path
--   (PATCH/history/rollback on /api/v1/admin/config/countries/{code}), and it runs through the pilot pool
--   as app_user — same shape as the sibling L0 platform write path (20261030083538). The write edits a
--   country's own row IN PLACE and appends an immutable whole-row version. Authorization is enforced at the
--   APP layer (SystemAdminOnlyMiddleware on the /admin/config group), not the DB role.
--   config.country_profiles is GLOBAL reference data (no RLS); the versions table is append-only (its
--   INSERT grant + REVOKE UPDATE,DELETE landed in 20261031095921 — CFG.5a).
-- Date: 2026-10-31
--
-- Idempotent; migration_role-runnable (GRANT on config.* which migration_role owns). Only UPDATE is granted
-- on config.country_profiles (the write path edits existing country rows; it does not create or delete them).
-- country_profile_versions already has SELECT+INSERT from CFG.5a, so no change is needed there.

-- +goose Up
GRANT UPDATE ON config.country_profiles TO app_user;

-- +goose Down
REVOKE UPDATE ON config.country_profiles FROM app_user;
