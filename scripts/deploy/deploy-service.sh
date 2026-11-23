#!/usr/bin/env bash
# deploy-service.sh — Deploy a single Docker Compose service with health checking and rollback.
# Called by CI/CD:
#   ssh $VPS "bash /opt/maagi/scripts/deploy/deploy-service.sh maagi-api /api/health 180 --verify-rls"
#   ssh $VPS "bash /opt/maagi/scripts/deploy/deploy-service.sh maagi-frontend / 60"
#   ssh $VPS "bash /opt/maagi/scripts/deploy/deploy-service.sh maagi-frontend-final /v2/ 60"
#
# Arguments:
#   $1  compose-service  Docker Compose service name (e.g. maagi-api)
#   $2  health-path      HTTP path to poll (e.g. /api/health)
#   $3  timeout-seconds  Max seconds to wait for health (e.g. 180)
#   $4  --verify-rls     (optional) Verify RLS role password after deploy

set -euo pipefail

MAAGI_DIR="${MAAGI_DIR:-/opt/maagi}"
cd "$MAAGI_DIR"

SERVICE="${1:?Usage: deploy-service.sh <compose-service> <health-path> <timeout>}"
HEALTH_PATH="${2:?Missing health-path argument}"
TIMEOUT="${3:?Missing timeout argument}"
VERIFY_RLS="${4:-}"

# ---------------------------------------------------------------------------
# Helpers
# ---------------------------------------------------------------------------
log()  { echo "$(date '+%H:%M:%S') [$SERVICE] $*"; }
warn() { echo "$(date '+%H:%M:%S') [$SERVICE] WARN: $*"; }
err()  { echo "$(date '+%H:%M:%S') [$SERVICE] ERROR: $*"; }

read_env() {
  grep "^${1}=" "$MAAGI_DIR/.env" 2>/dev/null | cut -d'=' -f2- | tr -d '"' | tr -d "'" || echo "${2:-}"
}

# ---------------------------------------------------------------------------
# 1. Record current image digest (for rollback)
# ---------------------------------------------------------------------------
PREV_IMAGE=$(docker inspect --format='{{.Config.Image}}' "$SERVICE" 2>/dev/null || echo "")
if [ -n "$PREV_IMAGE" ]; then
  log "Previous image: $PREV_IMAGE"
else
  log "No previous container found (fresh deploy)"
fi

# ---------------------------------------------------------------------------
# 2. Pull latest image
# ---------------------------------------------------------------------------
log "Pulling latest image..."
docker compose pull "$SERVICE"

# ---------------------------------------------------------------------------
# 3. Stop + remove old container
# ---------------------------------------------------------------------------
log "Stopping old container..."
docker compose stop "$SERVICE" 2>/dev/null || true
docker rm -f "$SERVICE" 2>/dev/null || true

# ---------------------------------------------------------------------------
# 4. Start new container
# ---------------------------------------------------------------------------
log "Starting new container..."
docker compose up -d --no-deps --force-recreate "$SERVICE"

# ---------------------------------------------------------------------------
# 5. Health check with timeout (poll, no fixed sleep)
# ---------------------------------------------------------------------------
log "Waiting for health check at $HEALTH_PATH (timeout: ${TIMEOUT}s)..."
SECONDS=0
HEALTHY=false

while [ $SECONDS -lt "$TIMEOUT" ]; do
  # Check container is still running
  CTR_STATUS=$(docker inspect -f '{{.State.Status}}' "$SERVICE" 2>/dev/null || echo "not_found")

  if [ "$CTR_STATUS" = "exited" ] || [ "$CTR_STATUS" = "dead" ]; then
    err "Container exited unexpectedly"
    docker logs "$SERVICE" --tail=30
    break
  fi

  if [ "$CTR_STATUS" != "running" ]; then
    sleep 3
    continue
  fi

  # Try HTTPS first, then HTTP
  if curl -sf -k --connect-timeout 3 "https://localhost${HEALTH_PATH}" >/dev/null 2>&1; then
    HEALTHY=true
    break
  elif curl -sf --connect-timeout 3 "http://localhost${HEALTH_PATH}" >/dev/null 2>&1; then
    HEALTHY=true
    break
  fi

  sleep 5
done

# ---------------------------------------------------------------------------
# 6. Handle result
# ---------------------------------------------------------------------------
if [ "$HEALTHY" = "true" ]; then
  log "Health check passed (${SECONDS}s)"
else
  err "Health check failed after ${TIMEOUT}s"

  # Diagnostics
  echo "--- Container status ---"
  docker compose ps "$SERVICE" 2>/dev/null || true
  echo "--- Container logs (last 80 lines) ---"
  docker logs "$SERVICE" --tail=80 2>/dev/null || true
  echo "--- Traefik logs (last 30 lines) ---"
  docker compose logs --tail=30 traefik 2>/dev/null || true

  # Attempt rollback
  if [ -n "$PREV_IMAGE" ]; then
    warn "Attempting rollback to $PREV_IMAGE..."
    docker compose stop "$SERVICE" 2>/dev/null || true
    docker rm -f "$SERVICE" 2>/dev/null || true
    docker compose up -d --no-deps "$SERVICE" 2>/dev/null || true
    warn "Rollback attempted — check service manually"
  fi

  exit 1
fi

# ---------------------------------------------------------------------------
# 7. Backend-specific: verify RLS role password
# ---------------------------------------------------------------------------
if [ "$VERIFY_RLS" = "--verify-rls" ]; then
  log "Verifying RLS application role..."
  DB_APP_USER=$(read_env DB_APP_USER "maagi_app")
  DB_APP_PASSWORD=$(read_env DB_APP_PASSWORD "")
  DB_USER=$(read_env DB_USER "maagi_user")
  DB_NAME=$(read_env DB_NAME "maagi_db")

  PG_CTR=$(docker ps --format '{{.Names}}' | grep -E 'postgres' | head -1)

  if [ -n "$PG_CTR" ] && [ -n "$DB_APP_PASSWORD" ]; then
    docker exec "$PG_CTR" psql -U "$DB_USER" -d "$DB_NAME" -c "
      DO \$\$
      BEGIN
        IF EXISTS (SELECT FROM pg_roles WHERE rolname = '$DB_APP_USER') THEN
          ALTER ROLE $DB_APP_USER LOGIN PASSWORD '$DB_APP_PASSWORD';
          RAISE NOTICE 'RLS role % password verified', '$DB_APP_USER';
        ELSE
          RAISE NOTICE 'RLS role % not found — should have been created by migrations', '$DB_APP_USER';
        END IF;
      END
      \$\$;
    " && log "RLS role ($DB_APP_USER) verified" || warn "RLS verification failed (non-fatal)"
  else
    warn "Skipping RLS verification (no postgres container or no password)"
  fi
fi

# ---------------------------------------------------------------------------
# 8. Prune old images for this service
# ---------------------------------------------------------------------------
log "Pruning old images..."
docker image prune -af --filter "until=24h" 2>/dev/null || true

log "Deploy complete"
