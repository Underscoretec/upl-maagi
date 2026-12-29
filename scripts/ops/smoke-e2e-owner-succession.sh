#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — successions (deceased owners, estates, payout hold)
# =============================================================================
#
# Checks through the API that:
#   - a succession owner (owner_type succession: the estate's label and its representative) is created,
#     and gets a pending succession case (GET /owners/{id}/succession)
#   - its payouts are held while the case is not verified, then while its legal representative is not
#     verified; verifying both clears the hold (payout_held / payout_hold_reason)
#   - held successions appear in the Payment Center queue (GET /payment-exceptions, kind payout_held)
#   - reporting a death on an individual owner (PUT) opens a case and changes nothing else (still an
#     individual, never held); a date of death after the report is refused (owner.succession.invalid)
#   - an unknown action is refused; a dispute and a reopen change the status
# Creates its own owners (names start with "Smoke succession") and deletes them at the end.
#
# API only. Prerequisites: API at API_BASE (default http://localhost:8080); jq; an agency user who can
# create owners and read the Payment Center; an agency in a country offering the succession category.
# WRITES to the logged-in tenant (and deletes what it created).
#
# Usage:
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-owner-succession.sh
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

OWNERS=()
cleanup() { for id in "${OWNERS[@]:-}"; do [[ -n "$id" ]] && curl -s -o /dev/null -X DELETE "${AUTH[@]}" "$API_BASE/api/v1/owners/$id"; done; }
trap cleanup EXIT

call() { local m="$1" p="$2" b="${3:-}"; if [[ -n "$b" ]]; then curl -s -w '\n%{http_code}' -X "$m" "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/$p" -d "$b"; else curl -s -w '\n%{http_code}' -X "$m" "${AUTH[@]}" "$API_BASE/api/v1/$p"; fi; }
body() { sed '$d' <<<"$1"; }
status() { tail -n1 <<<"$1"; }
succession() { body "$(call GET "owners/$1/succession")"; }

step "1. A succession owner gets a pending case; its payouts are held"
R=$(call POST owners "{\"owner_type\":\"succession\",\"company_name\":\"Smoke succession Ayants droit de feu Kouassi $STAMP\",\"manager_name\":\"Awa Kouassi\",\"manager_salutation\":\"mrs\",\"email\":\"smoke.succ.$STAMP@example.test\",\"status\":\"active\"}")
expect_eq "succession owner created" "$(status "$R")" "201"
ESTATE=$(body "$R" | jq -r '.data.id'); OWNERS+=("$ESTATE")
S=$(succession "$ESTATE")
expect_eq "case opened" "$(jq -r '.data.case.status' <<<"$S")" "pending"
expect_eq "payouts held" "$(jq -r '.data.payout_held' <<<"$S") $(jq -r '.data.payout_hold_reason' <<<"$S")" "true succession_not_verified"
expect_eq "in the Payment Center" "$(body "$(call GET "payment-exceptions?kind=payout_held")" | jq -r --arg id "$ESTATE" '[.data.items[]? | select(.payee_id == $id)] | length')" "1"

step "2. Recording the deceased, then verifying the case and the representative"
R=$(call PATCH "owners/$ESTATE/succession" '{"deceased_salutation":"mr","deceased_name":"Bernard Kouassi","death_date":"2026-03-01","heir_count":4}')
expect_eq "deceased recorded" "$(status "$R") $(body "$R" | jq -r '.data.case.deceased_name')" "200 Bernard Kouassi"
R=$(call PATCH "owners/$ESTATE/succession" '{"action":"verify"}')
expect_eq "case verified" "$(body "$R" | jq -r '.data.case.status')" "verified"
expect_eq "still held: representative" "$(body "$R" | jq -r '.data.payout_hold_reason')" "representative_not_verified"
REP=$(body "$(call GET "owners/$ESTATE/representatives")" | jq -r '[.data.representatives[] | select(.role=="legal_representative" and .is_primary)][0].id')
[[ -n "$REP" && "$REP" != "null" ]] || fail "no primary legal representative for the estate"
call PATCH "owners/$ESTATE/representatives/$REP" '{"action":"verify"}' >/dev/null
S=$(succession "$ESTATE")
expect_eq "hold cleared" "$(jq -r '.data.payout_held' <<<"$S")" "false"
expect_eq "out of the Payment Center" "$(body "$(call GET "payment-exceptions?kind=payout_held")" | jq -r --arg id "$ESTATE" '[.data.items[]? | select(.payee_id == $id)] | length')" "0"

step "3. Dispute and reopen"
R=$(call PATCH "owners/$ESTATE/succession" '{"action":"dispute"}')
expect_eq "disputed, held again" "$(body "$R" | jq -r '.data.case.status') $(body "$R" | jq -r '.data.payout_held')" "disputed true"
R=$(call PATCH "owners/$ESTATE/succession" '{"action":"reopen"}')
expect_eq "reopened" "$(body "$R" | jq -r '.data.case.status')" "pending"
R=$(call PATCH "owners/$ESTATE/succession" '{"action":"close"}')
expect_eq "unknown action" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 owner.succession.invalid"

step "4. Reporting a death changes nothing else"
R=$(call POST owners "{\"owner_type\":\"individual\",\"first_name\":\"Smoke succession\",\"last_name\":\"Person $STAMP\",\"email\":\"smoke.succp.$STAMP@example.test\",\"status\":\"active\"}")
PERSON=$(body "$R" | jq -r '.data.id'); OWNERS+=("$PERSON")
expect_eq "no case before" "$(succession "$PERSON" | jq -r '.data.case')" "null"
R=$(call PUT "owners/$PERSON/succession" "{\"deceased_name\":\"Smoke succession Person $STAMP\",\"death_date\":\"2026-11-30\"}")
expect_eq "death reported" "$(status "$R") $(body "$R" | jq -r '.data.case.status')" "200 pending"
expect_eq "still an individual" "$(body "$(call GET "owners/$PERSON")" | jq -r '(.data.owner // .data).owner_type')" "individual"
expect_eq "never held" "$(body "$R" | jq -r '.data.payout_held')" "false"
R=$(call PATCH "owners/$PERSON/succession" '{"death_date":"2099-01-01"}')
expect_eq "a death after the report" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 owner.succession.invalid"

printf '\n\033[32mAll succession checks passed.\033[0m\n'
