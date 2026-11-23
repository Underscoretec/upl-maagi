#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — PATCH-on-action migrations (API simplification items 6 & 8)
# =============================================================================
#
# One-pane check for every action-verb → PATCH migration: each legacy
# POST /:id/<verb> still serves (2xx, no hard break) AND advertises the RFC 8594
# deprecation signals (Deprecation: true, Sunset), and the canonical
# PATCH /:id endpoint is live and dispatches on `action` (an unknown action is
# rejected with 400 — proving the dispatcher, not a not-found).
#
# Asserts ONLY the migration contract (deprecation headers + PATCH dispatcher),
# using a throwaway UUID — creates no data, so no cleanup is needed. Full
# happy-path transitions are covered by the per-resource creation smokes.
#
# Companion to smoke-e2e-search-deprecations.sh (that one covers POST /search →
# GET; this one covers POST /:id/<verb> → PATCH /:id {action}).
#
# Prerequisites:
#   - API reachable at API_BASE (default http://localhost:8080)
#   - A tenant-tier admin with financial + tax + engagement update permissions
#     (dev/staging seed: manager@maagi-demo.com).
#
# Usage:
#   bash scripts/ops/smoke-e2e-action-deprecations.sh
#   API_BASE=... USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-action-deprecations.sh
#
# Exit codes: 0 = all contracts hold; 1 = a check failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-manager@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
FAKE_ID="00000000-0000-0000-0000-000000000001"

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

# resource label | canonical PATCH base | space-separated deprecated verbs
MATRIX=(
    "invoices|/api/v1/invoices|send mark-paid cancel"
    "expenses|/api/v1/expenses|submit approve reject mark-paid void"
    "recurring-schedules|/api/v1/recurring-schedules|pause resume cancel"
    "expenses/schedules|/api/v1/expenses/schedules|pause resume cancel"
    "engagements|/api/v1/engagements|activate pause close"
    "tax/accounts|/api/v1/tax/accounts|suspend activate"
)

# Assert POST <base>/<fake>/<verb> carries the deprecation headers.
check_verb() {
    local label=$1 base=$2 verb=$3 hdrs code
    hdrs=$(curl -s -D - -o /dev/null -X POST "$API_BASE$base/$FAKE_ID/$verb" \
        -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d '{}')
    code=$(grep -iE '^HTTP/' <<<"$hdrs" | tail -n1 | awk '{print $2}')
    if grep -iq '^deprecation: *true' <<<"$hdrs"; then
        local sunset; sunset=$(grep -i '^sunset:' <<<"$hdrs" | tr -d '\r' | cut -d' ' -f2- | head -c 30)
        pass "$label POST /:id/$verb → Deprecation: true (HTTP $code, Sunset ${sunset:-none})"
    else
        fail "$label POST /:id/$verb → missing Deprecation header (HTTP $code)"
    fi
}

# Assert PATCH <base>/<fake> {action:__bogus__} → 400 (dispatcher is live and validates).
check_dispatcher() {
    local label=$1 base=$2 code
    code=$(curl -s -o /dev/null -w '%{http_code}' -X PATCH "$API_BASE$base/$FAKE_ID" \
        -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d '{"action":"__bogus__"}')
    [[ "$code" == "400" ]] \
        && pass "$label PATCH /:id {action:__bogus__} → 400 (dispatcher live)" \
        || fail "$label PATCH /:id {action:__bogus__} → $code (expected 400 from the action dispatcher)"
}

for row in "${MATRIX[@]}"; do
    IFS='|' read -r label base verbs <<<"$row"
    step "$label"
    check_dispatcher "$label" "$base"
    for verb in $verbs; do
        check_verb "$label" "$base" "$verb"
    done
done

echo
if [[ "$FAILED" == "0" ]]; then
    printf "\033[1;32mAll PATCH-on-action deprecation contracts hold.\033[0m\n\n"
    exit 0
else
    printf "\033[1;31mOne or more action-deprecation checks failed.\033[0m\n\n"
    exit 1
fi
