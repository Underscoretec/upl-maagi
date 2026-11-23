#!/usr/bin/env bash
# deploy-blue-green.sh — Orchestrates blue-green deployments on the App Server.
#
# Subcommands:
#   deploy   — Pull images, run pre-flight migration, start new slot, health check
#   switch   — Update Traefik routing to the new slot
#   rollback — Switch Traefik back to old slot, tear down new slot
#   status   — Show current active slot and container states
#   cleanup  — Tear down the inactive slot
#   hold     — Extend retention window indefinitely (cancel auto-cleanup)
#
# Environment variables (required):
#   DB_HOST              — Database host (private IP of DB server)
#   BACKEND_IMAGE        — Backend Docker image
#   FRONTEND_IMAGE       — Frontend Docker image
#   FRONTEND_FINAL_IMAGE — Frontend-final Docker image
#
# Environment variables (optional):
#   MAAGI_BASE_DIR       — Base deployment directory (default: /opt/maagi)
#   API_ROUTER_RULE      — Traefik API router rule
#   WS_ROUTER_RULE       — Traefik WebSocket router rule
#   FRONTEND_ROUTER_RULE — Traefik frontend router rule
#   FRONTEND_V2_ROUTER_RULE — Traefik frontend-v2 router rule
#   TLS_CERT_RESOLVER    — TLS cert resolver (default: letsencrypt)
#   HEALTH_RETRIES       — Number of health check retries (default: 12)
#   HEALTH_INTERVAL      — Seconds between health check retries (default: 10)
#
# Usage:
#   ./deploy-blue-green.sh deploy
#   ./deploy-blue-green.sh switch
#   ./deploy-blue-green.sh rollback
#   ./deploy-blue-green.sh status
#   ./deploy-blue-green.sh cleanup
#   ./deploy-blue-green.sh hold

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

# --- Configuration ---

MAAGI_BASE_DIR="${MAAGI_BASE_DIR:-/opt/maagi}"
ACTIVE_SLOT_FILE="${MAAGI_BASE_DIR}/active-slot"
HOLD_FILE="${MAAGI_BASE_DIR}/.hold-cleanup"

ROUTING_TEMPLATE="${REPO_ROOT}/configs/deployment/traefik/dynamic/routing.yml.tpl"
ROUTING_OUTPUT="${MAAGI_BASE_DIR}/configs/deployment/traefik/dynamic/routing.yml"

APP_COMPOSE="${REPO_ROOT}/docker-compose.production-app.yml"
INFRA_COMPOSE="${REPO_ROOT}/docker-compose.production-infra.yml"

HEALTH_RETRIES="${HEALTH_RETRIES:-12}"
HEALTH_INTERVAL="${HEALTH_INTERVAL:-10}"

# --- Container Runtime Detection ---

detect_compose_cmd() {
    if command -v docker &>/dev/null && docker compose version &>/dev/null 2>&1; then
        echo "docker compose"
    elif command -v podman-compose &>/dev/null; then
        echo "podman-compose"
    elif command -v docker-compose &>/dev/null; then
        echo "docker-compose"
    else
        echo ""
    fi
}

detect_container_cmd() {
    if command -v docker &>/dev/null; then
        echo "docker"
    elif command -v podman &>/dev/null; then
        echo "podman"
    else
        echo ""
    fi
}

COMPOSE_CMD=$(detect_compose_cmd)
CONTAINER_CMD=$(detect_container_cmd)

# --- Logging ---

log_info()  { echo "[INFO]  $(date '+%Y-%m-%d %H:%M:%S') $*"; }
log_warn()  { echo "[WARN]  $(date '+%Y-%m-%d %H:%M:%S') $*"; }
log_error() { echo "[ERROR] $(date '+%Y-%m-%d %H:%M:%S') $*" >&2; }

# --- Slot Logic ---

# Read the active slot from the state file. Returns "blue" or "green".
# If no file exists, defaults to "blue" (first-time setup).
read_active_slot() {
    if [ -f "${ACTIVE_SLOT_FILE}" ]; then
        cat "${ACTIVE_SLOT_FILE}"
    else
        echo "blue"
    fi
}

# Write the active slot to the state file.
write_active_slot() {
    local slot="$1"
    mkdir -p "$(dirname "${ACTIVE_SLOT_FILE}")"
    echo "${slot}" > "${ACTIVE_SLOT_FILE}"
}

# Given a slot, return the opposite slot.
opposite_slot() {
    local slot="$1"
    if [ "${slot}" = "blue" ]; then
        echo "green"
    else
        echo "blue"
    fi
}

# --- Port Mapping ---

# Returns preview ports for a given slot.
# Usage: get_ports <slot>
# Sets: API_PREVIEW_PORT, FE_PREVIEW_PORT, FE_FINAL_PREVIEW_PORT
get_ports() {
    local slot="$1"
    case "${slot}" in
        blue)
            API_PREVIEW_PORT=8081
            FE_PREVIEW_PORT=8082
            FE_FINAL_PREVIEW_PORT=8083
            ;;
        green)
            API_PREVIEW_PORT=8091
            FE_PREVIEW_PORT=8092
            FE_FINAL_PREVIEW_PORT=8093
            ;;
        *)
            log_error "Invalid slot: ${slot}"
            return 1
            ;;
    esac
}

# --- Health Check ---

# Check health of services in a slot.
# Args: <api_port> <fe_port> <fe_final_port>
# Returns: 0 if all healthy, 1 if any failed after retries.
check_health() {
    local api_port="$1"
    local fe_port="$2"
    local fe_final_port="$3"
    local retries="${HEALTH_RETRIES}"
    local interval="${HEALTH_INTERVAL}"

    log_info "Starting health checks (max ${retries} attempts, ${interval}s interval)"

    for attempt in $(seq 1 "${retries}"); do
        local all_healthy=true

        if ! curl -sf "http://localhost:${api_port}/health" > /dev/null 2>&1; then
            all_healthy=false
        fi

        if ! curl -sf "http://localhost:${fe_port}/health" > /dev/null 2>&1; then
            all_healthy=false
        fi

        if ! curl -sf "http://localhost:${fe_final_port}/health" > /dev/null 2>&1; then
            all_healthy=false
        fi

        if [ "${all_healthy}" = "true" ]; then
            log_info "All health checks passed (attempt ${attempt}/${retries})"
            return 0
        fi

        if [ "${attempt}" -lt "${retries}" ]; then
            log_warn "Health check attempt ${attempt}/${retries} failed, retrying in ${interval}s..."
            sleep "${interval}"
        fi
    done

    log_error "Health checks failed after ${retries} attempts"
    return 1
}

# --- Routing Config Generation ---

# Generate Traefik routing config from template for a given slot.
generate_routing_config() {
    local slot="$1"
    local output_file="${2:-${ROUTING_OUTPUT}}"

    if [ ! -f "${ROUTING_TEMPLATE}" ]; then
        log_error "Routing template not found: ${ROUTING_TEMPLATE}"
        return 1
    fi

    # Set defaults for router rules
    export SLOT="${slot}"
    export API_ROUTER_RULE="${API_ROUTER_RULE:-PathPrefix(\`/api\`)}"
    export WS_ROUTER_RULE="${WS_ROUTER_RULE:-PathPrefix(\`/ws\`)}"
    export FRONTEND_ROUTER_RULE="${FRONTEND_ROUTER_RULE:-PathPrefix(\`/\`)}"
    export FRONTEND_V2_ROUTER_RULE="${FRONTEND_V2_ROUTER_RULE:-PathPrefix(\`/v2\`)}"
    export TLS_CERT_RESOLVER="${TLS_CERT_RESOLVER:-letsencrypt}"

    mkdir -p "$(dirname "${output_file}")"
    envsubst < "${ROUTING_TEMPLATE}" > "${output_file}"

    log_info "Generated routing config for slot=${slot} → ${output_file}"
}

# --- Migration Pre-flight ---

# Run database migrations using a one-shot container.
run_migration() {
    local backend_image="${BACKEND_IMAGE:?BACKEND_IMAGE is required}"

    if [ -z "${CONTAINER_CMD}" ]; then
        log_error "No container runtime found (docker or podman required)"
        return 1
    fi

    log_info "Running pre-flight migration with image: ${backend_image}"

    local -a env_args=()
    # Pass database env vars
    [ -n "${DB_HOST:-}" ]               && env_args+=(-e "DB_HOST=${DB_HOST}")
    [ -n "${DB_PORT:-}" ]               && env_args+=(-e "DB_PORT=${DB_PORT}")
    [ -n "${DB_NAME:-}" ]               && env_args+=(-e "DB_NAME=${DB_NAME}")
    [ -n "${DB_USER:-}" ]               && env_args+=(-e "DB_USER=${DB_USER}")
    [ -n "${DB_PASSWORD:-}" ]           && env_args+=(-e "DB_PASSWORD=${DB_PASSWORD}")
    [ -n "${DB_MIGRATION_USER:-}" ]     && env_args+=(-e "DB_MIGRATION_USER=${DB_MIGRATION_USER}")
    [ -n "${DB_MIGRATION_PASSWORD:-}" ] && env_args+=(-e "DB_MIGRATION_PASSWORD=${DB_MIGRATION_PASSWORD}")
    [ -n "${DB_SSLMODE:-}" ]            && env_args+=(-e "DB_SSLMODE=${DB_SSLMODE}")

    if ${CONTAINER_CMD} run --rm \
        --network maagi-network \
        "${env_args[@]}" \
        "${backend_image}" \
        /home/appuser/main migrate up; then
        log_info "Pre-flight migration completed successfully"
        return 0
    else
        log_error "Pre-flight migration failed"
        return 1
    fi
}

# --- Compose Operations ---

# Start a slot's application services.
start_slot() {
    local slot="$1"

    if [ -z "${COMPOSE_CMD}" ]; then
        log_error "No compose tool found"
        return 1
    fi

    get_ports "${slot}"

    log_info "Starting slot=${slot} (API:${API_PREVIEW_PORT}, FE:${FE_PREVIEW_PORT}, FE-Final:${FE_FINAL_PREVIEW_PORT})"

    export SLOT="${slot}"
    export API_PREVIEW_PORT
    export FE_PREVIEW_PORT
    export FE_FINAL_PREVIEW_PORT

    ${COMPOSE_CMD} -f "${APP_COMPOSE}" -p "maagi-${slot}" up -d
}

# Stop and remove a slot's application services.
stop_slot() {
    local slot="$1"

    if [ -z "${COMPOSE_CMD}" ]; then
        log_error "No compose tool found"
        return 1
    fi

    log_info "Stopping slot=${slot}"

    export SLOT="${slot}"
    get_ports "${slot}"
    export API_PREVIEW_PORT
    export FE_PREVIEW_PORT
    export FE_FINAL_PREVIEW_PORT

    ${COMPOSE_CMD} -f "${APP_COMPOSE}" -p "maagi-${slot}" down
}

# --- Subcommands ---

cmd_deploy() {
    local active
    active=$(read_active_slot)
    local target
    target=$(opposite_slot "${active}")

    log_info "=== Blue-Green Deploy ==="
    log_info "Active slot: ${active}"
    log_info "Target slot: ${target}"

    # Step 1: Pull images
    log_info "--- Step 1: Pull images ---"
    if [ -n "${CONTAINER_CMD}" ]; then
        ${CONTAINER_CMD} pull "${BACKEND_IMAGE:?BACKEND_IMAGE is required}"
        ${CONTAINER_CMD} pull "${FRONTEND_IMAGE:?FRONTEND_IMAGE is required}"
        ${CONTAINER_CMD} pull "${FRONTEND_FINAL_IMAGE:?FRONTEND_FINAL_IMAGE is required}"
    fi

    # Step 2: Pre-flight migration
    log_info "--- Step 2: Pre-flight migration ---"
    if ! run_migration; then
        log_error "Migration failed — aborting deploy"
        return 1
    fi

    # Step 3: Start new slot
    log_info "--- Step 3: Start target slot (${target}) ---"
    if ! start_slot "${target}"; then
        log_error "Failed to start slot=${target} — aborting"
        return 1
    fi

    # Step 4: Health check
    log_info "--- Step 4: Health check ---"
    get_ports "${target}"
    if ! check_health "${API_PREVIEW_PORT}" "${FE_PREVIEW_PORT}" "${FE_FINAL_PREVIEW_PORT}"; then
        log_error "Health check failed for slot=${target}"
        log_info "Preview URLs (via SSH tunnel):"
        log_info "  API:          http://localhost:${API_PREVIEW_PORT}/health"
        log_info "  Frontend:     http://localhost:${FE_PREVIEW_PORT}"
        log_info "  Frontend v2:  http://localhost:${FE_FINAL_PREVIEW_PORT}"
        log_error "Deploy halted — run 'rollback' to tear down ${target}, active slot (${active}) is still serving"
        return 1
    fi

    log_info "=== Deploy complete ==="
    log_info "Target slot ${target} is healthy and ready"
    log_info "Preview URLs (via SSH tunnel):"
    log_info "  API:          http://localhost:${API_PREVIEW_PORT}/health"
    log_info "  Frontend:     http://localhost:${FE_PREVIEW_PORT}"
    log_info "  Frontend v2:  http://localhost:${FE_FINAL_PREVIEW_PORT}"
    log_info ""
    log_info "Next steps:"
    log_info "  1. Visually review via SSH tunnel"
    log_info "  2. Run: $0 switch"
}

cmd_switch() {
    local active
    active=$(read_active_slot)
    local target
    target=$(opposite_slot "${active}")

    log_info "=== Switching traffic: ${active} → ${target} ==="

    # Generate routing config pointing to the target slot
    if ! generate_routing_config "${target}"; then
        log_error "Failed to generate routing config"
        return 1
    fi

    # Update active slot file
    write_active_slot "${target}"

    # Remove hold file if present
    rm -f "${HOLD_FILE}"

    log_info "Traffic switched to slot=${target}"
    log_info "Old slot (${active}) is still running for rollback"
    log_info "Run '$0 cleanup' after retention window to remove old slot"
}

cmd_rollback() {
    local active
    active=$(read_active_slot)
    local previous
    previous=$(opposite_slot "${active}")

    log_info "=== Rolling back: ${active} → ${previous} ==="

    # Generate routing config pointing back to the previous slot
    if ! generate_routing_config "${previous}"; then
        log_error "Failed to generate routing config"
        return 1
    fi

    # Revert active slot file
    write_active_slot "${previous}"

    # Tear down the failed slot
    log_info "Tearing down failed slot=${active}"
    stop_slot "${active}" || log_warn "Failed to stop slot=${active} — manual cleanup may be needed"

    log_info "Rollback complete — traffic restored to slot=${previous}"
}

cmd_status() {
    local active
    active=$(read_active_slot)
    local inactive
    inactive=$(opposite_slot "${active}")

    echo "=== Blue-Green Status ==="
    echo "Active slot:   ${active}"
    echo "Inactive slot: ${inactive}"
    echo "Active slot file: ${ACTIVE_SLOT_FILE}"
    echo ""

    if [ -f "${HOLD_FILE}" ]; then
        echo "Hold: ACTIVE (cleanup is paused)"
    else
        echo "Hold: inactive"
    fi
    echo ""

    if [ -n "${CONTAINER_CMD}" ]; then
        echo "--- Container Status ---"
        ${CONTAINER_CMD} ps --filter "name=maagi-api-" --filter "name=maagi-frontend-" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}" 2>/dev/null || \
        ${CONTAINER_CMD} ps --filter "name=maagi-api-" --filter "name=maagi-frontend-" 2>/dev/null || \
        ${CONTAINER_CMD} ps 2>/dev/null | grep -E "maagi-(api|frontend)" || \
        echo "(Could not list containers)"
    else
        echo "(No container runtime found)"
    fi
}

cmd_cleanup() {
    if [ -f "${HOLD_FILE}" ]; then
        log_warn "Cleanup is on hold — run '$0 switch' or remove ${HOLD_FILE} first"
        return 1
    fi

    local active
    active=$(read_active_slot)
    local inactive
    inactive=$(opposite_slot "${active}")

    log_info "=== Cleaning up inactive slot: ${inactive} ==="
    stop_slot "${inactive}" || log_warn "Failed to stop slot=${inactive}"
    log_info "Cleanup complete"
}

cmd_hold() {
    mkdir -p "$(dirname "${HOLD_FILE}")"
    touch "${HOLD_FILE}"
    log_info "Hold activated — automatic cleanup is paused"
    log_info "Both slots will remain running until 'cleanup' or 'switch' is called"
}

cmd_help() {
    cat <<'USAGE'
Usage: deploy-blue-green.sh <command>

Commands:
  deploy    Pull images, run pre-flight migration, start new slot, health check
  switch    Update Traefik routing to the new (healthy) slot
  rollback  Revert routing to previous slot, tear down failed slot
  status    Show active slot, container states, hold status
  cleanup   Tear down inactive slot (respects hold)
  hold      Pause automatic cleanup (keep both slots running)
  help      Show this help message

Environment variables:
  BACKEND_IMAGE          Backend Docker image (required for deploy)
  FRONTEND_IMAGE         Frontend Docker image (required for deploy)
  FRONTEND_FINAL_IMAGE   Frontend-final Docker image (required for deploy)
  DB_HOST                Database host (required for migration)
  MAAGI_BASE_DIR         Base directory (default: /opt/maagi)
  HEALTH_RETRIES         Health check retries (default: 12)
  HEALTH_INTERVAL        Seconds between retries (default: 10)

Examples:
  # Full deploy flow
  BACKEND_IMAGE=ghcr.io/org/backend:v1.2 \
  FRONTEND_IMAGE=ghcr.io/org/frontend:v1.2 \
  FRONTEND_FINAL_IMAGE=ghcr.io/org/frontend-final:v1.2 \
  DB_HOST=10.0.0.2 \
    ./deploy-blue-green.sh deploy

  # Switch traffic after visual review
  ./deploy-blue-green.sh switch

  # Rollback if something goes wrong
  ./deploy-blue-green.sh rollback

  # Check status
  ./deploy-blue-green.sh status
USAGE
}

# --- Main ---

main() {
    local command="${1:-help}"

    case "${command}" in
        deploy)   cmd_deploy   ;;
        switch)   cmd_switch   ;;
        rollback) cmd_rollback ;;
        status)   cmd_status   ;;
        cleanup)  cmd_cleanup  ;;
        hold)     cmd_hold     ;;
        help|--help|-h)
            cmd_help
            ;;
        *)
            log_error "Unknown command: ${command}"
            echo ""
            cmd_help
            return 1
            ;;
    esac
}

# Allow sourcing for testing without executing main
if [ "${BASH_SOURCE[0]}" = "$0" ]; then
    main "$@"
fi
