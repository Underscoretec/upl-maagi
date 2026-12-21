#!/usr/bin/env bash
# =============================================================================
# E2E — Agency legal details, collection accounts and where payments arrive
# =============================================================================
#
# Exercises, through the API only, what an agency administrator sets up in
# Agency Configuration and what the payment flow does with it:
#
#   1. Country forms: business_registration and bank_account exist for the
#      agency's country, with conditional fields (applies_when).
#   2. Legal details: a malformed value is refused field by field (422); the
#      IDU path saves and the RCCM sent alongside is dropped.
#   3. Collection accounts (payee_type=agency): one default per type (a default
#      bank account and a default Mobile Money number); another agency's id is
#      refused.
#   4. Payments record the account they arrived in: a bank transfer (awaits
#      clearance) and a Mobile Money payment (completed); an unknown account is
#      refused with invalid_collection_account.
#   5. GET /payment-destinations/:id/payments lists what each account received,
#      with the total of completed payments and the count awaiting clearance.
#   6. A draft invoice preview prints the agency's legal line and payment
#      details.
#   Optional: STAFF_EMAIL (non-admin of the same agency) sees the account
#   numbers masked and cannot change accounts; OTHER_EMAIL (admin of another
#   agency) cannot read this agency's account payments.
#
# Writes to the target agency: legal details (restored at the end when the
# agency had some), three collection accounts (deactivated at the end unless
# --keep), one renter and two payments named E2E-COLLECT-<suffix> (kept: there
# is no API to delete them). Run it against a test agency, not a live one.
#
# Pure-API: no podman / docker / psql. jq required.
#
# Usage:
#   bash scripts/ops/smoke-e2e-collection-accounts.sh
#   USER_EMAIL=admin@e2e-agency.test STAFF_EMAIL=… OTHER_EMAIL=admin@kcra.com \
#     bash scripts/ops/smoke-e2e-collection-accounts.sh
#   bash scripts/ops/smoke-e2e-collection-accounts.sh --keep
#
# Env:
#   API_BASE       (default http://localhost:8080)
#   USER_EMAIL     agency administrator of a Côte d'Ivoire test agency
#                  (default admin@e2e-agency.test)
#   USER_PASSWORD  (default password123; also used for STAFF_EMAIL/OTHER_EMAIL)
#   STAFF_EMAIL    optional: non-admin staff of the same agency
#   OTHER_EMAIL    optional: administrator of another agency
#   CURRENCY       (default XOF)
#
# Exit codes: 0 = all assertions passed; 1 = a step failed.
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@e2e-agency.test}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
STAFF_EMAIL="${STAFF_EMAIL:-}"
OTHER_EMAIL="${OTHER_EMAIL:-}"
CURRENCY="${CURRENCY:-XOF}"
KEEP=false
for arg in "$@"; do
    case "$arg" in
        --keep) KEEP=true ;;
        -h|--help) sed -n '/^# E2E —/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    esac
done

SUFFIX="$(date -u +%Y%m%d%H%M%S)-$$"
TODAY="$(date -u +%Y-%m-%d)"
CREATED_ACCOUNTS=()
ORIGINAL_LEGAL="{}"

# ----- helpers ---------------------------------------------------------------
pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; cleanup; exit 1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }
http_status() { tail -n 1 <<<"$1"; }
http_body()   { sed '$d' <<<"$1"; }
require_jq() { command -v jq >/dev/null || { echo "jq not installed (brew install jq)"; exit 1; }; }

call() { # call TOKEN METHOD URL [BODY]
    local token=$1 method=$2 url=$3 body=${4:-}
    local args=(-s -w '\n%{http_code}' -X "$method" -H "Authorization: Bearer $token" -H "Content-Type: application/json")
    [[ -n "$body" ]] && args+=(-d "$body")
    curl "${args[@]}" "$API_BASE/api/v1$url"
}

login() {
    local body
    body=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
        -d "$(jq -nc --arg e "$1" --arg p "$USER_PASSWORD" '{email:$e,password:$p}')")
    jq -r '.data.access_token // empty' <<<"$body"
}

cleanup() {
    [[ -n "${TOKEN:-}" ]] || return 0
    if [[ "$ORIGINAL_LEGAL" != "{}" && "$ORIGINAL_LEGAL" != "null" ]]; then
        call "$TOKEN" PUT /tenants/current/legal-details "$(jq -nc --argjson v "$ORIGINAL_LEGAL" '{values:$v}')" >/dev/null
        note "legal details restored"
    fi
    if ! $KEEP; then
        for id in "${CREATED_ACCOUNTS[@]}"; do call "$TOKEN" DELETE "/payment-destinations/$id" >/dev/null; done
        [[ ${#CREATED_ACCOUNTS[@]} -gt 0 ]] && note "${#CREATED_ACCOUNTS[@]} collection account(s) deactivated"
    fi
}

create_account() { # create_account KIND LABEL DEFAULT DETAILS_JSON → prints id
    local body resp
    body=$(jq -nc --arg t "$TENANT_ID" --arg n "$AGENCY_NAME" --arg k "$1" --arg l "$2" --argjson p "$3" --argjson d "$4" \
        '{payee_type:"agency", payee_id:$t, payee_name:$n, destination_kind:$k, display_label:$l, is_primary:$p,
          show_on_documents:true, details:$d}')
    resp=$(call "$TOKEN" POST /payment-destinations "$body")
    [[ "$(http_status "$resp")" == "201" ]] || { note "$(http_body "$resp")"; return 1; }
    jq -r '.data.id' <<<"$(http_body "$resp")"
}

is_default() { # is_default ID → true/false, from the agency's list
    local resp
    resp=$(call "$TOKEN" GET "/payment-destinations?payee_type=agency&payee_id=$TENANT_ID")
    jq -r --arg id "$1" '.data.items[] | select(.id==$id) | .is_primary' <<<"$(http_body "$resp")"
}

record_payment() { # record_payment METHOD AMOUNT ACCOUNT_ID REF → prints "status body"
    local body
    body=$(jq -nc --arg c "$RENTER_ID" --argjson a "$2" --arg cur "$CURRENCY" --arg m "$1" --arg acc "$3" --arg r "$4" \
        '{client_id:$c, amount:{amount:$a, currency:$cur}, method:$m, receipt_ref:$r,
          description:"E2E collection accounts smoke", generate_receipt:false, collection_account_id:$acc}')
    call "$TOKEN" POST /payments/invoice-settlement "$body"
}

# ----- preflight -------------------------------------------------------------
require_jq
step "Preflight"
curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
TOKEN=$(login "$USER_EMAIL")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
TENANT=$(http_body "$(call "$TOKEN" GET /tenants/current)")
TENANT_ID=$(jq -r '.data.id' <<<"$TENANT")
AGENCY_NAME=$(jq -r '.data.company_info.legal_name // .data.name' <<<"$TENANT")
ORIGINAL_LEGAL=$(jq -c '.data.company_info.legal // {}' <<<"$TENANT")
pass "Authenticated as $USER_EMAIL — agency $AGENCY_NAME ($TENANT_ID), country $(jq -r '.data.country // "?"' <<<"$TENANT")"

# ----- 1. country forms ------------------------------------------------------
step "1. Country forms"
FORM=$(http_body "$(call "$TOKEN" GET /settings/ui-schemas/business_registration)")
[[ "$(jq -r '.data.empty' <<<"$FORM")" == "false" ]] || fail "No business_registration form for this agency's country (use a Côte d'Ivoire agency)"
[[ "$(jq -r '.data.fields[] | select(.key=="idu") | .applies_when.identification' <<<"$FORM")" == "idu" ]] \
    || fail "business_registration: idu has no applies_when {identification: idu}"
pass "business_registration: $(jq '.data.fields | length' <<<"$FORM") fields, idu shown only for identification=idu"
BANK_FORM=$(http_body "$(call "$TOKEN" GET /settings/ui-schemas/bank_account)")
jq -e '.data.fields[] | select(.key=="account_name")' <<<"$BANK_FORM" >/dev/null || fail "bank_account form has no account_name"
pass "bank_account: $(jq -r '[.data.fields[].key] | join(", ")' <<<"$BANK_FORM")"

# ----- 2. legal details ------------------------------------------------------
step "2. Legal details"
RESP=$(call "$TOKEN" PUT /tenants/current/legal-details \
    '{"values":{"legal_form":"sarl","identification":"separate","rccm":"ABJ-2005"}}')
[[ "$(http_status "$RESP")" == "422" ]] || fail "Malformed legal details answered $(http_status "$RESP"), expected 422"
CODES=$(jq -c '[.details.fields[] | "\(.field)=\(.code)"]' <<<"$(http_body "$RESP")")
[[ "$(jq -r '.code' <<<"$(http_body "$RESP")")" == "legal_details_invalid" ]] || fail "Expected code legal_details_invalid"
grep -q '"rccm=invalid_format"' <<<"$CODES" && grep -q '"dfe=required"' <<<"$CODES" || fail "Field errors missing: $CODES"
pass "Refused field by field: $CODES"

LEGAL='{"legal_form":"sarl","share_capital":"1 000 000","identification":"idu","idu":"CI-ABJ-2020-B-1234","rccm":"dropped","postal_box":"01 BP 1234 Abidjan 01","representative_name":"E2E Représentant","representative_title":"Gérant"}'
RESP=$(call "$TOKEN" PUT /tenants/current/legal-details "$(jq -nc --argjson v "$LEGAL" '{values:$v}')")
[[ "$(http_status "$RESP")" == "200" ]] || fail "Valid legal details answered $(http_status "$RESP"): $(http_body "$RESP")"
STORED=$(jq -c '.data.company_info.legal' <<<"$(http_body "$RESP")")
[[ "$(jq -r '.share_capital' <<<"$STORED")" == "1000000" && "$(jq -r '.rccm // "absent"' <<<"$STORED")" == "absent" ]] \
    || fail "Stored legal details unexpected: $STORED"
pass "Saved: capital as a number, the hidden RCCM dropped"

# ----- 3. collection accounts ------------------------------------------------
step "3. Collection accounts (one default per type)"
BANK_A=$(create_account bank_transfer "E2E Bank A $SUFFIX" true \
    '{"bank_name":"Bank A","account_name":"E2E AGENCY","bank_code":"CI092","branch_code":"01009","account_number":"003395090008","rib_key":"74"}') \
    || fail "Could not create bank account A"
CREATED_ACCOUNTS+=("$BANK_A")
MOBILE=$(create_account mobile_money "E2E Wave $SUFFIX" true '{"provider":"wave","phone":"0701020304","account_name":"E2E AGENCY"}') \
    || fail "Could not create the Mobile Money number"
CREATED_ACCOUNTS+=("$MOBILE")
[[ "$(is_default "$BANK_A")" == "true" && "$(is_default "$MOBILE")" == "true" ]] \
    || fail "A default Mobile Money number must leave the default bank account in place"
pass "Default bank account and default Mobile Money number side by side"
BANK_B=$(create_account bank_transfer "E2E Bank B $SUFFIX" true \
    '{"bank_name":"Bank B","account_name":"E2E AGENCY","bank_code":"CI121","branch_code":"01301","account_number":"030416607001","rib_key":"71"}') \
    || fail "Could not create bank account B"
CREATED_ACCOUNTS+=("$BANK_B")
[[ "$(is_default "$BANK_A")" == "false" && "$(is_default "$BANK_B")" == "true" && "$(is_default "$MOBILE")" == "true" ]] \
    || fail "A new default bank account must replace the old one only"
pass "New default bank account replaced the old one; Mobile Money default untouched"
RESP=$(call "$TOKEN" POST /payment-destinations "$(jq -nc --arg id "$(uuidgen | tr 'A-Z' 'a-z')" \
    '{payee_type:"agency", payee_id:$id, payee_name:"x", destination_kind:"bank_transfer", display_label:"x", details:{bank_name:"x",account_number:"1",account_name:"x"}}')")
[[ "$(http_status "$RESP")" == "400" ]] || fail "An account for another agency id answered $(http_status "$RESP"), expected 400"
pass "Another agency's id refused (INVALID_PAYEE_ID)"

# ----- 4. payments record where they arrived --------------------------------
step "4. Payments record the account they arrived in"
RENTER_BODY=$(jq -nc --arg s "$SUFFIX" '{renter_type:"individual", first_name:"E2E", last_name:("Collect-"+$s),
    email:("e2e-collect-"+$s+"@example.test"), phone:"0700000000"}')
RESP=$(call "$TOKEN" POST /renters "$RENTER_BODY")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /renters returned $(http_status "$RESP"): $(http_body "$RESP")"
RENTER_ID=$(jq -r '.data.id // .data.renter.id // empty' <<<"$(http_body "$RESP")")
[[ -n "$RENTER_ID" ]] || fail "Created renter but no id"
pass "Renter E2E Collect-$SUFFIX ($RENTER_ID)"

RESP=$(record_payment bank_transfer 150000 "$BANK_B" "E2E-COLLECT-$SUFFIX-BANK")
[[ "$(http_status "$RESP")" == "201" ]] || fail "Bank transfer answered $(http_status "$RESP"): $(http_body "$RESP")"
pass "Bank transfer into Bank B recorded (pending clearance: $(jq -r '.data.pending_clearance' <<<"$(http_body "$RESP")"))"
RESP=$(record_payment wave 50000 "$MOBILE" "E2E-COLLECT-$SUFFIX-WAVE")
[[ "$(http_status "$RESP")" == "201" ]] || fail "Wave payment answered $(http_status "$RESP"): $(http_body "$RESP")"
pass "Wave payment into the Mobile Money number recorded"
RESP=$(record_payment cash 1000 "$(uuidgen | tr 'A-Z' 'a-z')" "E2E-COLLECT-$SUFFIX-BAD")
[[ "$(http_status "$RESP")" == "400" && "$(jq -r '.code' <<<"$(http_body "$RESP")")" == "invalid_collection_account" ]] \
    || fail "An unknown account answered $(http_status "$RESP") $(jq -r '.code' <<<"$(http_body "$RESP")"), expected 400 invalid_collection_account"
pass "Unknown account refused (invalid_collection_account), nothing recorded"

# ----- 5. what each account received ----------------------------------------
step "5. Payments received per account"
B=$(http_body "$(call "$TOKEN" GET "/payment-destinations/$BANK_B/payments?from=$TODAY&to=$TODAY")")
jq -e --arg r "E2E-COLLECT-$SUFFIX-BANK" '.data.items[] | select(.receipt_ref==$r)' <<<"$B" >/dev/null \
    || fail "Bank B does not list the transfer: $(jq -c '.data' <<<"$B")"
pass "Bank B: $(jq -r '.data.count' <<<"$B") payment(s), $(jq -r '.data.pending_count' <<<"$B") awaiting clearance"
M=$(http_body "$(call "$TOKEN" GET "/payment-destinations/$MOBILE/payments?from=$TODAY&to=$TODAY")")
TOTAL=$(jq -r --arg c "$CURRENCY" '[.data.total_received[] | select(.currency==$c) | .amount] | add // 0' <<<"$M")
[[ "$TOTAL" -ge 50000 ]] || fail "Mobile Money total received $TOTAL, expected at least 50000"
pass "Mobile Money number: received $TOTAL $CURRENCY"
A=$(http_body "$(call "$TOKEN" GET "/payment-destinations/$BANK_A/payments?from=$TODAY&to=$TODAY")")
[[ "$(jq -r '.data.count' <<<"$A")" == "0" ]] || fail "Bank A lists payments it did not receive"
pass "Bank A: nothing (the transfer went to Bank B)"

# ----- 6. documents print the details ----------------------------------------
step "6. Draft invoice preview prints the legal line and payment details"
DUE="$(date -u -v+15d +%Y-%m-%dT00:00:00Z 2>/dev/null || date -u -d '+15 days' +%Y-%m-%dT00:00:00Z)"
PREVIEW_BODY=$(jq -nc --arg c "$RENTER_ID" --arg d "$DUE" --arg cur "$CURRENCY" \
    '{client_id:$c, client_name:"E2E Collect", client_email:"e2e-collect@example.test", title:"E2E preview",
      due_date:$d, currency:$cur, items:[{description:"Loyer", quantity:1, unit_price:150000}]}')
# The draft renders through the rent notice template, without saving anything.
RESP=$(curl -s -w '\n%{http_code}' -X POST "$API_BASE/api/v1/invoices/preview" -H "Authorization: Bearer $TOKEN" \
    -H "Content-Type: application/json" -d "$PREVIEW_BODY")
[[ "$(http_status "$RESP")" == "200" ]] || fail "Draft preview answered $(http_status "$RESP"): $(http_body "$RESP" | head -c 300)"
HTML=$(http_body "$RESP")
grep -q "agency-legal-line" <<<"$HTML" && grep -q "IDU CI-ABJ-2020-B-1234" <<<"$HTML" \
    || fail "Preview has no legal line with the IDU"
pass "Legal line printed: $(grep -o 'agency-legal-line">[^<]*' <<<"$HTML" | head -1 | sed 's/.*">//')"
grep -q "agency-payment" <<<"$HTML" && grep -q "CI121 01301 030416607001 71" <<<"$HTML" \
    || fail "Preview has no payment details with Bank B's RIB"
pass "Payment details printed with Bank B's RIB"
if grep -q "lors du paiement" <<<"$HTML"; then
    pass "Payment reference printed: $(grep -o 'lors du paiement : <strong>[^<]*' <<<"$HTML" | head -1 | sed 's/.*<strong>//')"
else
    note "No payment reference: a draft has no notice number yet (printed once the notice is issued)"
fi

# ----- optional: staff and another agency ------------------------------------
if [[ -n "$STAFF_EMAIL" ]]; then
    step "Staff (not an agency admin)"
    STAFF=$(login "$STAFF_EMAIL"); [[ -n "$STAFF" ]] || fail "Login failed for $STAFF_EMAIL"
    L=$(http_body "$(call "$STAFF" GET "/payment-destinations?payee_type=agency&payee_id=$TENANT_ID")")
    NUM=$(jq -r --arg id "$BANK_B" '.data.items[] | select(.id==$id) | .details.account_number' <<<"$L")
    [[ "$NUM" == "••••7001" ]] || fail "Staff sees the account number as '$NUM', expected ••••7001"
    pass "Account number masked for staff: $NUM"
    RESP=$(call "$STAFF" DELETE "/payment-destinations/$BANK_B")
    [[ "$(http_status "$RESP")" == "403" ]] || fail "Staff delete answered $(http_status "$RESP"), expected 403"
    pass "Staff cannot remove a collection account (403)"
else
    note "STAFF_EMAIL not set — masking and admin-only checks skipped"
fi
if [[ -n "$OTHER_EMAIL" ]]; then
    step "Another agency"
    OTHER=$(login "$OTHER_EMAIL"); [[ -n "$OTHER" ]] || fail "Login failed for $OTHER_EMAIL"
    RESP=$(call "$OTHER" GET "/payment-destinations/$BANK_B/payments")
    [[ "$(http_status "$RESP")" == "404" ]] || fail "Another agency read Bank B's payments ($(http_status "$RESP"))"
    pass "Another agency gets 404 on this agency's account payments"
else
    note "OTHER_EMAIL not set — isolation check skipped"
fi

step "Cleanup"
cleanup
note "Kept: renter E2E Collect-$SUFFIX and its two payments (E2E-COLLECT-$SUFFIX-*)"
step "Done"
pass "Legal details, collection accounts and payment reconciliation work end to end."
