#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — renter representatives (legal representative, signatory, contact)
# =============================================================================
#
# Checks through the API that:
#   - an organisation renter created with a contact person gets that person as its primary legal
#     representative and primary contact (GET /renters/{id}/representatives)
#   - a new primary legal representative (POST) makes the previous one step down and becomes the renter's
#     contact person (the name documents print: "Société X, représentée par ...")
#   - a signatory is recorded; its authority can be verified (PATCH {"action":"verify"})
#   - a natural person cannot have a legal representative (rental.renter.representative.role_not_for_person);
#     a nameless representative is refused (rental.renter.representative.invalid)
#   - a representative is removed (DELETE); an unknown one answers 404 (rental.renter.representative.not_found)
# Creates its own renters (names start with "Smoke renter reps") and deletes them at the end.
#
# API only. Prerequisites: API at API_BASE (default http://localhost:8080); jq; an agency user who can
# create renters.
# WRITES to the logged-in tenant (and deletes what it created).
#
# Usage:
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-renter-representatives.sh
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

RENTERS=()
cleanup() { for id in "${RENTERS[@]:-}"; do [[ -n "$id" ]] && curl -s -o /dev/null -X DELETE "${AUTH[@]}" "$API_BASE/api/v1/renters/$id"; done; }
trap cleanup EXIT

call() { local m="$1" p="$2" b="${3:-}"; if [[ -n "$b" ]]; then curl -s -w '\n%{http_code}' -X "$m" "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/$p" -d "$b"; else curl -s -w '\n%{http_code}' -X "$m" "${AUTH[@]}" "$API_BASE/api/v1/$p"; fi; }
body() { sed '$d' <<<"$1"; }
status() { tail -n1 <<<"$1"; }
reps() { body "$(call GET "renters/$1/representatives")" | jq -c '.data.representatives'; }
renter_id() { body "$1" | jq -r '.data.renter_profile.id // .data.id // .data.renter.id // empty'; }

step "1. The contact person becomes the legal representative and contact"
R=$(call POST renters "{\"renter_type\":\"company\",\"company_name\":\"Smoke renter reps SA $STAMP\",\"contact_person_name\":\"Jean Kouassi\",\"salutation\":\"mr\",\"email\":\"smoke.rreps.$STAMP@example.test\",\"phone\":\"+22507$(printf '%08d' $((STAMP % 100000000)))\"}")
expect_eq "organisation renter created" "$(status "$R")" "201"
ORG=$(renter_id "$R"); RENTERS+=("$ORG")
L=$(reps "$ORG")
expect_eq "primary legal representative" "$(jq -r '[.[] | select(.role=="legal_representative" and .is_primary)][0].full_name' <<<"$L")" "Jean Kouassi"
expect_eq "primary contact" "$(jq -r '[.[] | select(.role=="contact" and .is_primary)][0].full_name' <<<"$L")" "Jean Kouassi"
expect_eq "title kept" "$(jq -r '[.[] | select(.role=="legal_representative")][0].salutation' <<<"$L")" "mr"

step "2. A new primary legal representative"
R=$(call POST "renters/$ORG/representatives" '{"role":"legal_representative","full_name":"Awa Koné","salutation":"mrs","phone":"+2250701020304","is_primary":true}')
expect_eq "recorded" "$(status "$R")" "201"
L=$(reps "$ORG")
expect_eq "one primary legal representative" "$(jq -r '[.[] | select(.role=="legal_representative" and .is_primary)] | length' <<<"$L")" "1"
expect_eq "the renter's contact person follows" "$(body "$(call GET "renters/$ORG")" | jq -r '(.data.renter // .data.renter_profile // .data).contact_person_name')" "Awa Koné"

step "3. A signatory, verified"
R=$(call POST "renters/$ORG/representatives" '{"role":"authorized_signatory","full_name":"Paul Yao","email":"paul.yao@example.test"}')
expect_eq "signatory recorded" "$(status "$R")" "201"
SIG=$(body "$R" | jq -r '.data.id')
R=$(call PATCH "renters/$ORG/representatives/$SIG" '{"action":"verify"}')
expect_eq "verified" "$(body "$R" | jq -r '.data.verification_status')" "verified"

step "4. Rules"
R=$(call POST renters "{\"renter_type\":\"individual\",\"first_name\":\"Smoke renter reps\",\"last_name\":\"Person $STAMP\",\"email\":\"smoke.rrepp.$STAMP@example.test\",\"phone\":\"+22505$(printf '%08d' $((STAMP % 100000000)))\"}")
PERSON=$(renter_id "$R"); RENTERS+=("$PERSON")
[[ -n "$PERSON" ]] || fail "person renter not created: $(body "$R" | head -c 300)"
R=$(call POST "renters/$PERSON/representatives" '{"role":"legal_representative","full_name":"X"}')
expect_eq "a person has no legal representative" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 rental.renter.representative.role_not_for_person"
R=$(call POST "renters/$PERSON/representatives" '{"role":"contact","full_name":"  "}')
expect_eq "a name is required" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 rental.renter.representative.invalid"

step "5. Removal"
R=$(call DELETE "renters/$ORG/representatives/$SIG")
expect_eq "removed" "$(status "$R")" "200"
R=$(call DELETE "renters/$ORG/representatives/$SIG")
expect_eq "gone" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "404 rental.renter.representative.not_found"

printf '\n\033[32mAll renter representative checks passed.\033[0m\n'
