#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — owner directory (owners list filters, primary contacts, portfolio counts)
# =============================================================================
#
# Checks through the API that:
#   - GET /owners/summary counts the whole portfolio (total = active + inactive + others) and per category
#   - a joint ownership owner with a contact shows up filtered by category, carries its primary contact,
#     and is found by its representative's name and by the distinctive part of its legal name
#   - the contact, properties, engagement, tax profile and payout account filters answer; an unknown value
#     is refused (400 owner.filter_invalid)
#   - the summary does not move with the list's filters
# Creates its own owner (name starts with "Smoke directory") and deletes it at the end.
#
# API only. Prerequisites: API at API_BASE (default http://localhost:8080); jq; an agency user who can
# create owners. WRITES to the logged-in tenant (and deletes what it created).
#
# Usage:
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-owner-directory.sh
#
# Exit: 0 = all checks passed; 1 = a check failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@e2e-agency.test}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
STAMP="$(date +%s)"

case "${1:-}" in -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;; esac

pass() { printf '\033[32m  PASS\033[0m  %s\n' "$1"; }
step() { printf '\n\033[1;36m== %s ==\033[0m\n' "$1"; }
fail() { printf '\033[31m  FAIL\033[0m  %s\n' "$1"; exit 1; }
expect_eq() { [[ "$2" == "$3" ]] && pass "$1 = $2" || fail "$1: got '$2', want '$3'"; }

TOKEN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}" | jq -r '.data.access_token // empty')
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"
AUTH=(-H "Authorization: Bearer $TOKEN")

OWNER=""
cleanup() { [[ -n "$OWNER" ]] && curl -s -o /dev/null -X DELETE "${AUTH[@]}" "$API_BASE/api/v1/owners/$OWNER"; }
trap cleanup EXIT

get() { curl -s "${AUTH[@]}" "$API_BASE/api/v1/$1"; }
items() { jq -c '(.data.items // .data // [])'; }

step "1. Portfolio counts"
S=$(get owners/summary | jq -c .data)
expect_eq "counts add up" "$(jq -r '(.total >= .active + .inactive) and ([.by_category[]] | add // 0) == .total' <<<"$S")" "true"

step "2. A joint ownership owner and its contact"
R=$(curl -s -w '\n%{http_code}' -X POST "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/owners" \
    -d "{\"owner_type\":\"joint_tenancy\",\"company_name\":\"Smoke directory AYANTS DROIT Zorobi$STAMP\",\"manager_name\":\"Awa Zorobi$STAMP\",\"manager_salutation\":\"mrs\",\"email\":\"smoke.dir.$STAMP@example.test\",\"status\":\"active\"}")
expect_eq "created" "$(tail -n1 <<<"$R")" "201"
OWNER=$(sed '$d' <<<"$R" | jq -r '.data.id')
L=$(get "owners?categories=joint_tenancy&page_size=100" | items)
expect_eq "in its category" "$(jq -r --arg id "$OWNER" '[.[] | select(.id == $id)] | length' <<<"$L")" "1"
expect_eq "primary contact" "$(jq -r --arg id "$OWNER" '.[] | select(.id == $id) | .primary_contact.full_name' <<<"$L")" "Awa Zorobi$STAMP"
expect_eq "found by its representative" "$(get "owners?search=Awa%20Zorobi$STAMP" | items | jq -r --arg id "$OWNER" '[.[] | select(.id == $id)] | length')" "1"
expect_eq "found by the distinctive name" "$(get "owners?search=Zorobi$STAMP" | items | jq -r --arg id "$OWNER" '[.[] | select(.id == $id)] | length')" "1"

step "3. Filters"
for q in contact=assigned contact=missing properties=with properties=without engagement=rental engagement=none tax_profile=complete tax_profile=missing payout_account=configured payout_account=missing documents=incomplete; do
    expect_eq "$q answers" "$(curl -s -o /dev/null -w '%{http_code}' "${AUTH[@]}" "$API_BASE/api/v1/owners?$q")" "200"
done
expect_eq "the new owner has no property" "$(get "owners?properties=without&categories=joint_tenancy&page_size=100" | items | jq -r --arg id "$OWNER" '[.[] | select(.id == $id)] | length')" "1"
R=$(curl -s -w '\n%{http_code}' "${AUTH[@]}" "$API_BASE/api/v1/owners?engagement=boat")
expect_eq "unknown value" "$(tail -n1 <<<"$R") $(sed '$d' <<<"$R" | jq -r '.code // empty')" "400 owner.filter_invalid"
expect_eq "counts ignore the list's filters" "$(get owners/summary | jq -r '.data.total')" "$(( $(jq -r .total <<<"$S") + 1 ))"

printf '\n\033[32mAll owner directory checks passed.\033[0m\n'
