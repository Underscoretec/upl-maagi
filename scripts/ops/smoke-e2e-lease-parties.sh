#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — lease parties (renters and named persons in explicit roles)
# =============================================================================
#
# Checks through the API that, on an active lease of the logged-in agency:
#   - a named person who is not a renter is added as occupant (POST /leases/{id}/parties) and saved:
#     GET /leases/{id}/parties lists it with its name
#   - its details change (PATCH: role authorized_signatory, phone) and are saved
#   - a co-renter without a renter, or a person without a name, is refused (400 rental.lease.party_invalid)
#   - the party is removed (DELETE): it no longer appears among the active parties
# The removed party stays in the lease's party history (inactive), as for any party that leaves.
#
# API only. Prerequisites: API at API_BASE (default http://localhost:8080); jq; an agency user who can edit
# leases; at least one active lease.
#
# Usage:
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-lease-parties.sh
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

call() { local m="$1" p="$2" b="${3:-}"; if [[ -n "$b" ]]; then curl -s -w '\n%{http_code}' -X "$m" "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/$p" -d "$b"; else curl -s -w '\n%{http_code}' -X "$m" "${AUTH[@]}" "$API_BASE/api/v1/$p"; fi; }
body() { sed '$d' <<<"$1"; }
status() { tail -n1 <<<"$1"; }

LEASE=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/leases?status=active&page_size=1" | jq -r '.data | (.leases // .items // .)[0].id // empty')
[[ -n "$LEASE" ]] || fail "no active lease in this agency"
pass "lease $LEASE"
PARTY=""
cleanup() { [[ -n "$PARTY" ]] && curl -s -o /dev/null -X DELETE "${AUTH[@]}" "$API_BASE/api/v1/leases/$LEASE/parties/$PARTY"; }
trap cleanup EXIT
active_party() { body "$(call GET "leases/$LEASE/parties")" | jq -r --arg id "$1" '[.data.parties // [] | .[] | select(.id == $id)][0] // empty'; }

step "1. A named person as occupant"
R=$(call POST "leases/$LEASE/parties" "{\"role\":\"occupant\",\"salutation\":\"mr\",\"full_name\":\"Smoke parties Paul Yao $STAMP\",\"phone\":\"+2250701020304\"}")
expect_eq "added" "$(status "$R")" "201"
PARTY=$(body "$R" | jq -r '.data.party.id')
P=$(active_party "$PARTY")
expect_eq "saved and listed" "$(jq -r '.full_name' <<<"$P")" "Smoke parties Paul Yao $STAMP"
expect_eq "no renter" "$(jq -r '.renter_id // "" | if . == "00000000-0000-0000-0000-000000000000" then "" else . end' <<<"$P")" ""

step "2. Its details change"
R=$(call PATCH "leases/$LEASE/parties/$PARTY" '{"role":"authorized_signatory","phone":"+2250799999999"}')
expect_eq "updated" "$(status "$R")" "200"
P=$(active_party "$PARTY")
expect_eq "role saved" "$(jq -r '.role' <<<"$P")" "authorized_signatory"
expect_eq "phone saved" "$(jq -r '.phone' <<<"$P")" "+2250799999999"

step "3. Rules"
R=$(call POST "leases/$LEASE/parties" '{"role":"co_renter","full_name":"Smoke parties X"}')
expect_eq "a co-renter must be a renter" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 rental.lease.party_invalid"
R=$(call POST "leases/$LEASE/parties" '{"role":"third_party_payer"}')
expect_eq "a person needs a name" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 rental.lease.party_invalid"

step "4. Removal"
R=$(call DELETE "leases/$LEASE/parties/$PARTY")
expect_eq "removed" "$(status "$R")" "200"
expect_eq "no longer active" "$(active_party "$PARTY")" ""
PARTY=""

printf '\n\033[32mAll lease party checks passed.\033[0m\n'
