#!/usr/bin/env bash
# test-deploy-script.sh — Unit tests for deploy-blue-green.sh
#
# Tests slot logic, port mapping, routing config generation, argument parsing,
# and active-slot file operations using temporary directories and mocked commands.
#
# Usage: ./scripts/test-deploy-script.sh
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEPLOY_SCRIPT="${SCRIPT_DIR}/deploy-blue-green.sh"

PASS=0
FAIL=0

pass() { echo "  ✅ $1"; PASS=$((PASS + 1)); }
fail() { echo "  ❌ $1"; FAIL=$((FAIL + 1)); }

# Create temp dir for test state
TEST_DIR=$(mktemp -d)
trap 'rm -rf "${TEST_DIR}"' EXIT

# Source the deploy script to get access to functions
# Override MAAGI_BASE_DIR so it uses our temp dir
export MAAGI_BASE_DIR="${TEST_DIR}"
export ACTIVE_SLOT_FILE="${TEST_DIR}/active-slot"
export HOLD_FILE="${TEST_DIR}/.hold-cleanup"

# We need to source the script to access its functions
# First, override REPO_ROOT-derived paths
export ROUTING_TEMPLATE="${SCRIPT_DIR}/../configs/deployment/traefik/dynamic/routing.yml.tpl"
export ROUTING_OUTPUT="${TEST_DIR}/routing.yml"
export APP_COMPOSE="${SCRIPT_DIR}/../docker-compose.production-app.yml"

# Source functions from the deploy script
source "${DEPLOY_SCRIPT}"

echo "=== Deploy Script Unit Tests ==="
echo ""

# -----------------------------------------------------------------------
echo "--- Slot Logic ---"

# Test: opposite_slot blue → green
result=$(opposite_slot "blue")
if [ "${result}" = "green" ]; then
    pass "opposite_slot blue → green"
else
    fail "opposite_slot blue → green (got: ${result})"
fi

# Test: opposite_slot green → blue
result=$(opposite_slot "green")
if [ "${result}" = "blue" ]; then
    pass "opposite_slot green → blue"
else
    fail "opposite_slot green → blue (got: ${result})"
fi

# Test: read_active_slot with no file → defaults to blue
rm -f "${ACTIVE_SLOT_FILE}"
result=$(read_active_slot)
if [ "${result}" = "blue" ]; then
    pass "read_active_slot defaults to blue when no file"
else
    fail "read_active_slot defaults to blue when no file (got: ${result})"
fi

# Test: write_active_slot + read_active_slot
write_active_slot "green"
result=$(read_active_slot)
if [ "${result}" = "green" ]; then
    pass "write_active_slot green → read_active_slot returns green"
else
    fail "write_active_slot green → read_active_slot (got: ${result})"
fi

# Test: write_active_slot overwrites
write_active_slot "blue"
result=$(read_active_slot)
if [ "${result}" = "blue" ]; then
    pass "write_active_slot overwrites previous value"
else
    fail "write_active_slot overwrites previous value (got: ${result})"
fi

# Test: write_active_slot creates parent directories
rm -rf "${TEST_DIR}/nested"
export ACTIVE_SLOT_FILE="${TEST_DIR}/nested/deep/active-slot"
write_active_slot "green"
result=$(read_active_slot)
export ACTIVE_SLOT_FILE="${TEST_DIR}/active-slot"
if [ "${result}" = "green" ]; then
    pass "write_active_slot creates parent directories"
else
    fail "write_active_slot creates parent directories (got: ${result})"
fi

echo ""

# -----------------------------------------------------------------------
echo "--- Port Mapping ---"

# Test: blue ports
get_ports "blue"
if [ "${API_PREVIEW_PORT}" = "8081" ] && [ "${FE_PREVIEW_PORT}" = "8082" ] && [ "${FE_FINAL_PREVIEW_PORT}" = "8083" ]; then
    pass "Blue slot ports: 8081/8082/8083"
else
    fail "Blue slot ports (got: ${API_PREVIEW_PORT}/${FE_PREVIEW_PORT}/${FE_FINAL_PREVIEW_PORT})"
fi

# Test: green ports
get_ports "green"
if [ "${API_PREVIEW_PORT}" = "8091" ] && [ "${FE_PREVIEW_PORT}" = "8092" ] && [ "${FE_FINAL_PREVIEW_PORT}" = "8093" ]; then
    pass "Green slot ports: 8091/8092/8093"
else
    fail "Green slot ports (got: ${API_PREVIEW_PORT}/${FE_PREVIEW_PORT}/${FE_FINAL_PREVIEW_PORT})"
fi

# Test: invalid slot returns error
if get_ports "invalid" 2>/dev/null; then
    fail "Invalid slot should return error"
else
    pass "Invalid slot returns error"
fi

echo ""

# -----------------------------------------------------------------------
echo "--- Routing Config Generation ---"

# Test: generate routing config for blue slot
if [ -f "${ROUTING_TEMPLATE}" ]; then
    generate_routing_config "blue" "${TEST_DIR}/routing-blue.yml" > /dev/null 2>&1
    if [ -f "${TEST_DIR}/routing-blue.yml" ]; then
        if grep -q "maagi-api-blue" "${TEST_DIR}/routing-blue.yml"; then
            pass "Blue routing config references maagi-api-blue"
        else
            fail "Blue routing config missing maagi-api-blue"
        fi

        if grep -q "maagi-frontend-blue" "${TEST_DIR}/routing-blue.yml"; then
            pass "Blue routing config references maagi-frontend-blue"
        else
            fail "Blue routing config missing maagi-frontend-blue"
        fi

        if grep -q "maagi-frontend-final-blue" "${TEST_DIR}/routing-blue.yml"; then
            pass "Blue routing config references maagi-frontend-final-blue"
        else
            fail "Blue routing config missing maagi-frontend-final-blue"
        fi

        # Validate YAML syntax
        if python3 -c "import sys,yaml; yaml.safe_load(open('${TEST_DIR}/routing-blue.yml'))" 2>/dev/null; then
            pass "Blue routing config is valid YAML"
        else
            fail "Blue routing config is invalid YAML"
        fi
    else
        fail "Blue routing config file not created"
    fi

    # Test: generate routing config for green slot
    generate_routing_config "green" "${TEST_DIR}/routing-green.yml" > /dev/null 2>&1
    if [ -f "${TEST_DIR}/routing-green.yml" ]; then
        if grep -q "maagi-api-green" "${TEST_DIR}/routing-green.yml"; then
            pass "Green routing config references maagi-api-green"
        else
            fail "Green routing config missing maagi-api-green"
        fi

        if grep -q "maagi-frontend-green" "${TEST_DIR}/routing-green.yml"; then
            pass "Green routing config references maagi-frontend-green"
        else
            fail "Green routing config missing maagi-frontend-green"
        fi

        if grep -q "maagi-frontend-final-green" "${TEST_DIR}/routing-green.yml"; then
            pass "Green routing config references maagi-frontend-final-green"
        else
            fail "Green routing config missing maagi-frontend-final-green"
        fi

        if python3 -c "import sys,yaml; yaml.safe_load(open('${TEST_DIR}/routing-green.yml'))" 2>/dev/null; then
            pass "Green routing config is valid YAML"
        else
            fail "Green routing config is invalid YAML"
        fi

        # Verify no cross-slot contamination
        if grep -q "maagi-api-blue" "${TEST_DIR}/routing-green.yml"; then
            fail "Green config contains blue references"
        else
            pass "Green config has no blue references"
        fi
    else
        fail "Green routing config file not created"
    fi

    # Test: generated config has expected router rules
    if grep -q 'PathPrefix' "${TEST_DIR}/routing-blue.yml"; then
        pass "Routing config contains PathPrefix rules"
    else
        fail "Routing config missing PathPrefix rules"
    fi

    if grep -q 'certResolver' "${TEST_DIR}/routing-blue.yml"; then
        pass "Routing config contains certResolver"
    else
        fail "Routing config missing certResolver"
    fi

    if grep -q 'api-ratelimit@file' "${TEST_DIR}/routing-blue.yml"; then
        pass "Routing config references api-ratelimit middleware"
    else
        fail "Routing config missing api-ratelimit middleware"
    fi
else
    echo "  ⏭️  Routing template not found — skipping routing config tests"
fi

echo ""

# -----------------------------------------------------------------------
echo "--- Argument Parsing ---"

# Test: help command exits 0
if "${DEPLOY_SCRIPT}" help > /dev/null 2>&1; then
    pass "help command exits 0"
else
    fail "help command exits non-zero"
fi

# Test: --help flag exits 0
if "${DEPLOY_SCRIPT}" --help > /dev/null 2>&1; then
    pass "--help flag exits 0"
else
    fail "--help flag exits non-zero"
fi

# Test: -h flag exits 0
if "${DEPLOY_SCRIPT}" -h > /dev/null 2>&1; then
    pass "-h flag exits 0"
else
    fail "-h flag exits non-zero"
fi

# Test: invalid command exits non-zero
if "${DEPLOY_SCRIPT}" invalid-command > /dev/null 2>&1; then
    fail "Invalid command should exit non-zero"
else
    pass "Invalid command exits non-zero"
fi

# Test: no args shows help (exits 0)
if "${DEPLOY_SCRIPT}" > /dev/null 2>&1; then
    pass "No args shows help and exits 0"
else
    fail "No args should show help and exit 0"
fi

# Test: help output contains all subcommands
HELP_OUTPUT=$("${DEPLOY_SCRIPT}" help 2>&1)
for cmd in deploy switch rollback status cleanup hold; do
    if echo "${HELP_OUTPUT}" | grep -q "${cmd}"; then
        pass "Help text documents '${cmd}' command"
    else
        fail "Help text missing '${cmd}' command"
    fi
done

echo ""

# -----------------------------------------------------------------------
echo "--- Hold Logic ---"

# Test: hold creates hold file
rm -f "${HOLD_FILE}"
cmd_hold > /dev/null 2>&1
if [ -f "${HOLD_FILE}" ]; then
    pass "cmd_hold creates hold file"
else
    fail "cmd_hold does not create hold file"
fi

# Test: cleanup refuses when hold is active
if cmd_cleanup > /dev/null 2>&1; then
    fail "cleanup should refuse when hold is active"
else
    pass "cleanup refuses when hold is active"
fi

# Test: cleanup proceeds after hold is removed
rm -f "${HOLD_FILE}"
# cleanup will fail because no compose tool or containers, but it should not refuse due to hold
# We just check it doesn't exit with the hold-specific message
CLEANUP_OUTPUT=$(cmd_cleanup 2>&1 || true)
if echo "${CLEANUP_OUTPUT}" | grep -q "on hold"; then
    fail "cleanup should not mention hold after hold file removed"
else
    pass "cleanup does not mention hold after hold file removed"
fi

echo ""

# -----------------------------------------------------------------------
echo "--- Status Command ---"

# Test: status shows active slot
write_active_slot "blue"
STATUS_OUTPUT=$(cmd_status 2>&1)
if echo "${STATUS_OUTPUT}" | grep -q "Active slot:.*blue"; then
    pass "Status shows active slot=blue"
else
    fail "Status does not show active slot=blue"
fi

write_active_slot "green"
STATUS_OUTPUT=$(cmd_status 2>&1)
if echo "${STATUS_OUTPUT}" | grep -q "Active slot:.*green"; then
    pass "Status shows active slot=green"
else
    fail "Status does not show active slot=green"
fi

# Test: status shows hold state
touch "${HOLD_FILE}"
STATUS_OUTPUT=$(cmd_status 2>&1)
if echo "${STATUS_OUTPUT}" | grep -q "Hold:.*ACTIVE"; then
    pass "Status shows hold ACTIVE when hold file exists"
else
    fail "Status does not show hold ACTIVE"
fi

rm -f "${HOLD_FILE}"
STATUS_OUTPUT=$(cmd_status 2>&1)
if echo "${STATUS_OUTPUT}" | grep -q "Hold:.*inactive"; then
    pass "Status shows hold inactive when no hold file"
else
    fail "Status does not show hold inactive"
fi

echo ""

# -----------------------------------------------------------------------
echo "--- Switch Logic ---"

# Test: switch updates active slot and generates routing config
write_active_slot "blue"
# Override routing output to temp dir for test
ROUTING_OUTPUT="${TEST_DIR}/switch-routing.yml"
if cmd_switch > /dev/null 2>&1; then
    new_active=$(read_active_slot)
    if [ "${new_active}" = "green" ]; then
        pass "Switch changes active from blue to green"
    else
        fail "Switch should change active to green (got: ${new_active})"
    fi

    if [ -f "${TEST_DIR}/switch-routing.yml" ] && grep -q "maagi-api-green" "${TEST_DIR}/switch-routing.yml"; then
        pass "Switch generates routing config for green"
    else
        fail "Switch did not generate correct routing config"
    fi
else
    fail "Switch command failed"
fi

# Test: switch removes hold file
touch "${HOLD_FILE}"
write_active_slot "green"
cmd_switch > /dev/null 2>&1
if [ ! -f "${HOLD_FILE}" ]; then
    pass "Switch removes hold file"
else
    fail "Switch should remove hold file"
fi

echo ""

# -----------------------------------------------------------------------
echo "--- Rollback Logic ---"

# Rollback will try to stop a slot (which will fail without containers) but
# should still update routing and active slot file
write_active_slot "green"
ROUTING_OUTPUT="${TEST_DIR}/rollback-routing.yml"
cmd_rollback > /dev/null 2>&1 || true  # ignore compose failures
rolled_back=$(read_active_slot)
if [ "${rolled_back}" = "blue" ]; then
    pass "Rollback reverts active from green to blue"
else
    fail "Rollback should revert to blue (got: ${rolled_back})"
fi

if [ -f "${TEST_DIR}/rollback-routing.yml" ] && grep -q "maagi-api-blue" "${TEST_DIR}/rollback-routing.yml"; then
    pass "Rollback generates routing config for blue"
else
    fail "Rollback did not generate correct routing config"
fi

echo ""

# -----------------------------------------------------------------------
echo "--- Container Runtime Detection ---"

# Test: detect functions return something (or empty on CI without container runtime)
DETECTED_COMPOSE=$(detect_compose_cmd)
DETECTED_CONTAINER=$(detect_container_cmd)
if [ -n "${DETECTED_COMPOSE}" ]; then
    pass "Detected compose tool: ${DETECTED_COMPOSE}"
else
    pass "No compose tool detected (OK for CI/test environments)"
fi

if [ -n "${DETECTED_CONTAINER}" ]; then
    pass "Detected container runtime: ${DETECTED_CONTAINER}"
else
    pass "No container runtime detected (OK for CI/test environments)"
fi

echo ""

# -----------------------------------------------------------------------
echo "=== Results: ${PASS} passed, ${FAIL} failed ==="

if [ "${FAIL}" -gt 0 ]; then
    exit 1
fi
exit 0
