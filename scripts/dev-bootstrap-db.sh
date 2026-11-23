#!/usr/bin/env bash
# Prepare a FRESH dev database for the migrations (make dev-bootstrap-db).
#
# The baseline migration assumes the app roles, migration_role's grants, the
# role memberships and the extensions already exist (a superuser step it does
# not do itself). Production gets them from the deploy workflow, tests from
# internal/shared/integration_tests/bootstrap.go (BootstrapRolesExtensionsSQL);
# this is the dev equivalent and must stay in step with that function.
# Idempotent: safe to run on a database that already has them.
set -euo pipefail

CONTAINER="${DEV_PG_CONTAINER:-maagi-postgres-dev}"
SUPERUSER="${DEV_PG_SUPERUSER:-maagi_user}"
DB="${DEV_PG_DB:-maagi_db}"
MIGRATION_PASSWORD="${DEV_MIGRATION_PASSWORD:-maagi_migration_dev}"
APP_PASSWORD="${DEV_APP_PASSWORD:-maagi_password}"

# Read the list first: with pipefail, `podman ps | grep -q` fails when grep exits
# early and podman gets SIGPIPE, even though the container is running.
running="$(podman ps --format '{{.Names}}')"
if ! grep -qx "$CONTAINER" <<<"$running"; then
  echo "❌ ${CONTAINER} is not running. Run 'make dev-services' first." >&2
  exit 1
fi

podman exec -i "$CONTAINER" psql -v ON_ERROR_STOP=1 -U "$SUPERUSER" -d "$DB" <<SQL
DO \$\$ BEGIN CREATE ROLE migration_role LOGIN NOINHERIT BYPASSRLS; EXCEPTION WHEN duplicate_object THEN NULL; END \$\$;
DO \$\$ BEGIN CREATE ROLE app_user     NOLOGIN NOBYPASSRLS; EXCEPTION WHEN duplicate_object THEN NULL; END \$\$;
DO \$\$ BEGIN CREATE ROLE app_readonly NOLOGIN NOBYPASSRLS; EXCEPTION WHEN duplicate_object THEN NULL; END \$\$;
DO \$\$ BEGIN CREATE ROLE maagi_app    LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE; EXCEPTION WHEN duplicate_object THEN NULL; END \$\$;
ALTER ROLE migration_role PASSWORD '${MIGRATION_PASSWORD}' NOCREATEDB NOCREATEROLE;
ALTER ROLE maagi_app      PASSWORD '${APP_PASSWORD}';
GRANT CREATE, CONNECT ON DATABASE ${DB} TO migration_role;
GRANT CREATE, USAGE ON SCHEMA public TO migration_role;
GRANT app_user     TO maagi_app      WITH INHERIT FALSE, SET TRUE;
GRANT app_readonly TO maagi_app      WITH INHERIT FALSE, SET TRUE;
GRANT app_user     TO migration_role WITH INHERIT FALSE, SET TRUE;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS btree_gin   WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS pg_trgm     WITH SCHEMA public;
SQL

echo "✅ ${DB}: roles, grants and extensions ready for the migrations"
echo "   Start the API (air / make run-local): it applies the migrations and seeds reference data."
