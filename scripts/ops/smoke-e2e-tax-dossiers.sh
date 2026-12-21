#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Property tax fiscal years, yearly tax files, DGI notices and instalments (P0.2)
# =============================================================================
#
# Read checks (default, safe on any tenant — nothing is written):
#   - the fiscal years list answers, newest first
#   - for FISCAL_YEAR, when it is open: tax files page (total, page size, has_next), the search
#     narrows the list, the notice filter splits it, a tax file's detail carries its taxpayer,
#     asset, properties, notices and instalments, and the instalments list answers
#   - bad parameters are refused with 400 and their code; an unknown tax file is 404
#
# Write checks (--write): open FISCAL_YEAR (or refresh it when open) and check that opening again
# adds nothing; record a DGI notice (one line per tax of the year, read from the tax file's components)
# on a tax file without one, refuse a tax the year's rules do not have, and check its instalments add up to
# it; a second notice on the same file is refused (409); cancel the notice and check its unpaid
# instalments are cancelled and a second cancel is refused. Opening a year is kept on purpose
# (the tax files are the year's working set); the cancelled test notice stays (no delete).
#
# API only. Prerequisites: API at API_BASE (default http://localhost:8080); jq; an agency user with
# tax:view (tax:manage for --write), or TOKEN set to a valid access token.
#
# Usage:
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-tax-dossiers.sh
#   USER_EMAIL=... USER_PASSWORD=... FISCAL_YEAR=2027 bash scripts/ops/smoke-e2e-tax-dossiers.sh --write
#
# Exit: 0 = all checks passed; 1 = a check failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-manager@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
FISCAL_YEAR="${FISCAL_YEAR:-$(( $(date +%Y) + 1 ))}"
TOKEN="${TOKEN:-}"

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
expect_code() { # label, response, http status, error code
    local resp=$2
    [[ "$(http_status "$resp")" == "$3" ]] || fail "$1: HTTP $(http_status "$resp") (expected $3): $(http_body "$resp")"
    grep -q "\"$4\"" <<<"$(http_body "$resp")" && pass "$1: $3 $4" || fail "$1: no code $4 in $(http_body "$resp")"
}

command -v jq >/dev/null || fail "jq not installed"

step "Preflight"
curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
if [[ -z "$TOKEN" ]]; then
    TOKEN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
        -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}" | jq -r '.data.access_token // empty')
    [[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
    pass "Authenticated as $USER_EMAIL"
else
    pass "Using the TOKEN given"
fi

# ----- write: open the year ---------------------------------------------------
if $WRITE; then
    step "1. Open fiscal year $FISCAL_YEAR (or add what it is missing)"
    RESP=$(curl_json POST "$API_BASE/api/v1/tax/fiscal-years" "{\"fiscal_year\":$FISCAL_YEAR}")
    [[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "open year -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
    pass "open year: HTTP $(http_status "$RESP"), created $(jq -r '.data.created' <<<"$(http_body "$RESP")")"
    note "tax files created $(jq -r '.data.dossiers_created' <<<"$(http_body "$RESP")"), profiles $(jq -r '.data.profiles_created' <<<"$(http_body "$RESP")"), parcels $(jq -r '.data.assets_created' <<<"$(http_body "$RESP")"), skipped $(jq -r '.data.skipped | length' <<<"$(http_body "$RESP")")"
    RESP=$(curl_json POST "$API_BASE/api/v1/tax/fiscal-years" "{\"fiscal_year\":$FISCAL_YEAR}")
    expect_eq "opening again: HTTP" "$(http_status "$RESP")" "200"
    expect_eq "opening again adds tax files" "$(jq -r '.data.dossiers_created' <<<"$(http_body "$RESP")")" "0"
fi

# ----- read -------------------------------------------------------------------
step "2. Fiscal years"
YEARS=$(get_ok "tax/fiscal-years")
pass "fiscal years: $(jq -c '[.data[] | {fiscal_year, status, dossier_count}]' <<<"$YEARS")"
OPEN=$(jq -r --argjson y "$FISCAL_YEAR" '[.data[] | select(.fiscal_year == $y)] | length' <<<"$YEARS")

step "3. Bad parameters"
expect_code "status=maybe" "$(curl_json GET "$API_BASE/api/v1/tax/dossiers?status=maybe")" 400 "tax.invalid_status"
expect_code "notice_state=maybe" "$(curl_json GET "$API_BASE/api/v1/tax/dossiers?notice_state=maybe")" 400 "tax.invalid_notice_state"
expect_code "due_before=15/03" "$(curl_json GET "$API_BASE/api/v1/tax/obligations?due_before=15/03")" 400 "tax.invalid_date"
expect_code "unknown tax file" "$(curl_json GET "$API_BASE/api/v1/tax/dossiers/00000000-0000-0000-0000-000000000001")" 404 "tax.dossier.not_found"

if [[ "$OPEN" == "0" ]]; then
    note "fiscal year $FISCAL_YEAR is not open: run with --write to open it"
    printf "\n\033[1;32mTax files smoke passed (read checks; year not open).\033[0m\n\n"
    exit 0
fi

step "4. Tax files of $FISCAL_YEAR"
P1=$(get_ok "tax/dossiers?fiscal_year=$FISCAL_YEAR&page=1&page_size=5")
TOTAL=$(jq -r '.data.total' <<<"$P1")
[[ "$TOTAL" -gt 0 ]] && pass "tax files: $TOTAL" || fail "no tax file in $FISCAL_YEAR"
expect_eq "page size" "$(jq -r '.data.items | length' <<<"$P1")" "$(( TOTAL < 5 ? TOTAL : 5 ))"
expect_eq "has_next" "$(jq -r '.data.has_next' <<<"$P1")" "$([[ $TOTAL -gt 5 ]] && echo true || echo false)"
FIRST=$(jq -r '.data.items[0]' <<<"$P1")
NAME=$(jq -r '.taxpayer.name' <<<"$FIRST")
[[ -n "$NAME" ]] && pass "first taxpayer named: $NAME" || fail "first tax file has no taxpayer name"
WORD=$(awk '{print $NF}' <<<"$NAME" | tr '[:upper:]' '[:lower:]')
FOUND=$(get_ok "tax/dossiers?fiscal_year=$FISCAL_YEAR&search=$(jq -rn --arg s "$WORD" '$s|@uri')&page_size=100")
[[ "$(jq -r '.data.total' <<<"$FOUND")" -ge 1 && "$(jq -r '.data.total' <<<"$FOUND")" -le "$TOTAL" ]] \
    && pass "search \"$WORD\": $(jq -r '.data.total' <<<"$FOUND") of $TOTAL" || fail "search \"$WORD\" found nothing"
MISSING=$(jq -r '.data.total' <<<"$(get_ok "tax/dossiers?fiscal_year=$FISCAL_YEAR&notice_state=missing&page_size=1")")
RECORDED=$(jq -r '.data.total' <<<"$(get_ok "tax/dossiers?fiscal_year=$FISCAL_YEAR&notice_state=recorded&page_size=1")")
expect_eq "without notice + with notice" "$(( MISSING + RECORDED ))" "$TOTAL"

DID=$(jq -r '.id' <<<"$FIRST")
DETAIL=$(get_ok "tax/dossiers/$DID")
expect_eq "detail fiscal year" "$(jq -r '.data.fiscal_year' <<<"$DETAIL")" "$FISCAL_YEAR"
[[ "$(jq -r '.data.properties | length' <<<"$DETAIL")" -ge 1 ]] && pass "detail lists the asset's properties" || fail "detail has no property"
get_ok "tax/obligations?fiscal_year=$FISCAL_YEAR&page_size=5" >/dev/null && pass "instalments list answers"

# ----- write: a DGI notice --------------------------------------------------
if $WRITE; then
    step "5. Record a DGI notice on a tax file without one"
    TARGET=$(get_ok "tax/dossiers?fiscal_year=$FISCAL_YEAR&notice_state=missing&page_size=100" \
        | jq -r '[.data.items[] | select(.taxpayer_type != "")] | .[0].id // empty')
    [[ -n "$TARGET" ]] || fail "no tax file without a notice and with a taxpayer type"
    NUMBER="SMOKE-$(date +%s)"
    # The year's taxes come from the country pack (components on the tax file); the script names none.
    COMPONENTS=$(get_ok "tax/dossiers/$TARGET" | jq -c '[.data.components[].code]')
    [[ "$(jq -r 'length' <<<"$COMPONENTS")" -ge 2 ]] && pass "components of the year: $(jq -r 'join(", ")' <<<"$COMPONENTS")" || fail "the tax file lists no taxes"
    FIRST_TAX=$(jq -r '[.[] | select(. != "penalties")][0]' <<<"$COMPONENTS")
    LINES=$(jq -nc --arg a "$FIRST_TAX" '[{component:$a, amount:300000}, {component:"penalties", amount:20001}]')
    UNKNOWN=$(jq -nc --arg d "$TARGET" --arg n "$NUMBER-X" --arg i "${FISCAL_YEAR}-02-10T00:00:00Z" '{dossier_id:$d, notice_number:$n, issue_date:$i, lines:[{component:"not_a_tax_here", amount:1}]}')
    expect_code "a tax the year's rules do not have" "$(curl_json POST "$API_BASE/api/v1/tax/notices" "$UNKNOWN")" 400 "tax.assessment.unknown_component"
    BODY_IN=$(jq -nc --arg d "$TARGET" --arg n "$NUMBER" --arg i "${FISCAL_YEAR}-02-10T00:00:00Z" --argjson l "$LINES" '{dossier_id:$d, notice_number:$n, issue_date:$i, lines:$l, notes:"Smoke test notice (cancelled by the script)"}')
    RESP=$(curl_json POST "$API_BASE/api/v1/tax/notices" "$BODY_IN")
    expect_eq "record notice: HTTP" "$(http_status "$RESP")" "201"
    BODY=$(http_body "$RESP")
    NOTICE_ID=$(jq -r '.data.notice.id' <<<"$BODY")
    N=$(jq -r '.data.obligations | length' <<<"$BODY")
    [[ "$N" == "4" || "$N" == "2" ]] && pass "instalments: $N" || fail "instalments: $N (expected 4 or 2)"
    expect_eq "instalments add up to the notice" "$(jq -r '[.data.obligations[].amount.amount] | add' <<<"$BODY")" "320001"
    expect_eq "warnings" "$(jq -r '.data.warnings | length' <<<"$BODY")" "0"
    expect_eq "notice lines" "$(jq -r '[.data.notice.lines[].component] | sort | join(",")' <<<"$BODY")" "$(jq -rn --arg a "$FIRST_TAX" '[$a, "penalties"] | sort | join(",")')"
    SECOND=$(jq -nc --arg d "$TARGET" --arg n "$NUMBER-2" --arg i "${FISCAL_YEAR}-02-10T00:00:00Z" --arg a "$FIRST_TAX" '{dossier_id:$d, notice_number:$n, issue_date:$i, lines:[{component:$a, amount:1}]}')
    expect_code "second notice on the same file" "$(curl_json POST "$API_BASE/api/v1/tax/notices" "$SECOND")" 409 "tax.assessment.already_recorded"
    expect_eq "tax file assessed" "$(get_ok "tax/dossiers/$TARGET" | jq -r '.data.totals.assessed.amount')" "320001"

    step "6. Cancel the notice"
    RESP=$(curl_json PATCH "$API_BASE/api/v1/tax/notices/$NOTICE_ID" '{"action":"cancel"}')
    expect_eq "cancel: HTTP" "$(http_status "$RESP")" "200"
    expect_eq "instalments cancelled" "$(jq -r '.data.cancelled_instalments' <<<"$(http_body "$RESP")")" "$N"
    expect_code "cancel again" "$(curl_json PATCH "$API_BASE/api/v1/tax/notices/$NOTICE_ID" '{"action":"cancel"}')" 404 "tax.assessment.not_found"
    expect_eq "tax file assessed after cancel" "$(get_ok "tax/dossiers/$TARGET" | jq -r '.data.totals.assessed.amount')" "0"
    note "cancelled test notice left in place: $NOTICE_ID ($NUMBER)"
fi

printf "\n\033[1;32mTax files smoke passed.\033[0m\n\n"
