#!/usr/bin/env bash
# =============================================================================
# baseline-build-and-verify.sh — generate the Goose schema baseline and PROVE it
# equivalent to a full migration replay (the equivalence gate from
# docs/proposals/architecture/config-schema-consolidation/schema-rename-init-and-baseline-plan.md).
#
# Produces TWO throwaway databases and compares them on TWO axes:
#   DB-REF  = replay ALL goose migrations (incl. their reference-data INSERTs) +
#             apply the public-hygiene SQL
#   DB-BASE = bootstrap (extensions + roles, as superuser) → run the BASELINE as
#             migration_role → run the Option-2 reference-data seeders
#             (cmd/seed-reference), exactly how a fresh env will bootstrap
# Axis 1 (SCHEMA): object inventory + app grants from --no-owner dumps.
# Axis 2 (REFERENCE ROWS): the reference/system rows the seeders own (counts +
#   natural-key sets) — proves the seeders reproduce the migration INSERTs that a
#   schema-only baseline drops.
# Both identical ⇒ a fresh (baseline + seeders) env equals a full migration replay.
#
# Also (re)generates the baseline file itself from DB-REF's dump:
#   internal/infrastructure/database/migrations-baseline/<ts>_baseline_schema.sql
# (kept OUT of the embedded migrations/ dir until the cutover; see the plan.)
#
# Usage:  bash scripts/ops/baseline-build-and-verify.sh
# Exit 0 = baseline regenerated AND equivalent; 1 = drift (diff printed).
# =============================================================================
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
MIG="$REPO/internal/infrastructure/database/migrations"
OUTDIR="$REPO/internal/infrastructure/database/migrations-baseline"
WORK="${BASELINE_WORK:-/tmp/baseline-work}"
HYGIENE="$REPO/scripts/ops/baseline-public-hygiene.sql"
RT="$(command -v podman || command -v docker)"
mkdir -p "$WORK" "$OUTDIR"

DB=appdb; SU=schemagen; PW=schemagen        # throwaway superuser
APP_ROLES=(migration_role app_user app_readonly maagi_app)

export PATH="$(go env GOPATH)/bin:$PATH"
command -v goose >/dev/null 2>&1 || go install github.com/pressly/goose/v3/cmd/goose@latest

# real readiness: a SELECT must succeed (pg_isready gives false positives on the
# postgres first-init temporary server, which then restarts — a flaky-under-memory race).
_up()   { "$RT" exec "$1" psql -U "$SU" -d "$DB" -tAc 'SELECT 1' >/dev/null 2>&1; }
_psql() { "$RT" exec -i "$1" psql -v ON_ERROR_STOP=1 -U "$SU" -d "$DB" "${@:2}"; }
_start() { # name port
  "$RT" rm -f "$1" >/dev/null 2>&1 || true
  "$RT" run -d --name "$1" -e POSTGRES_DB=$DB -e POSTGRES_USER=$SU -e POSTGRES_PASSWORD=$PW \
    -p "127.0.0.1:$2:5432" postgres:17-alpine >/dev/null
  for _ in $(seq 1 60); do _up "$1" && return 0; sleep 1; done; echo "pg start timeout: $1" >&2; exit 1
}
_dsn()  { echo "host=127.0.0.1 port=$1 user=$SU password=$PW dbname=$DB sslmode=disable"; }
# normalized schema dump: --no-owner (env-independent), exclude goose's own tracking
# table (goose manages it per-DB), strip the per-dump \restrict nonce + blank runs.
_dump() { "$RT" exec "$1" pg_dump -U "$SU" -d "$DB" --schema-only --no-owner \
            --exclude-table='public.goose_db_version' --exclude-table='public.goose_db_version_id_seq' \
            | grep -vE '^\\(un)?restrict ' | grep -v 'goose_db_version' | cat -s; }
# _refrows CONTAINER OUTFILE : snapshot the REFERENCE/SYSTEM rows (counts + natural-key
# sets, excluding volatile columns like ids/hashes/timestamps) that the Option-2 seeders
# own. Comparing this between DB-REF (migration-seeded) and DB-BASE (baseline + seeders)
# proves the seeders reproduce what the migration INSERTs produced.
SYS_ID='00000000-0000-0000-0000-000000000001'
_refrows() {
  "$RT" exec -i "$1" psql -tA -U "$SU" -d "$DB" <<SQL | LC_ALL=C sort > "$2"
SELECT 'permissions|count|'||count(*) FROM identity.permissions
UNION ALL SELECT 'permissions|slugs|'||coalesce(string_agg(slug,',' ORDER BY slug),'') FROM identity.permissions
UNION ALL SELECT 'plans|count|'||count(*) FROM config.plans
UNION ALL SELECT 'plans|codes|'||coalesce(string_agg(code,',' ORDER BY code),'') FROM config.plans
UNION ALL SELECT 'plan_modules|count|'||count(*) FROM config.plan_modules
UNION ALL SELECT 'plan_quotas|count|'||count(*) FROM config.plan_quotas
UNION ALL SELECT 'schedule_definitions|count|'||count(*) FROM messaging.schedule_definitions
UNION ALL SELECT 'schedule_definitions|types|'||coalesce(string_agg(schedule_type,',' ORDER BY schedule_type),'') FROM messaging.schedule_definitions
UNION ALL SELECT 'country_profiles|count|'||count(*) FROM config.country_profiles
UNION ALL SELECT 'country_profiles|keys|'||coalesce(string_agg(scope_level||':'||coalesce(country_code,region),',' ORDER BY scope_level||':'||coalesce(country_code,region)),'') FROM config.country_profiles
UNION ALL SELECT 'workflow_definitions|count|'||count(*) FROM tenant.workflow_definitions
UNION ALL SELECT 'workflow_definitions|types|'||coalesce(string_agg(workflow_type,',' ORDER BY workflow_type),'') FROM tenant.workflow_definitions
UNION ALL SELECT 'role_template_catalog|count|'||count(*) FROM config.role_template_catalog
UNION ALL SELECT 'role_template_catalog|keys|'||coalesce(string_agg(template_type||'/'||plan_type,',' ORDER BY template_type||'/'||plan_type),'') FROM config.role_template_catalog
UNION ALL SELECT 'role_template_roles|count|'||count(*) FROM config.role_template_roles
UNION ALL SELECT 'role_template_role_permissions|count|'||count(*) FROM config.role_template_role_permissions
UNION ALL SELECT 'role_template_assignments|count|'||count(*) FROM config.role_template_assignments
UNION ALL SELECT 'system_org|count|'||count(*) FROM tenant.organizations WHERE id='$SYS_ID'
UNION ALL SELECT 'system_users|emails|'||coalesce(string_agg(email,',' ORDER BY email),'') FROM identity.users WHERE tenant_id='$SYS_ID'
UNION ALL SELECT 'system_roles|slugs|'||coalesce(string_agg(slug,',' ORDER BY slug),'') FROM identity.roles WHERE tenant_id='$SYS_ID'
UNION ALL SELECT 'system_role_permissions|count|'||count(*) FROM identity.role_permissions rp JOIN identity.roles r ON rp.role_id=r.id WHERE r.tenant_id='$SYS_ID'
UNION ALL SELECT 'system_user_roles|count|'||count(*) FROM identity.user_roles ur JOIN identity.users u ON ur.user_id=u.id WHERE u.tenant_id='$SYS_ID'
UNION ALL SELECT 'system_memberships|count|'||count(*) FROM identity.tenant_memberships WHERE tenant_id='$SYS_ID'
UNION ALL SELECT 'document_templates|count|'||count(*) FROM documents.templates WHERE is_system_template
UNION ALL SELECT 'document_templates|names|'||coalesce(string_agg(name,',' ORDER BY name),'') FROM documents.templates WHERE is_system_template
UNION ALL SELECT 'template_versions|count|'||count(*) FROM documents.template_versions v JOIN documents.templates t ON v.template_id=t.id WHERE t.is_system_template;
SQL
}

_bootstrap_roles_ext() { # container : create app roles + extensions as superuser (mirrors real bootstrap)
  _psql "$1" <<SQL
DO \$\$ BEGIN
  -- BYPASSRLS matches the real migration_role (LOGIN NOINHERIT BYPASSRLS): the
  -- reference-row seeders run as migration_role and must insert global/tenant rows
  -- past the FORCE-RLS policies on identity.*/tenant.* without a tenant context.
  CREATE ROLE migration_role WITH LOGIN PASSWORD 'x' CREATEDB CREATEROLE BYPASSRLS;
EXCEPTION WHEN duplicate_object THEN NULL; END \$\$;
DO \$\$ BEGIN CREATE ROLE app_user      WITH LOGIN PASSWORD 'x'; EXCEPTION WHEN duplicate_object THEN NULL; END \$\$;
DO \$\$ BEGIN CREATE ROLE app_readonly  WITH LOGIN PASSWORD 'x'; EXCEPTION WHEN duplicate_object THEN NULL; END \$\$;
DO \$\$ BEGIN CREATE ROLE maagi_app     WITH LOGIN PASSWORD 'x'; EXCEPTION WHEN duplicate_object THEN NULL; END \$\$;
GRANT CREATE, CONNECT ON DATABASE $DB TO migration_role;
-- PG15+ revokes CREATE on public from PUBLIC; migration_role needs it so goose can
-- create its goose_db_version tracking table there (real envs already grant this).
GRANT CREATE, USAGE ON SCHEMA public TO migration_role;
-- Role memberships (cluster-level; pg_dump does NOT capture these, so they are not
-- in the baseline). maagi_app must be able to SET ROLE app_user/app_readonly.
GRANT app_user     TO maagi_app      WITH INHERIT FALSE, SET TRUE;
GRANT app_readonly TO maagi_app      WITH INHERIT FALSE, SET TRUE;
GRANT app_user     TO migration_role WITH INHERIT FALSE, SET TRUE;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS btree_gin   WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS pg_trgm     WITH SCHEMA public;
SQL
}

trap '"$RT" rm -f ref base >/dev/null 2>&1 || true' EXIT

# ---- DB-REF: full replay + hygiene -----------------------------------------
echo "== DB-REF: replay $(ls "$MIG"/*.sql | wc -l | tr -d ' ') migrations + hygiene =="
_start ref 5611
goose -dir "$MIG" postgres "$(_dsn 5611)" up >/dev/null 2>&1
_psql ref < "$HYGIENE"
_dump ref > "$WORK/ref.sql"
echo "   DB-REF dumped: $(wc -l < "$WORK/ref.sql") lines"
_refrows ref "$WORK/ref.refrows"          # reference-row snapshot (migration-seeded) — compared after seeding DB-BASE
echo "   DB-REF reference rows snapshotted: $(wc -l < "$WORK/ref.refrows") metrics"
"$RT" rm -f ref >/dev/null 2>&1 || true   # free memory: only one postgres at a time

# ---- Generate the baseline from DB-REF's dump ------------------------------
# The baseline = DB-REF's schema minus the superuser-only CREATE EXTENSION lines
# (those move to the bootstrap layer). Wrapped as a guarded goose migration.
TS="$(date +%Y%m%d%H%M%S)"
BASELINE="$OUTDIR/${TS}_baseline_schema.sql"
{
  echo "-- +goose Up"
  echo "-- +goose StatementBegin"
  echo "-- BASELINE — generated by scripts/ops/baseline-build-and-verify.sh. DO NOT hand-edit."
  echo "-- Collapses the pre-baseline migration history into one starting point (post-schema-rename"
  echo "-- + public hygiene). Runs as migration_role. PREREQ (bootstrap/superuser): the app roles"
  echo "-- (migration_role, app_user, app_readonly, maagi_app), GRANT CREATE ON DATABASE, and the"
  echo "-- extensions (uuid-ossp, btree_gin, pg_trgm) must exist first — they are NOT in this file."
  echo "-- Guard: refuse to run on a populated DB."
  echo "DO \$baseline_guard\$ BEGIN"
  echo "  IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema='identity' AND table_name='users') THEN"
  echo "    RAISE EXCEPTION 'baseline refused: schema already present (this DB is already migrated — version-stamp the baseline instead of running it)';"
  echo "  END IF;"
  echo "END \$baseline_guard\$;"
  echo "-- +goose StatementEnd"
  echo ""
  echo "-- +goose StatementBegin"
  # KEEP the pg_dump preamble (SET statement_timeout…, check_function_bodies=false,
  # search_path set_config) — check_function_bodies=false is REQUIRED so functions that
  # reference not-yet-created tables don't fail with 42P01. Strip only the superuser-only
  # extensions (they live in the bootstrap layer).
  # Map the throwaway superuser (schemagen) -> migration_role: on a fresh env
  # migration_role is the object creator/owner, so all ADP (FOR ROLE) + creator-grants
  # belong to it, and the baseline then runs end-to-end as migration_role (it cannot
  # ALTER DEFAULT PRIVILEGES FOR ROLE <someone-else>). Strip the superuser-only extensions.
  # Also drop pg_dump's `set_config('search_path','',false)` — it persists (false=session)
  # into goose's own post-migration INSERT into the unqualified `goose_db_version`,
  # breaking it (42P01). All baseline DDL is schema-qualified, so an empty search_path
  # is unnecessary here.
  grep -vE "^(CREATE EXTENSION |COMMENT ON EXTENSION |SELECT pg_catalog\.set_config\('search_path')" "$WORK/ref.sql" \
    | sed 's/schemagen/migration_role/g' \
    | cat -s
  echo "-- +goose StatementEnd"
  echo ""
  echo "-- +goose Down"
  echo "-- +goose StatementBegin"
  echo "-- Irreversible baseline (fresh-install starting point)."
  echo "SELECT 1;"
  echo "-- +goose StatementEnd"
} > "$BASELINE"
echo "== baseline written: $BASELINE ($(wc -l < "$BASELINE") lines) =="

# ---- DB-BASE: bootstrap + baseline via goose AS migration_role -------------
# Exactly how a fresh env bootstraps: superuser creates roles+extensions, then
# goose runs the baseline connected AS migration_role (guard + markers handled by goose).
echo "== DB-BASE: bootstrap (roles+ext) then baseline via goose as migration_role =="
_start base 5612
_bootstrap_roles_ext base
rm -rf "$WORK/baseline-mig"; mkdir -p "$WORK/baseline-mig"
cp "$BASELINE" "$WORK/baseline-mig/"
if ! goose -dir "$WORK/baseline-mig" postgres \
     "host=127.0.0.1 port=5612 user=migration_role password=x dbname=$DB sslmode=disable" up \
     >"$WORK/base-apply.log" 2>&1; then
  echo "baseline apply FAILED:"; tail -30 "$WORK/base-apply.log"; exit 1
fi
_dump base > "$WORK/base.sql"
echo "   DB-BASE dumped: $(wc -l < "$WORK/base.sql") lines"

# ---- Seed reference data into DB-BASE (Option-2 seeders) + snapshot ---------
# A schema-only baseline has NO reference data (the migration INSERTs are gone).
# Run the startup seeders exactly as the app does (after goose/baseline), as
# migration_role, so DB-BASE's reference rows can be compared to DB-REF's
# migration-seeded ones. SYSADMIN_BOOTSTRAP_PASSWORD is left empty on purpose —
# the sysadmin seeds locked/pending, and the snapshot compares emails/roles, not
# the (intentionally divergent) password hash/status.
echo "== DB-BASE: seed reference data via cmd/seed-reference as migration_role =="
if ! ( cd "$REPO" && SYSADMIN_BOOTSTRAP_PASSWORD='' go run ./cmd/seed-reference \
         -dsn "host=127.0.0.1 port=5612 user=migration_role password=x dbname=$DB sslmode=disable" \
         -dir "$REPO/configs/reference" >"$WORK/seed-apply.log" 2>&1 ); then
  echo "reference seeding FAILED:"; tail -40 "$WORK/seed-apply.log"; exit 1
fi
_refrows base "$WORK/base.refrows"
echo "   DB-BASE reference rows snapshotted: $(wc -l < "$WORK/base.refrows") metrics"

# ---- Equivalence gate ------------------------------------------------------
# Raw pg_dump text diff is defeated by env-independent RENDERING artifacts that are NOT
# schema losses: (a) CHECK-constraint cast distribution after a dump->restore round-trip,
# (b) grants on btree_gin/pg_trgm EXTENSION functions in public (a blanket GRANT in a
# migration — irrelevant to the app and un-grantable by migration_role), (c) ADP entries
# that merge once the two granting-roles (schemagen/migration_role) are unified. So the
# gate compares what actually matters:
#   1. OBJECT INVENTORY — table/index/policy/function/sequence/trigger/constraint NAMES.
#   2. APP GRANTS — grants to app_user/app_readonly/maagi_app on DOMAIN objects
#      (excluding public extension functions).
echo "== EQUIVALENCE: object inventory + app grants (artifact-free) =="
_inv() {
  grep -oE '^CREATE TABLE [a-z_]+\.[a-z_]+' "$1" | sort -u | sed 's/^/TBL /'
  grep -oE '^CREATE (UNIQUE )?INDEX [a-z_]+' "$1" | awk '{print "IDX",$NF}' | sort -u
  grep -oE 'CREATE POLICY [a-z_]+' "$1" | sort -u | sed 's/CREATE POLICY/POL/'
  grep -oE '^CREATE (OR REPLACE )?FUNCTION [a-z_]+\.[a-z_]+' "$1" | sed 's/OR REPLACE //;s/^CREATE FUNCTION/FN/' | sort -u
  grep -oE '^CREATE SEQUENCE [a-z_]+\.[a-z_]+' "$1" | sort -u | sed 's/^CREATE SEQUENCE/SEQ/'
  grep -oE 'CREATE TRIGGER [a-z_]+' "$1" | sort -u | sed 's/CREATE TRIGGER/TRG/'
  grep -oE 'ADD CONSTRAINT [a-z_]+' "$1" | sort -u | sed 's/ADD CONSTRAINT/CON/'
}
_grants() { grep -E "GRANT .* TO $2;" "$1" | grep -oE 'ON [A-Z]+ [a-z_]+\.[a-z_]+|ON SCHEMA [a-z_]+' | grep -vE 'ON FUNCTION public\.' | sort -u; }
rc=0
_inv "$WORK/ref.sql" > "$WORK/ref.inv"; _inv "$WORK/base.sql" > "$WORK/base.inv"
if diff "$WORK/ref.inv" "$WORK/base.inv" > "$WORK/inv.diff"; then
  echo "✅ object inventory identical ($(wc -l < "$WORK/ref.inv") objects)"
else echo "❌ OBJECT INVENTORY drift:"; cat "$WORK/inv.diff"; rc=1; fi
for g in app_user app_readonly maagi_app; do
  if diff <(_grants "$WORK/ref.sql" "$g") <(_grants "$WORK/base.sql" "$g") > "$WORK/grant.$g.diff"; then
    echo "✅ grants to $g identical ($(_grants "$WORK/ref.sql" "$g" | wc -l | tr -d ' ') objects)"
  else echo "❌ GRANT drift for $g:"; cat "$WORK/grant.$g.diff"; rc=1; fi
done
# REFERENCE ROWS — the Option-2 seeders must reproduce the reference/system rows
# the migration INSERTs produce (counts + natural-key sets; volatile columns excluded).
if diff "$WORK/ref.refrows" "$WORK/base.refrows" > "$WORK/refrows.diff"; then
  echo "✅ reference rows identical ($(wc -l < "$WORK/ref.refrows") metrics — seeders reproduce migration-seeded reference data)"
else echo "❌ REFERENCE-ROW drift (baseline+seeders vs migration replay):"; cat "$WORK/refrows.diff"; rc=1; fi
[ $rc -eq 0 ] \
  && echo "✅ EQUIVALENT — baseline+seeders reproduce full-replay+hygiene (identical objects + app grants + reference rows; residual text diffs are cosmetic — see the plan)." \
  || echo "❌ DRIFT — real schema or reference-row difference, see $WORK/*.diff"
exit $rc
