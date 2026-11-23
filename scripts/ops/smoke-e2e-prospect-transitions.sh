#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Prospect lifecycle transitions via PATCH {action}
# =============================================================================
#
# Exercises the prospect pipeline end-to-end against the live API, driving a
# prospect through its full lifecycle with PATCH /prospects/:id {"action":...}
# and asserting the status after each step:
#
#   prospect --submit_application--> applicant --start_vetting--> in_vetting
#            --approve--> approved --convert_to_renter--> renter
#
# Also covers: the reject path (prospect --reject--> rejected on a 2nd prospect),
# the state-machine guard (convert before approval is rejected 4xx), the action
# dispatcher (unknown action -> 400), and that the deprecated POST verbs still
# serve with RFC 8594 Deprecation headers (superseded by PATCH {action}).
#
# Pure-API for the assertions; --clean is DB-side (conversion creates a
# rental.renters row referenced by prospects.renter_profile_id, so an API-only
# teardown is blocked by the FK). Auto-detects podman/docker; override with
# DB_CONTAINER / DB_USER_PG / DB_NAME / CONTAINER_CLI.
#
# Prerequisites: API at API_BASE (default http://localhost:8080); jq; a tenant-
# tier user with prospect + property access (dev seed: manager@maagi-demo.com);
# at least one property in the tenant (for the conversion step).
#
# Usage:
#   bash scripts/ops/smoke-e2e-prospect-transitions.sh          # runs + deletes entities
#   bash scripts/ops/smoke-e2e-prospect-transitions.sh --keep   # runs + retains entities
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

KEEP=false
for arg in "$@"; do case "$arg" in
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
prospect_status() { jq -r '.data.status // .data.prospect.status // empty' <<<"$1"; }
require_jq() { command -v jq >/dev/null || fail "jq not installed"; }

# Read a prospect's authoritative status via GET (action responses vary in shape
# — e.g. start_vetting returns the vetting workflow, not the prospect).
fetch_status() { prospect_status "$(http_body "$(curl_json GET "$API_BASE/api/v1/prospects/$1")")"; }

# PATCH a prospect with a JSON body carrying {action:...}, then assert its status.
assert_action() {
    local id=$1 body=$2 want=$3 resp status rbody got
    resp=$(curl_json PATCH "$API_BASE/api/v1/prospects/$id" "$body")
    status=$(http_status "$resp"); rbody=$(http_body "$resp")
    [[ "$status" == "200" ]] || fail "PATCH prospects/$id $(jq -c '.action' <<<"$body") -> HTTP $status: $rbody"
    got=$(fetch_status "$id")
    [[ "$got" == "$want" ]] \
        && pass "$(jq -r '.action' <<<"$body") -> status=$got" \
        || fail "$(jq -r '.action' <<<"$body") -> status=$got (expected $want)"
}

# Assert an invalid transition is REJECTED with a 4xx (state-machine guard).
assert_rejected() {
    local id=$1 body=$2 label=$3 code
    code=$(curl -s -o /dev/null -w '%{http_code}' -X PATCH "$API_BASE/api/v1/prospects/$id" \
        -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "$body")
    [[ "$code" =~ ^4[0-9][0-9]$ ]] \
        && pass "$label rejected (HTTP $code)" \
        || fail "$label returned HTTP $code (expected a 4xx — an invalid transition must not be applied)"
}

create_prospect() {
    local suffix=$1 resp body id st phone
    # Unique 10-digit phone per prospect (the shared date prefix would otherwise collide).
    phone="+225$(printf '%010d' $(( (RANDOM << 15 | RANDOM) % 10000000000 )))"
    resp=$(curl_json POST "$API_BASE/api/v1/prospects" \
        "{\"first_name\":\"E2E\",\"last_name\":\"Prospect-${suffix}\",\"email\":\"e2e-prospect-${suffix}@smoke.maagi.test\",\"phone_number\":\"${phone}\",\"source\":\"agent\"}")
    [[ "$(http_status "$resp")" =~ ^20[01]$ ]] || fail "POST /prospects: $(http_body "$resp")"
    body=$(http_body "$resp"); id=$(jq -r '.data.id // .data.prospect.id // empty' <<<"$body")
    [[ -n "$id" ]] || fail "no prospect id in create response"
    st=$(prospect_status "$body")
    [[ "$st" == "prospect" ]] || fail "new prospect status=$st (expected prospect)"
    echo "$id"
}

require_jq
step "Preflight"
curl -sf "$API_BASE/api/v1/rental/health" >/dev/null 2>&1 || curl -sf "$API_BASE/health" >/dev/null 2>&1 || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"

# A property is required for the conversion step — use any existing one.
PROP_RESP=$(curl_json GET "$API_BASE/api/v1/properties?page=1&limit=1")
PROPERTY_ID=$(jq -r '.data.items[0].id // .data[0].id // empty' <<<"$(http_body "$PROP_RESP")")
[[ -n "$PROPERTY_ID" ]] || fail "no property found in tenant (needed for convert_to_renter)"
pass "Using property $PROPERTY_ID for conversion"

SUFFIX="$(date -u +%Y%m%d%H%M%S)-$$"
MOVE_IN="$(date -u +%Y-%m-%dT00:00:00Z)"

# ----- happy path: full lifecycle --------------------------------------------
step "1. Create prospect"
PID=$(create_prospect "$SUFFIX")
pass "Prospect: $PID (status=prospect)"

step "2. Reject an out-of-order transition (convert before approval)"
assert_rejected "$PID" "{\"action\":\"convert_to_renter\",\"property_id\":\"${PROPERTY_ID}\",\"move_in_date\":\"${MOVE_IN}\"}" "convert from prospect"

step "3. Drive lifecycle via PATCH /prospects/:id { action }"
assert_action "$PID" '{"action":"submit_application","personal_info":{"date_of_birth":"1990-01-15T00:00:00Z","nationality":"CI","id_type":"national_id","id_number":"CI-E2E","marital_status":"single"},"employment_info":{"employment_status":"employed","employer_name":"E2E Corp","job_title":"Engineer","monthly_income":{"amount":50000000,"currency":"XOF"}},"references":[{"name":"Ama Kone","relationship":"former_landlord","phone":"+2250700000000","years_known":3}],"consent_credit_check":true}' applicant
assert_action "$PID" "{\"action\":\"start_vetting\",\"prospect_id\":\"${PID}\",\"workflow_type\":\"standard\",\"auto_approve\":false}" in_vetting
assert_action "$PID" '{"action":"approve","reason":"e2e smoke approval","auto_convert":false}' approved

step "4. Convert approved prospect to renter"
CONV=$(curl_json PATCH "$API_BASE/api/v1/prospects/$PID" "{\"action\":\"convert_to_renter\",\"property_id\":\"${PROPERTY_ID}\",\"move_in_date\":\"${MOVE_IN}\"}")
[[ "$(http_status "$CONV")" == "200" ]] || fail "convert_to_renter -> HTTP $(http_status "$CONV"): $(http_body "$CONV")"
PROSPECT_AFTER=$(http_body "$(curl_json GET "$API_BASE/api/v1/prospects/$PID")")
CONV_STATUS=$(prospect_status "$PROSPECT_AFTER")
RENTER_ID=$(jq -r '.data.renter_profile_id // .data.prospect.renter_profile_id // empty' <<<"$PROSPECT_AFTER")
[[ "$CONV_STATUS" == "renter" ]] && pass "convert_to_renter -> status=renter" \
    || fail "convert_to_renter -> status=$CONV_STATUS (expected renter)"
[[ -n "$RENTER_ID" ]] && pass "renter profile created: $RENTER_ID" || note "no renter_profile_id returned (teardown will skip renters)"

# ----- reject path on a second prospect --------------------------------------
step "5. Reject path (second prospect)"
PID2=$(create_prospect "${SUFFIX}-r")
pass "Prospect: $PID2"
assert_action "$PID2" '{"action":"reject","reason":"e2e smoke rejection"}' rejected

# ----- dispatcher + deprecation ----------------------------------------------
step "6. Dispatcher validation + deprecated verb headers"
CODE=$(curl -s -o /dev/null -w '%{http_code}' -X PATCH "$API_BASE/api/v1/prospects/$PID2" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"action":"__bogus__"}')
[[ "$CODE" == "400" ]] && pass "PATCH {action:__bogus__} -> 400" || fail "bogus action -> $CODE (expected 400)"
for verb in submit-application start-vetting approve reject convert-to-renter; do
    H=$(curl -s -D - -o /dev/null -X POST "$API_BASE/api/v1/prospects/$PID2/$verb" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{}')
    grep -iq '^deprecation: *true' <<<"$H" && pass "POST /:id/$verb carries Deprecation: true" || fail "POST /:id/$verb missing Deprecation header"
done

# ----- cleanup ---------------------------------------------------------------
step "7. Cleanup"
cleanup_sql() {
    cat <<SQL
BEGIN;
  DELETE FROM rental.prospect_lifecycle_events WHERE prospect_id IN ('${PID}','${PID2}');
  DELETE FROM rental.prospects WHERE id IN ('${PID}','${PID2}');
  DELETE FROM rental.renters   WHERE id = '${RENTER_ID:-00000000-0000-0000-0000-000000000000}';
COMMIT;
SQL
}
if [[ "$KEEP" == "true" ]]; then
    note "(--keep) leaving entities in place; to delete later run:"; cleanup_sql | sed 's/^/    /'
else
    cli="$CONTAINER_CLI"; [[ -z "$cli" ]] && { command -v podman >/dev/null && cli=podman || cli=docker; }
    if cleanup_sql | "$cli" exec -i "$DB_CONTAINER" psql -v ON_ERROR_STOP=1 -q -U "$DB_USER_PG" -d "$DB_NAME" >/dev/null 2>&1; then
        pass "Cleaned up via $cli exec $DB_CONTAINER (pass --keep to retain)"
    else
        note "auto-cleanup failed (no $cli / container?) — run the SQL below manually, or re-run with --keep:"; cleanup_sql | sed 's/^/    /'
    fi
fi

printf "\n\033[1;32mProspect transition smoke passed — full pipeline green.\033[0m\n\n"
