#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — postal address of owners and renters (country pack postal_address)
# =============================================================================
#
# Checks through the API that, for an agency whose country pack declares a postal address:
#   - the pack's postal_address schema is served (GET /settings/ui-schemas/postal_address) with its parts,
#     format, one-line reading and the parties asked for it
#   - an owner created with only the line ("08 Bp 2422 Abidjan 08") gets its parts (a PO box, line 1
#     "08 Bp 2422", locality "Abidjan 08") and the printed line, as typed
#   - an organisation renter created with the parts of a street address gets one printed line per part
#   - an unreadable address or a part the country does not have is refused (400 invalid_postal_address)
#   - an empty object clears the owner's postal address
# Creates its own owner and renter (names start with "Smoke postal") and deletes them at the end.
#
# API only. Prerequisites: API at API_BASE (default http://localhost:8080); jq; an agency user who can
# create owners and renters; an agency in a country whose pack declares postal_address (e.g. CI).
# WRITES to the logged-in tenant (and deletes what it created).
#
# Usage:
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-party-postal-address.sh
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

OWNER=""; RENTER=""
cleanup() {
    [[ -n "$OWNER" ]] && curl -s -o /dev/null -X DELETE "${AUTH[@]}" "$API_BASE/api/v1/owners/$OWNER"
    [[ -n "$RENTER" ]] && curl -s -o /dev/null -X DELETE "${AUTH[@]}" "$API_BASE/api/v1/renters/$RENTER"
}
trap cleanup EXIT

call() { local m="$1" p="$2" b="${3:-}"; if [[ -n "$b" ]]; then curl -s -w '\n%{http_code}' -X "$m" "${AUTH[@]}" -H "Content-Type: application/json" "$API_BASE/api/v1/$p" -d "$b"; else curl -s -w '\n%{http_code}' -X "$m" "${AUTH[@]}" "$API_BASE/api/v1/$p"; fi; }
body() { sed '$d' <<<"$1"; }
status() { tail -n1 <<<"$1"; }

step "1. The country pack declares the postal address"
S=$(body "$(call GET settings/ui-schemas/postal_address)")
expect_eq "parts" "$(jq -r '[(.data.schema // .data).fields[].key] | join(",")' <<<"$S")" "kind,line1,line2,locality,region,postal_code,country"
expect_eq "asked of" "$(jq -r '(.data.schema // .data).parties | join(",")' <<<"$S")" "owner,renter_organization"

step "2. An owner from one line"
R=$(call POST owners "{\"owner_type\":\"individual\",\"first_name\":\"Smoke postal\",\"last_name\":\"Owner $STAMP\",\"email\":\"smoke.postal.$STAMP@example.test\",\"status\":\"active\",\"postal_address\":{\"line\":\"08 Bp 2422 Abidjan 08\"}}")
expect_eq "owner created" "$(status "$R")" "201"
OWNER=$(body "$R" | jq -r '.data.id')
O=$(body "$(call GET "owners/$OWNER")" | jq -c '(.data.owner // .data).postal_address')
expect_eq "printed line" "$(jq -r '.line' <<<"$O")" "08 Bp 2422 Abidjan 08"
expect_eq "parts" "$(jq -r '[.fields.kind, .fields.line1, .fields.locality] | join("|")' <<<"$O")" "po_box|08 Bp 2422|Abidjan 08"

step "3. An organisation renter from its parts"
R=$(call POST renters "{\"renter_type\":\"company\",\"company_name\":\"Smoke postal SA $STAMP\",\"email\":\"smoke.postalr.$STAMP@example.test\",\"phone\":\"+22507$(printf '%08d' $((STAMP % 100000000)))\",\"postal_address\":{\"fields\":{\"kind\":\"street\",\"line1\":\"12 rue des Jardins\",\"line2\":\"Immeuble Alpha, 3e étage\",\"locality\":\"Abidjan 01\"}}}")
expect_eq "renter created" "$(status "$R")" "201"
RENTER=$(body "$R" | jq -r '.data.renter_profile.id // .data.id // .data.renter.id // empty')
expect_eq "printed lines" "$(body "$(call GET "renters/$RENTER")" | jq -r '(.data.renter // .data).postal_address.line' | paste -sd '|' -)" "12 rue des Jardins|Immeuble Alpha, 3e étage|Abidjan 01"

step "4. Refusals and clearing"
R=$(call PATCH "owners/$OWNER" '{"postal_address":{"line":"rue des jardins"}}')
expect_eq "unreadable line" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 invalid_postal_address"
R=$(call PATCH "renters/$RENTER" '{"postal_address":{"fields":{"kind":"street","line1":"x","locality":"Abidjan","zone":"08"}}}')
expect_eq "unknown part" "$(status "$R") $(body "$R" | jq -r '.code // empty')" "400 invalid_postal_address"
R=$(call PATCH "owners/$OWNER" '{"postal_address":{}}')
expect_eq "cleared" "$(status "$R") $(body "$(call GET "owners/$OWNER")" | jq -r '(.data.owner // .data).postal_address // "none"')" "200 none"

printf '\n\033[32mAll postal address checks passed.\033[0m\n'
