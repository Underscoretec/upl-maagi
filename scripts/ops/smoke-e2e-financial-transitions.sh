#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Financial PATCH-on-action rollout (API simplification item 6)
# =============================================================================
#
# Exercises the financial module's newly-migrated PATCH-on-action surface across
# five resources by asserting, for each, that (a) the new PATCH dispatcher
# rejects an unknown action with a 400 and (b) the legacy action-verb POSTs now
# carry RFC 8594 deprecation headers:
#
#   ledger-adjustments   PATCH /ledger-adjustments/:id
#                        (submit|approve|second-approve|reject|post|reverse)
#   owner advances       PATCH /owners/:id/advances/:advance_id
#                        (approve|reject|write-off)
#   renter accounts      PATCH /accounts/renters/:id
#                        (initiate-settlement|complete-settlement|write-off|escalate)
#   payment destinations PATCH /payment-destinations/:id (verify)
#   payments             PATCH /payments/:id (refund)
#
# Every dispatcher peeks the body's `action` before touching the database, and
# the deprecation middleware runs before the handler, so both checks are valid
# with throwaway IDs — no fixture graph is created and nothing is mutated, hence
# no cleanup. (Full positive/negative transition paths need heavy financial
# fixtures — renter/lease/account/adjustment graphs — and are a follow-up; the
# delegated handlers themselves are the same ones already covered by their unit
# tests, now reached via PATCH.)
#
# Prerequisites: API at API_BASE (default http://localhost:8080); jq; a user with
# financial read/update/create (dev seed: admin@maagi-demo.com).
#
# Usage:
#   bash scripts/ops/smoke-e2e-financial-transitions.sh
#
# Exit: 0 = all checks passed; 1 = a step failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"

# --clean/--keep accepted for parity with the other smokes (this one creates
# nothing, so both are no-ops).
for arg in "$@"; do case "$arg" in
    --clean|--keep) ;;
    -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac; done

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
require_jq() { command -v jq >/dev/null || fail "jq not installed"; }

FAKE=00000000-0000-0000-0000-000000000001

assert_dispatcher_400() { # url label
    local code; code=$(curl -s -o /dev/null -w '%{http_code}' -X PATCH "$1" \
        -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"action":"__bogus__"}')
    [[ "$code" == "400" ]] && pass "$2 -> HTTP 400" || fail "$2 -> HTTP $code (expected 400; if 403 the user lacks financial perms)"
}
assert_deprecated() { # method path
    local h; h=$(curl -s -D - -o /dev/null -X "$1" "$API_BASE$2" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{}')
    grep -iqE '^deprecation: *(true|@[0-9]+)' <<<"$h" && pass "$1 $2 carries a Deprecation header" || fail "$1 $2 missing Deprecation header"
}

require_jq
step "Preflight"
curl -sf "$API_BASE/api/v1/rental/health" >/dev/null || curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"

step "1. Ledger adjustments: dispatcher + deprecated verbs"
assert_dispatcher_400 "$API_BASE/api/v1/ledger-adjustments/$FAKE" "PATCH /ledger-adjustments/:id {action:__bogus__}"
for v in submit approve second-approve reject post reverse; do assert_deprecated POST "/api/v1/ledger-adjustments/$FAKE/$v"; done

step "2. Owner advances: dispatcher + deprecated verbs"
assert_dispatcher_400 "$API_BASE/api/v1/owners/$FAKE/advances/$FAKE" "PATCH /owners/:id/advances/:advance_id {action:__bogus__}"
for v in approve reject write-off; do assert_deprecated POST "/api/v1/owners/$FAKE/advances/$FAKE/$v"; done

step "3. Renter accounts: dispatcher + deprecated verbs"
assert_dispatcher_400 "$API_BASE/api/v1/accounts/renters/$FAKE" "PATCH /accounts/renters/:id {action:__bogus__}"
for v in initiate-settlement complete-settlement write-off escalate; do assert_deprecated POST "/api/v1/accounts/renters/$FAKE/$v"; done

step "4. Payment destinations: dispatcher + deprecated verb"
assert_dispatcher_400 "$API_BASE/api/v1/payment-destinations/$FAKE" "PATCH /payment-destinations/:id {action:__bogus__}"
assert_deprecated POST "/api/v1/payment-destinations/$FAKE/verify"

step "5. Payments: dispatcher + deprecated verb"
assert_dispatcher_400 "$API_BASE/api/v1/payments/$FAKE" "PATCH /payments/:id {action:__bogus__}"
assert_deprecated POST "/api/v1/payments/$FAKE/refund"

printf "\n\033[1;32mFinancial transition smoke passed — all checks green.\033[0m\n\n"
