-- Grant the runtime role (app_user) access to the River job-queue tables.
--
-- River's schema (20260817031729_river_schema) is created by whatever role runs
-- Goose (in dev that's the superuser maggi_user, in prod migration_role). The
-- app runtime connects as app_user, which owns none of the river_* tables and
-- so got "permission denied for table river_queue" when the client started.
-- migration_role's ALTER DEFAULT PRIVILEGES only covers objects migration_role
-- itself creates, so — exactly like tenant.numbering_schemes (20260806020143) —
-- these grants must be explicit. app_user exists in dev, prod, and the test
-- containers (created by the dev/prod role-parity migrations), so granting to it
-- by name is portable.
--
-- River tables have no RLS/tenant_id; the app_user pool is used only for
-- job-queue mechanics (all tenant business writes stay on the GORM pool under
-- RLS), so plain CRUD + sequence usage is the complete privilege set.

-- +goose Up
GRANT SELECT, INSERT, UPDATE, DELETE ON
  river_job, river_leader, river_queue, river_migration, river_notification
  TO app_user;
GRANT USAGE, SELECT ON SEQUENCE river_job_id_seq, river_notification_id_seq TO app_user;

-- +goose Down
REVOKE ALL ON
  river_job, river_leader, river_queue, river_migration, river_notification
  FROM app_user;
REVOKE ALL ON SEQUENCE river_job_id_seq, river_notification_id_seq FROM app_user;
