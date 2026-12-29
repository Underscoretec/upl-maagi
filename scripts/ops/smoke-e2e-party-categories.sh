#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — shared owner and renter categories
# =============================================================================
#
# Checks through the API that:
#   - the country pack offers the categories (UI schemas owner_category and renter_category) with the
#     six codes and their labels (plus succession and joint ownership for owners), when the agency's
#     country declares them; a category or legal form the country does not have is refused
#   - an owner created with a French label ("Entreprise individuelle") is stored as individual_enterprise
#     and needs no company name; an association owner without a company name is refused
#   - an owner's category can be changed (PATCH owner_type) when the new names are present
#   - an organisation's legal form is stored as a code ("S.C.I" -> sci), a person never has one, and a
#     malformed one is refused with invalid_legal_form
#   - a renter created as "Association / ONG" is stored as nonprofit, the old code "government" as
#     public_body, and an unknown category is refused with invalid_party_category
#   - an owner's tax number goes to its tax profile (created, then updated); a renter's tax number is
#     stored; a number not in the country's format is refused with invalid_tax_number
#   - renter updates: a bad tax number or a legal form the country does not offer is refused; a renter
#     that becomes a private individual keeps neither
#   - the lease form's new renter (POST /leases new_renter) refuses an unknown category, a bad tax number
#     and a legal form the country does not offer, and creates no renter then (no lease is ever created)
#   - withholding proofs answer; the rule requires the renter's tax number where the country says so
#   - the withholding rule lists sole proprietors and the new organisation categories (Côte d'Ivoire)
# Creates its own owners and renters (names start with "Smoke categories") and deletes them at the end.
#
# API only. Prerequisites: API at API_BASE (default http://localhost:8080); jq; an agency user who can
# create owners and renters.
# WRITES to the logged-in tenant (and deletes what it created).
#
# Usage:
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-party-categories.sh
#
# Exit: 0 = all checks passed; 1 = a check failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@e2e-agency.test}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
YEAR="$(date +%Y)"
STAMP="$(date +%s)"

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

OWNERS=() RENTERS=()
cleanup() {
    for id in "${OWNERS[@]:-}"; do [[ -n "$id" ]] && curl -s -o /dev/null -X DELETE "${AUTH[@]}" "$API_BASE/api/v1/owners/$id"; done
    for id in "${RENTERS[@]:-}"; do [[ -n "$id" ]] && curl -s -o /dev/null -X DELETE "${AUTH[@]}" "$API_BASE/api/v1/renters/$id"; done
}
trap cleanup EXIT

post() { curl -s -w '\n%{http_code}' -X POST "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/$1" -d "$2"; }
patch() { curl -s -w '\n%{http_code}' -X PATCH "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/$1" -d "$2"; }
body() { sed '$d' <<<"$1"; }
status() { tail -n1 <<<"$1"; }

step "1. Categories offered by the country pack"
for role in owner renter; do
    S=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/settings/ui-schemas/${role}_category")
    if [[ "$(jq -r '.data.empty' <<<"$S")" == "true" ]]; then
        note "${role}_category not declared by this agency's country (forms use the platform list)"
        continue
    fi
    WANT="individual,individual_enterprise,company,nonprofit,public_body,other_organization"
    [[ "$role" == "owner" ]] && WANT="$WANT,succession,joint_tenancy" # estates and joint ownership are owner categories only
    expect_eq "${role}_category offered options" "$(jq -r '[.data.fields[0].options[] | select(.hidden != true) | .value] | join(",")' <<<"$S")" "$WANT"
    expect_eq "${role}_category labels come from the pack" "$(jq -r '.data.fields[0].options[] | select(.value == "individual") | .translations.fr // empty' <<<"$S")" "Particulier"
done
OWNER_SCHEMA=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/settings/ui-schemas/owner_category")
COUNTRY_PACK=$(jq -r '.data.empty' <<<"$OWNER_SCHEMA")

step "2. Owners"
R=$(post owners "{\"owner_type\":\"Entreprise individuelle\",\"first_name\":\"Smoke categories\",\"last_name\":\"Sole $STAMP\",\"email\":\"smoke.sole.$STAMP@example.test\",\"phone\":\"+2250700$((STAMP % 1000000))\",\"status\":\"active\"}")
expect_eq "sole proprietor created" "$(status "$R")" "201"
SOLE=$(body "$R" | jq -r '.data.id'); OWNERS+=("$SOLE")
expect_eq "stored category" "$(body "$R" | jq -r '.data.owner_type')" "individual_enterprise"

R=$(post owners "{\"owner_type\":\"nonprofit\",\"email\":\"smoke.ngo.$STAMP@example.test\",\"status\":\"active\"}")
expect_eq "association without a company name is refused" "$(status "$R")" "400"
R=$(post owners "{\"owner_type\":\"martian\",\"first_name\":\"Smoke categories\",\"last_name\":\"X\",\"email\":\"smoke.x.$STAMP@example.test\",\"status\":\"active\"}")
expect_eq "unknown owner category" "$(status "$R")" "400"
expect_eq "error code" "$(body "$R" | jq -r '.code // .error.code // empty')" "invalid_party_category"

R=$(patch "owners/$SOLE" "{\"owner_type\":\"company\",\"company_name\":\"Smoke categories Ets $STAMP\"}")
expect_eq "category changed" "$(status "$R")" "200"
expect_eq "now a company" "$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/owners/$SOLE" | jq -r '.data.owner_type // .data.owner.owner_type')" "company"

if [[ "$COUNTRY_PACK" == "false" ]]; then
    expect_eq "joint ownership is offered" "$(jq -r '.data.fields[0].options[] | select(.value == "joint_tenancy") | .hidden // false' <<<"$OWNER_SCHEMA")" "false"
    R=$(post owners "{\"owner_type\":\"Indivision\",\"company_name\":\"Smoke categories Indivision $STAMP\",\"manager_name\":\"Awa Koné\",\"email\":\"smoke.ind.$STAMP@example.test\",\"status\":\"active\"}")
    expect_eq "an owner recorded as Indivision" "$(status "$R")" "201"
    OWNERS+=("$(body "$R" | jq -r '.data.id')")
    expect_eq "stored as joint tenancy" "$(body "$R" | jq -r '.data.owner_type')" "joint_tenancy"
    R=$(post owners "{\"owner_type\":\"trust\",\"company_name\":\"Smoke categories Trust $STAMP\",\"email\":\"smoke.tr.$STAMP@example.test\",\"status\":\"active\"}")
    expect_eq "a category the country does not offer is refused" "$(status "$R")" "400"
fi

step "2b. Legal forms"
R=$(post owners "{\"owner_type\":\"company\",\"company_name\":\"Smoke categories SCI $STAMP\",\"legal_form\":\"S.C.I\",\"email\":\"smoke.sci.$STAMP@example.test\",\"status\":\"active\"}")
expect_eq "company with a legal form created" "$(status "$R")" "201"
SCIO=$(body "$R" | jq -r '.data.id'); OWNERS+=("$SCIO")
expect_eq "legal form stored as a code" "$(body "$R" | jq -r '.data.legal_form')" "sci"
R=$(post owners "{\"owner_type\":\"individual\",\"first_name\":\"Smoke categories\",\"last_name\":\"Person $STAMP\",\"legal_form\":\"sarl\",\"email\":\"smoke.p.$STAMP@example.test\",\"status\":\"active\"}")
expect_eq "person created" "$(status "$R")" "201"
OWNERS+=("$(body "$R" | jq -r '.data.id')")
expect_eq "a person has no legal form" "$(body "$R" | jq -r '.data.legal_form // ""')" ""
R=$(patch "owners/$SCIO" "{\"legal_form\":\"12 Ltd\"}")
expect_eq "a malformed legal form is refused" "$(status "$R")" "400"
expect_eq "error code" "$(body "$R" | jq -r '.code // .error.code // empty')" "invalid_legal_form"
if [[ "$COUNTRY_PACK" == "false" ]]; then
    R=$(patch "owners/$SCIO" "{\"legal_form\":\"eurl\"}")
    expect_eq "a legal form the country does not offer is refused" "$(status "$R")" "400"
fi

step "2c. Tax number"
TAXF=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/settings/ui-schemas/party_tax_identity")
TAX_PATTERN=$(jq -r '.data.fields[0].validation.pattern // empty' <<<"$TAXF")
R=$(post owners "{\"owner_type\":\"company\",\"company_name\":\"Smoke categories Fiscal $STAMP\",\"tax_id\":\"1234567a\",\"email\":\"smoke.fis.$STAMP@example.test\",\"status\":\"active\"}")
expect_eq "owner with a tax number created" "$(status "$R")" "201"
FISO=$(body "$R" | jq -r '.data.id'); OWNERS+=("$FISO")
expect_eq "the number is on the owner's tax profile" "$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/accounts/owner/$FISO" | jq -r '[.data[]? // .data.accounts[]? | .account_number_last4][0] // empty')" "567A"
R=$(patch "owners/$FISO" "{\"tax_id\":\"7654321B\"}")
expect_eq "owner tax number changed" "$(status "$R")" "200"
expect_eq "the profile has the new number" "$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/accounts/owner/$FISO" | jq -r '[.data[]? // .data.accounts[]? | .account_number_last4][0] // empty')" "321B"
if [[ -n "$TAX_PATTERN" ]]; then
    R=$(patch "owners/$FISO" "{\"tax_id\":\"123\"}")
    expect_eq "a tax number not in the country's format is refused" "$(status "$R")" "400"
    expect_eq "error code" "$(body "$R" | jq -r '.code // .error.code // empty')" "invalid_tax_number"
else
    note "no tax number format for this agency's country"
fi

step "3. Renters"
R=$(post renters "{\"renter_type\":\"Association / ONG\",\"legal_form\":\"other\",\"company_name\":\"Smoke categories ONG $STAMP\",\"email\":\"smoke.rngo.$STAMP@example.test\",\"phone\":\"+2250701$((STAMP % 1000000))\"}")
expect_eq "association renter created" "$(status "$R")" "201"
NGO=$(body "$R" | jq -r '.data.renter.id'); RENTERS+=("$NGO")
expect_eq "stored category" "$(body "$R" | jq -r '.data.renter.renter_type')" "nonprofit"
expect_eq "renter legal form" "$(body "$R" | jq -r '.data.renter.legal_form')" "other"
R=$(patch "renters/$NGO" "{\"tax_number\":\"1234567 c\"}")
expect_eq "renter tax number recorded" "$(status "$R")" "200"
expect_eq "stored normalized" "$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/renters/$NGO" | jq -r '.data.renter.tax_number // .data.tax_number')" "1234567 C"

R=$(post renters "{\"renter_type\":\"government\",\"company_name\":\"Smoke categories Ministère $STAMP\",\"email\":\"smoke.rgov.$STAMP@example.test\",\"phone\":\"+2250702$((STAMP % 1000000))\"}")
expect_eq "old code accepted" "$(status "$R")" "201"
GOV=$(body "$R" | jq -r '.data.renter.id'); RENTERS+=("$GOV")
expect_eq "stored as public body" "$(body "$R" | jq -r '.data.renter.renter_type')" "public_body"

R=$(post renters "{\"renter_type\":\"indivision\",\"company_name\":\"Smoke categories $STAMP\",\"email\":\"smoke.rbad.$STAMP@example.test\",\"phone\":\"+2250703$((STAMP % 1000000))\"}")
expect_eq "a renter is never an indivision" "$(status "$R")" "400"
expect_eq "error code" "$(body "$R" | jq -r '.code // .error.code // empty')" "invalid_party_category"

R=$(patch "renters/$NGO" "{\"renter_type\":\"other_organization\"}")
expect_eq "renter category changed" "$(status "$R")" "200"

step "3b. Renter updates"
if [[ -n "$TAX_PATTERN" ]]; then
    R=$(patch "renters/$NGO" "{\"tax_number\":\"123\"}")
    expect_eq "renter tax number not in the country's format refused" "$(body "$R" | jq -r '.code // .error.code // empty')" "invalid_tax_number"
fi
if [[ "$COUNTRY_PACK" == "false" ]]; then
    R=$(patch "renters/$NGO" "{\"legal_form\":\"eurl\"}")
    expect_eq "renter legal form the country does not offer refused" "$(body "$R" | jq -r '.code // .error.code // empty')" "invalid_legal_form"
fi
R=$(patch "renters/$GOV" "{\"renter_type\":\"individual\",\"first_name\":\"Smoke categories\",\"last_name\":\"Person $STAMP\"}")
expect_eq "renter becomes a private individual" "$(status "$R")" "200"
GOVR=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/renters/$GOV")
expect_eq "a private individual keeps no legal form" "$(jq -r '.data.renter.legal_form // .data.legal_form // ""' <<<"$GOVR")" ""
expect_eq "nor a tax number" "$(jq -r '.data.renter.tax_number // .data.tax_number // ""' <<<"$GOVR")" ""

step "3c. The lease form's new renter"
PROP=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/properties?page_size=1" | jq -r '.data.items[0].id // empty')
if [[ -z "$PROP" ]]; then
    note "no property in this agency: skipped"
else
    # Call as: LAST_EMAIL=$(new_email); R=$(lease_new_renter '<renter json>' "$LAST_EMAIL")
    new_email() { echo "smoke.lease.$STAMP.$RANDOM@example.test"; }
    lease_new_renter() {
        local renter="$1" email="$2"
        local body
        body=$(jq -nc --arg p "$PROP" --argjson r "$renter" --arg e "$email" \
            '{property_id: $p, new_renter: ($r + {email: $e, phone: "+2250708000000"}),
              monthly_rent: {amount: 100000, currency: "XOF"}, security_deposit: {amount: 0, currency: "XOF"},
              start_date: "2099-01-01T00:00:00Z", end_date: "2099-12-31T00:00:00Z"}')
        curl -s -w '\n%{http_code}' -X POST "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/leases" -d "$body"
    }
    no_renter_left() {
        curl -s "${AUTH[@]}" "$API_BASE/api/v1/renters?search=$LAST_EMAIL" | jq -r '[.data.renters // .data.items // [] | .[]] | length'
    }
    LAST_EMAIL=$(new_email); R=$(lease_new_renter '{"renter_type":"martian","company_name":"Smoke categories X"}' "$LAST_EMAIL")
    expect_eq "new renter with an unknown category refused" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 invalid_party_category"
    expect_eq "no renter created" "$(no_renter_left)" "0"
    if [[ -n "$TAX_PATTERN" ]]; then
        LAST_EMAIL=$(new_email); R=$(lease_new_renter '{"renter_type":"company","company_name":"Smoke categories X","tax_number":"123"}' "$LAST_EMAIL")
        expect_eq "new renter with a bad tax number refused" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 invalid_tax_number"
        expect_eq "no renter created" "$(no_renter_left)" "0"
    fi
    if [[ "$COUNTRY_PACK" == "false" ]]; then
        LAST_EMAIL=$(new_email); R=$(lease_new_renter '{"renter_type":"company","company_name":"Smoke categories X","legal_form":"eurl"}' "$LAST_EMAIL")
        expect_eq "new renter with a legal form the country does not offer refused" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 invalid_legal_form"
        expect_eq "no renter created" "$(no_renter_left)" "0"
    fi
fi

step "3d. Country forms and withholding proofs"
if [[ -n "$TAX_PATTERN" ]]; then
    expect_eq "tax number label from the pack" "$([[ -n "$(jq -r '.data.fields[0].label_key // empty' <<<"$TAXF")" ]] && echo yes || echo no)" "yes"
fi
PROOFS=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/withholding-proofs?page_size=5")
expect_eq "withholding proofs answer" "$(jq -r '.success' <<<"$PROOFS")" "true"
if [[ "$(jq -r '[.data.items // [] | .[]] | length' <<<"$PROOFS")" != "0" ]]; then
    FIRST_RENTER=$(jq -r '.data.items[0].renter_id // empty' <<<"$PROOFS")
    if [[ -n "$FIRST_RENTER" ]]; then
        expect_eq "a proof request shows the renter's tax number" "$(jq -r '.data.items[0].renter_tax_number // ""' <<<"$PROOFS")" \
            "$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/renters/$FIRST_RENTER" | jq -r '.data.renter.tax_number // .data.tax_number // ""')"
    fi
else
    note "no withholding proof request in this agency"
fi

step "4. Renter withholding rule"
RULE=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/leases/withholding-rule?date=$YEAR-03-01")
if [[ "$(jq -r '.data.available' <<<"$RULE")" == "true" ]]; then
    for rt in individual_enterprise nonprofit public_body other_organization company; do
        expect_eq "$rt withholds" "$(jq -r --arg t "$rt" '.data.rule.renter_types | index($t) != null' <<<"$RULE")" "true"
    done
    expect_eq "individual does not" "$(jq -r '.data.rule.renter_types | index("individual") == null' <<<"$RULE")" "true"
    if [[ "$COUNTRY_PACK" == "false" ]]; then
        expect_eq "the renter's tax number is required to withhold" "$(jq -r '.data.rule.requires_renter_tax_number' <<<"$RULE")" "true"
    fi
else
    note "no withholding rule for this agency's country"
fi

printf '\n\033[32mAll party category checks passed.\033[0m\n'
