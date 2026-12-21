#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — tax record import takes the agency's country and currency
# =============================================================================
#
# Creates a company owner with an owner code, imports one tax record for it through the import API
# (entity_type tax_records), then checks through the API that:
#   - the tax account the import created is in the agency's country (no country is assumed)
#   - the declaration it created is in that country's currency, from the country pack
#     (GET /tax/authority gives the country; the expected currency is passed as EXPECTED_CURRENCY)
#   - an amount written with a currency next to it ("150 000 FCFA") is read as the number
# then deletes the declaration, the account and the owner.
#
# API only. Prerequisites: API at API_BASE (default http://localhost:8080); jq; an agency user with
# tenant:bulk_import and tax:manage. WRITES to the logged-in tenant (and cleans up).
#
# Usage:
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-tax-record-import.sh
#   USER_EMAIL=... USER_PASSWORD=... EXPECTED_CURRENCY=XOF bash scripts/ops/smoke-e2e-tax-record-import.sh
#
# Exit: 0 = all checks passed; 1 = a check failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@e2e-agency.test}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
EXPECTED_CURRENCY="${EXPECTED_CURRENCY:-XOF}"
TAX_YEAR="${TAX_YEAR:-$(date +%Y)}"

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

TMP=$(mktemp -d)
OWNER_ID="" ACCOUNT_ID="" DECL_ID=""
cleanup() {
    [[ -n "$DECL_ID" ]] && curl -s -o /dev/null -X DELETE "${AUTH[@]}" "$API_BASE/api/v1/tax/declarations/$DECL_ID"
    [[ -n "$ACCOUNT_ID" ]] && curl -s -o /dev/null -X DELETE "${AUTH[@]}" "$API_BASE/api/v1/tax/accounts/$ACCOUNT_ID"
    [[ -n "$OWNER_ID" ]] && curl -s -o /dev/null -X DELETE "${AUTH[@]}" "$API_BASE/api/v1/owners/$OWNER_ID"
    rm -rf "$TMP"
}
trap cleanup EXIT

step "1. The agency's country"
COUNTRY=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/authority" | jq -r '.data.country_code // empty')
[[ -n "$COUNTRY" ]] || fail "GET /tax/authority gave no country"
pass "country $COUNTRY"

step "2. A company owner with an owner code"
SUFFIX="$(date -u +%H%M%S)$$"
CODE="P-TX$(tr '0-9' 'A-HJK' <<<"$SUFFIX")" # owner codes take letters, not every digit
BODY=$(jq -nc --arg c "$CODE" --arg s "$SUFFIX" '{company_name: ("E2E Tax Import " + $s), first_name: "E2E", last_name: ("Import-" + $s),
    email: ("e2e-taximport-" + $s + "@smoke.maagi.test"), phone: ("+225" + ("0700" + $s)[0:10]), owner_type: "company", status: "active", owner_code: $c}')
RESP=$(curl -s -X POST "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/owners" -d "$BODY")
OWNER_ID=$(jq -r '.data.id // empty' <<<"$RESP")
[[ -n "$OWNER_ID" ]] || fail "POST /owners: $RESP"
pass "owner $OWNER_ID ($CODE)"

step "3. Import one tax record"
printf 'owner_code,tax_year,annual_tax,tax_center,month_01\n%s,%s,150 000 FCFA,Abidjan Plateau,0\n' "$CODE" "$TAX_YEAR" > "$TMP/tax_records.csv"
RESP=$(curl -s -X POST "${AUTH[@]}" -F "entity_type=tax_records" -F "file=@$TMP/tax_records.csv;type=text/csv" "$API_BASE/api/v1/imports/jobs")
JOB_ID=$(jq -r '.data.job.id // .data.id // empty' <<<"$RESP")
[[ -n "$JOB_ID" ]] || fail "POST /imports/jobs: $RESP"
pass "import job $JOB_ID"
STATUS=""
for _ in $(seq 1 60); do
    STATUS=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/imports/jobs/$JOB_ID" | jq -r '.data.status // empty')
    [[ "$STATUS" =~ ^(completed|completed_with_errors|failed)$ ]] && break
    sleep 1
done
note "job status: $STATUS"
[[ "$STATUS" =~ ^completed ]] || fail "import job ended $STATUS: $(curl -s "${AUTH[@]}" "$API_BASE/api/v1/imports/jobs/$JOB_ID/report" | jq -c '.data' | cut -c1-400)"

step "4. Country and currency of what the import created"
ACCT=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/accounts/owner/$OWNER_ID")
ACCOUNT_ID=$(jq -r '(.data | if type == "array" then .[0] else (.items[0] // .) end) | .id // empty' <<<"$ACCT")
[[ -n "$ACCOUNT_ID" ]] || fail "no tax account for the imported owner: $ACCT"
expect_eq "account country" "$(jq -r '(.data | if type == "array" then .[0] else (.items[0] // .) end) | .jurisdiction_code' <<<"$ACCT")" "$COUNTRY"

DECLS=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/declarations?year=$TAX_YEAR&owner_code=$CODE&page_size=10")
DECL_ID=$(jq -r '(.data.items // .data.declarations // [])[0].id // empty' <<<"$DECLS")
[[ -n "$DECL_ID" ]] || fail "no declaration for the imported owner: $(cut -c1-300 <<<"$DECLS")"
DECL=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/declarations/$DECL_ID")
expect_eq "declared amount" "$(jq -r '(.data.declared_amount // .data.declaration.declared_amount).amount' <<<"$DECL")" "150000"
expect_eq "declaration currency" "$(jq -r '(.data.declared_amount // .data.declaration.declared_amount).currency' <<<"$DECL")" "$EXPECTED_CURRENCY"

printf '\n\033[1;32mTax record import smoke passed.\033[0m\n'
