#!/usr/bin/env bash
# setup-infra.sh — Bootstrap infrastructure services on the VPS.
# Called by CI/CD: ssh $VPS "bash /opt/maagi/scripts/deploy/setup-infra.sh"
#
# Env vars (all optional — defaults read from /opt/maagi/.env):
#   MAAGI_DIR          Override deployment root (default: /opt/maagi)

set -euo pipefail

MAAGI_DIR="${MAAGI_DIR:-/opt/maagi}"
cd "$MAAGI_DIR"

# ---------------------------------------------------------------------------
# Helpers
# ---------------------------------------------------------------------------
log()  { echo "$(date '+%H:%M:%S') [INFO]  $*"; }
warn() { echo "$(date '+%H:%M:%S') [WARN]  $*"; }
err()  { echo "$(date '+%H:%M:%S') [ERROR] $*"; }

container_status() {
  docker inspect -f '{{.State.Status}}' "$1" 2>/dev/null || echo "not_found"
}

read_env() {
  # Read a value from .env without sourcing the whole file
  grep "^${1}=" "$MAAGI_DIR/.env" 2>/dev/null | cut -d'=' -f2- | tr -d '"' | tr -d "'" || echo "${2:-}"
}

# ---------------------------------------------------------------------------
# 1. Remove stuck / exited containers
# ---------------------------------------------------------------------------
log "Checking infrastructure container health..."
for ctr in maagi-postgres maagi-redis maagi-nats maagi-garage maagi-vault; do
  status=$(container_status "$ctr")
  if [ "$status" = "exited" ] || [ "$status" = "dead" ]; then
    warn "Removing stuck container $ctr (status=$status)"
    docker rm -f "$ctr" 2>/dev/null || true
  fi
done

# ---------------------------------------------------------------------------
# 2. Start core infrastructure services
# ---------------------------------------------------------------------------
log "Starting core infrastructure (postgres, redis, nats, vault)..."
docker compose up -d --force-recreate postgres redis nats vault 2>&1 || {
  warn "docker compose up failed for core services, retrying after cleanup..."
  docker rm -f maagi-postgres maagi-redis maagi-nats maagi-vault 2>/dev/null || true
  docker compose up -d postgres redis nats vault
}

log "Waiting for core services to be ready..."
sleep 15

# ---------------------------------------------------------------------------
# 3. Garage S3 storage + initialization
# ---------------------------------------------------------------------------
log "Starting Garage S3 storage..."
docker rm -f maagi-garage 2>/dev/null || true
docker compose up -d garage

if [ -x "$MAAGI_DIR/scripts/check-garage.sh" ]; then
  log "Initializing Garage S3 storage..."
  GARAGE_ADMIN_TOKEN=$(read_env GARAGE_ADMIN_TOKEN "admin_token_change_me_in_production") \
  GARAGE_HOST=localhost \
  GARAGE_PORT=3900 \
    "$MAAGI_DIR/scripts/check-garage.sh" || warn "Garage init script returned non-zero — continuing"
else
  warn "check-garage.sh not found or not executable — skipping Garage init"
fi

sleep 5

# ---------------------------------------------------------------------------
# 4. Tailscale socket permissions for Traefik
# ---------------------------------------------------------------------------
log "Configuring Tailscale socket for Traefik..."
TS_SOCKET="/var/run/tailscale/tailscaled.sock"

if [ -S "$TS_SOCKET" ]; then
  sudo chmod 666 "$TS_SOCKET"
  log "Tailscale socket permissions set"
elif [ -S /tmp/tailscaled.sock ]; then
  warn "Tailscale socket at /tmp, creating symlink..."
  sudo mkdir -p /var/run/tailscale
  sudo ln -sf /tmp/tailscaled.sock "$TS_SOCKET"
  sudo chmod 666 "$TS_SOCKET"
else
  warn "Tailscale socket not found — Traefik SSL may not work"
fi

# ---------------------------------------------------------------------------
# 5. Start Traefik reverse proxy
# ---------------------------------------------------------------------------
log "Starting Traefik reverse proxy..."
docker rm -f maagi-traefik 2>/dev/null || true
docker compose up -d --no-deps --force-recreate traefik

log "Waiting for Traefik to initialize..."
sleep 10

TRAEFIK_STATUS=$(container_status maagi-traefik)
if [ "$TRAEFIK_STATUS" != "running" ]; then
  err "Traefik not running (status=$TRAEFIK_STATUS)"
  docker compose logs --tail=50 traefik
  exit 1
fi
log "Traefik is running"

# Quick HTTPS smoke test (non-fatal)
if curl -sf -k --connect-timeout 5 https://localhost/api/health >/dev/null 2>&1; then
  log "HTTPS responding on localhost"
elif curl -sf --connect-timeout 5 http://localhost/api/health >/dev/null 2>&1; then
  log "HTTP responding on localhost"
else
  warn "Health endpoint not yet responding (may still be provisioning)"
fi

# ---------------------------------------------------------------------------
# 6. Pre-create / verify RLS application role
# ---------------------------------------------------------------------------
log "Pre-creating RLS application role..."
DB_APP_USER=$(read_env DB_APP_USER "maagi_app")
DB_APP_PASSWORD=$(read_env DB_APP_PASSWORD "")
DB_USER=$(read_env DB_USER "maagi_user")
DB_NAME=$(read_env DB_NAME "maagi_db")

PG_CTR=$(docker ps --format '{{.Names}}' | grep -E 'postgres' | head -1)

if [ -z "$PG_CTR" ]; then
  warn "PostgreSQL container not running — skipping RLS role pre-creation"
else
  # Wait for postgres readiness
  for i in $(seq 1 30); do
    if docker exec "$PG_CTR" pg_isready -U "$DB_USER" -d "$DB_NAME" >/dev/null 2>&1; then
      break
    fi
    [ "$i" -eq 30 ] && { warn "PostgreSQL not ready after 60 s"; break; }
    sleep 2
  done

  if [ -n "$DB_APP_PASSWORD" ]; then
    docker exec "$PG_CTR" psql -U "$DB_USER" -d "$DB_NAME" -c "
      DO \$\$
      BEGIN
        IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '$DB_APP_USER') THEN
          CREATE ROLE $DB_APP_USER LOGIN PASSWORD '$DB_APP_PASSWORD' NOSUPERUSER NOCREATEDB NOCREATEROLE;
          RAISE NOTICE 'Created % role', '$DB_APP_USER';
        ELSE
          ALTER ROLE $DB_APP_USER LOGIN PASSWORD '$DB_APP_PASSWORD';
          RAISE NOTICE 'Updated % role password', '$DB_APP_USER';
        END IF;
      END
      \$\$;
    " && log "RLS role ($DB_APP_USER) ready" || warn "RLS role pre-creation failed — migrations will handle it"
  else
    warn "DB_APP_PASSWORD not set — role will use default password from migrations"
  fi
fi

# ---------------------------------------------------------------------------
# 7. Final status
# ---------------------------------------------------------------------------
log "Infrastructure service status:"
docker compose ps postgres redis nats vault garage traefik 2>/dev/null || true

log "Infrastructure setup complete"
