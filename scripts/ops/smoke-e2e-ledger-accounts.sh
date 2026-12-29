#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Ledger accounts: renter, owner, agency and vendor accounts open
# at the right moment, in the agency's currency, and receive their entries
# =============================================================================
#
# Checks over the API that each ledger account type opens when it should
# (docs/architecture/account-ledger-swad.md, "When each account opens"):
#
#   1. Agency currency  read from the agency (Settings, else Localization): every
#                       account below must be in it.
#   2. Owner            an owner created with a property has NO ledger account
#                       (creating an owner opens none); activating a rental
#                       engagement opens one, active, in the agency's currency.
#   3. Renter           a draft lease (POST /leases) has no renter account yet;
#                       signing it issues the first invoice and opens the renter's
#                       account, in the lease's currency.
#   4. Postings         the first invoice is paid (POST /payments/invoice-settlement):
#                       the renter's account gets the payment and the owner's
#                       account its share (the owner and agency legs are posted,
#                       which needs the owner account), and the agency ledger grows.
#   5. Agency           GET /accounts/agency returns the agency's one account, in the
#                       agency's currency.
#   6. Vendor           a vendor created without a currency has its account, in the
#                       agency's currency (skipped when the plan disables vendors).
#
# Ledger postings run on events, so the account and ledger checks wait up to
# WAIT seconds (default 30).
#
# WHAT IT LEAVES BEHIND (by design, on the test agency): one owner, property,
# unit, renter, signed lease with its paid first invoice, the owner's and
# renter's accounts and their entries, and one vendor. All are named
# "Smoke ledger <run id>"; the rental engagement stays active.
#
# Pure API: no podman / docker / psql. jq and curl required.
#
# Prerequisites: API at API_BASE running this branch (the owner account opens on
# engagement activation from the ledger account fix on); an agency admin of the
# test agency (dev: the E2E Test Agency admin).
#
# Usage:
#   USER_EMAIL=admin@e2e-agency.test USER_PASSWORD=... bash scripts/ops/smoke-e2e-ledger-accounts.sh
#   USER_PASSWORD_FILE=/path/to/pw bash scripts/ops/smoke-e2e-ledger-accounts.sh
#
# Env: API_BASE (http://localhost:8080), USER_EMAIL, USER_PASSWORD or
#      USER_PASSWORD_FILE, RENT (150000, minor units), WAIT (30 seconds).
#
# Exit: 0 = all checks passed; 1 = a check failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@e2e-agency.test}"
RENT="${RENT:-150000}"
WAIT="${WAIT:-30}"
if [[ -z "${USER_PASSWORD:-}" && -n "${USER_PASSWORD_FILE:-}" ]]; then
    USER_PASSWORD=$(<"$USER_PASSWORD_FILE")
fi
USER_PASSWORD="${USER_PASSWORD:-password123}"

for arg in "$@"; do case "$arg" in
    -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac; done

RUN="$(date -u +%Y%m%d%H%M%S)-$$"
LABEL="Smoke ledger $RUN"
PHONE_SUFFIX="${RUN:4:8}"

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
expect_2xx() { # response label -> fails unless 200/201
    [[ "$(http_status "$1")" =~ ^20[01]$ ]] || fail "$2 -> HTTP $(http_status "$1"): $(http_body "$1" | jq -c '{code,error,message}' 2>/dev/null || http_body "$1" | head -c 300)"
}
extract_id() {
    jq -r '.data.id // .data.owner.id // .data.property.id // .data.engagement.id // .data.unit.id
           // .data.renter.id // .data.lease.id // .data.vendor.id // empty' <<<"$1"
}
# The account in a list response (data.accounts) matching a jq filter, or empty.
account_where() { # body jq-filter
    jq -c "[(.data.accounts // [])[] | select($2)][0] // empty" <<<"$1"
}
# Waits until "$1" (a shell function printing a value) prints something non-empty.
wait_for() { # fn label
    local out i
    for ((i = 0; i < WAIT; i++)); do
        out=$("$1")
        [[ -n "$out" ]] && { printf '%s' "$out"; return 0; }
        sleep 1
    done
    return 1
}
command -v jq >/dev/null || fail "jq not installed"

# ----- preflight -------------------------------------------------------------
step "Preflight"
curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL: $(jq -c '{error,message,code}' <<<"$LOGIN" 2>/dev/null)"
pass "Authenticated as $USER_EMAIL"

# ----- 1. agency currency ----------------------------------------------------
step "1. Agency currency"
RESP=$(curl_json GET "$API_BASE/api/v1/tenants/current"); expect_2xx "$RESP" "GET /tenants/current"
CURRENCY=$(http_body "$RESP" | jq -r '.data.settings.currency // empty | select(. != "")')
[[ -n "$CURRENCY" ]] || CURRENCY=$(http_body "$RESP" | jq -r '.data.localization.currency // empty | select(. != "")')
[[ -n "$CURRENCY" ]] || fail "the agency has no currency (Settings or Localization)"
pass "Agency currency: $CURRENCY"

# ----- 2. owner: no account until an engagement activates --------------------
step "2. Owner account opens on engagement activation"
RESP=$(curl_json POST "$API_BASE/api/v1/owners" "{\"first_name\":\"Smoke\",\"last_name\":\"Ledger $RUN\",\"email\":\"smoke-ledger-$RUN@smoke.maagi.test\",\"phone\":\"+22507$PHONE_SUFFIX\",\"owner_type\":\"individual\",\"status\":\"active\"}")
expect_2xx "$RESP" "POST /owners"; OWNER_ID=$(extract_id "$(http_body "$RESP")"); [[ -n "$OWNER_ID" ]] || fail "no owner id"
RESP=$(curl_json POST "$API_BASE/api/v1/properties" "{\"title\":\"$LABEL\",\"property_type\":\"residential\",\"owner_id\":\"$OWNER_ID\",\"city\":\"Abidjan\",\"country\":\"CI\",\"address\":{\"street\":\"1 Ledger Lane\",\"city\":\"Abidjan\",\"country\":\"CI\"},\"characteristics\":{},\"legal_info\":{}}")
expect_2xx "$RESP" "POST /properties"; PROPERTY_ID=$(extract_id "$(http_body "$RESP")"); [[ -n "$PROPERTY_ID" ]] || fail "no property id"
note "owner $OWNER_ID, property $PROPERTY_ID"

owner_account() {
    local r; r=$(curl_json GET "$API_BASE/api/v1/accounts/owners?property_id=$PROPERTY_ID&page_size=50")
    account_where "$(http_body "$r")" ".owner_id == \"$OWNER_ID\""
}
[[ -z "$(owner_account)" ]] || fail "an owner without an engagement already has a ledger account"
pass "No ledger account for an owner without an engagement"

RESP=$(curl_json POST "$API_BASE/api/v1/engagements" "{\"property_id\":\"$PROPERTY_ID\",\"owner_id\":\"$OWNER_ID\",\"engagement_type\":\"rental\",\"commission_rate\":10.0,\"notes\":\"$LABEL\"}")
expect_2xx "$RESP" "POST /engagements"; ENGAGEMENT_ID=$(extract_id "$(http_body "$RESP")"); [[ -n "$ENGAGEMENT_ID" ]] || fail "no engagement id"
RESP=$(curl_json PATCH "$API_BASE/api/v1/engagements/$ENGAGEMENT_ID" '{"action":"activate"}'); expect_2xx "$RESP" "activate the engagement"
OWNER_ACC=$(wait_for owner_account) || fail "no owner ledger account $WAIT s after the engagement activated (is the API on the ledger account fix?)"
OWNER_ACC_ID=$(jq -r .id <<<"$OWNER_ACC")
[[ "$(jq -r .status <<<"$OWNER_ACC")" == "active" ]] || fail "owner account status $(jq -r .status <<<"$OWNER_ACC"), expected active"
[[ "$(jq -r .currency <<<"$OWNER_ACC")" == "$CURRENCY" ]] || fail "owner account in $(jq -r .currency <<<"$OWNER_ACC"), expected $CURRENCY"
pass "Owner account $OWNER_ACC_ID opened on activation, active, in $CURRENCY"

RESP=$(curl_json PATCH "$API_BASE/api/v1/engagements/$ENGAGEMENT_ID" '{"action":"pause"}'); expect_2xx "$RESP" "pause the engagement"
RESP=$(curl_json PATCH "$API_BASE/api/v1/engagements/$ENGAGEMENT_ID" '{"action":"activate"}'); expect_2xx "$RESP" "activate the engagement again"
sleep 3
COUNT=$(http_body "$(curl_json GET "$API_BASE/api/v1/accounts/owners?property_id=$PROPERTY_ID&page_size=50")" | jq "[.data.accounts[] | select(.owner_id == \"$OWNER_ID\")] | length")
[[ "$COUNT" == "1" ]] || fail "$COUNT owner accounts after a second activation, expected 1"
pass "A second activation opens no second account"

# ----- 3. renter: the lease opens its account --------------------------------
step "3. Renter account opens with the first invoice (at signing)"
RESP=$(curl_json POST "$API_BASE/api/v1/properties/$PROPERTY_ID/units" "{\"unit_number\":\"L-$PHONE_SUFFIX\",\"unit_type\":\"apartment\",\"bedrooms\":2,\"bathrooms\":1}")
expect_2xx "$RESP" "POST /properties/{id}/units"; UNIT_ID=$(extract_id "$(http_body "$RESP")"); [[ -n "$UNIT_ID" ]] || fail "no unit id"
RESP=$(curl_json POST "$API_BASE/api/v1/renters" "{\"renter_type\":\"individual\",\"first_name\":\"Smoke\",\"last_name\":\"Renter $RUN\",\"email\":\"smoke-ledger-renter-$RUN@smoke.maagi.test\",\"phone\":\"+22501$PHONE_SUFFIX\"}")
expect_2xx "$RESP" "POST /renters"; RENTER_ID=$(extract_id "$(http_body "$RESP")"); [[ -n "$RENTER_ID" ]] || fail "no renter id"
START=$(date -u +%Y-%m-%d)
END=$(date -u -v+1y +%Y-%m-%d 2>/dev/null || date -u -d '+1 year' +%Y-%m-%d)
RESP=$(curl_json POST "$API_BASE/api/v1/leases" "{\"unit_id\":\"$UNIT_ID\",\"property_id\":\"$PROPERTY_ID\",\"engagement_id\":\"$ENGAGEMENT_ID\",\"renter_id\":\"$RENTER_ID\",\"monthly_rent\":{\"amount\":$RENT,\"currency\":\"$CURRENCY\"},\"security_deposit\":{\"amount\":$((RENT * 2)),\"currency\":\"$CURRENCY\"},\"start_date\":\"${START}T00:00:00Z\",\"end_date\":\"${END}T00:00:00Z\"}")
expect_2xx "$RESP" "POST /leases"; LEASE_ID=$(extract_id "$(http_body "$RESP")"); [[ -n "$LEASE_ID" ]] || fail "no lease id"
note "lease $LEASE_ID"

renter_account() {
    local r; r=$(curl_json GET "$API_BASE/api/v1/accounts/renters?property_id=$PROPERTY_ID&page_size=50")
    account_where "$(http_body "$r")" ".lease_id == \"$LEASE_ID\""
}
[[ -z "$(renter_account)" ]] || fail "a draft lease already has a renter account (expected it with the first invoice, at signing)"
pass "No renter account for a draft lease"
RESP=$(curl_json PATCH "$API_BASE/api/v1/leases/$LEASE_ID" "{\"action\":\"sign\",\"signed_contract_url\":\"https://smoke.maagi.test/contracts/$LEASE_ID.pdf\"}")
expect_2xx "$RESP" "sign the lease"
RENTER_ACC=$(wait_for renter_account) || fail "no renter ledger account $WAIT s after the lease was signed"
RENTER_ACC_ID=$(jq -r .id <<<"$RENTER_ACC")
[[ "$(jq -r .currency <<<"$RENTER_ACC")" == "$CURRENCY" ]] || fail "renter account in $(jq -r .currency <<<"$RENTER_ACC"), expected $CURRENCY"
pass "Renter account $RENTER_ACC_ID opened at signing, in $CURRENCY"

# ----- 4. postings reach the renter, owner and agency ledgers ----------------
step "4. Paying the first invoice posts to the renter, owner and agency ledgers"
ledger_total() { # path -> total_count
    http_body "$(curl_json GET "$API_BASE/api/v1/accounts/$1?page_size=1")" | jq -r '.data.total_count // 0'
}
AGENCY_BEFORE=$(ledger_total agency/ledger)
OWNER_BEFORE=$(ledger_total "owners/$OWNER_ACC_ID/ledger")
RENTER_BEFORE=$(ledger_total "renters/$RENTER_ACC_ID/ledger")
OBLIG=$(http_body "$(curl_json GET "$API_BASE/api/v1/leases/$LEASE_ID")" | jq -r '.data.lease.initial_obligation.total.amount // .data.initial_obligation.total.amount // empty')
[[ -n "$OBLIG" && "$OBLIG" != "0" ]] || fail "the signed lease has no first invoice to pay"
RESP=$(curl_json POST "$API_BASE/api/v1/payments/invoice-settlement" "{\"client_id\":\"$RENTER_ID\",\"amount\":{\"amount\":$OBLIG,\"currency\":\"$CURRENCY\"},\"method\":\"cash\",\"receipt_ref\":\"SMOKE-LEDGER-$RUN\",\"description\":\"$LABEL\"}")
expect_2xx "$RESP" "POST /payments/invoice-settlement"
note "first invoice paid: $OBLIG $CURRENCY"

grew() { # path before -> prints the new total when it grew
    local now; now=$(ledger_total "$1")
    (( now > $2 )) && printf '%s' "$now"
}
renter_grew() { grew "renters/$RENTER_ACC_ID/ledger" "$RENTER_BEFORE"; }
owner_grew()  { grew "owners/$OWNER_ACC_ID/ledger" "$OWNER_BEFORE"; }
agency_grew() { grew agency/ledger "$AGENCY_BEFORE"; }
wait_for renter_grew >/dev/null || fail "no entry on the renter account $WAIT s after the payment"
pass "Renter account received the payment"
wait_for owner_grew >/dev/null || fail "no entry on the owner account $WAIT s after the payment (owner and agency legs skipped?)"
pass "Owner account received its share"
wait_for agency_grew >/dev/null || fail "the agency ledger did not grow $WAIT s after the payment"
pass "Agency ledger received its legs"

# ----- 5. agency: one account, the agency's currency -------------------------
step "5. Agency account"
RESP=$(curl_json GET "$API_BASE/api/v1/accounts/agency"); expect_2xx "$RESP" "GET /accounts/agency"
AGENCY_CUR=$(http_body "$RESP" | jq -r '.data.account.currency // empty')
[[ "$AGENCY_CUR" == "$CURRENCY" ]] || fail "agency account in $AGENCY_CUR, expected $CURRENCY"
pass "Agency account $(http_body "$RESP" | jq -r .data.account.id) in $CURRENCY"

# ----- 6. vendor: opened with the vendor, agency currency --------------------
step "6. Vendor account opens with the vendor"
RESP=$(curl_json POST "$API_BASE/api/v1/vendors" "{\"vendor_kind\":\"utility\",\"display_name\":\"$LABEL\"}")
if [[ "$(http_status "$RESP")" == "403" ]]; then
    warn "vendors are disabled on this agency's plan: vendor check skipped"
else
    expect_2xx "$RESP" "POST /vendors"; VENDOR_ID=$(extract_id "$(http_body "$RESP")"); [[ -n "$VENDOR_ID" ]] || fail "no vendor id"
    RESP=$(curl_json GET "$API_BASE/api/v1/vendors/$VENDOR_ID/account"); expect_2xx "$RESP" "GET /vendors/{id}/account"
    VCUR=$(http_body "$RESP" | jq -r '.data.currency // .data.account.currency // empty')
    [[ "$VCUR" == "$CURRENCY" ]] || fail "vendor account in $VCUR, expected $CURRENCY (created without a currency)"
    pass "Vendor $VENDOR_ID has its account, in $CURRENCY"
fi

step "Done"
pass "All ledger account checks passed ($LABEL)"
