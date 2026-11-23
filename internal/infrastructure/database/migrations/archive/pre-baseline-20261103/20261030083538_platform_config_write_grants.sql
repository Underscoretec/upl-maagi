-- Migration: grant the CFG.6 platform-admin L0 write path on config.platform_configs
-- Purpose: The original config.platform_configs migration (20261027123733) granted app_user SELECT only,
--   deferring writes to "platform-admin/migration_role (CFG.6 admin API)". CFG.6 now ships the write path
--   (PATCH /api/v1/admin/config/platform), and it runs through the RLS-fenced pilot pool as app_user —
--   same as the sibling L3 store (config.entity_configs), whose write path grants app_user full CRUD.
--   Authorization is enforced at the APP layer (SystemAdminOnlyMiddleware on the /admin/config group),
--   not the DB role. platform_configs is GLOBAL reference data (no RLS); the versions table is append-only.
-- Date: 2026-10-30
--
-- Idempotent; migration_role-runnable (GRANT on config.* which migration_role owns).

-- +goose Up
GRANT SELECT, INSERT, UPDATE, DELETE ON config.platform_configs TO app_user;
GRANT SELECT, INSERT ON config.platform_config_versions TO app_user;

-- +goose Down
REVOKE INSERT, UPDATE, DELETE ON config.platform_configs FROM app_user;
REVOKE INSERT ON config.platform_config_versions FROM app_user;
