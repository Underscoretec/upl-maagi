#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Sales lifecycle transitions via PATCH {action} (API item 6)
# =============================================================================
#
# Exercises the NEW sales PATCH-on-action endpoints end-to-end for all three
# sales resources — listings, viewings, offers — by building a real object graph
# (owner -> property -> sales engagement -> listing -> viewing/offer) and driving
# each through its state machine with PATCH /sales/<resource>/:id {"action":...},
# asserting the status after every transition.
#
# It also does NEGATIVE testing: every state machine's illegal transitions must
# be REJECTED with a 4xx (not silently applied, not a 500). And it confirms the
# dispatcher rejects an unknown action (400) and that the deprecated action-verb
# POSTs still serve with RFC 8594 deprecation headers.
#
#   Listing:  draft --publish--> active --pause--> paused --publish--> active
#             --sold--> sold(terminal).  Rejected: pause@draft, publish@sold.
#   Viewing:  scheduled --confirm--> confirmed --complete--> completed(terminal).
#             Rejected: complete@scheduled, confirm@completed.
#   Offer:    pending --accept--> accepted(terminal).
#             Rejected: reject@accepted.
#
# Pure-API for the assertions; --clean is DB-side (sales rows + the property FK
# chain have no API-only teardown). Auto-detects podman/docker; override with
# DB_CONTAINER / DB_USER_PG / DB_NAME / CONTAINER_CLI.
#
# Prerequisites: API at API_BASE (default http://localhost:8080); jq; a tenant-
# tier admin (dev seed: manager@maagi-demo.com).
#
# Usage:
#   bash scripts/ops/smoke-e2e-sales-transitions.sh          # runs + deletes entities
#   bash scripts/ops/smoke-e2e-sales-transitions.sh --keep   # runs + retains entities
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
    --clean) ;; # accepted no-op alias for the default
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

# PATCH <resource>/:id {action} and assert the resulting status.
assert_transition() { # resource id action want
    local resource=$1 id=$2 action=$3 want=$4 resp status body got
    resp=$(curl_json PATCH "$API_BASE/api/v1/sales/$resource/$id" "{\"action\":\"$action\"}")
    status=$(http_status "$resp"); body=$(http_body "$resp")
    [[ "$status" == "200" ]] || fail "PATCH $resource/$id {action:$action} -> HTTP $status: $body"
    got=$(jq -r '.data.status // empty' <<<"$body")
    [[ "$got" == "$want" ]] \
        && pass "$resource action=$action -> status=$got" \
        || fail "$resource action=$action -> status=$got (expected $want)"
}

# PATCH <resource>/:id {action + extra fields} and assert the resulting status.
assert_transition_body() { # resource id json want
    local resource=$1 id=$2 payload=$3 want=$4 resp status body got action
    action=$(jq -r '.action' <<<"$payload")
    resp=$(curl_json PATCH "$API_BASE/api/v1/sales/$resource/$id" "$payload")
    status=$(http_status "$resp"); body=$(http_body "$resp")
    [[ "$status" == "200" ]] || fail "PATCH $resource/$id {action:$action} -> HTTP $status: $body"
    got=$(jq -r '.data.status // empty' <<<"$body")
    [[ "$got" == "$want" ]] \
        && pass "$resource action=$action -> status=$got" \
        || fail "$resource action=$action -> status=$got (expected $want)"
}

# An illegal transition must be rejected with a 4xx (not applied, not a 500).
assert_rejected() { # resource id action label
    local resource=$1 id=$2 action=$3 label=$4 code
    code=$(curl -s -o /dev/null -w '%{http_code}' -X PATCH "$API_BASE/api/v1/sales/$resource/$id" \
        -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "{\"action\":\"$action\"}")
    [[ "$code" =~ ^4[0-9][0-9]$ ]] \
        && pass "$label: $resource action=$action rejected (HTTP $code)" \
        || fail "$label: $resource action=$action returned HTTP $code (expected a 4xx — an invalid transition must not be applied)"
}

assert_dispatcher_400() { # resource id
    local resource=$1 id=$2 code
    code=$(curl -s -o /dev/null -w '%{http_code}' -X PATCH "$API_BASE/api/v1/sales/$resource/$id" \
        -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"action":"__bogus__"}')
    [[ "$code" == "400" ]] && pass "$resource PATCH {action:__bogus__} -> 400" || fail "$resource bogus action -> $code (expected 400)"
}

assert_deprecated() { # method path
    local h; h=$(curl -s -D - -o /dev/null -X "$1" "$API_BASE$2" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{}')
    grep -iq '^deprecation: *true' <<<"$h" && pass "$1 $2 carries Deprecation: true" || fail "$1 $2 missing Deprecation header"
}

require_jq
step "Preflight"
curl -sf "$API_BASE/api/v1/rental/health" >/dev/null || curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"

S="$(date -u +%Y%m%d%H%M%S)-$$"
PHONE="+225${S:4:10}"
MONEY='{"amount":25000000,"currency":"XOF"}'

# ----- graph: owner -> property -> sales engagement --------------------------
# Two listings: L1 exercises the direct listing state machine (incl. the `sold`
# action); L2 stays active to host the viewing + offer (accepting an offer
# auto-sells its listing, so it can't double as the direct-sold subject).
step "1. Seed owner -> property -> sales engagement -> 2 listings"
RESP=$(curl_json POST "$API_BASE/api/v1/owners" "{\"first_name\":\"E2E\",\"last_name\":\"Sales-${S}\",\"email\":\"e2e-sales-${S}@smoke.maagi.test\",\"phone\":\"${PHONE}\",\"owner_type\":\"individual\",\"status\":\"active\"}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /owners: $(http_body "$RESP")"
OWNER_ID=$(extract_id "$(http_body "$RESP")"); [[ -n "$OWNER_ID" ]] || fail "no owner id"
pass "Owner: $OWNER_ID"

RESP=$(curl_json POST "$API_BASE/api/v1/properties" "{\"title\":\"E2E Sales Property ${S}\",\"property_type\":\"residential\",\"owner_id\":\"${OWNER_ID}\",\"city\":\"Abidjan\",\"country\":\"CI\",\"address\":{\"street\":\"1 Sales Lane\",\"city\":\"Abidjan\",\"country\":\"CI\"},\"characteristics\":{},\"legal_info\":{}}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /properties: $(http_body "$RESP")"
PROPERTY_ID=$(extract_id "$(http_body "$RESP")"); [[ -n "$PROPERTY_ID" ]] || fail "no property id"
pass "Property: $PROPERTY_ID"

RESP=$(curl_json POST "$API_BASE/api/v1/engagements" "{\"property_id\":\"${PROPERTY_ID}\",\"owner_id\":\"${OWNER_ID}\",\"engagement_type\":\"sales\",\"commission_rate\":5.0,\"notes\":\"Sales smoke ${S}\"}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /engagements: $(http_body "$RESP")"
ENG_ID=$(extract_id "$(http_body "$RESP")"); [[ -n "$ENG_ID" ]] || fail "no engagement id"
pass "Sales engagement: $ENG_ID"

mk_listing() { # title-suffix -> echoes listing id
    local r; r=$(curl_json POST "$API_BASE/api/v1/sales/listings" "{\"property_id\":\"${PROPERTY_ID}\",\"engagement_id\":\"${ENG_ID}\",\"title\":\"E2E Listing $1 ${S}\",\"asking_price\":${MONEY}}")
    [[ "$(http_status "$r")" =~ ^20[01]$ ]] || fail "POST /sales/listings ($1): $(http_body "$r")"
    jq -r '.data.id // empty' <<<"$(http_body "$r")"
}
LISTING_ID=$(mk_listing L1);  [[ -n "$LISTING_ID"  ]] || fail "no L1 listing id"
LISTING2_ID=$(mk_listing L2); [[ -n "$LISTING2_ID" ]] || fail "no L2 listing id"
pass "Listings: L1=$LISTING_ID  L2=$LISTING2_ID"

# ----- listing lifecycle (L1) ------------------------------------------------
step "2. Listing: reject illegal transition from draft, then drive lifecycle"
assert_rejected   listings "$LISTING_ID" pause "from draft"          # draft -> paused not allowed
assert_transition listings "$LISTING_ID" publish  active
assert_transition listings "$LISTING_ID" pause    paused
assert_transition listings "$LISTING_ID" publish  active             # resume
assert_transition_body listings "$LISTING_ID" "{\"action\":\"sold\",\"sale_price\":${MONEY}}" sold

step "3. Listing: reject transitions from terminal (sold)"
assert_rejected   listings "$LISTING_ID" publish  "from sold"
assert_rejected   listings "$LISTING_ID" pause    "from sold"

# ----- viewing + offer need an active listing: publish L2 --------------------
step "4. Publish L2 (host for viewing + offer)"
assert_transition listings "$LISTING2_ID" publish active

# ----- viewing lifecycle -----------------------------------------------------
step "5. Viewing: schedule, reject illegal skip, then drive lifecycle"
FUTURE=$(date -u -v+7d +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || date -u -d '+7 days' +%Y-%m-%dT%H:%M:%SZ)
RESP=$(curl_json POST "$API_BASE/api/v1/sales/viewings" "{\"listing_id\":\"${LISTING2_ID}\",\"engagement_id\":\"${ENG_ID}\",\"viewer_name\":\"E2E Viewer\",\"scheduled_at\":\"${FUTURE}\"}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /sales/viewings: $(http_body "$RESP")"
VIEWING_ID=$(jq -r '.data.id // empty' <<<"$(http_body "$RESP")"); [[ -n "$VIEWING_ID" ]] || fail "no viewing id"
pass "Viewing: $VIEWING_ID (status=$(jq -r '.data.status' <<<"$(http_body "$RESP")"))"
assert_rejected   viewings "$VIEWING_ID" complete "from scheduled"   # must confirm before completing
assert_transition viewings "$VIEWING_ID" confirm  confirmed
assert_transition_body viewings "$VIEWING_ID" '{"action":"complete","feedback":"Interested buyer"}' completed
assert_rejected   viewings "$VIEWING_ID" confirm  "from completed"

# ----- offer lifecycle (accepting auto-sells L2) -----------------------------
step "6. Offer: submit, drive to accepted, reject from terminal"
RESP=$(curl_json POST "$API_BASE/api/v1/sales/offers" "{\"listing_id\":\"${LISTING2_ID}\",\"engagement_id\":\"${ENG_ID}\",\"buyer_name\":\"E2E Buyer\",\"offer_amount\":${MONEY}}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /sales/offers: $(http_body "$RESP")"
OFFER_ID=$(jq -r '.data.id // empty' <<<"$(http_body "$RESP")"); [[ -n "$OFFER_ID" ]] || fail "no offer id"
pass "Offer: $OFFER_ID (status=$(jq -r '.data.status' <<<"$(http_body "$RESP")"))"
assert_transition offers "$OFFER_ID" accept accepted
assert_rejected   offers "$OFFER_ID" reject "from accepted"

# ----- dispatcher + deprecation ----------------------------------------------
step "7. Dispatcher validation (unknown action -> 400)"
assert_dispatcher_400 listings "$LISTING_ID"
assert_dispatcher_400 viewings "$VIEWING_ID"
assert_dispatcher_400 offers   "$OFFER_ID"

step "8. Deprecated action-verb POSTs carry RFC 8594 headers"
assert_deprecated POST "/api/v1/sales/listings/$LISTING_ID/publish"
assert_deprecated POST "/api/v1/sales/listings/$LISTING_ID/pause"
assert_deprecated POST "/api/v1/sales/listings/$LISTING_ID/withdraw"
assert_deprecated POST "/api/v1/sales/listings/$LISTING_ID/sold"
assert_deprecated POST "/api/v1/sales/viewings/$VIEWING_ID/confirm"
assert_deprecated POST "/api/v1/sales/viewings/$VIEWING_ID/complete"
assert_deprecated POST "/api/v1/sales/viewings/$VIEWING_ID/cancel"
assert_deprecated POST "/api/v1/sales/viewings/$VIEWING_ID/no-show"
assert_deprecated POST "/api/v1/sales/offers/$OFFER_ID/accept"
assert_deprecated POST "/api/v1/sales/offers/$OFFER_ID/reject"
assert_deprecated POST "/api/v1/sales/offers/$OFFER_ID/counter"
assert_deprecated POST "/api/v1/sales/offers/$OFFER_ID/withdraw"

# ----- cleanup ---------------------------------------------------------------
step "9. Cleanup"
cleanup_sql() {
    cat <<SQL
BEGIN;
  DELETE FROM sales.offers            WHERE id = '${OFFER_ID}';
  DELETE FROM sales.viewings          WHERE id = '${VIEWING_ID}';
  DELETE FROM sales.listings          WHERE id IN ('${LISTING_ID}', '${LISTING2_ID}');
  DELETE FROM engagement.engagements  WHERE id = '${ENG_ID}';
  DELETE FROM property.properties     WHERE id = '${PROPERTY_ID}';
  DELETE FROM owner.owners            WHERE id = '${OWNER_ID}';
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

printf "\n\033[1;32mSales transition smoke passed — all transitions green.\033[0m\n\n"
