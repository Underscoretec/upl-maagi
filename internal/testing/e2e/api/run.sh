#!/usr/bin/env bash
# Run API pagination E2E tests
#
# Usage:
#   ./internal/testing/e2e/api/run.sh             # test against localhost:8080
#   API_BASE_URL=http://host:port ./run.sh    # test against custom URL
#
# Prerequisites: API server must be running (make run-local)

set -euo pipefail
cd "$(dirname "$0")/../../../.."

BASE="${API_BASE_URL:-http://localhost:8080/api/v1}"

echo "══════════════════════════════════════════════════════"
echo "  API Pagination E2E Tests"
echo "  Target: ${BASE}"
echo "══════════════════════════════════════════════════════"
echo ""

# Quick health check
if ! curl -sf "${BASE%/api/v1}/health" > /dev/null 2>&1; then
  echo "ERROR: API server not reachable at ${BASE%/api/v1}/health"
  echo "Start it with: make run-local"
  exit 1
fi

echo "✓ API server is reachable"
echo ""

go test -v -timeout 5m -count=1 ./internal/testing/e2e/api/ "$@"
