#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Engagement events reach their handlers (outbox → NATS → handler)
# =============================================================================
#
# Engagement changes write their events (engagement.created / .activated / .paused
# / .closed) to the outbox; the relay publishes them and the handlers act. This
# checks that path over the API, end to end:
#
#   1. Sales      activating a sales engagement creates its draft listing
#                 (sales EngagementActivatedHandler); closing it withdraws the
#                 listing (sales EngagementClosedHandler).
#   2. Owner      an owner with two active rental engagements: closing one leaves
#                 the owner account active (another engagement remains); closing
#                 the last one closes the account (balance 0)
#                 (financial EngagementTerminatedOwnerAccountHandler).
#
# Handlers run on events, so each check waits up to WAIT seconds (default 30).
#
# WHAT IT LEAVES BEHIND (by design, on the test agency): two owners, three
# properties, their closed engagements, a withdrawn draft listing and a closed
# owner account, all named "Smoke events <run id>".
#
# Pure API: no podman / docker / psql. jq and curl required.
#
# Prerequisites: API at API_BASE running this branch, with the outbox relay and
# NATS up; an agency admin of the test agency (dev: the E2E Test Agency admin);
# the sales module enabled on the agency's plan (else step 1 is skipped).
#
# Usage:
#   USER_EMAIL=admin@e2e-agency.test USER_PASSWORD=... bash scripts/ops/smoke-e2e-engagement-events.sh
#
# Env: API_BASE (http://localhost:8080), USER_EMAIL, USER_PASSWORD or
#      USER_PASSWORD_FILE, WAIT (30 seconds).
#
# Exit: 0 = all checks passed; 1 = a check failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@e2e-agency.test}"
WAIT="${WAIT:-30}"
if [[ -z "${USER_PASSWORD:-}" && -n "${USER_PASSWORD_FILE:-}" ]]; then
    USER_PASSWORD=$(<"$USER_PASSWORD_FILE")
fi
USER_PASSWORD="${USER_PASSWORD:-password123}"

for arg in "$@"; do case "$arg" in
    -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac; done

RUN="$(date -u +%Y%m%d%H%M%S)-$$"
LABEL="Smoke events $RUN"
SUFFIX="${RUN:4:8}"

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
warn() { printf "\033[33m  WARN\033[0m  %s\n" "$1"; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }
http_status() { tail -n 1 <<<"$1"; }
http_body()   { sed '$d' <<<"$1"; }
curl_json() { # method url [body]
    local args=(-s -w '\n%{http_code}' -X "$1" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json")
    [[ -n "${3:-}" ]] && args+=(-d "$3")
    curl "${args[@]}" "$2"
}
expect_2xx() {
    [[ "$(http_status "$1")" =~ ^20[01]$ ]] || fail "$2 -> HTTP $(http_status "$1"): $(http_body "$1" | jq -c '{code,error,message}' 2>/dev/null || http_body "$1" | head -c 300)"
}
extract_id() {
    jq -r '.data.id // .data.owner.id // .data.property.id // .data.engagement.id // empty' <<<"$1"
}
wait_for() { # fn -> waits until fn prints something
    local out i
    for ((i = 0; i < WAIT; i++)); do
        out=$("$1")
        [[ -n "$out" ]] && { printf '%s' "$out"; return 0; }
        sleep 1
    done
    return 1
}
command -v jq >/dev/null || fail "jq not installed"

new_owner() { # tag -> owner id
    local r
    r=$(curl_json POST "$API_BASE/api/v1/owners" "{\"first_name\":\"Smoke\",\"last_name\":\"Events $1 $RUN\",\"email\":\"smoke-events-$1-$RUN@smoke.maagi.test\",\"phone\":\"+22507$SUFFIX$2\",\"owner_type\":\"individual\",\"status\":\"active\"}")
    expect_2xx "$r" "POST /owners"; extract_id "$(http_body "$r")"
}
new_property() { # owner tag -> property id
    local r
    r=$(curl_json POST "$API_BASE/api/v1/properties" "{\"title\":\"$LABEL $2\",\"property_type\":\"residential\",\"owner_id\":\"$1\",\"city\":\"Abidjan\",\"country\":\"CI\",\"address\":{\"street\":\"1 Events Lane\",\"city\":\"Abidjan\",\"country\":\"CI\"},\"characteristics\":{},\"legal_info\":{}}")
    expect_2xx "$r" "POST /properties"; extract_id "$(http_body "$r")"
}
new_engagement() { # owner property type -> engagement id (activated)
    local r id
    r=$(curl_json POST "$API_BASE/api/v1/engagements" "{\"property_id\":\"$2\",\"owner_id\":\"$1\",\"engagement_type\":\"$3\",\"commission_rate\":10.0,\"notes\":\"$LABEL\"}")
    expect_2xx "$r" "POST /engagements ($3)"; id=$(extract_id "$(http_body "$r")")
    r=$(curl_json PATCH "$API_BASE/api/v1/engagements/$id" '{"action":"activate"}'); expect_2xx "$r" "activate the $3 engagement"
    printf '%s' "$id"
}
close_engagement() {
    local r; r=$(curl_json PATCH "$API_BASE/api/v1/engagements/$1" '{"action":"close"}'); expect_2xx "$r" "close the engagement"
}

# ----- preflight -------------------------------------------------------------
step "Preflight"
curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"

# ----- 1. sales: listing follows the engagement ------------------------------
step "1. Sales engagement: activation creates the listing, closing withdraws it"
S_OWNER=$(new_owner sales 1); S_PROP=$(new_property "$S_OWNER" sales)
S_ENG=$(new_engagement "$S_OWNER" "$S_PROP" sales)
note "sales engagement $S_ENG"
listing_status() { # -> status of the engagement's first listing
    local r; r=$(curl_json GET "$API_BASE/api/v1/engagements/$S_ENG/sales/listings")
    [[ "$(http_status "$r")" == "403" ]] && { printf 'module-disabled'; return; }
    http_body "$r" | jq -r '(.data | if type == "array" then .[0].status elif type == "object" then (.listings // .items // [])[0].status else empty end) // empty'
}
FIRST=$(wait_for listing_status) || fail "no listing $WAIT s after the sales engagement activated (engagement.activated not delivered?)"
if [[ "$FIRST" == "module-disabled" ]]; then
    warn "sales is disabled on this agency's plan: sales check skipped"
else
    [[ "$FIRST" == "draft" ]] || fail "the listing created on activation is $FIRST, expected draft"
    pass "Activation created a draft listing"
    close_engagement "$S_ENG"
    withdrawn() { [[ "$(listing_status)" == "withdrawn" ]] && printf 'yes'; }
    wait_for withdrawn >/dev/null || fail "the listing is $(listing_status) $WAIT s after the engagement closed, expected withdrawn (engagement.closed not delivered?)"
    pass "Closing withdrew the listing"
fi

# ----- 2. owner account follows the owner's last engagement ------------------
step "2. Owner account: closed only with the owner's last active engagement"
OWNER=$(new_owner rental 2); P1=$(new_property "$OWNER" A); P2=$(new_property "$OWNER" B)
E1=$(new_engagement "$OWNER" "$P1" rental); E2=$(new_engagement "$OWNER" "$P2" rental)
account_status() {
    local r; r=$(curl_json GET "$API_BASE/api/v1/accounts/owners?property_id=$P1&page_size=50")
    http_body "$r" | jq -r "[(.data.accounts // [])[] | select(.owner_id == \"$OWNER\")][0].status // empty"
}
STATUS=$(wait_for account_status) || fail "no owner account after the activations"
[[ "$STATUS" == "active" ]] || fail "owner account is $STATUS after the activations, expected active"
pass "Owner account active with two engagements"

close_engagement "$E1"
sleep 8
[[ "$(account_status)" == "active" ]] || fail "owner account is $(account_status) after closing one of two engagements, expected active"
pass "Closing one of two engagements leaves the account active"

close_engagement "$E2"
closed() { [[ "$(account_status)" == "closed" ]] && printf 'yes'; }
wait_for closed >/dev/null || fail "owner account is $(account_status) $WAIT s after the last engagement closed, expected closed (balance 0)"
pass "Closing the last engagement closed the account"

step "Done"
pass "All engagement event checks passed ($LABEL)"
