#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Property tax account transitions via PATCH {action} (API item 6)
# =============================================================================
#
# Exercises the NEW tax-account PATCH-on-action endpoint end-to-end: creates an
# owner + a property tax account, then drives the account through its lifecycle
# with PATCH /tax/accounts/:id {"action":...}, asserting status after each.
# Also verifies the deprecated POST /:id/{suspend,activate} verbs still serve
# with RFC 8594 headers and that the dispatcher rejects an unknown action (400).
#
# Transition path: active --suspend--> suspended --activate--> active
#                  --close--> closed.
# (close was a previously-unwired FE call — service+domain supported it but no
#  route existed; it is now reachable via PATCH {action:close}.)
#
# Pure-API for assertions; --clean is DB-side (auto-detects podman/docker;
# override DB_CONTAINER / DB_USER_PG / DB_NAME / CONTAINER_CLI).
#
# Prerequisites: API at API_BASE (default http://localhost:8080); jq; a tenant-
# tier admin (dev seed: manager@maagi-demo.com).
#
# Usage:
#   bash scripts/ops/smoke-e2e-tax-transitions.sh          # runs + deletes entities
#   bash scripts/ops/smoke-e2e-tax-transitions.sh --keep   # runs + retains entities
#
# Exit: 0 = all transitions + checks passed; 1 = a step failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-manager@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"

DB_CONTAINER="${DB_CONTAINER:-maagi-postgres-dev}"
DB_USER_PG="${DB_USER_PG:-maagi_user}"
DB_NAME="${DB_NAME:-maagi_db}"
CONTAINER_CLI="${CONTAINER_CLI:-}"

KEEP=false; CLEAN=false
for arg in "$@"; do case "$arg" in
    --clean) CLEAN=true ;;
    --keep)  KEEP=true ;;
    -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac; done

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }
http_status() { tail -n 1 <<<"$1"; }
http_body()   { sed '$d' <<<"$1"; }

curl_json() {
    local method=$1 url=$2 body=${3:-}
    local args=(-s -w '\n%{http_code}' -X "$method" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json")
    [[ -n "$body" ]] && args+=(-d "$body")
    curl "${args[@]}" "$url"
}
extract_id() { jq -r '.data.id // .data.owner.id // .data.account.id // empty' <<<"$1"; }
require_jq() { command -v jq >/dev/null || fail "jq not installed"; }

assert_transition() {
    local id=$1 action=$2 want=$3 resp status body got
    resp=$(curl_json PATCH "$API_BASE/api/v1/tax/accounts/$id" "{\"action\":\"$action\"}")
    status=$(http_status "$resp"); body=$(http_body "$resp")
    [[ "$status" == "200" ]] || fail "PATCH tax/accounts/$id {action:$action} -> HTTP $status: $body"
    got=$(jq -r '.data.status // empty' <<<"$body")
    [[ "$got" == "$want" ]] \
        && pass "action=$action -> status=$got" \
        || fail "action=$action -> status=$got (expected $want). Body: $(jq -c '.data|{status}' <<<"$body")"
}

# Assert an invalid transition is REJECTED with a 4xx (state-machine guard).
assert_rejected() {
    local id=$1 action=$2 label=$3 code
    code=$(curl -s -o /dev/null -w '%{http_code}' -X PATCH "$API_BASE/api/v1/tax/accounts/$id" \
        -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "{\"action\":\"$action\"}")
    [[ "$code" =~ ^4[0-9][0-9]$ ]] \
        && pass "$label: action=$action rejected (HTTP $code)" \
        || fail "$label: action=$action returned HTTP $code (expected a 4xx rejection — an invalid transition must not be applied)"
}

require_jq
step "Preflight"
curl -sf "$API_BASE/api/v1/rental/health" >/dev/null || curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"

SUFFIX="$(date -u +%Y%m%d%H%M%S)-$$"
PHONE="+225${SUFFIX:4:10}"

# ----- graph: owner -> tax account -------------------------------------------
step "1. Seed owner -> property tax account (active)"
RESP=$(curl_json POST "$API_BASE/api/v1/owners" "{\"first_name\":\"E2E\",\"last_name\":\"Tax-${SUFFIX}\",\"email\":\"e2e-tax-${SUFFIX}@smoke.maagi.test\",\"phone\":\"${PHONE}\",\"owner_type\":\"individual\",\"status\":\"active\"}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /owners: $(http_body "$RESP")"
OWNER_ID=$(extract_id "$(http_body "$RESP")"); [[ -n "$OWNER_ID" ]] || fail "no owner id"
pass "Owner: $OWNER_ID"

RESP=$(curl_json POST "$API_BASE/api/v1/tax/accounts" "{\"owner_id\":\"${OWNER_ID}\",\"jurisdiction_code\":\"CI\"}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /tax/accounts: $(http_body "$RESP")"
BODY=$(http_body "$RESP"); ACCOUNT_ID=$(extract_id "$BODY"); [[ -n "$ACCOUNT_ID" ]] || fail "no account id"
STATUS0=$(jq -r '.data.status' <<<"$BODY")
pass "Tax account: $ACCOUNT_ID (status=$STATUS0)"

# ----- invalid transition from the initial (active) state --------------------
step "2. Reject invalid transition from active (state-machine guard)"
assert_rejected "$ACCOUNT_ID" activate "already active"   # active → activate is rejected

# ----- transitions via PATCH {action} ----------------------------------------
step "3. Drive lifecycle via PATCH /tax/accounts/:id { action }"
assert_transition "$ACCOUNT_ID" suspend  suspended
assert_transition "$ACCOUNT_ID" activate active
assert_transition "$ACCOUNT_ID" close    closed

# ----- invalid transitions from the terminal (closed) state ------------------
step "4. Reject invalid transitions from closed"
assert_rejected "$ACCOUNT_ID" suspend "cannot suspend a closed account"
assert_rejected "$ACCOUNT_ID" close   "already closed"

# ----- dispatcher + deprecation ----------------------------------------------
step "5. Dispatcher validation + deprecated verb headers"
CODE=$(curl -s -o /dev/null -w '%{http_code}' -X PATCH "$API_BASE/api/v1/tax/accounts/$ACCOUNT_ID" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"action":"__bogus__"}')
[[ "$CODE" == "400" ]] && pass "PATCH {action:__bogus__} -> 400" || fail "bogus action -> $CODE (expected 400)"
for verb in suspend activate; do
    H=$(curl -s -D - -o /dev/null -X POST "$API_BASE/api/v1/tax/accounts/$ACCOUNT_ID/$verb" -H "Authorization: Bearer $TOKEN")
    grep -iq '^deprecation: *true' <<<"$H" && pass "POST /:id/$verb carries Deprecation: true" || fail "POST /:id/$verb missing Deprecation header"
done

# ----- cleanup ---------------------------------------------------------------
step "6. Cleanup"
cleanup_sql() {
    cat <<SQL
BEGIN;
  DELETE FROM tax.property_tax_accounts WHERE id = '${ACCOUNT_ID}';
  DELETE FROM owner.owners              WHERE id = '${OWNER_ID}';
COMMIT;
SQL
}
if [[ "$KEEP" == "true" ]]; then
    note "(--keep) leaving entities in place; to delete later run:"; cleanup_sql | sed 's/^/    /'
else
    # Default: delete the entities this run created.
    cli="$CONTAINER_CLI"; [[ -z "$cli" ]] && { command -v podman >/dev/null && cli=podman || cli=docker; }
    if cleanup_sql | "$cli" exec -i "$DB_CONTAINER" psql -v ON_ERROR_STOP=1 -q -U "$DB_USER_PG" -d "$DB_NAME" >/dev/null 2>&1; then
        pass "Cleaned up via $cli exec $DB_CONTAINER (pass --keep to retain)"
    else
        note "auto-cleanup failed (no $cli / container?) — run the SQL below manually, or re-run with --keep:"; cleanup_sql | sed 's/^/    /'
    fi
fi

printf "\n\033[1;32mTax account transition smoke passed — all transitions green.\033[0m\n\n"
