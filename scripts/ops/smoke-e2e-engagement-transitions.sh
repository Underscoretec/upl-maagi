#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Engagement lifecycle transitions via PATCH {action} (API item 6)
# =============================================================================
#
# Exercises the NEW engagement PATCH-on-action endpoint end-to-end: builds a
# real object graph (owner -> property -> engagement) and drives the engagement
# through its lifecycle with PATCH /engagements/:id {"action":...}, asserting the
# status after each transition. Also verifies the deprecated POST /:id/{activate,
# pause,close} verbs still serve with RFC 8594 headers and that the dispatcher
# rejects an unknown action with 400.
#
# Transition path: draft --activate--> active --pause--> paused --activate-->
# active --close--> closed.
#
# Pure-API for the assertions; --clean is DB-side (engagements have no DELETE
# endpoint, and the property FK blocks an API-only teardown). Auto-detects
# podman/docker; override with DB_CONTAINER / DB_USER_PG / DB_NAME / CONTAINER_CLI.
#
# Prerequisites: API at API_BASE (default http://localhost:8080); jq; a tenant-
# tier admin (dev seed: manager@maagi-demo.com).
#
# Usage:
#   bash scripts/ops/smoke-e2e-engagement-transitions.sh          # runs + deletes entities
#   bash scripts/ops/smoke-e2e-engagement-transitions.sh --keep   # runs + retains entities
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
extract_id() { jq -r '.data.id // .data.owner.id // .data.property.id // .data.engagement.id // empty' <<<"$1"; }
require_jq() { command -v jq >/dev/null || fail "jq not installed"; }

# PATCH an engagement with an action and assert the resulting status.
assert_transition() {
    local id=$1 action=$2 want=$3 resp status body got
    resp=$(curl_json PATCH "$API_BASE/api/v1/engagements/$id" "{\"action\":\"$action\"}")
    status=$(http_status "$resp"); body=$(http_body "$resp")
    [[ "$status" == "200" ]] || fail "PATCH engagements/$id {action:$action} -> HTTP $status: $body"
    got=$(jq -r '.data.status // .data.engagement.status // empty' <<<"$body")
    [[ "$got" == "$want" ]] \
        && pass "action=$action -> status=$got" \
        || fail "action=$action -> status=$got (expected $want). Body: $(jq -c '.data|{status}' <<<"$body")"
}

# Assert an invalid transition is REJECTED with a 4xx (state-machine guard), not
# silently applied. A 200 or 5xx is a failure.
assert_rejected() {
    local id=$1 action=$2 label=$3 code
    code=$(curl -s -o /dev/null -w '%{http_code}' -X PATCH "$API_BASE/api/v1/engagements/$id" \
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

# ----- graph: owner -> property -> engagement --------------------------------
step "1. Seed owner -> property -> engagement (draft)"
RESP=$(curl_json POST "$API_BASE/api/v1/owners" "{\"first_name\":\"E2E\",\"last_name\":\"Eng-${SUFFIX}\",\"email\":\"e2e-eng-${SUFFIX}@smoke.maagi.test\",\"phone\":\"${PHONE}\",\"owner_type\":\"individual\",\"status\":\"active\"}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /owners: $(http_body "$RESP")"
OWNER_ID=$(extract_id "$(http_body "$RESP")"); [[ -n "$OWNER_ID" ]] || fail "no owner id"
pass "Owner: $OWNER_ID"

RESP=$(curl_json POST "$API_BASE/api/v1/properties" "{\"title\":\"E2E Eng Property ${SUFFIX}\",\"property_type\":\"residential\",\"owner_id\":\"${OWNER_ID}\",\"city\":\"Abidjan\",\"country\":\"CI\",\"address\":{\"street\":\"1 Eng Lane\",\"city\":\"Abidjan\",\"country\":\"CI\"},\"characteristics\":{},\"legal_info\":{}}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /properties: $(http_body "$RESP")"
PROPERTY_ID=$(extract_id "$(http_body "$RESP")"); [[ -n "$PROPERTY_ID" ]] || fail "no property id"
pass "Property: $PROPERTY_ID"

RESP=$(curl_json POST "$API_BASE/api/v1/engagements" "{\"property_id\":\"${PROPERTY_ID}\",\"owner_id\":\"${OWNER_ID}\",\"engagement_type\":\"rental\",\"commission_rate\":10.0,\"notes\":\"Smoke ${SUFFIX}\"}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /engagements: $(http_body "$RESP")"
BODY=$(http_body "$RESP"); ENG_ID=$(extract_id "$BODY"); [[ -n "$ENG_ID" ]] || fail "no engagement id"
STATUS0=$(jq -r '.data.status // .data.engagement.status' <<<"$BODY")
pass "Engagement: $ENG_ID (status=$STATUS0)"

# ----- invalid transition from the initial (draft) state ---------------------
step "2. Reject invalid transition from draft (state-machine guard)"
assert_rejected "$ENG_ID" pause "from draft"   # draft → paused is not allowed

# ----- transitions via PATCH {action} ----------------------------------------
step "3. Drive lifecycle via PATCH /engagements/:id { action }"
assert_transition "$ENG_ID" activate active
assert_transition "$ENG_ID" pause    paused
assert_transition "$ENG_ID" activate active   # resume
assert_transition "$ENG_ID" close    closed

# ----- invalid transitions from the terminal (closed) state ------------------
step "4. Reject invalid transitions from closed (terminal)"
assert_rejected "$ENG_ID" activate "from closed"
assert_rejected "$ENG_ID" pause    "from closed"

# ----- dispatcher + deprecation ----------------------------------------------
step "5. Dispatcher validation + deprecated verb headers"
CODE=$(curl -s -o /dev/null -w '%{http_code}' -X PATCH "$API_BASE/api/v1/engagements/$ENG_ID" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"action":"__bogus__"}')
[[ "$CODE" == "400" ]] && pass "PATCH {action:__bogus__} -> 400" || fail "bogus action -> $CODE (expected 400)"
for verb in activate pause close; do
    H=$(curl -s -D - -o /dev/null -X POST "$API_BASE/api/v1/engagements/$ENG_ID/$verb" -H "Authorization: Bearer $TOKEN")
    grep -iq '^deprecation: *true' <<<"$H" && pass "POST /:id/$verb carries Deprecation: true" || fail "POST /:id/$verb missing Deprecation header"
done

# ----- cleanup ---------------------------------------------------------------
step "6. Cleanup"
cleanup_sql() {
    cat <<SQL
BEGIN;
  DELETE FROM engagement.engagements WHERE id = '${ENG_ID}';
  DELETE FROM property.properties    WHERE id = '${PROPERTY_ID}';
  DELETE FROM owner.owners           WHERE id = '${OWNER_ID}';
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

printf "\n\033[1;32mEngagement transition smoke passed — all transitions green.\033[0m\n\n"
