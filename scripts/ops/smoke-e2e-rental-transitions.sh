#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Rental PATCH-on-action rollout (API simplification item 6)
# =============================================================================
#
# Exercises the rental module's PATCH-on-action surface across four resources:
#
#   Leases       — PatchLease already dispatches sign/activate/terminate/cancel/
#                  renew (F6/F7, covered by unit tests). Here we assert the
#                  dispatcher rejects an unknown action (400) and that the legacy
#                  action-verb POSTs now carry RFC 8594 deprecation headers.
#   Rent-payments— PatchPayment already dispatches clear/reverse/process/
#                  apply_late_fee/refund. Same contract checks (400 + headers).
#   Renters      — NEW PatchRenterProfile dispatcher: full positive path —
#                  create a renter, PATCH {action:verify} -> verified, and a
#                  second renter PATCH {action:reject} -> rejected. Plus a 400 on
#                  an unknown action and deprecation headers on the verb POSTs.
#   Prospects    — NEW PatchProspect dispatcher: proves the dispatcher routes to
#                  the service (a create->approve is an illegal transition and
#                  must be REJECTED with a 4xx — negative testing), plus a 400 on
#                  an unknown action and deprecation headers on the verb POSTs.
#                  (The full submit_application->vetting->approve happy path needs
#                  heavy nested application payloads; deferred as a follow-up.)
#
# Renters/prospects are created and DELETED by default (--keep retains). Lease and
# payment checks use throwaway IDs (the dispatcher's 400 branch and the
# deprecation middleware both run before any DB access), so nothing to clean up
# there. Auto-detects podman/docker; override DB_CONTAINER / DB_USER_PG / DB_NAME
# / CONTAINER_CLI.
#
# Prerequisites: API at API_BASE (default http://localhost:8080); jq; a tenant-
# tier admin (dev seed: manager@maagi-demo.com).
#
# Usage:
#   bash scripts/ops/smoke-e2e-rental-transitions.sh          # runs + deletes entities
#   bash scripts/ops/smoke-e2e-rental-transitions.sh --keep   # runs + retains entities
#
# Exit: 0 = all checks passed; 1 = a step failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-manager@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"

DB_CONTAINER="${DB_CONTAINER:-maagi-postgres-dev}"
DB_USER_PG="${DB_USER_PG:-maagi_user}"
DB_NAME="${DB_NAME:-maagi_db}"
CONTAINER_CLI="${CONTAINER_CLI:-}"

KEEP=false
for arg in "$@"; do case "$arg" in
    --clean) ;; # accepted no-op alias for the default
    --keep)  KEEP=true ;;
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
require_jq() { command -v jq >/dev/null || fail "jq not installed"; }

FAKE=00000000-0000-0000-0000-000000000001

# PATCH {action} and assert an HTTP status code.
assert_status_code() { # method url body expected label
    local code; code=$(curl -s -o /dev/null -w '%{http_code}' -X "$1" "$2" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' ${3:+-d "$3"})
    [[ "$code" == "$5" ]] && pass "$4 -> HTTP $code" || fail "$4 -> HTTP $code (expected $5)"
}
# Assert a 4xx (proper rejection — not a 200, not a 5xx).
assert_4xx() { # method url body label
    local code; code=$(curl -s -o /dev/null -w '%{http_code}' -X "$1" "$2" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' ${3:+-d "$3"})
    [[ "$code" =~ ^4[0-9][0-9]$ ]] && pass "$4 -> HTTP $code (rejected)" || fail "$4 -> HTTP $code (expected a 4xx rejection)"
}
assert_deprecated() { # method path
    # RFC 8594 permits the Deprecation header value to be "true" OR an "@<unix>"
    # timestamp (the rental payment handlers use the timestamp form via a
    # module-local helper). Accept either — presence is what matters.
    local h; h=$(curl -s -D - -o /dev/null -X "$1" "$API_BASE$2" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{}')
    grep -iqE '^deprecation: *(true|@[0-9]+)' <<<"$h" && pass "$1 $2 carries a Deprecation header" || fail "$1 $2 missing Deprecation header"
}

require_jq
step "Preflight"
curl -sf "$API_BASE/api/v1/rental/health" >/dev/null || curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"
S="$(date -u +%Y%m%d%H%M%S)-$$"

# ----- leases: dispatcher + deprecation (happy path covered by F6/F7 tests) ---
step "1. Leases: dispatcher rejects unknown action; verb POSTs deprecated"
assert_status_code PATCH "$API_BASE/api/v1/leases/$FAKE" '{"action":"__bogus__"}' "PATCH /leases/:id {action:__bogus__}" 400
for v in sign activate terminate cancel renew; do assert_deprecated POST "/api/v1/leases/$FAKE/$v"; done

# ----- rent-payments: dispatcher + deprecation --------------------------------
step "2. Rent-payments: dispatcher rejects unknown action; verb POSTs deprecated"
assert_status_code PATCH "$API_BASE/api/v1/rent-payments/$FAKE" '{"action":"__bogus__"}' "PATCH /rent-payments/:id {action:__bogus__}" 400
assert_deprecated POST "/api/v1/rent-payments/$FAKE/process"
assert_deprecated POST "/api/v1/rent-payments/$FAKE/late-fee"
assert_deprecated POST "/api/v1/rent-payments/$FAKE/refund"

# ----- renters: NEW dispatcher, full positive path ----------------------------
step "3. Renters: PATCH {action:verify|reject} drives verification"
mk_renter() { # tag phone-digit -> echoes id
    local r; r=$(curl_json POST "$API_BASE/api/v1/renters" "{\"renter_type\":\"individual\",\"first_name\":\"E2E\",\"last_name\":\"$1-$S\",\"email\":\"e2e-$1-$S@smoke.maagi.test\",\"phone\":\"+225${2}${S:6:6}\"}")
    [[ "$(http_status "$r")" =~ ^20[01]$ ]] || fail "POST /renters ($1): $(http_body "$r")"
    jq -r '.data.id // .data.renter.id // empty' <<<"$(http_body "$r")"
}
RENTER_A=$(mk_renter verify 1); [[ -n "$RENTER_A" ]] || fail "no renter A id"
RENTER_B=$(mk_renter reject 2); [[ -n "$RENTER_B" ]] || fail "no renter B id"
pass "Renters: A=$RENTER_A  B=$RENTER_B"

RESP=$(curl_json PATCH "$API_BASE/api/v1/renters/$RENTER_A" '{"action":"verify","notes":"e2e verified"}')
[[ "$(http_status "$RESP")" == "200" ]] || fail "PATCH renters/A {verify}: $(http_body "$RESP")"
GOT=$(jq -r '.data.verification_status // .data.renter.verification_status // empty' <<<"$(http_body "$RESP")")
[[ "$GOT" == "verified" ]] && pass "verify -> verification_status=$GOT" || fail "verify -> verification_status=$GOT (expected verified)"

RESP=$(curl_json PATCH "$API_BASE/api/v1/renters/$RENTER_B" '{"action":"reject","reason":"e2e rejected"}')
[[ "$(http_status "$RESP")" == "200" ]] || fail "PATCH renters/B {reject}: $(http_body "$RESP")"
GOT=$(jq -r '.data.verification_status // .data.renter.verification_status // empty' <<<"$(http_body "$RESP")")
[[ "$GOT" == "rejected" ]] && pass "reject -> verification_status=$GOT" || fail "reject -> verification_status=$GOT (expected rejected)"

assert_status_code PATCH "$API_BASE/api/v1/renters/$RENTER_A" '{"action":"__bogus__"}' "renter PATCH {action:__bogus__}" 400
assert_deprecated POST "/api/v1/renters/$RENTER_A/verify"
assert_deprecated POST "/api/v1/renters/$RENTER_A/reject"

# ----- prospects: NEW dispatcher, routing + negative transition ---------------
step "4. Prospects: dispatcher routes to service; illegal transition rejected"
RESP=$(curl_json POST "$API_BASE/api/v1/prospects" "{\"first_name\":\"E2E\",\"last_name\":\"Prospect-$S\",\"email\":\"e2e-prospect-$S@smoke.maagi.test\",\"phone_number\":\"+225${S:4:10}\",\"source\":\"website\"}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /prospects: $(http_body "$RESP")"
PROSPECT_ID=$(jq -r '.data.id // .data.prospect.id // empty' <<<"$(http_body "$RESP")"); [[ -n "$PROSPECT_ID" ]] || fail "no prospect id"
pass "Prospect: $PROSPECT_ID (status=$(jq -r '.data.status // .data.prospect.status // "?"' <<<"$(http_body "$RESP")"))"
# A brand-new prospect is in status=prospect; approving skips applicant/vetting →
# the dispatcher must route to the service and the service must reject it (4xx).
assert_4xx PATCH "$API_BASE/api/v1/prospects/$PROSPECT_ID" '{"action":"approve"}' "prospect PATCH {approve} from status=prospect (illegal)"
assert_status_code PATCH "$API_BASE/api/v1/prospects/$PROSPECT_ID" '{"action":"__bogus__"}' "prospect PATCH {action:__bogus__}" 400
for v in submit-application start-vetting approve reject convert-to-renter; do assert_deprecated POST "/api/v1/prospects/$PROSPECT_ID/$v"; done
note "Full submit_application->start_vetting->approve happy path (heavy nested application payloads) is a follow-up."

# ----- cleanup ---------------------------------------------------------------
step "5. Cleanup"
cleanup_sql() {
    cat <<SQL
BEGIN;
  DELETE FROM rental.prospects WHERE id = '${PROSPECT_ID}';
  DELETE FROM rental.renters   WHERE id IN ('${RENTER_A}', '${RENTER_B}');
COMMIT;
SQL
}
if [[ "$KEEP" == "true" ]]; then
    note "(--keep) leaving entities in place; to delete later run:"; cleanup_sql | sed 's/^/    /'
else
    cli="$CONTAINER_CLI"; [[ -z "$cli" ]] && { command -v podman >/dev/null && cli=podman || cli=docker; }
    if cleanup_sql | "$cli" exec -i "$DB_CONTAINER" psql -v ON_ERROR_STOP=1 -q -U "$DB_USER_PG" -d "$DB_NAME" >/dev/null 2>&1; then
        pass "Cleaned up via $cli exec $DB_CONTAINER (pass --keep to retain)"
    else
        note "auto-cleanup failed (no $cli / container?) — run the SQL below manually, or re-run with --keep:"; cleanup_sql | sed 's/^/    /'
    fi
fi

printf "\n\033[1;32mRental transition smoke passed — all checks green.\033[0m\n\n"
