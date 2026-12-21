#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Owner-approved tax funding plans and the owner tax reserve (P0.3 part A)
# =============================================================================
#
# Read checks (default, safe on any tenant — nothing is written):
#   - the funding plans list answers (paged)
#   - the owner funds list carries tax_reserved per owner and in the totals, and every owner's
#     available = balance + deferred - in_progress - tax_reserved
#   - an unknown plan is 404 with its code
#
# Write checks (--write), on an active tax engagement whose owner has no plan yet:
#   - draft a version (the plan is created with it), revise the draft, propose it
#   - a second version while one is in negotiation is refused (409)
#   - with an owner portal login (OWNER_EMAIL and OWNER_PASSWORD, for an owner whose tax engagement
#     is used): the owner sees the proposal and approves it, the version is active from today, then
#     the agency terminates it with a reason
#   - without one: the agency withdraws the proposal
#   The plan and its versions stay (plans have no delete); the script prints the plan id.
#
# API only. Prerequisites: API at API_BASE (default http://localhost:8080); jq; an agency user with
# tax:view and tax:plan_propose, or TOKEN set to a valid access token.
#
# Usage:
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-tax-funding-plans.sh
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-tax-funding-plans.sh --write
#   ... OWNER_EMAIL=... OWNER_PASSWORD=... OWNER_ID=... bash scripts/ops/smoke-e2e-tax-funding-plans.sh --write
#
# Exit: 0 = all checks passed; 1 = a check failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-manager@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
OWNER_EMAIL="${OWNER_EMAIL:-}"
OWNER_PASSWORD="${OWNER_PASSWORD:-}"
OWNER_ID="${OWNER_ID:-}"
TOKEN="${TOKEN:-}"
TODAY=$(date -u +%Y-%m-%d)

WRITE=false
for arg in "$@"; do case "$arg" in
    --write) WRITE=true ;;
    -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac; done

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }
http_status() { tail -n 1 <<<"$1"; }
http_body()   { sed '$d' <<<"$1"; }

curl_as() { # token, method, url, [body]
    local tok=$1 method=$2 url=$3 body=${4:-}
    local args=(-s -w '\n%{http_code}' -X "$method" -H "Authorization: Bearer $tok" -H "Content-Type: application/json")
    [[ -n "$body" ]] && args+=(-d "$body")
    curl "${args[@]}" "$url"
}
curl_json() { curl_as "$TOKEN" "$@"; }
get_ok() {
    local resp
    resp=$(curl_json GET "$API_BASE/api/v1/$1")
    [[ "$(http_status "$resp")" == "200" ]] || fail "GET $1 -> HTTP $(http_status "$resp"): $(http_body "$resp")"
    http_body "$resp"
}
expect_eq() { [[ "$2" == "$3" ]] && pass "$1 = $3" || fail "$1 = $2 (expected $3)"; }
expect_code() { # label, response, http status, error code
    [[ "$(http_status "$2")" == "$3" ]] || fail "$1: HTTP $(http_status "$2") (expected $3): $(http_body "$2")"
    grep -q "\"$4\"" <<<"$(http_body "$2")" && pass "$1: $3 $4" || fail "$1: no code $4 in $(http_body "$2")"
}
login() {
    curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
        -d "$(jq -nc --arg e "$1" --arg p "$2" '{email:$e, password:$p}')" | jq -r '.data.access_token // empty'
}

command -v jq >/dev/null || fail "jq not installed"

step "Preflight"
curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
if [[ -z "$TOKEN" ]]; then
    TOKEN=$(login "$USER_EMAIL" "$USER_PASSWORD")
    [[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
    pass "Authenticated as $USER_EMAIL"
else
    pass "Using the TOKEN given"
fi

# ----- read -------------------------------------------------------------------
step "1. Funding plans"
PLANS=$(get_ok "tax/funding-plans?page_size=5")
pass "funding plans: $(jq -r '.data.total' <<<"$PLANS")"
expect_code "unknown plan" "$(curl_json GET "$API_BASE/api/v1/tax/funding-plans/00000000-0000-0000-0000-000000000001")" 404 "tax.funding_plan.not_found"

step "2. Owner funds carry the tax reserve"
FUNDS=$(get_ok "accounts/owners/funds?page_size=100")
[[ "$(jq -r '.data.totals | has("tax_reserved")' <<<"$FUNDS")" == "true" ]] && pass "totals.tax_reserved present" || fail "totals.tax_reserved missing"
BAD=$(jq -r '[.data.owners[] | select(has("tax_reserved") | not)] | length' <<<"$FUNDS")
expect_eq "owners without tax_reserved" "$BAD" "0"
WRONG=$(jq -r '[.data.owners[] | select(.available != (.balance + .deferred - .in_progress - .tax_reserved))] | length' <<<"$FUNDS")
expect_eq "owners whose available is not balance + deferred - in progress - reserved" "$WRONG" "0"

if ! $WRITE; then
    printf "\n\033[1;32mFunding plans smoke passed (read checks).\033[0m\n\n"
    exit 0
fi

# ----- write ------------------------------------------------------------------
OWNER_TOKEN=""
if [[ -n "$OWNER_EMAIL" ]]; then
    [[ -n "$OWNER_ID" ]] || fail "OWNER_ID is required with OWNER_EMAIL"
    OWNER_TOKEN=$(login "$OWNER_EMAIL" "$OWNER_PASSWORD")
    [[ -n "$OWNER_TOKEN" ]] || fail "Owner login failed for $OWNER_EMAIL"
    pass "Owner authenticated as $OWNER_EMAIL"
fi

step "3. Pick a tax engagement whose owner has no plan"
ENGAGEMENTS=$(get_ok "engagements?type=tax&status=active&page_size=100")
MANDATE=""; PLAN_OWNER=""
if [[ -n "$OWNER_TOKEN" ]]; then
    mine=$(curl_as "$OWNER_TOKEN" GET "$API_BASE/api/v1/owners/me/tax/funding-plans")
    [[ "$(http_status "$mine")" == "200" ]] && pass "owner portal plans answer" || fail "owner portal plans -> HTTP $(http_status "$mine")"
fi
for row in $(jq -r '.data.items[] | "\(.id)|\(.owner_id)"' <<<"$ENGAGEMENTS"); do
    eid=${row%%|*}; oid=${row##*|}
    # With an owner login, use that owner's own engagement (OWNER_ID).
    [[ -n "$OWNER_ID" && "$oid" != "$OWNER_ID" ]] && continue
    # Usable: the owner has no plan, or (with an owner login) a plan with nothing active or in negotiation.
    plans=$(get_ok "tax/funding-plans?owner_id=$oid&page_size=1")
    n=$(jq -r '.data.total' <<<"$plans")
    busy=$(jq -r '[.data.items[] | select(.awaiting_owner or .active_version_id != null)] | length' <<<"$plans")
    if [[ "$n" == "0" || ( -n "$OWNER_ID" && "$busy" == "0" ) ]]; then MANDATE=$eid; PLAN_OWNER=$oid; break; fi
done
[[ -n "$MANDATE" ]] || fail "no active tax engagement whose owner has no plan in progress"
pass "engagement $MANDATE (owner $PLAN_OWNER)"

step "4. Draft, revise and propose"
TERMS=$(jq -nc --arg m "$MANDATE" --arg d "$TODAY" '{mandate_id:$m, frequency:"monthly", amount_method:"fixed", fixed_amount:25000,
    covers_all_properties:true, effective_from:$d, shortfall_rule:"request_funds", termination_handling:"release_to_owner",
    notes:"Smoke test plan"}')
RESP=$(curl_json POST "$API_BASE/api/v1/tax/funding-plans" "$TERMS")
expect_eq "draft: HTTP" "$(http_status "$RESP")" "201"
BODY=$(http_body "$RESP")
PLAN_ID=$(jq -r '.data.plan_id // .data.id' <<<"$BODY")
# Versions come newest first: the draft just made is versions[0].
VERSION_ID=$(get_ok "tax/funding-plans/$PLAN_ID" | jq -r '.data.versions[0].id')
expect_eq "new version status" "$(get_ok "tax/funding-plans/$PLAN_ID" | jq -r '.data.versions[0].status')" "draft"
RESP=$(curl_json PATCH "$API_BASE/api/v1/tax/funding-plans/versions/$VERSION_ID" "$(jq -c '.fixed_amount = 30000 | del(.mandate_id)' <<<"$TERMS")")
expect_eq "revise draft: HTTP" "$(http_status "$RESP")" "200"
expect_eq "revised amount" "$(get_ok "tax/funding-plans/$PLAN_ID" | jq -r '.data.versions[0].fixed_amount')" "30000"
RESP=$(curl_json PATCH "$API_BASE/api/v1/tax/funding-plans/versions/$VERSION_ID" '{"action":"propose"}')
expect_eq "propose: HTTP" "$(http_status "$RESP")" "200"
expect_eq "status after propose" "$(get_ok "tax/funding-plans/$PLAN_ID" | jq -r '.data.versions[0].status')" "proposed"
expect_eq "awaiting owner" "$(get_ok "tax/funding-plans/$PLAN_ID" | jq -r '.data.awaiting_owner')" "true"
expect_code "second version in negotiation" "$(curl_json POST "$API_BASE/api/v1/tax/funding-plans" "$TERMS")" 409 "tax.funding_plan.version_in_negotiation"
expect_code "propose again" "$(curl_json PATCH "$API_BASE/api/v1/tax/funding-plans/versions/$VERSION_ID" '{"action":"propose"}')" 409 "tax.funding_plan.not_draft"

if [[ -n "$OWNER_TOKEN" ]]; then
    step "5. The owner approves in the portal"
    MINE=$(curl_as "$OWNER_TOKEN" GET "$API_BASE/api/v1/owners/me/tax/funding-plans")
    [[ "$(http_body "$MINE" | jq -r --arg p "$PLAN_ID" '[.data.items[] | select(.id == $p and .awaiting_owner)] | length')" == "1" ]] \
        && pass "the owner sees the proposal" || fail "the proposal is not in the owner's portal (is $OWNER_EMAIL the engagement's owner?)"
    RESP=$(curl_as "$OWNER_TOKEN" PATCH "$API_BASE/api/v1/owners/me/tax/funding-plans/versions/$VERSION_ID" '{"action":"approve"}')
    expect_eq "approve: HTTP" "$(http_status "$RESP")" "200"
    expect_eq "status after approval" "$(get_ok "tax/funding-plans/$PLAN_ID" | jq -r '.data.versions[0].status')" "active"
    RESP=$(curl_json PATCH "$API_BASE/api/v1/tax/funding-plans/versions/$VERSION_ID" '{"action":"terminate","reason":"Smoke test"}')
    expect_eq "terminate: HTTP" "$(http_status "$RESP")" "200"
    expect_eq "status after termination" "$(get_ok "tax/funding-plans/$PLAN_ID" | jq -r '.data.versions[0].status')" "terminated"
else
    step "5. Withdraw the proposal (no owner login given)"
    RESP=$(curl_json PATCH "$API_BASE/api/v1/tax/funding-plans/versions/$VERSION_ID" '{"action":"withdraw"}')
    expect_eq "withdraw: HTTP" "$(http_status "$RESP")" "200"
    expect_eq "status after withdrawal" "$(get_ok "tax/funding-plans/$PLAN_ID" | jq -r '.data.versions[0].status')" "withdrawn"
    expect_code "terminate a withdrawn version" "$(curl_json PATCH "$API_BASE/api/v1/tax/funding-plans/versions/$VERSION_ID" '{"action":"terminate","reason":"x"}')" 409 "tax.funding_plan.not_terminable"
    note "owner approval not exercised: set OWNER_EMAIL and OWNER_PASSWORD to cover it"
fi
note "test plan left in place (no delete): $PLAN_ID"

printf "\n\033[1;32mFunding plans smoke passed.\033[0m\n\n"
