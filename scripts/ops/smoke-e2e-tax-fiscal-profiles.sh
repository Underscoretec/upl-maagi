#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Property tax fiscal profiles, rules catalog and declaration fees
# =============================================================================
#
# Read checks (default, safe on any tenant — nothing is written):
#   - the yearly rule sets load and are marked as estimates (unverified, no automation)
#   - the rules catalog carries the TVHA history (v1 rental value -> v2 market value from 2026)
#   - the 2026 rule set holds the IRF/IPF rates per taxpayer type
#   - the taxpayer categories come from the pack (codes, labels, subcategories, rate categories)
#   - the tax authority comes from the pack (name, short name, identifier label, tax centres)
#   - the fee preview for 7,200,000 gives 30,600 + 5,508 VAT (CI decree scale, per slice)
#   - the forgone fees report answers for the fiscal year
#   - every existing tax account carries a taxpayer type
#   - classing a legal entity as an individual is refused with 400 and its code (writes nothing)
#
# Write checks (--write): create a company owner, a property and a tax account in the
# logged-in tenant, class it as a large enterprise with and without a sector (an unknown
# sector or category is refused), add two fiscal profile versions (the second needs a reason), a
# taxable asset with the property linked, then delete what the API can delete.
# Fiscal profile versions have no delete; the script prints the ids it leaves.
#
# API only. Prerequisites: API at API_BASE (default http://localhost:8080); jq; an agency
# user with tax:view (tax:manage for --write).
#
# Usage:
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-tax-fiscal-profiles.sh
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-tax-fiscal-profiles.sh --write
#
# Exit: 0 = all checks passed; 1 = a check failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-manager@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
FISCAL_YEAR="${FISCAL_YEAR:-2026}"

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

curl_json() {
    local method=$1 url=$2 body=${3:-}
    local args=(-s -w '\n%{http_code}' -X "$method" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json")
    [[ -n "$body" ]] && args+=(-d "$body")
    curl "${args[@]}" "$url"
}
get_ok() {
    local resp
    resp=$(curl_json GET "$API_BASE/api/v1/$1")
    [[ "$(http_status "$resp")" == "200" ]] || fail "GET $1 -> HTTP $(http_status "$resp"): $(http_body "$resp")"
    http_body "$resp"
}
expect_eq() { [[ "$2" == "$3" ]] && pass "$1 = $3" || fail "$1 = $2 (expected $3)"; }
extract_id() { jq -r '.data.id // .data.owner.id // .data.property.id // .data.account.id // empty' <<<"$1"; }

command -v jq >/dev/null || fail "jq not installed"

step "Preflight"
curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
TOKEN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}" | jq -r '.data.access_token // empty')
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"

# ----- rule sets -------------------------------------------------------------
step "1. Yearly rule sets"
BODY=$(get_ok "tax/rule-sets")
for y in 2025 2026 2027; do
    [[ "$(jq -r --arg id "ci-$y" '[.data[] | select(.id == $id)] | length' <<<"$BODY")" == "1" ]] \
        && pass "rule set ci-$y present" || fail "rule set ci-$y missing"
done
RS=$(get_ok "tax/rule-sets/ci-$FISCAL_YEAR")
expect_eq "ci-$FISCAL_YEAR can_drive_automation" "$(jq -r '.data.can_drive_automation' <<<"$RS")" "false"
rate() { jq -r --arg c "$1" --arg t "$2" '[.data.rates[] | select(.category == $c and .taxpayer_type == $t) | .rate_bps][0] // "missing"' <<<"$RS"; }
expect_eq "IRF individual (bps)"            "$(rate irf individual)" "300"
expect_eq "IPF individual (bps)"            "$(rate ipf individual)" "900"
expect_eq "IRF individual_enterprise (bps)" "$(rate irf individual_enterprise)" "400"
expect_eq "IPF individual_enterprise (bps)" "$(rate ipf individual_enterprise)" "1100"
expect_eq "IRF legal_entity (bps)"          "$(rate irf legal_entity)" "400"
expect_eq "IPF legal_entity (bps)"          "$(rate ipf legal_entity)" "1100"
expect_eq "combined rental value rate, individual (bps)" "$(jq -r '.data.combined_rental_value_bps.individual' <<<"$RS")" "1200"
expect_eq "combined rental value rate, legal_entity (bps)" "$(jq -r '.data.combined_rental_value_bps.legal_entity' <<<"$RS")" "1500"

step "1b. Taxpayer categories from the country pack"
expect_eq "categories" "$(jq -r '[.data.taxpayer_categories[].code] | join(",")' <<<"$RS")" \
    "individual,individual_enterprise,legal_entity,large_enterprise,medium_enterprise"
expect_eq "large enterprise label (fr)" "$(jq -r '.data.taxpayer_categories[] | select(.code == "large_enterprise") | .labels.fr' <<<"$RS")" "Grande entreprise"
expect_eq "large enterprise subcategories" "$(jq -r '[.data.taxpayer_categories[] | select(.code == "large_enterprise") | .subcategories[].code] | join(",")' <<<"$RS")" \
    "industrial,commercial,services"
expect_eq "large enterprise pays the company rates" "$(jq -r '.data.taxpayer_categories[] | select(.code == "large_enterprise") | .rate_categories.enterprise' <<<"$RS")" "legal_entity"
expect_eq "individual enterprise needs a holding" "$(jq -r '.data.taxpayer_categories[] | select(.code == "individual_enterprise") | .default_asset_holding // "none"' <<<"$RS")" "none"
expect_eq "no CI-only calendar field" "$(jq -r '.data.calendar | has("dge_dme_without_sector")' <<<"$RS")" "false"
expect_eq "tax name (fr)" "$(jq -r '.data.categories[] | select(.code == "irf") | .labels.fr' <<<"$RS")" "Impôt sur le revenu foncier (IRF)"
expect_eq "trigger label (en)" "$(jq -r '.data.supplementary_triggers[] | select(.code == "property_transfer") | .labels.en' <<<"$RS")" "Property sold or transferred"
expect_eq "triggers labelled per language" "$(jq -r '[.data.supplementary_triggers[] | select(.labels.en == null or .labels.fr == null)] | length' <<<"$RS")" "0"

step "1c. Tax authority from the country pack"
AU=$(get_ok "tax/authority")
expect_eq "authority country"     "$(jq -r '.data.country_code' <<<"$AU")" "CI"
expect_eq "authority short name"  "$(jq -r '.data.short_name.fr' <<<"$AU")" "DGI"
expect_eq "identifier label (en)" "$(jq -r '.data.identifier_label.en' <<<"$AU")" "Taxpayer account number (NCC)"
[[ "$(jq -r '.data.tax_centres | length' <<<"$AU")" -gt 0 ]] && pass "tax centres listed" || fail "no tax centre in the pack"
expect_eq "no tax centre code used as a jurisdiction" "$(jq -r '[.data.tax_centres[].code | select(test("^[A-Z]{2}-"))] | length' <<<"$AU")" "0"

# ----- catalog ---------------------------------------------------------------
step "2. Rules catalog — TVHA history"
CAT=$(get_ok "tax/rules-catalog?rule_key=rate.tvha")
expect_eq "TVHA entries" "$(jq -r '.data | length' <<<"$CAT")" "2"
expect_eq "ci.rate.tvha.v2 supersedes" "$(jq -r '.data[] | select(.id == "ci.rate.tvha.v2") | .supersedes' <<<"$CAT")" "ci.rate.tvha.v1"

# ----- fee preview -----------------------------------------------------------
step "3. Declaration fee preview (7,200,000 rental value)"
FP=$(get_ok "tax/rule-sets/ci-$FISCAL_YEAR/fee-preview?annual_rental_value=7200000")
expect_eq "method"       "$(jq -r '.data.method' <<<"$FP")" "per_slice"
expect_eq "fee_excl_vat" "$(jq -r '.data.fee_excl_vat.amount' <<<"$FP")" "30600"
expect_eq "vat"          "$(jq -r '.data.vat.amount' <<<"$FP")" "5508"
expect_eq "projection"   "$(jq -r '.data.projection' <<<"$FP")" "true"
expect_eq "note"         "$(jq -r '.data.note' <<<"$FP")" "tax.estimate.authority_notice_final"

# ----- forgone fees report ---------------------------------------------------
step "4. Forgone fees report ($FISCAL_YEAR)"
RP=$(get_ok "tax/reports/declaration-fees?fiscal_year=$FISCAL_YEAR")
expect_eq "rental_value_source" "$(jq -r '.data.rental_value_source' <<<"$RP")" "lease_monthly_rent_x_months_in_force"
note "owners in report: $(jq -r '.data.owner_count' <<<"$RP")"

# ----- existing accounts -----------------------------------------------------
step "5. Existing tax accounts carry a taxpayer type"
AC=$(get_ok "tax/accounts?page_size=100")
expect_eq "accounts without taxpayer_type" "$(jq -r '[.data.items[] | select(.taxpayer_type == null)] | length' <<<"$AC")" "0"
note "by type: $(jq -c '.data.items | group_by(.taxpayer_type) | map({(.[0].taxpayer_type): length}) | add // {}' <<<"$AC")"

LE_ID=$(jq -r '[.data.items[] | select(.taxpayer_type == "legal_entity") | .id][0] // empty' <<<"$AC")
if [[ -n "$LE_ID" ]]; then
    RESP=$(curl_json PATCH "$API_BASE/api/v1/tax/accounts/$LE_ID" '{"taxpayer_type":"individual"}')
    expect_eq "legal entity -> individual: HTTP" "$(http_status "$RESP")" "400"
    expect_eq "legal entity -> individual: code" "$(http_body "$RESP" | jq -r '.code // .error_code // .error')" "tax.classification.incompatible_with_legal_identity"
else
    note "no legal-entity account in this tenant; guard check runs under --write"
fi

# ----- write checks ----------------------------------------------------------
if [[ "$WRITE" == "true" ]]; then
    SUFFIX="$(date -u +%Y%m%d%H%M%S)-$$"
    step "6. Create company owner, property and tax account"
    RESP=$(curl_json POST "$API_BASE/api/v1/owners" "{\"company_name\":\"E2E Fiscal ${SUFFIX}\",\"first_name\":\"E2E\",\"last_name\":\"Fiscal-${SUFFIX}\",\"email\":\"e2e-fiscal-${SUFFIX}@smoke.maagi.test\",\"phone\":\"+225${SUFFIX:4:10}\",\"owner_type\":\"company\",\"status\":\"active\"}")
    [[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /owners: $(http_body "$RESP")"
    OWNER_ID=$(extract_id "$(http_body "$RESP")"); pass "owner $OWNER_ID"

    RESP=$(curl_json POST "$API_BASE/api/v1/properties" "{\"title\":\"E2E Fiscal ${SUFFIX}\",\"property_type\":\"residential\",\"owner_id\":\"${OWNER_ID}\",\"city\":\"Abidjan\",\"country\":\"CI\",\"address\":{\"street\":\"1 Smoke Test Lane\",\"city\":\"Abidjan\",\"country\":\"CI\"},\"characteristics\":{},\"legal_info\":{}}")
    [[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /properties: $(http_body "$RESP")"
    PROPERTY_ID=$(extract_id "$(http_body "$RESP")"); pass "property $PROPERTY_ID"

    RESP=$(curl_json POST "$API_BASE/api/v1/tax/accounts" "{\"owner_id\":\"${OWNER_ID}\",\"jurisdiction_code\":\"CI\",\"declaration_fee_policy\":\"discount\",\"declaration_fee_discount_percent\":25}")
    [[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /tax/accounts: $(http_body "$RESP")"
    BODY=$(http_body "$RESP"); ACCOUNT_ID=$(extract_id "$BODY"); pass "tax account $ACCOUNT_ID"
    expect_eq "taxpayer_type from owner type" "$(jq -r '.data.taxpayer_type' <<<"$BODY")" "legal_entity"
    expect_eq "declaration_fee_policy"        "$(jq -r '.data.declaration_fee_policy' <<<"$BODY")" "discount"

    RESP=$(curl_json PATCH "$API_BASE/api/v1/tax/accounts/$ACCOUNT_ID" '{"taxpayer_type":"individual"}')
    expect_eq "legal entity -> individual: HTTP" "$(http_status "$RESP")" "400"

    RESP=$(curl_json PATCH "$API_BASE/api/v1/tax/accounts/$ACCOUNT_ID" '{"taxpayer_type":"large_enterprise"}')
    expect_eq "large enterprise without a sector: HTTP" "$(http_status "$RESP")" "200"
    expect_eq "no subcategory" "$(http_body "$RESP" | jq -r '.data.taxpayer_subcategory')" "null"
    RESP=$(curl_json PATCH "$API_BASE/api/v1/tax/accounts/$ACCOUNT_ID" '{"taxpayer_subcategory":"services"}')
    expect_eq "sector services: HTTP" "$(http_status "$RESP")" "200"
    expect_eq "subcategory" "$(http_body "$RESP" | jq -r '.data.taxpayer_subcategory')" "services"
    RESP=$(curl_json PATCH "$API_BASE/api/v1/tax/accounts/$ACCOUNT_ID" '{"taxpayer_subcategory":"mining"}')
    expect_eq "unknown sector: HTTP" "$(http_status "$RESP")" "400"
    expect_eq "unknown sector: code" "$(http_body "$RESP" | jq -r '.code // .error_code // .error')" "tax.taxpayer.invalid_subcategory"
    RESP=$(curl_json PATCH "$API_BASE/api/v1/tax/accounts/$ACCOUNT_ID" '{"taxpayer_type":"martian"}')
    expect_eq "unknown category: HTTP" "$(http_status "$RESP")" "400"
    expect_eq "unknown category: code" "$(http_body "$RESP" | jq -r '.code // .error_code // .error')" "tax.taxpayer.invalid_type"
    RESP=$(curl_json PATCH "$API_BASE/api/v1/tax/accounts/$ACCOUNT_ID" '{"taxpayer_type":"legal_entity"}')
    expect_eq "back to legal entity: HTTP" "$(http_status "$RESP")" "200"
    expect_eq "the sector is cleared" "$(http_body "$RESP" | jq -r '.data.taxpayer_subcategory')" "null"

    step "7. Fiscal profile versions"
    PF="\"property_id\":\"${PROPERTY_ID}\",\"development_status\":\"built\",\"use\":\"residential\""
    RESP=$(curl_json POST "$API_BASE/api/v1/tax/fiscal-profiles" "{${PF},\"effective_from\":\"${FISCAL_YEAR}-01-01T00:00:00Z\"}")
    expect_eq "first version: HTTP" "$(http_status "$RESP")" "201"
    V1=$(extract_id "$(http_body "$RESP")")
    expect_eq "first version asset_holding" "$(http_body "$RESP" | jq -r '.data.asset_holding')" "enterprise"

    RESP=$(curl_json POST "$API_BASE/api/v1/tax/fiscal-profiles" "{${PF},\"effective_from\":\"${FISCAL_YEAR}-07-01T00:00:00Z\"}")
    [[ "$(http_status "$RESP")" =~ ^4[0-9][0-9]$ ]] && pass "second version without a reason refused (HTTP $(http_status "$RESP"))" \
        || fail "second version without a reason -> HTTP $(http_status "$RESP")"

    RESP=$(curl_json POST "$API_BASE/api/v1/tax/fiscal-profiles" "{${PF},\"effective_from\":\"${FISCAL_YEAR}-07-01T00:00:00Z\",\"built_area_sqm\":240,\"change_reason\":\"Extension completed\"}")
    expect_eq "second version with a reason: HTTP" "$(http_status "$RESP")" "201"
    V2=$(extract_id "$(http_body "$RESP")")
    LIST=$(get_ok "tax/fiscal-profiles?property_id=$PROPERTY_ID")
    expect_eq "versions on property" "$(jq -r '.data | length' <<<"$LIST")" "2"

    step "8. Taxable asset with the property linked"
    RESP=$(curl_json POST "$API_BASE/api/v1/tax/taxable-assets" "{\"kind\":\"parcel\",\"label\":\"E2E parcel ${SUFFIX}\",\"properties\":[{\"property_id\":\"${PROPERTY_ID}\"}]}")
    expect_eq "create taxable asset: HTTP" "$(http_status "$RESP")" "201"
    ASSET_ID=$(extract_id "$(http_body "$RESP")")
    expect_eq "linked properties" "$(get_ok "tax/taxable-assets/$ASSET_ID" | jq -r '.data.properties | length')" "1"

    step "9. Cleanup"
    for path in "tax/taxable-assets/$ASSET_ID" "tax/accounts/$ACCOUNT_ID" "properties/$PROPERTY_ID" "owners/$OWNER_ID"; do
        code=$(curl -s -o /dev/null -w '%{http_code}' -X DELETE -H "Authorization: Bearer $TOKEN" "$API_BASE/api/v1/$path")
        [[ "$code" =~ ^20[04]$ ]] && pass "DELETE $path" || note "DELETE $path -> HTTP $code (left in place)"
    done
    note "fiscal profile versions left (no delete endpoint): $V1 $V2"
fi

printf "\n\033[1;32mTax fiscal profiles smoke passed.\033[0m\n\n"
