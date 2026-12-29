#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — renter withholding at source on leases
# =============================================================================
#
# Checks through the API that:
#   - GET /leases/withholding-rule gives the country's rule (renter types, rates by owner category)
#   - when the country requires it, withholding is refused until the renter's tax number is recorded
#     (rental.lease.withholding_needs_tax_number); the renter's number is put back as it was
#   - a lease whose renter is a company can be set to withhold (PATCH rent_withholding), and the lease
#     reads back with the period; it can then be cleared ({"from": null})
#   - a lease whose renter is an individual is refused (rental.lease.withholding_not_allowed)
#   - dates out of order are refused (rental.lease.withholding_dates_invalid)
#   - GET /tax/withholding-proofs answers with its page shape, and the proof endpoints refuse an unknown
#     request or a bad action with their codes
#   - the official request action answers for an unknown request, and tax files carry their credits
# Uses existing leases of the logged-in tenant and puts each one back as it was.
#
# API only. Prerequisites: API at API_BASE (default http://localhost:8080); jq; an agency user who can
# edit leases; at least one active lease with a company renter and one with an individual renter.
# WRITES to the logged-in tenant (and restores).
#
# Usage:
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-rent-withholding.sh
#   EXPECTED_RATES="1200,1500" bash scripts/ops/smoke-e2e-rent-withholding.sh
#
# Exit: 0 = all checks passed; 1 = a check failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@e2e-agency.test}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
EXPECTED_RATES="${EXPECTED_RATES:-1200,1500}"
YEAR="$(date +%Y)"

case "${1:-}" in -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;; esac

pass() { printf '\033[32m  PASS\033[0m  %s\n' "$1"; }
note() { printf '        %s\n' "$1"; }
step() { printf '\n\033[1;36m== %s ==\033[0m\n' "$1"; }
fail() { printf '\033[31m  FAIL\033[0m  %s\n' "$1"; exit 1; }
expect_eq() { [[ "$2" == "$3" ]] && pass "$1 = $2" || fail "$1: got '$2', want '$3'"; }

TOKEN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}" | jq -r '.data.access_token // empty')
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"
AUTH=(-H "Authorization: Bearer $TOKEN")

COMPANY_LEASE="" COMPANY_BEFORE="null" COMPANY_RENTER="" COMPANY_TAX_NUMBER=""
restore() {
    if [[ -n "$COMPANY_RENTER" ]]; then
        curl -s -o /dev/null -X PATCH "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/renters/$COMPANY_RENTER" \
            -d "$(jq -nc --arg t "$COMPANY_TAX_NUMBER" '{tax_number: $t}')"
    fi
    if [[ -n "$COMPANY_LEASE" ]]; then
        local body
        if [[ "$COMPANY_BEFORE" == "null" ]]; then body='{"rent_withholding":{"from":null}}'
        else body=$(jq -nc --argjson w "$COMPANY_BEFORE" '{rent_withholding: $w}'); fi
        curl -s -o /dev/null -X PATCH "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/leases/$COMPANY_LEASE" -d "$body"
    fi
}
trap restore EXIT

patch() { curl -s -X PATCH "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/leases/$1" -d "$2"; }

step "1. The country's rule"
RULE=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/leases/withholding-rule?date=$YEAR-03-01")
expect_eq "available" "$(jq -r '.data.available' <<<"$RULE")" "true"
expect_eq "company renters may withhold" "$(jq -r '.data.rule.renter_types | index("company") != null' <<<"$RULE")" "true"
expect_eq "individual renters may not" "$(jq -r '.data.rule.renter_types | index("individual") == null' <<<"$RULE")" "true"
expect_eq "rates" "$(jq -r '[.data.rule.rates[].rate_bps] | unique | map(tostring) | join(",")' <<<"$RULE")" "$EXPECTED_RATES"
CODE=$(curl -s -o /dev/null -w '%{http_code}' "${AUTH[@]}" "$API_BASE/api/v1/leases/withholding-rule?date=01-03-$YEAR")
expect_eq "a bad date is refused" "$CODE" "400"

step "2. Leases with a company and an individual renter"
INDIVIDUAL_LEASE=""
while IFS=$'\t' read -r lid rid; do
    [[ -n "$COMPANY_LEASE" && -n "$INDIVIDUAL_LEASE" ]] && break
    rtype=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/renters/$rid" | jq -r '.data.renter.renter_type // .data.renter_type // empty')
    case "$rtype" in
        company) [[ -z "$COMPANY_LEASE" ]] && COMPANY_LEASE=$lid && COMPANY_RENTER=$rid ;;
        individual) [[ -z "$INDIVIDUAL_LEASE" ]] && INDIVIDUAL_LEASE=$lid ;;
    esac
done < <(curl -s "${AUTH[@]}" "$API_BASE/api/v1/leases?status=active&page_size=100" | jq -r '.data | (.leases // .items // .)[] | select(.renter_id != null) | [.id, .renter_id] | @tsv')
[[ -n "$COMPANY_LEASE" ]] || fail "no active lease with a company renter"
[[ -n "$INDIVIDUAL_LEASE" ]] || fail "no active lease with an individual renter"
COMPANY_BEFORE=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/leases/$COMPANY_LEASE" | jq -c '.data.lease.rent_withholding // .data.rent_withholding // null')
pass "company lease $COMPANY_LEASE (withholding before: $COMPANY_BEFORE)"
pass "individual lease $INDIVIDUAL_LEASE"

step "3. The company renter withholds"
COMPANY_TAX_NUMBER=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/renters/$COMPANY_RENTER" | jq -r '.data.renter.tax_number // .data.tax_number // empty')
if [[ "$(jq -r '.data.rule.requires_renter_tax_number // false' <<<"$RULE")" == "true" ]]; then
    curl -s -o /dev/null -X PATCH "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/renters/$COMPANY_RENTER" -d '{"tax_number":""}'
    RESP=$(patch "$COMPANY_LEASE" "{\"rent_withholding\":{\"from\":\"$YEAR-02-01T00:00:00Z\"}}")
    expect_eq "refused without the renter's tax number" "$(jq -r '.code // .error.code // empty' <<<"$RESP")" "rental.lease.withholding_needs_tax_number"
    curl -s -o /dev/null -X PATCH "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/renters/$COMPANY_RENTER" -d '{"tax_number":"1234567A"}'
fi
RESP=$(patch "$COMPANY_LEASE" "{\"rent_withholding\":{\"from\":\"$YEAR-02-01T00:00:00Z\"}}")
expect_eq "saved" "$(jq -r '.success' <<<"$RESP")" "true"
GOT=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/leases/$COMPANY_LEASE" | jq -r '(.data.lease.rent_withholding // .data.rent_withholding).from // empty')
expect_eq "reads back from" "${GOT:0:10}" "$YEAR-02-01"

RESP=$(patch "$COMPANY_LEASE" "{\"rent_withholding\":{\"from\":\"$YEAR-06-01T00:00:00Z\",\"to\":\"$YEAR-02-01T00:00:00Z\"}}")
expect_eq "end before start" "$(jq -r '.code // .error.code // empty' <<<"$RESP")" "rental.lease.withholding_dates_invalid"

RESP=$(patch "$COMPANY_LEASE" '{"rent_withholding":{"from":null}}')
expect_eq "cleared" "$(jq -r '.success' <<<"$RESP")" "true"
GOT=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/leases/$COMPANY_LEASE" | jq -c '.data.lease.rent_withholding // .data.rent_withholding // null')
expect_eq "no withholding after clearing" "$GOT" "null"

step "4. The individual renter cannot withhold"
RESP=$(patch "$INDIVIDUAL_LEASE" "{\"rent_withholding\":{\"from\":\"$YEAR-02-01T00:00:00Z\"}}")
expect_eq "refused" "$(jq -r '.code // .error.code // empty' <<<"$RESP")" "rental.lease.withholding_not_allowed"
GOT=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/leases/$INDIVIDUAL_LEASE" | jq -c '.data.lease.rent_withholding // .data.rent_withholding // null')
expect_eq "nothing saved" "$GOT" "null"

step "5. Withholding proof requests"
PROOFS=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/withholding-proofs")
expect_eq "list answers" "$(jq -r '.success' <<<"$PROOFS")" "true"
expect_eq "page shape" "$(jq -r '.data | has("items") and has("total") and has("unresolved")' <<<"$PROOFS")" "true"
note "$(jq -r '.data.total' <<<"$PROOFS") proof request(s), $(jq -r '.data.unresolved' <<<"$PROOFS") unresolved invoice(s)"
UNKNOWN=00000000-0000-4000-8000-000000000000
RESP=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/withholding-proofs/$UNKNOWN")
expect_eq "unknown request" "$(jq -r '.code // .error.code // empty' <<<"$RESP")" "tax.withholding_proof.not_found"
RESP=$(curl -s -X PATCH "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/tax/withholding-proofs/$UNKNOWN" -d '{"action":"approve"}')
expect_eq "bad action" "$(jq -r '.code // .error.code // empty' <<<"$RESP")" "tax.invalid_request"
CODE=$(curl -s -o /dev/null -w '%{http_code}' "${AUTH[@]}" "$API_BASE/api/v1/tax/withholding-proofs?due_before=2026-13-01")
expect_eq "bad date" "$CODE" "400"
FIRST=$(jq -r '.data.items[0].id // empty' <<<"$PROOFS")
if [[ -n "$FIRST" ]]; then
    ONE=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/withholding-proofs/$FIRST")
    expect_eq "a request lists its invoices" "$(jq -r '(.data.invoices | length) > 0' <<<"$ONE")" "true"
fi

step "6. Official requests and credits"
RESP=$(curl -s -X PATCH "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/tax/withholding-proofs/$UNKNOWN" -d '{"action":"request"}')
expect_eq "request for an unknown proof" "$(jq -r '.code // .error.code // empty' <<<"$RESP")" "tax.withholding_proof.not_found"
YEAR_ID=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/fiscal-years" | jq -r 'if (.data | type) == "array" then .data[0].fiscal_year else (.data.items[0].fiscal_year // empty) end')
if [[ -n "$YEAR_ID" ]]; then
    FILES=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/dossiers?fiscal_year=$YEAR_ID&page_size=5")
    if [[ "$(jq -r '(.data.items // []) | length' <<<"$FILES")" != "0" ]]; then
        expect_eq "tax files carry their credits" "$(jq -r '.data.items[0].totals | has("credits")' <<<"$FILES")" "true"
    else
        note "no tax file in $YEAR_ID to check"
    fi
else
    note "no fiscal year open to check tax files"
fi

printf '\n\033[1;32mRenter withholding smoke passed.\033[0m\n'
