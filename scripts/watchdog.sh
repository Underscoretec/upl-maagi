#!/usr/bin/env bash
# watchdog.sh — Service health monitor with Slack alerting
# Checks: API, Frontend, PostgreSQL, Redis, NATS, Vault, Traefik
# Designed to run via systemd timer every 2 minutes.
#
# Environment variables:
#   SLACK_WEBHOOK_URL  — Slack incoming webhook URL (optional)
#   WATCHDOG_LOG       — Log file path (default: /var/log/maagi/watchdog.log)
#   APP_SERVER         — App server address (default: localhost)
#   DB_SERVER          — DB server address (default: localhost)
#   COMPOSE_DIR        — Docker compose directory (default: /opt/maagi)

set -euo pipefail

SLACK_WEBHOOK_URL="${SLACK_WEBHOOK_URL:-}"
WATCHDOG_LOG="${WATCHDOG_LOG:-/var/log/maagi/watchdog.log}"
APP_SERVER="${APP_SERVER:-localhost}"
DB_SERVER="${DB_SERVER:-localhost}"
COMPOSE_DIR="${COMPOSE_DIR:-/opt/maagi}"
HOSTNAME=$(hostname)

FAILURES=()
WARNINGS=()

log() {
  local ts
  ts=$(date -u '+%Y-%m-%dT%H:%M:%SZ')
  echo "[$ts] $1" | tee -a "$WATCHDOG_LOG"
}

check_http() {
  local name="$1" url="$2" timeout="${3:-5}"
  if curl -sf --max-time "$timeout" "$url" > /dev/null 2>&1; then
    log "OK: $name"
    return 0
  else
    log "FAIL: $name ($url)"
    FAILURES+=("$name")
    return 1
  fi
}

check_container() {
  local name="$1"
  local status
  status=$(docker inspect --format='{{.State.Status}}' "$name" 2>/dev/null || echo "not_found")
  if [ "$status" = "running" ]; then
    log "OK: container $name (running)"
    return 0
  else
    log "FAIL: container $name (status=$status)"
    FAILURES+=("container:$name")
    return 1
  fi
}

check_container_health() {
  local name="$1"
  local health
  health=$(docker inspect --format='{{.State.Health.Status}}' "$name" 2>/dev/null || echo "none")
  if [ "$health" = "healthy" ]; then
    log "OK: container $name (healthy)"
    return 0
  elif [ "$health" = "none" ]; then
    # No healthcheck configured — just check running
    check_container "$name"
    return $?
  else
    log "WARN: container $name (health=$health)"
    WARNINGS+=("container:$name health=$health")
    return 1
  fi
}

send_slack_alert() {
  local severity="$1" message="$2"
  [ -z "$SLACK_WEBHOOK_URL" ] && return 0

  local color
  case "$severity" in
    critical) color="#FF0000" ;;
    warning)  color="#FFA500" ;;
    *)        color="#36A64F" ;;
  esac

  local payload
  payload=$(cat <<EOF
{
  "attachments": [{
    "color": "$color",
    "title": "MAAGI Watchdog Alert — $HOSTNAME",
    "text": "$message",
    "ts": $(date +%s)
  }]
}
EOF
)

  curl -sf -X POST -H 'Content-type: application/json' \
    --data "$payload" "$SLACK_WEBHOOK_URL" > /dev/null 2>&1 || \
    log "WARN: Failed to send Slack alert"
}

# ── Main checks ─────────────────────────────────────────────────

log "=== Watchdog run start ==="

# Determine active slot
ACTIVE_SLOT=""
if [ -f /opt/maagi/active-slot ]; then
  ACTIVE_SLOT=$(cat /opt/maagi/active-slot)
fi

# 1. API health (via direct port and Traefik)
if [ -n "$ACTIVE_SLOT" ]; then
  check_container_health "maagi-api-${ACTIVE_SLOT}" || true
fi
check_http "API (Traefik)" "https://${APP_SERVER}/api/v1/health/ready" 10 || true

# 2. Frontend health
check_http "Frontend (Traefik)" "https://${APP_SERVER}/" 5 || true

# 3. Traefik
check_http "Traefik ping" "http://${APP_SERVER}/ping" 3 || true

# 4. PostgreSQL (via container health on DB server)
if [ "$DB_SERVER" = "localhost" ] || [ "$DB_SERVER" = "127.0.0.1" ]; then
  check_container_health "maagi-postgres" || true
fi

# 5. Redis
if [ -n "$ACTIVE_SLOT" ]; then
  check_container "maagi-redis" || true
fi

# 6. NATS
if [ -n "$ACTIVE_SLOT" ]; then
  check_container "maagi-nats" || true
fi

# 7. Vault
check_http "Vault" "http://${APP_SERVER}:8200/v1/sys/health" 3 || true

# ── Report results ──────────────────────────────────────────────

if [ ${#FAILURES[@]} -gt 0 ]; then
  FAIL_LIST=$(printf ', %s' "${FAILURES[@]}")
  FAIL_LIST=${FAIL_LIST:2}
  log "CRITICAL: ${#FAILURES[@]} check(s) failed: $FAIL_LIST"
  send_slack_alert "critical" ":rotating_light: *${#FAILURES[@]} service(s) DOWN*: $FAIL_LIST"
  exit 2
elif [ ${#WARNINGS[@]} -gt 0 ]; then
  WARN_LIST=$(printf ', %s' "${WARNINGS[@]}")
  WARN_LIST=${WARN_LIST:2}
  log "WARNING: ${#WARNINGS[@]} warning(s): $WARN_LIST"
  send_slack_alert "warning" ":warning: ${#WARNINGS[@]} service warning(s): $WARN_LIST"
  exit 1
else
  log "ALL CHECKS PASSED"
  exit 0
fi
