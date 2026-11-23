#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Maintenance lifecycle transitions via PATCH {action} (API item 6)
# =============================================================================
#
# Exercises the NEW maintenance PATCH-on-action endpoints end-to-end across all
# three sub-resources (contractors, requests, work-orders): builds a real object
# graph and drives each entity through its state machine with
# PATCH /maintenance/<resource>/:id {"action":...}, asserting the status after
# each transition. It ALSO validates that INVALID transitions are properly
# REJECTED with a 4xx (not silently applied, and not a 500), and that the
# deprecated POST /:id/<verb> routes still serve with RFC 8594 headers.
#
# Verified transition paths (positive):
#   contractor: pending --activate--> active --suspend--> suspended
#               --activate--> active --deactivate--> inactive ; (throwaway) blacklist
#   request:    submitted --(/transition start_review)--> reviewing --approve-->
#               approved --assign--> assigned            (complete needs in_progress;
#               driven via /transition start_work — noted below)
#   work-order: pending --assign--> assigned --start--> in_progress
#               --complete--> completed ; (throwaway) assign--schedule ; cancel
#
# Created entities are DELETED by default (DB-side — maintenance rows +
# owner/property have no full API teardown; auto-detects podman/docker, override
# DB_CONTAINER / DB_USER_PG / DB_NAME / CONTAINER_CLI). Pass --keep to retain
# them for inspection.
#
# Prerequisites: API at API_BASE (default http://localhost:8080); jq; a tenant-
# tier admin (dev seed: manager@maagi-demo.com).
#
# Usage:
#   bash scripts/ops/smoke-e2e-maintenance-transitions.sh          # runs + deletes entities
#   bash scripts/ops/smoke-e2e-maintenance-transitions.sh --keep   # runs + retains entities
#
# Exit: 0 = all transitions + rejections + checks passed; 1 = a step failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-manager@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"

DB_CONTAINER="${DB_CONTAINER:-maagi-postgres-dev}"
DB_USER_PG="${DB_USER_PG:-maagi_user}"
DB_NAME="${DB_NAME:-maagi_db}"
CONTAINER_CLI="${CONTAINER_CLI:-}"

KEEP=false; CLEAN=false
for arg in "$@"; do case "$arg" in
    --clean) CLEAN=true ;;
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
JID='.data.id // .data.contractor.id // .data.request.id // .data.work_order.id // .data.property.id // .data.owner.id // empty'
JST='.data.status // .data.contractor.status // .data.request.status // .data.work_order.status // empty'
require_jq() { command -v jq >/dev/null || fail "jq not installed"; }

# POST create; echo id (fails on non-2xx).
create() { # method url body label
    local resp; resp=$(curl_json POST "$2" "$3")
    [[ "$(http_status "$resp")" =~ ^20[01]$ ]] || fail "$4: $(http_body "$resp")"
    jq -r "$JID" <<<"$(http_body "$resp")"
}

# PATCH an action and assert the resulting status.
assert_transition() { # resource id body want label
    local resp status body got
    resp=$(curl_json PATCH "$API_BASE/api/v1/maintenance/$1/$2" "$3")
    status=$(http_status "$resp"); body=$(http_body "$resp")
    [[ "$status" == "200" ]] || fail "$5: PATCH $1/$2 $3 -> HTTP $status: $body"
    got=$(jq -r "$JST" <<<"$body")
    [[ "$got" == "$4" ]] && pass "$5 -> status=$got" || fail "$5 -> status=$got (expected $4)"
}

# POST /requests/:id/transition (generic state machine, for intermediate states).
assert_via_transition() { # id action want label
    local resp status got
    resp=$(curl_json POST "$API_BASE/api/v1/maintenance/requests/$1/transition" "{\"action\":\"$2\"}")
    status=$(http_status "$resp")
    [[ "$status" == "200" ]] || fail "$4: /transition $2 -> HTTP $status: $(http_body "$resp")"
    got=$(jq -r "$JST" <<<"$(http_body "$resp")")
    [[ "$got" == "$3" ]] && pass "$4 (/transition $2) -> status=$got" || fail "$4 -> status=$got (expected $3)"
}

# Assert an INVALID transition is rejected with a 4xx (proper rejection).
assert_rejected() { # resource id body label
    local code
    code=$(curl -s -o /dev/null -w '%{http_code}' -X PATCH "$API_BASE/api/v1/maintenance/$1/$2" \
        -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "$3")
    [[ "$code" =~ ^4[0-9][0-9]$ ]] \
        && pass "$4 rejected (HTTP $code)" \
        || fail "$4 returned HTTP $code (expected 4xx — an invalid transition must be rejected, not applied or 500)"
}

# Assert a deprecated POST /:id/<verb> carries the RFC 8594 headers.
assert_deprecated() { # resource id verb
    local h; h=$(curl -s -D - -o /dev/null -X POST "$API_BASE/api/v1/maintenance/$1/$2/$3" \
        -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{}')
    grep -iq '^deprecation: *true' <<<"$h" \
        && pass "$1 POST /:id/$3 carries Deprecation: true" \
        || fail "$1 POST /:id/$3 missing Deprecation header"
}

require_jq
step "Preflight"
curl -sf "$API_BASE/api/v1/rental/health" >/dev/null || curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
ACTOR=$(jq -r '.data.user.id // empty' <<<"$LOGIN")
[[ -n "$TOKEN" && -n "$ACTOR" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"

S="$(date -u +%Y%m%d%H%M%S)-$$"
PH="+225${S:6:8}"
IDS=()  # collected for cleanup: "table:id"

# ----- graph -----------------------------------------------------------------
step "1. Seed owner -> property -> contractor (active)"
OWNER=$(create POST "$API_BASE/api/v1/owners" "{\"first_name\":\"E2E\",\"last_name\":\"Mnt-$S\",\"email\":\"e2e-mnt-$S@smoke.maagi.test\",\"phone\":\"$PH\",\"owner_type\":\"individual\",\"status\":\"active\"}" "owner")
IDS+=("owner.owners:$OWNER"); pass "Owner: $OWNER"
PROPERTY=$(create POST "$API_BASE/api/v1/properties" "{\"title\":\"E2E Mnt $S\",\"property_type\":\"residential\",\"owner_id\":\"$OWNER\",\"city\":\"Abidjan\",\"country\":\"CI\",\"address\":{\"street\":\"x\",\"city\":\"Abidjan\",\"country\":\"CI\"},\"characteristics\":{},\"legal_info\":{}}" "property")
IDS+=("property.properties:$PROPERTY"); pass "Property: $PROPERTY"
mk_contractor() { create POST "$API_BASE/api/v1/maintenance/contractors" "{\"company_name\":\"C-$1-$S\",\"contact_name\":\"x\",\"email\":\"e2e-c-$1-$S@smoke.maagi.test\",\"phone\":\"+22${1}${S:8:7}\",\"business_type\":\"individual\",\"specialties\":[\"plumbing\"]}" "contractor $1"; }
CWO=$(mk_contractor 7); IDS+=("maintenance.contractors:$CWO")
assert_transition contractors "$CWO" '{"action":"activate"}' active "contractor(WO) activate"
pass "Contractor for WO assignment: $CWO (active)"

# ----- contractor lifecycle --------------------------------------------------
step "2. Contractor lifecycle via PATCH {action}"
CLIFE=$(mk_contractor 8); IDS+=("maintenance.contractors:$CLIFE")
note "created status=pending"
assert_transition contractors "$CLIFE" '{"action":"activate"}'   active     "activate"
assert_transition contractors "$CLIFE" '{"action":"suspend","reason":"x"}' suspended "suspend"
assert_transition contractors "$CLIFE" '{"action":"activate"}'   active     "re-activate"
assert_transition contractors "$CLIFE" '{"action":"deactivate","reason":"x"}' inactive "deactivate"
CBL=$(mk_contractor 9); IDS+=("maintenance.contractors:$CBL")
assert_transition contractors "$CBL" '{"action":"blacklist","reason":"x"}' blacklisted "blacklist (throwaway)"
step "2b. Contractor invalid transitions rejected (4xx)"
assert_rejected contractors "$CBL" '{"action":"activate"}' "activate a blacklisted contractor"
assert_rejected contractors "$CLIFE" '{"action":"__bogus__"}' "unknown action"

# ----- request lifecycle -----------------------------------------------------
step "3. Request lifecycle via PATCH {action} (+ /transition for review/work)"
mk_request() { create POST "$API_BASE/api/v1/maintenance/requests" "{\"property_id\":\"$PROPERTY\",\"requestor_id\":\"$ACTOR\",\"requestor_type\":\"property_manager\",\"title\":\"$1 $S\",\"description\":\"x\",\"category\":\"plumbing\",\"priority\":\"high\",\"contact_info\":{}}" "request $1"; }
REQ=$(mk_request Req); IDS+=("maintenance.maintenance_requests:$REQ")
note "created status=submitted"
assert_rejected requests "$REQ" '{"action":"approve"}' "approve before review (from submitted)"   # state guard
assert_via_transition "$REQ" start_review reviewing "start review"
assert_transition requests "$REQ" '{"action":"approve"}' approved "approve"
assert_transition requests "$REQ" "{\"action\":\"assign\",\"assigned_to\":\"$ACTOR\"}" assigned "assign"
note "request complete requires in_progress (start_work); the named 'complete' verb is validated via the work-order path below."
REQC=$(mk_request Cancel); IDS+=("maintenance.maintenance_requests:$REQC")
assert_transition requests "$REQC" '{"action":"cancel","reason":"x"}' cancelled "cancel (throwaway)"
step "3b. Request invalid transitions rejected (4xx)"
assert_rejected requests "$REQC" '{"action":"approve"}' "approve a cancelled request (terminal)"
assert_rejected requests "$REQ" '{"action":"__bogus__"}' "unknown action"

# ----- work-order lifecycle --------------------------------------------------
step "4. Work-order lifecycle via PATCH {action}"
mk_wo() { create POST "$API_BASE/api/v1/maintenance/work-orders" "{\"property_id\":\"$PROPERTY\",\"title\":\"$1 $S\",\"description\":\"x\",\"category\":\"plumbing\",\"priority\":\"high\",\"type\":\"reactive\",\"estimated_cost\":{\"amount\":10000,\"currency\":\"XOF\"}}" "work-order $1"; }
WO=$(mk_wo WO); IDS+=("maintenance.work_orders:$WO")
note "created status=pending"
assert_rejected work-orders "$WO" '{"action":"start"}' "start before assign (from pending)"   # state guard
assert_transition work-orders "$WO" "{\"action\":\"assign\",\"contractor_id\":\"$CWO\"}" assigned "assign"
assert_transition work-orders "$WO" '{"action":"start"}' in_progress "start"
assert_transition work-orders "$WO" '{"action":"complete","work_performed":"fixed","completion_notes":"ok","actual_cost":{"amount":10000,"currency":"XOF"}}' completed "complete"
# schedule (from pending — no contractor, so no availability dependency). Re-enabled
# after migration 20261024121613 widened work_orders_status_check to include 'scheduled'.
SSTART=$(date -u -d "+2 days" +%Y-%m-%dT09:00:00Z 2>/dev/null || date -u -v+2d +%Y-%m-%dT09:00:00Z)
SEND=$(date -u -d "+2 days" +%Y-%m-%dT17:00:00Z 2>/dev/null || date -u -v+2d +%Y-%m-%dT17:00:00Z)
WOS=$(mk_wo WOSchedule); IDS+=("maintenance.work_orders:$WOS")
assert_transition work-orders "$WOS" "{\"action\":\"schedule\",\"scheduled_start_date\":\"$SSTART\",\"scheduled_end_date\":\"$SEND\"}" scheduled "schedule (from pending)"
WOC=$(mk_wo WOCancel); IDS+=("maintenance.work_orders:$WOC")
assert_transition work-orders "$WOC" '{"action":"cancel","reason":"x"}' cancelled "cancel (throwaway)"
step "4b. Work-order invalid transitions rejected (4xx)"
assert_rejected work-orders "$WO" '{"action":"start"}' "start a completed work-order (terminal)"
assert_rejected work-orders "$WO" '{"action":"__bogus__"}' "unknown action"

# ----- deprecation contract --------------------------------------------------
step "5. Deprecated verb POSTs still carry RFC 8594 headers"
assert_deprecated contractors "$CWO" suspend
assert_deprecated requests "$REQ" cancel
assert_deprecated work-orders "$WOC" start

# ----- cleanup ---------------------------------------------------------------
step "6. Cleanup"
cleanup_sql() {
    echo "BEGIN;"
    # delete in FK-safe order: work_orders + requests (reference property) first,
    # then contractors, then property, then owner.
    for pair in "${IDS[@]}"; do
        [[ "$pair" == maintenance.work_orders:* ]] && echo "  DELETE FROM ${pair%%:*} WHERE id = '${pair##*:}';"
    done
    for pair in "${IDS[@]}"; do
        [[ "$pair" == maintenance.maintenance_requests:* ]] && echo "  DELETE FROM ${pair%%:*} WHERE id = '${pair##*:}';"
    done
    for pair in "${IDS[@]}"; do
        [[ "$pair" == maintenance.contractors:* ]] && echo "  DELETE FROM ${pair%%:*} WHERE id = '${pair##*:}';"
    done
    for pair in "${IDS[@]}"; do
        [[ "$pair" == property.properties:* ]] && echo "  DELETE FROM ${pair%%:*} WHERE id = '${pair##*:}';"
    done
    for pair in "${IDS[@]}"; do
        [[ "$pair" == owner.owners:* ]] && echo "  DELETE FROM ${pair%%:*} WHERE id = '${pair##*:}';"
    done
    echo "COMMIT;"
}
if [[ "$KEEP" == "true" ]]; then
    note "(--keep) leaving ${#IDS[@]} entities in place; to delete later run:"; cleanup_sql | sed 's/^/    /'
else
    # Default: delete the entities this run created.
    cli="$CONTAINER_CLI"; [[ -z "$cli" ]] && { command -v podman >/dev/null && cli=podman || cli=docker; }
    if cleanup_sql | "$cli" exec -i "$DB_CONTAINER" psql -v ON_ERROR_STOP=1 -q -U "$DB_USER_PG" -d "$DB_NAME" >/dev/null 2>&1; then
        pass "Cleaned up ${#IDS[@]} entities via $cli exec $DB_CONTAINER (pass --keep to retain)"
    else
        note "auto-cleanup failed (no $cli / container?) — run the SQL below manually, or re-run with --keep:"; cleanup_sql | sed 's/^/    /'
    fi
fi

printf "\n\033[1;32mMaintenance transition smoke passed — all transitions + rejections green.\033[0m\n\n"
