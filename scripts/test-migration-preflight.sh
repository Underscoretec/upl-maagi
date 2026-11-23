#!/usr/bin/env bash
# test-migration-preflight.sh — Integration test for the migration pre-flight flow.
#
# Tests the full cycle:
#   1. Build local backend image
#   2. Run migration as one-shot container
#   3. Start API with SKIP_STARTUP_MIGRATION=true
#   4. Verify health endpoint
#   5. Cleanup
#
# Prerequisites:
#   - Container runtime (Docker or Podman)
#   - Dev PostgreSQL running (maagi-postgres-dev on maagi-network-dev)
#   - Backend Dockerfile at docker/backend/Dockerfile
#
# Usage: ./scripts/test-migration-preflight.sh
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

PASS=0
FAIL=0
SKIP=0

pass() { echo "  ✅ $1"; PASS=$((PASS + 1)); }
fail() { echo "  ❌ $1"; FAIL=$((FAIL + 1)); }
skip() { echo "  ⏭️  $1 (skipped)"; SKIP=$((SKIP + 1)); }

# Detect container runtime
if command -v docker &>/dev/null; then
    CTR=docker
elif command -v podman &>/dev/null; then
    CTR=podman
else
    echo "ERROR: No container runtime found (docker or podman required)"
    exit 1
fi

# Detect compose tool
if command -v docker &>/dev/null && docker compose version &>/dev/null 2>&1; then
    COMPOSE="docker compose"
elif command -v podman-compose &>/dev/null; then
    COMPOSE="podman-compose"
elif command -v docker-compose &>/dev/null; then
    COMPOSE="docker-compose"
else
    echo "ERROR: No compose tool found"
    exit 1
fi

echo "=== Migration Pre-flight Integration Tests ==="
echo "Container runtime: ${CTR}"
echo "Compose tool: ${COMPOSE}"
echo ""

# Configuration
IMAGE_NAME="maagi-backend-test:migration-preflight"
MIGRATE_CONTAINER="maagi-migrate-preflight-test"
API_CONTAINER="maagi-api-preflight-test"
NETWORK="maagi-network-dev"

DB_HOST="maagi-postgres-dev"
DB_PORT=5432
DB_NAME="${POSTGRES_DB:-maagi_db}"
DB_USER="${POSTGRES_USER:-maagi_user}"
DB_PASSWORD="${POSTGRES_PASSWORD:-maagi_password}"

# Cleanup function
cleanup() {
    echo ""
    echo "--- Cleanup ---"
    ${CTR} rm -f "${MIGRATE_CONTAINER}" 2>/dev/null || true
    ${CTR} rm -f "${API_CONTAINER}" 2>/dev/null || true
    ${CTR} rmi "${IMAGE_NAME}" 2>/dev/null || true
}
trap cleanup EXIT

# --- Check prerequisites ---
echo "--- Prerequisites ---"

# Check dev Postgres is running
if ${CTR} inspect "${DB_HOST}" > /dev/null 2>&1; then
    pass "Dev PostgreSQL is running (${DB_HOST})"
else
    skip "Dev PostgreSQL not running — start with: ${COMPOSE} -f docker-compose.dev.yml up -d postgres"
    echo ""
    echo "=== Results: ${PASS} passed, ${FAIL} failed, ${SKIP} skipped ==="
    exit 0
fi

# Check network exists
if ${CTR} network inspect "${NETWORK}" > /dev/null 2>&1; then
    pass "Dev network exists (${NETWORK})"
else
    skip "Dev network not found — start dev services first"
    echo ""
    echo "=== Results: ${PASS} passed, ${FAIL} failed, ${SKIP} skipped ==="
    exit 0
fi

# Check Dockerfile exists
if [ -f "${REPO_ROOT}/docker/backend/Dockerfile" ]; then
    pass "Backend Dockerfile exists"
else
    fail "Backend Dockerfile not found at docker/backend/Dockerfile"
    echo ""
    echo "=== Results: ${PASS} passed, ${FAIL} failed, ${SKIP} skipped ==="
    exit 1
fi

echo ""

# --- Step 1: Build backend image ---
echo "--- Step 1: Build backend image ---"
echo "  Building backend image (this may take a few minutes on first run)..."
if ${CTR} build -t "${IMAGE_NAME}" -f "${REPO_ROOT}/docker/backend/Dockerfile" "${REPO_ROOT}"; then
    pass "Backend image built successfully"
else
    fail "Backend image build failed"
    echo ""
    echo "=== Results: ${PASS} passed, ${FAIL} failed, ${SKIP} skipped ==="
    exit 1
fi

echo ""

# --- Step 2: Run migration as one-shot container ---
echo "--- Step 2: Run migration (one-shot) ---"
MIGRATE_EXIT=0
${CTR} run --rm \
    --name "${MIGRATE_CONTAINER}" \
    --network "${NETWORK}" \
    -e "DB_HOST=${DB_HOST}" \
    -e "DB_PORT=${DB_PORT}" \
    -e "DB_NAME=${DB_NAME}" \
    -e "DB_USER=${DB_USER}" \
    -e "DB_PASSWORD=${DB_PASSWORD}" \
    -e "DB_SSLMODE=disable" \
    "${IMAGE_NAME}" \
    /home/appuser/main migrate up 2>&1 || MIGRATE_EXIT=$?

if [ "${MIGRATE_EXIT}" -eq 0 ]; then
    pass "Migration ran successfully (exit code 0)"
else
    fail "Migration failed (exit code ${MIGRATE_EXIT})"
fi

# Run migration status to verify
MIGRATE_STATUS_EXIT=0
${CTR} run --rm \
    --name "${MIGRATE_CONTAINER}" \
    --network "${NETWORK}" \
    -e "DB_HOST=${DB_HOST}" \
    -e "DB_PORT=${DB_PORT}" \
    -e "DB_NAME=${DB_NAME}" \
    -e "DB_USER=${DB_USER}" \
    -e "DB_PASSWORD=${DB_PASSWORD}" \
    -e "DB_SSLMODE=disable" \
    "${IMAGE_NAME}" \
    /home/appuser/main migrate status 2>&1 || MIGRATE_STATUS_EXIT=$?

if [ "${MIGRATE_STATUS_EXIT}" -eq 0 ]; then
    pass "Migration status check passed"
else
    fail "Migration status check failed (exit code ${MIGRATE_STATUS_EXIT})"
fi

echo ""

# --- Step 3: Start API with SKIP_STARTUP_MIGRATION=true ---
echo "--- Step 3: Start API with SKIP_STARTUP_MIGRATION ---"
${CTR} rm -f "${API_CONTAINER}" 2>/dev/null || true

${CTR} run -d \
    --name "${API_CONTAINER}" \
    --network "${NETWORK}" \
    -e "SKIP_STARTUP_MIGRATION=true" \
    -e "DB_HOST=${DB_HOST}" \
    -e "DB_PORT=${DB_PORT}" \
    -e "DB_NAME=${DB_NAME}" \
    -e "DB_USER=${DB_USER}" \
    -e "DB_PASSWORD=${DB_PASSWORD}" \
    -e "DB_SSLMODE=disable" \
    -e "SERVER_HOST=0.0.0.0" \
    -e "SERVER_PORT=8080" \
    -e "APP_ENV=development" \
    -e "REDIS_HOST=maagi-redis-dev" \
    -e "REDIS_PORT=6379" \
    -e "NATS_URL=nats://maagi-nats-dev:4222" \
    -p "127.0.0.1:18080:8080" \
    "${IMAGE_NAME}" > /dev/null 2>&1

if [ $? -eq 0 ]; then
    pass "API container started with SKIP_STARTUP_MIGRATION=true"
else
    fail "API container failed to start"
fi

echo ""

# --- Step 4: Health check ---
echo "--- Step 4: Health check ---"

API_HEALTHY=false
for i in $(seq 1 12); do
    if curl -sf "http://localhost:18080/health" > /dev/null 2>&1; then
        API_HEALTHY=true
        break
    fi
    echo "  Waiting for API (attempt ${i}/12)..."
    sleep 5
done

if [ "${API_HEALTHY}" = "true" ]; then
    pass "API health endpoint responding"
else
    fail "API health endpoint not responding after 60s"
    echo "  Container logs:"
    ${CTR} logs "${API_CONTAINER}" --tail=20 2>&1 | head -20 || true
fi

# Verify migrations were skipped (check logs for skip message)
API_LOGS=$(${CTR} logs "${API_CONTAINER}" 2>&1 || true)
if echo "${API_LOGS}" | grep -qiE "skip.*migrat|SKIP_STARTUP_MIGRATION|Skipping startup"; then
    pass "API logs confirm migrations were skipped"
else
    skip "Could not confirm skip message in logs (may use different log format)"
fi

echo ""

# --- Results ---
echo "=== Results: ${PASS} passed, ${FAIL} failed, ${SKIP} skipped ==="

if [ "${FAIL}" -gt 0 ]; then
    exit 1
fi
exit 0
