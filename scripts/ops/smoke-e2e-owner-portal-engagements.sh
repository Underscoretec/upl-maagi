#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Owner portal engagements
# =============================================================================
#
# Read only. Signs in as an owner portal user and checks GET /owners/me/engagements:
#   - the owner's engagements come back (rental, sales and tax), none in draft
#   - each names its property and has a known type
#   - the type filter keeps only that type; the status filter only that status
#   - an unknown type or status is refused with 400 and its code
#
# API only. Prerequisites: API at API_BASE (default http://localhost:8080); jq; an owner portal login
# (OWNER_EMAIL, OWNER_PASSWORD) or OWNER_TOKEN, for an owner with at least one engagement.
#
# Usage:
#   OWNER_EMAIL=... OWNER_PASSWORD=... bash scripts/ops/smoke-e2e-owner-portal-engagements.sh
#
# Exit: 0 = all checks passed; 1 = a check failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
OWNER_EMAIL="${OWNER_EMAIL:-}"
OWNER_PASSWORD="${OWNER_PASSWORD:-}"
OWNER_TOKEN="${OWNER_TOKEN:-}"

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
http_status() { tail -n 1 <<<"$1"; }
http_body()   { sed '$d' <<<"$1"; }
get() { curl -s -w '\n%{http_code}' -H "Authorization: Bearer $OWNER_TOKEN" "$API_BASE/api/v1/$1"; }
get_ok() {
    local resp; resp=$(get "$1")
    [[ "$(http_status "$resp")" == "200" ]] || fail "GET $1 -> HTTP $(http_status "$resp"): $(http_body "$resp")"
    http_body "$resp"
}
expect_eq() { [[ "$2" == "$3" ]] && pass "$1 = $3" || fail "$1 = $2 (expected $3)"; }
expect_code() {
    [[ "$(http_status "$2")" == "$3" ]] || fail "$1: HTTP $(http_status "$2") (expected $3)"
    grep -q "\"$4\"" <<<"$(http_body "$2")" && pass "$1: $3 $4" || fail "$1: no code $4"
}

command -v jq >/dev/null || fail "jq not installed"

step "Preflight"
curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
if [[ -z "$OWNER_TOKEN" ]]; then
    [[ -n "$OWNER_EMAIL" ]] || fail "set OWNER_EMAIL and OWNER_PASSWORD, or OWNER_TOKEN"
    OWNER_TOKEN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
        -d "$(jq -nc --arg e "$OWNER_EMAIL" --arg p "$OWNER_PASSWORD" '{email:$e, password:$p}')" | jq -r '.data.access_token // empty')
    [[ -n "$OWNER_TOKEN" ]] || fail "Owner login failed for $OWNER_EMAIL"
fi
pass "owner signed in"

step "1. My engagements"
ALL=$(get_ok "owners/me/engagements")
N=$(jq -r '.data | length' <<<"$ALL")
[[ "$N" -ge 1 ]] && pass "engagements: $N" || fail "no engagement (does this owner have one?)"
expect_eq "engagements in draft" "$(jq -r '[.data[] | select(.status == "draft")] | length' <<<"$ALL")" "0"
expect_eq "engagements of an unknown type" "$(jq -r '[.data[] | select(.engagement_type | IN("rental","sales","tax") | not)] | length' <<<"$ALL")" "0"
expect_eq "engagements without a property" "$(jq -r '[.data[] | select(.property_id == null or .property_title == "")] | length' <<<"$ALL")" "0"

step "2. Filters"
for type in $(jq -r '[.data[].engagement_type] | unique | .[]' <<<"$ALL"); do
    ONE=$(get_ok "owners/me/engagements?type=$type")
    expect_eq "type=$type: other types" "$(jq -r --arg t "$type" '[.data[] | select(.engagement_type != $t)] | length' <<<"$ONE")" "0"
    expect_eq "type=$type: count" "$(jq -r '.data | length' <<<"$ONE")" "$(jq -r --arg t "$type" '[.data[] | select(.engagement_type == $t)] | length' <<<"$ALL")"
done
STATUS=$(jq -r '.data[0].status' <<<"$ALL")
expect_eq "status=$STATUS: other statuses" "$(get_ok "owners/me/engagements?status=$STATUS" | jq -r --arg s "$STATUS" '[.data[] | select(.status != $s)] | length')" "0"
expect_code "type=lease" "$(get "owners/me/engagements?type=lease")" 400 "owner.engagements.invalid_type"
expect_code "status=draft" "$(get "owners/me/engagements?status=draft")" 400 "owner.engagements.invalid_status"

printf "\n\033[1;32mOwner portal engagements smoke passed.\033[0m\n\n"
