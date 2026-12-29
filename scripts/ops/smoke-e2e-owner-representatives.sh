#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — owner representatives (legal representative, signatory, contact, payee)
# =============================================================================
#
# Checks through the API that:
#   - an organisation owner created with a manager gets the manager as its primary legal representative
#     and primary contact (GET /owners/{id}/representatives)
#   - a new primary legal representative (POST) makes the previous one step down and becomes the owner's
#     manager (the name documents print: "SCI X, représentée par ...")
#   - a signatory is recorded; its authority can be verified (PATCH {"action":"verify"})
#   - a natural person cannot have a legal representative (owner.representative.role_not_for_person);
#     a nameless representative is refused (owner.representative.invalid)
#   - a representative is removed (DELETE); an unknown one answers 404 (owner.representative.not_found)
# Creates its own owners (names start with "Smoke representatives") and deletes them at the end.
#
# API only. Prerequisites: API at API_BASE (default http://localhost:8080); jq; an agency user who can
# create owners.
# WRITES to the logged-in tenant (and deletes what it created).
#
# Usage:
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-owner-representatives.sh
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
reps() { body "$(call GET "owners/$1/representatives")" | jq -c '.data.representatives'; }

step "1. The manager becomes the legal representative and contact"
R=$(call POST owners "{\"owner_type\":\"company\",\"company_name\":\"Smoke representatives SCI $STAMP\",\"manager_name\":\"Jean Kouassi\",\"manager_salutation\":\"mr\",\"email\":\"smoke.reps.$STAMP@example.test\",\"status\":\"active\"}")
expect_eq "organisation owner created" "$(status "$R")" "201"
ORG=$(body "$R" | jq -r '.data.id'); OWNERS+=("$ORG")
L=$(reps "$ORG")
expect_eq "primary legal representative" "$(jq -r '[.[] | select(.role=="legal_representative" and .is_primary)][0].full_name' <<<"$L")" "Jean Kouassi"
expect_eq "primary contact" "$(jq -r '[.[] | select(.role=="contact" and .is_primary)][0].full_name' <<<"$L")" "Jean Kouassi"
expect_eq "title kept" "$(jq -r '[.[] | select(.role=="legal_representative")][0].salutation' <<<"$L")" "mr"
R=$(call PATCH "owners/$ORG" '{"manager_capacity":"Gérant"}')
expect_eq "capacity from the owner form (a label)" "$(reps "$ORG" | jq -r '[.[] | select(.role=="legal_representative" and .is_primary)][0].capacity')" "gerant"
R=$(call PATCH "owners/$ORG" '{"manager_capacity":"astronaut"}')
expect_eq "an unknown capacity" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 owner.representative.invalid"

step "2. A new primary legal representative"
R=$(call POST "owners/$ORG/representatives" '{"role":"legal_representative","full_name":"Awa Koné","salutation":"mrs","phone":"+2250701020304","is_primary":true}')
expect_eq "recorded" "$(status "$R")" "201"
L=$(reps "$ORG")
expect_eq "one primary legal representative" "$(jq -r '[.[] | select(.role=="legal_representative" and .is_primary)] | length' <<<"$L")" "1"
expect_eq "the new one" "$(jq -r '[.[] | select(.role=="legal_representative" and .is_primary)][0].full_name' <<<"$L")" "Awa Koné"
expect_eq "the owner's manager follows" "$(body "$(call GET "owners/$ORG")" | jq -r '.data.manager_name // .data.owner.manager_name')" "Awa Koné"

step "3. A signatory, verified"
R=$(call POST "owners/$ORG/representatives" '{"role":"authorized_signatory","full_name":"Paul Yao","email":"paul.yao@example.test","effective_from":"2026-01-01"}')
expect_eq "signatory recorded" "$(status "$R")" "201"
SIG=$(body "$R" | jq -r '.data.id')
expect_eq "unverified at first" "$(body "$R" | jq -r '.data.verification_status')" "unverified"
R=$(call PATCH "owners/$ORG/representatives/$SIG" '{"action":"verify"}')
expect_eq "verified" "$(body "$R" | jq -r '.data.verification_status')" "verified"
R=$(call PATCH "owners/$ORG/representatives/$SIG" '{"effective_to":"2025-01-01"}')
expect_eq "an end before the start is refused" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 owner.representative.invalid"

step "4. Rules"
R=$(call POST owners "{\"owner_type\":\"individual\",\"first_name\":\"Smoke representatives\",\"last_name\":\"Person $STAMP\",\"email\":\"smoke.repp.$STAMP@example.test\",\"status\":\"active\"}")
PERSON=$(body "$R" | jq -r '.data.id'); OWNERS+=("$PERSON")
R=$(call POST "owners/$PERSON/representatives" '{"role":"legal_representative","full_name":"X"}')
expect_eq "a person has no legal representative" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 owner.representative.role_not_for_person"
R=$(call POST "owners/$PERSON/representatives" '{"role":"contact","full_name":"  "}')
expect_eq "a name is required" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 owner.representative.invalid"
R=$(call POST "owners/$PERSON/representatives" '{"role":"contact","full_name":"Fatou Diallo","is_primary":true}')
expect_eq "a person's contact" "$(status "$R")" "201"

step "5. Removal"
R=$(call DELETE "owners/$ORG/representatives/$SIG")
expect_eq "removed" "$(status "$R")" "200"
R=$(call DELETE "owners/$ORG/representatives/$SIG")
expect_eq "gone" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "404 owner.representative.not_found"

printf '\n\033[32mAll owner representative checks passed.\033[0m\n'
