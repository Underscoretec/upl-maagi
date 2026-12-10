#!/usr/bin/env bash
# test-compose-validity.sh — Validates production compose files for blue-green deployment.
#
# Checks:
# 1. YAML syntax validity for infra + app compose files
# 2. Service separation (no overlap between infra and app)
# 3. Network consistency (both reference external maagi-network)
# 4. App compose has zero Traefik Docker labels
# 5. Infra compose has zero application services
# 6. App compose SKIP_STARTUP_MIGRATION is set
# 7. Routing template generates valid YAML for both slots
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

INFRA_COMPOSE="${REPO_ROOT}/docker-compose.production-infra.yml"
APP_COMPOSE="${REPO_ROOT}/docker-compose.production-app.yml"
ROUTING_TEMPLATE="${REPO_ROOT}/configs/deployment/traefik/dynamic/routing.yml.tpl"

PASS=0
FAIL=0
SKIP=0

pass() { echo "  ✅ $1"; PASS=$((PASS + 1)); }
fail() { echo "  ❌ $1"; FAIL=$((FAIL + 1)); }
skip() { echo "  ⏭️  $1 (skipped)"; SKIP=$((SKIP + 1)); }

# Detect container compose tool: docker compose, podman-compose, or docker-compose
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

COMPOSE_CMD=$(detect_compose_cmd)

# compose_config runs the detected compose tool with "config" to validate and render
# a compose file. Args: env vars are set by the caller; $1 = compose file path.
compose_config() {
    local compose_file="$1"
    shift
    if [ -z "${COMPOSE_CMD}" ]; then
        # Fallback: validate YAML syntax only via python3
        python3 -c "import sys,yaml; yaml.safe_load(open('${compose_file}'))" 2>/dev/null
        return $?
    fi
    ${COMPOSE_CMD} -f "${compose_file}" config "$@" 2>/dev/null
}

# compose_config_services lists service names from a compose file.
compose_config_services() {
    local compose_file="$1"
    if [ -z "${COMPOSE_CMD}" ]; then
        # Fallback: extract top-level keys under "services:" via python3
        python3 -c "
import yaml, sys
with open('${compose_file}') as f:
    data = yaml.safe_load(f)
for svc in data.get('services', {}):
    print(svc)
" 2>/dev/null
        return $?
    fi
    ${COMPOSE_CMD} -f "${compose_file}" config --services 2>/dev/null
}

echo "=== Compose Validity Tests ==="
if [ -n "${COMPOSE_CMD}" ]; then
    echo "Using compose tool: ${COMPOSE_CMD}"
else
    echo "No compose tool found — falling back to python3 YAML validation"
fi
echo ""

# --- Infra Compose ---
echo "--- Infrastructure Compose ---"

if [ ! -f "${INFRA_COMPOSE}" ]; then
    skip "docker-compose.production-infra.yml not found"
else
    # 1. YAML syntax validity
    if compose_config "${INFRA_COMPOSE}" > /dev/null 2>&1; then
        pass "Infra compose YAML is valid"
    else
        fail "Infra compose YAML is invalid"
    fi

    # 2. Expected infra services present
    INFRA_SERVICES=$(compose_config_services "${INFRA_COMPOSE}" 2>/dev/null || true)

    for svc in traefik redis nats vault vault-unseal observability otel-collector; do
        if echo "${INFRA_SERVICES}" | grep -q "^${svc}$"; then
            pass "Infra has service: ${svc}"
        else
            fail "Infra missing service: ${svc}"
        fi
    done

    # 3. No app services in infra (check raw file — compose config may rename)
    INFRA_RAW=$(cat "${INFRA_COMPOSE}")
    for svc in maagi-api maagi-frontend maagi-frontend-final; do
        if echo "${INFRA_RAW}" | grep -q "${svc}"; then
            fail "Infra contains app service: ${svc}"
        else
            pass "Infra does not contain: ${svc}"
        fi
    done

    # 4. Network is external
    if grep -A2 "maagi-network" "${INFRA_COMPOSE}" | grep -q "external: true"; then
        pass "Infra network maagi-network is external"
    else
        fail "Infra network maagi-network is not external"
    fi
fi

echo ""
echo "--- Application Compose ---"

if [ ! -f "${APP_COMPOSE}" ]; then
    skip "docker-compose.production-app.yml not found"
else
    # 1. YAML syntax validity (check raw YAML since compose tools may fail on ${SLOT})
    if python3 -c "import yaml; yaml.safe_load(open('${APP_COMPOSE}'))" 2>/dev/null; then
        pass "App compose YAML is valid"
    else
        fail "App compose YAML is invalid"
    fi

    # 2. Check slot variable usage
    for slot_ref in 'maagi-api-${SLOT}' 'maagi-frontend-${SLOT}' 'maagi-frontend-final-${SLOT}'; do
        # shellcheck disable=SC2016
        if grep -q '${SLOT}' "${APP_COMPOSE}"; then
            pass "App compose uses \${SLOT} variable"
            break
        else
            fail "App compose missing \${SLOT} variable"
            break
        fi
    done

    # 3. Exactly 3 services
    APP_SERVICES=$(python3 -c "
import yaml
with open('${APP_COMPOSE}') as f:
    data = yaml.safe_load(f)
for svc in data.get('services', {}):
    print(svc)
" 2>/dev/null || true)
    SERVICE_COUNT=$(echo "${APP_SERVICES}" | grep -c . || true)
    if [ "${SERVICE_COUNT}" -eq 3 ]; then
        pass "App compose has exactly 3 services"
    else
        fail "App compose has ${SERVICE_COUNT} services (expected 3)"
    fi

    # 4. No infra services
    for svc in traefik redis nats vault vault-unseal observability otel-collector; do
        if echo "${APP_SERVICES}" | grep -q "^${svc}$"; then
            fail "App contains infra service: ${svc}"
        else
            pass "App does not contain infra service: ${svc}"
        fi
    done

    # 5. No Traefik Docker labels
    APP_RAW=$(cat "${APP_COMPOSE}")
    if echo "${APP_RAW}" | grep -q "traefik.enable"; then
        fail "App compose has Traefik Docker labels"
    else
        pass "App compose has no Traefik Docker labels"
    fi

    # 6. SKIP_STARTUP_MIGRATION is set
    if echo "${APP_RAW}" | grep -q "SKIP_STARTUP_MIGRATION"; then
        pass "App compose has SKIP_STARTUP_MIGRATION"
    else
        fail "App compose missing SKIP_STARTUP_MIGRATION"
    fi

    # 7. Network is external
    if grep -A2 "maagi-network" "${APP_COMPOSE}" | grep -q "external: true"; then
        pass "App network maagi-network is external"
    else
        fail "App network maagi-network is not external"
    fi
fi

echo ""
echo "--- Service Separation ---"

if [ -f "${INFRA_COMPOSE}" ] && [ -f "${APP_COMPOSE}" ]; then
    INFRA_SVCS=$(compose_config_services "${INFRA_COMPOSE}" 2>/dev/null | sort)
    APP_SVCS=$(python3 -c "
import yaml
with open('${APP_COMPOSE}') as f:
    data = yaml.safe_load(f)
for svc in sorted(data.get('services', {})):
    print(svc)
" 2>/dev/null)

    OVERLAP=$(comm -12 <(echo "${INFRA_SVCS}") <(echo "${APP_SVCS}"))
    if [ -z "${OVERLAP}" ]; then
        pass "No service overlap between infra and app compose"
    else
        fail "Service overlap: ${OVERLAP}"
    fi
else
    skip "Cannot check separation — one or both compose files missing"
fi

echo ""
echo "--- Routing Template ---"

if [ ! -f "${ROUTING_TEMPLATE}" ]; then
    skip "Routing template not found at ${ROUTING_TEMPLATE}"
else
    for slot in blue green; do
        # Export all required vars for envsubst
        export SLOT="${slot}"
        export API_ROUTER_RULE="PathPrefix(\`/api\`)"
        export WS_ROUTER_RULE="PathPrefix(\`/ws\`)"
        export FRONTEND_ROUTER_RULE="PathPrefix(\`/\`)"
        export FRONTEND_V2_ROUTER_RULE="PathPrefix(\`/v2\`)"
        export TLS_CERT_RESOLVER="letsencrypt"

        GENERATED=$(envsubst < "${ROUTING_TEMPLATE}" 2>/dev/null)
        if echo "${GENERATED}" | python3 -c "import sys,yaml; yaml.safe_load(sys.stdin)" 2>/dev/null; then
            pass "Routing template generates valid YAML (SLOT=${slot})"
        else
            fail "Routing template generates invalid YAML (SLOT=${slot})"
        fi

        if echo "${GENERATED}" | grep -q "maagi-api-${slot}"; then
            pass "Routing template references maagi-api-${slot}"
        else
            fail "Routing template missing maagi-api-${slot}"
        fi
    done
fi

echo ""
echo "--- Traefik Static Config ---"

TRAEFIK_YML="${REPO_ROOT}/configs/deployment/traefik/traefik.yml"
if [ -f "${TRAEFIK_YML}" ]; then
    if grep -q "network: maagi-network" "${TRAEFIK_YML}"; then
        pass "Traefik static config uses external network name (maagi-network)"
    elif grep -q "network: maagi_maagi-network" "${TRAEFIK_YML}"; then
        fail "Traefik static config still uses compose-prefixed network (maagi_maagi-network)"
    else
        skip "Could not determine network name in traefik.yml"
    fi
else
    skip "traefik.yml not found"
fi

# The staging stack creates the network itself: without a fixed name compose
# prefixes it, traefik.yml's name no longer matches, and Traefik may pick a
# network it can't reach for containers on two.
VPS_COMPOSE="${REPO_ROOT}/docker-compose.vps.yml"
if [ -f "${VPS_COMPOSE}" ]; then
    if awk '/^networks:/{n=1} n && /^  maagi-network:/{m=1; next} m && /^  [^ ]/{exit} m && /name: maagi-network$/{found=1} END{exit !found}' "${VPS_COMPOSE}"; then
        pass "Staging compose names its network maagi-network"
    else
        fail "Staging compose network has no fixed name (compose would create maagi_maagi-network)"
    fi
fi

echo ""
echo "=== Results: ${PASS} passed, ${FAIL} failed, ${SKIP} skipped ==="

if [ "${FAIL}" -gt 0 ]; then
    exit 1
fi
exit 0
