#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — POST /:resource/search deprecations (API simplification item 9)
# =============================================================================
#
# One-pane check that every legacy POST /search endpoint retired in the generic-
# query rollout still serves (2xx, no hard break) AND advertises the RFC 8594
# deprecation signals (Deprecation: true, Sunset, Link rel="successor-version"),
# and that each advertised successor GET is reachable (2xx).
#
# Covers the resources whose GET is bespoke or lacks a pgx read path
# (properties, maintenance requests/work-orders/contractors, rent-payments) plus
# leases + renters (which also have their own dedicated query smokes:
# smoke-e2e-lease-search.sh / smoke-e2e-renter-search.sh). This script asserts
# ONLY the deprecation contract — it creates no data, so no cleanup is needed.
#
# Prerequisites:
#   - API reachable at API_BASE (default http://localhost:8080)
#   - Tenant-tier admin user (dev/staging seed: manager@maagi-demo.com)
#
# Usage:
#   bash scripts/ops/smoke-e2e-search-deprecations.sh
#   API_BASE=... USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-search-deprecations.sh
#
# Exit codes: 0 = all deprecation contracts hold; 1 = a check failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-manager@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; FAILED=1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }
FAILED=0

command -v curl >/dev/null || { echo "curl required"; exit 1; }

step "Preflight"
if ! curl -sf "$API_BASE/api/v1/rental/health" >/dev/null && ! curl -sf "$API_BASE/health" >/dev/null; then
    echo "API not reachable at $API_BASE"; exit 1
fi
pass "API responding at $API_BASE"

LOGIN_BODY=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(printf '%s' "$LOGIN_BODY" | sed -n 's/.*"access_token":"\([^"]*\)".*/\1/p')
[[ -n "$TOKEN" ]] || { echo "Login failed for $USER_EMAIL"; exit 1; }
pass "Authenticated as $USER_EMAIL"

# resource | POST search path | successor GET path
MATRIX=(
    "leases|/api/v1/leases/search|/api/v1/leases"
    "renters|/api/v1/renters/search|/api/v1/renters"
    "rent-payments|/api/v1/rent-payments/search|/api/v1/rent-payments"
    "properties|/api/v1/properties/search|/api/v1/properties"
    "maintenance-requests|/api/v1/maintenance/requests/search|/api/v1/maintenance/requests"
    "maintenance-work-orders|/api/v1/maintenance/work-orders/search|/api/v1/maintenance/work-orders"
    "maintenance-contractors|/api/v1/maintenance/contractors/search|/api/v1/maintenance/contractors"
)

check_deprecation() {
    local name=$1 postPath=$2 getPath=$3
    local hdrs code

    hdrs=$(curl -s -D - -o /dev/null -X POST "$API_BASE$postPath" \
        -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d '{}')
    code=$(grep -iE '^HTTP/' <<<"$hdrs" | tail -n1 | awk '{print $2}')

    [[ "$code" =~ ^2[0-9][0-9]$ ]] \
        && pass "$name: POST $postPath serves (HTTP $code)" \
        || fail "$name: POST $postPath returned $code (expected 2xx)"

    grep -iq '^deprecation: *true' <<<"$hdrs" \
        && pass "$name: Deprecation: true" \
        || fail "$name: missing Deprecation header"

    grep -iq '^sunset:' <<<"$hdrs" \
        && pass "$name: Sunset $(grep -i '^sunset:' <<<"$hdrs" | tr -d '\r' | cut -d' ' -f2-)" \
        || fail "$name: missing Sunset header"

    if grep -iq "^link:.*<$getPath>.*successor-version" <<<"$hdrs"; then
        pass "$name: Link → successor $getPath"
    else
        fail "$name: Link successor mismatch (want $getPath). Got: $(grep -i '^link:' <<<"$hdrs" | tr -d '\r')"
    fi

    code=$(curl -s -o /dev/null -w '%{http_code}' "$API_BASE$getPath?page_size=1" -H "Authorization: Bearer $TOKEN")
    [[ "$code" =~ ^2[0-9][0-9]$ ]] \
        && pass "$name: successor GET $getPath reachable (HTTP $code)" \
        || fail "$name: successor GET $getPath returned $code"
}

for row in "${MATRIX[@]}"; do
    IFS='|' read -r name postPath getPath <<<"$row"
    step "$name"
    check_deprecation "$name" "$postPath" "$getPath"
done

echo
if [[ "$FAILED" == "0" ]]; then
    printf "\033[1;32mAll POST /search deprecation contracts hold.\033[0m\n\n"
    exit 0
else
    printf "\033[1;31mOne or more deprecation checks failed.\033[0m\n\n"
    exit 1
fi
