#!/usr/bin/env bash
# cleanup-vault-roles.sh — Remove expired Vault dynamic DB roles from PostgreSQL
# Vault creates roles like v-approle-maagi_app-XXXXX with VALID UNTIL timestamps.
# After expiry, these orphaned roles accumulate and clutter the database.
#
# Usage:
#   ./cleanup-vault-roles.sh              # Dry-run (list expired roles)
#   ./cleanup-vault-roles.sh --apply      # Actually drop expired roles
#   ./cleanup-vault-roles.sh --apply --quiet  # Drop without prompting
#
# Connection (auto-detected, in priority order):
#   1. Containerized postgres — if `docker` or `podman` has a running postgres
#      container, psql runs INSIDE it over the local socket (no host psql needed).
#      This is the prod/dev default. Override the container with PG_CONTAINER.
#   2. Local psql — used when USE_LOCAL_PSQL=1, or when no container runtime /
#      container is found but a `psql` binary is on PATH (uses PGHOST/PGPORT).
#
# Environment variables:
#   PG_CONTAINER     — postgres container name (default: auto-detect
#                      maagi-postgres → maagi-postgres-dev → any running postgres)
#   CONTAINER_RUNTIME— force `docker` or `podman` (default: auto-detect)
#   USE_LOCAL_PSQL=1 — force the host psql path even if a container exists
#   PGUSER           — privileged role that can DROP the expired roles. In
#                      container mode, defaults to the container's POSTGRES_USER
#                      (the init superuser); otherwise defaults to maagi_user.
#                      Must be a superuser or hold CREATEROLE with admin on the
#                      v-approle-* roles.
#   PGDATABASE       — database (default: maagi_db)
#   PGHOST, PGPORT   — only used on the local-psql path (defaults localhost:5432)
#   SLACK_WEBHOOK_URL— Optional Slack alerting

set -euo pipefail

APPLY=false
QUIET=false
for arg in "$@"; do
  case "$arg" in
    --apply) APPLY=true ;;
    --quiet) QUIET=true ;;
  esac
done

PGDATABASE="${PGDATABASE:-maagi_db}"
SLACK_WEBHOOK_URL="${SLACK_WEBHOOK_URL:-}"
# Remember whether PGUSER was supplied by the caller BEFORE we apply any default,
# so container mode can fall back to the container's own superuser when it wasn't.
PGUSER_EXPLICIT="${PGUSER:-}"

log() {
  echo "[$(date -u '+%Y-%m-%dT%H:%M:%SZ')] $1"
}

# --- Resolve how we run psql: containerized postgres (preferred) or host psql ---
detect_runtime() {
  if [ -n "${CONTAINER_RUNTIME:-}" ]; then
    command -v "$CONTAINER_RUNTIME" >/dev/null 2>&1 && { echo "$CONTAINER_RUNTIME"; return 0; }
    return 1
  fi
  local rt
  for rt in docker podman; do
    command -v "$rt" >/dev/null 2>&1 && { echo "$rt"; return 0; }
  done
  return 1
}

detect_container() {
  local rt="$1" name c
  if [ -n "${PG_CONTAINER:-}" ]; then echo "$PG_CONTAINER"; return 0; fi
  # Prefer the known prod (single-g) then dev (double-g) names, then any running
  # container whose name looks like postgres.
  for name in maagi-postgres maagi-postgres-dev; do
    if "$rt" ps --format '{{.Names}}' 2>/dev/null | grep -qx "$name"; then
      echo "$name"; return 0
    fi
  done
  c="$("$rt" ps --format '{{.Names}}' 2>/dev/null | grep -iE 'postgres' | head -1 || true)"
  [ -n "$c" ] && { echo "$c"; return 0; }
  return 1
}

MODE=""
RUNTIME=""
CONTAINER=""
if [ "${USE_LOCAL_PSQL:-0}" = "1" ]; then
  command -v psql >/dev/null 2>&1 || { echo "ERROR: USE_LOCAL_PSQL=1 but no psql on PATH" >&2; exit 1; }
  MODE="local"
else
  RUNTIME="$(detect_runtime || true)"
  if [ -n "$RUNTIME" ] && CONTAINER="$(detect_container "$RUNTIME")"; then
    MODE="container"
  elif command -v psql >/dev/null 2>&1; then
    MODE="local"
  fi
fi

if [ -z "$MODE" ]; then
  echo "ERROR: no running postgres container (docker/podman) and no host psql found." >&2
  echo "       Set PG_CONTAINER, or install psql and set USE_LOCAL_PSQL=1." >&2
  exit 1
fi

# Pick the connecting role.
if [ -n "$PGUSER_EXPLICIT" ]; then
  PGUSER="$PGUSER_EXPLICIT"
elif [ "$MODE" = "container" ]; then
  # Use the container's init superuser unless told otherwise — it can DROP roles.
  PGUSER="$("$RUNTIME" exec "$CONTAINER" printenv POSTGRES_USER 2>/dev/null || true)"
  [ -z "$PGUSER" ] && PGUSER="maagi_user"
else
  PGUSER="maagi_user"
fi

if [ "$MODE" = "container" ]; then
  log "Using containerized postgres: runtime=$RUNTIME container=$CONTAINER user=$PGUSER db=$PGDATABASE"
else
  log "Using host psql: host=${PGHOST:-localhost}:${PGPORT:-5432} user=$PGUSER db=$PGDATABASE"
fi

# run_psql — execute psql regardless of mode. SQL/flags are passed as args
# (e.g. -tAc "<query>" or -c "<stmt>"), so psql never needs stdin. We deliberately
# do NOT pass `docker exec -i` and we redirect stdin from /dev/null: an interactive
# `exec -i` inside the `while read` drop loop below would consume the loop's
# here-string and the loop would process only the FIRST role (observed: 1 of 1895
# dropped then "complete").
run_psql() {
  if [ "$MODE" = "local" ]; then
    PGHOST="${PGHOST:-localhost}" PGPORT="${PGPORT:-5432}" \
      psql -U "$PGUSER" -d "$PGDATABASE" "$@" < /dev/null
  else
    "$RUNTIME" exec "$CONTAINER" psql -U "$PGUSER" -d "$PGDATABASE" "$@" < /dev/null
  fi
}

# Find expired v-approle-* roles
EXPIRED_ROLES="$(run_psql -tAc "
  SELECT rolname FROM pg_roles
  WHERE rolname LIKE 'v-approle-%'
    AND rolvaliduntil IS NOT NULL
    AND rolvaliduntil < NOW()
  ORDER BY rolvaliduntil;
")"

if [ -z "$EXPIRED_ROLES" ]; then
  log "No expired Vault roles found."
  exit 0
fi

ROLE_COUNT="$(printf '%s\n' "$EXPIRED_ROLES" | grep -c . )"
log "Found $ROLE_COUNT expired Vault role(s):"
printf '%s\n' "$EXPIRED_ROLES" | while read -r role; do
  [ -n "$role" ] && echo "  - $role"
done

if [ "$APPLY" != "true" ]; then
  log "Dry-run mode. Use --apply to drop these roles."
  exit 0
fi

if [ "$QUIET" != "true" ]; then
  echo ""
  read -rp "Drop $ROLE_COUNT expired roles? [y/N] " confirm
  if [ "$confirm" != "y" ] && [ "$confirm" != "Y" ]; then
    log "Aborted."
    exit 0
  fi
fi

DROPPED=0
FAILED=0

# NOTE: iterate via a here-string (NOT `echo "$ROLES" | while`) so the loop runs
# in THIS shell and the DROPPED/FAILED counters survive — a piped while runs in a
# subshell and the totals were always reported as 0. The here-string is bound to
# FD 3 (read <&3) so nothing run inside the loop can consume it, even if a future
# psql invocation reads stdin.
while read -r role <&3; do
  [ -n "$role" ] || continue
  if err_output="$(run_psql -v ON_ERROR_STOP=1 -c "
    REASSIGN OWNED BY \"$role\" TO \"$PGUSER\";
    DROP OWNED BY \"$role\";
    DROP ROLE IF EXISTS \"$role\";
  " 2>&1)"; then
    log "Dropped: $role"
    DROPPED=$((DROPPED + 1))
  else
    # Surface the real reason (permission denied / dependency) instead of hiding it.
    log "FAILED to drop: $role — ${err_output//$'\n'/ }"
    FAILED=$((FAILED + 1))
  fi
done 3<<< "$EXPIRED_ROLES"

log "Cleanup complete: dropped=$DROPPED, failed=$FAILED"

# Slack notification
if [ -n "$SLACK_WEBHOOK_URL" ] && [ "$DROPPED" -gt 0 ]; then
  curl -sf -X POST -H 'Content-type: application/json' \
    --data "{\"text\":\":broom: Vault role cleanup on $(hostname): dropped $DROPPED expired role(s), $FAILED failed.\"}" \
    "$SLACK_WEBHOOK_URL" > /dev/null 2>&1 || true
fi
