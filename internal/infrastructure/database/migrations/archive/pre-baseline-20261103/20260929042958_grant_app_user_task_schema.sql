-- +goose Up
-- Migration: Grant the runtime role (app_user) access to the task schema
-- Purpose: the Home Phase 4 tasks module created schema `task` + task.tasks
--   (owned by migration_role) but never granted the application runtime role
--   (app_user) any privileges. The pilot pgx pool + River tasks sweep run as
--   app_user (SET ROLE), so every task read/write failed with
--   "permission denied for schema task (SQLSTATE 42501)". New schemas created
--   after 20260312000002_create_app_user_role.sql must grant app_user explicitly
--   (the create_app_user_role migration only enumerated the schemas existing at
--   that time; the jobs schema did its own inline grant — task forgot).
-- Date: 2026-09-29
--
-- Plain DDL (goose splits on ';'). app_user is guaranteed to exist in every
-- environment (created 2026-03-12), matching the jobs-schema grant precedent.

GRANT USAGE ON SCHEMA task TO app_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA task TO app_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA task GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO app_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA task GRANT USAGE, SELECT ON SEQUENCES TO app_user;

-- +goose Down
ALTER DEFAULT PRIVILEGES IN SCHEMA task REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM app_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA task REVOKE USAGE, SELECT ON SEQUENCES FROM app_user;
REVOKE SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA task FROM app_user;
REVOKE USAGE ON SCHEMA task FROM app_user;
