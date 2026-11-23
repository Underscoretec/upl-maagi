#!/usr/bin/env bash
# =============================================================================
# Ops — reap orphaned idle Postgres connections (dev)
# =============================================================================
#
# Heavy dev sessions that restart the API repeatedly — or an OOM-kill of `air` —
# leave the dead instances' pgx/GORM pool connections as `idle` zombies in
# Postgres (an ungraceful SIGKILL never drains the pools). They pile up against
# max_connections until a fresh start can't get a slot and fails with:
#
#   FATAL: remaining connection slots are reserved for roles with the SUPERUSER
#   attribute (SQLSTATE 53300)
#
# This reaps idle connections for the application roles that have sat idle longer
# than IDLE_MINUTES. It NEVER touches active connections or superuser sessions,
# and a live API simply reconnects any of its idle pool connections that get
# reaped — so it is safe to run while the API is up. DRY-RUN by default.
#
# Usage:
#   bash scripts/ops/reap-orphan-db-connections.sh            # report only (dry-run)
#   bash scripts/ops/reap-orphan-db-connections.sh --force    # actually terminate
#   IDLE_MINUTES=10 bash scripts/ops/reap-orphan-db-connections.sh --force
#
# Overrides: DB_CONTAINER, DB_USER_PG, DB_NAME, CONTAINER_CLI, IDLE_MINUTES,
# APP_ROLES (comma-separated).
#
# Exit: 0 = ran; 1 = a precondition failed.
# =============================================================================

set -uo pipefail

DB_CONTAINER="${DB_CONTAINER:-maagi-postgres-dev}"
DB_USER_PG="${DB_USER_PG:-maagi_user}"
DB_NAME="${DB_NAME:-maagi_db}"
CONTAINER_CLI="${CONTAINER_CLI:-}"
IDLE_MINUTES="${IDLE_MINUTES:-2}"
APP_ROLES="${APP_ROLES:-maagi_user,maagi_app,migration_role}"

FORCE=false
for arg in "$@"; do case "$arg" in
    --force) FORCE=true ;;
    -h|--help) sed -n '/^# Ops/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac; done

pass() { printf "\033[32m  %s\033[0m\n" "$1"; }
fail() { printf "\033[31mFAIL\033[0m %s\n" "$1"; exit 1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }

# Auto-detect the container CLI if not pinned.
if [[ -z "$CONTAINER_CLI" ]]; then
    if command -v podman >/dev/null && podman ps --format '{{.Names}}' 2>/dev/null | grep -qx "$DB_CONTAINER"; then
        CONTAINER_CLI=podman
    elif command -v docker >/dev/null && docker ps --format '{{.Names}}' 2>/dev/null | grep -qx "$DB_CONTAINER"; then
        CONTAINER_CLI=docker
    else
        fail "no running container named '$DB_CONTAINER' under podman/docker (set DB_CONTAINER / CONTAINER_CLI)"
    fi
fi

# Build the role IN-list: 'a','b','c'
ROLE_LIST="'$(echo "$APP_ROLES" | sed "s/,/','/g")'"

psql_q() { "$CONTAINER_CLI" exec -i "$DB_CONTAINER" psql -U "$DB_USER_PG" -d "$DB_NAME" -tAc "$1" 2>&1; }

# The reap predicate (shared by the count, the preview and the terminate): idle,
# an app role, idle for >= IDLE_MINUTES, never a superuser, never this session.
WHERE="state = 'idle'
   AND usename IN ($ROLE_LIST)
   AND now() - state_change >= interval '${IDLE_MINUTES} minutes'
   AND usename NOT IN (SELECT rolname FROM pg_roles WHERE rolsuper)
   AND pid <> pg_backend_pid()"

step "Current connections ($CONTAINER_CLI exec $DB_CONTAINER)"
MAXC=$(psql_q "SHOW max_connections;")
TOTAL=$(psql_q "SELECT count(*) FROM pg_stat_activity;")
printf "  total %s / max_connections %s\n" "$TOTAL" "$MAXC"
"$CONTAINER_CLI" exec -i "$DB_CONTAINER" psql -U "$DB_USER_PG" -d "$DB_NAME" \
    -c "SELECT usename, state, count(*) FROM pg_stat_activity GROUP BY usename, state ORDER BY 3 DESC;" 2>&1 | sed 's/^/  /'

CANDIDATES=$(psql_q "SELECT count(*) FROM pg_stat_activity WHERE $WHERE;")
step "Reap candidates — idle >= ${IDLE_MINUTES}m on roles [$APP_ROLES]: ${CANDIDATES:-0}"

if [[ "${CANDIDATES:-0}" == "0" ]]; then
    pass "nothing to reap — the pool is clean."
    exit 0
fi

if [[ "$FORCE" != true ]]; then
    printf "  (dry-run) re-run with --force to terminate these %s connection(s).\n" "$CANDIDATES"
    exit 0
fi

REAPED=$(psql_q "SELECT count(*) FILTER (WHERE pg_terminate_backend(pid)) FROM pg_stat_activity WHERE $WHERE;")
AFTER=$(psql_q "SELECT count(*) FROM pg_stat_activity;")
pass "terminated ${REAPED:-0} orphan idle connection(s) — total now ${AFTER:-?}/${MAXC}."
