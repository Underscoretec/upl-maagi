-- Move River's job-queue tables from public into a dedicated `jobs` schema, and
-- grant the runtime role (app_user) MAINTAIN so River's maintenance can run.
--
-- Why: River's tables (vendored in 20260817031729) were created in public — the
-- wrong home for infrastructure tables. They now live in `jobs`; the River client
-- is told to use it via river.Config.Schema = "jobs" (River qualifies every query
-- with that prefix). ALTER TABLE ... SET SCHEMA moves each table together with its
-- owned sequence and indexes.
--
-- MAINTAIN (PostgreSQL 17): grants REINDEX/VACUUM/ANALYZE/CLUSTER without table
-- ownership. River's Reindexer runs on the app pool under app_user (SET ROLE,
-- #737), which owns none of the river_* tables, so REINDEX was failing every tick
-- with "permission denied for index river_job_* (SQLSTATE 42501)". This grants the
-- least privilege that fixes it (no ownership change).

-- +goose Up
CREATE SCHEMA IF NOT EXISTS jobs;
GRANT USAGE ON SCHEMA jobs TO app_user;

-- River references its function + enum schema-qualified too (the driver templates
-- `{schema}.river_job_state_in_bitmask` / `{schema}.river_job_state`), so they
-- must move with the tables. Move the function first (its signature resolves while
-- both it and the type are still in public), then the type, then the tables
-- (owned sequences + indexes follow each table automatically).
ALTER FUNCTION river_job_state_in_bitmask(bit, river_job_state) SET SCHEMA jobs;
ALTER TYPE river_job_state SET SCHEMA jobs;

ALTER TABLE river_migration    SET SCHEMA jobs;
ALTER TABLE river_job          SET SCHEMA jobs;
ALTER TABLE river_leader       SET SCHEMA jobs;
ALTER TABLE river_queue        SET SCHEMA jobs;
ALTER TABLE river_notification SET SCHEMA jobs;

GRANT SELECT, INSERT, UPDATE, DELETE, MAINTAIN ON
  jobs.river_job, jobs.river_leader, jobs.river_queue, jobs.river_migration, jobs.river_notification
  TO app_user;
GRANT USAGE, SELECT ON SEQUENCE jobs.river_job_id_seq, jobs.river_notification_id_seq TO app_user;

-- +goose Down
ALTER TABLE jobs.river_migration    SET SCHEMA public;
ALTER TABLE jobs.river_job          SET SCHEMA public;
ALTER TABLE jobs.river_leader       SET SCHEMA public;
ALTER TABLE jobs.river_queue        SET SCHEMA public;
ALTER TABLE jobs.river_notification SET SCHEMA public;
ALTER TYPE jobs.river_job_state SET SCHEMA public;
ALTER FUNCTION jobs.river_job_state_in_bitmask(bit, river_job_state) SET SCHEMA public;
DROP SCHEMA IF EXISTS jobs;
