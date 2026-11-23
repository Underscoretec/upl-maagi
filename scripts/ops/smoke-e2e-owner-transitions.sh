#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Owner verification PATCH-on-action (API simplification item 6)
# =============================================================================
#
# Exercises the NEW owner PATCH-on-action endpoint end-to-end: creates owners and
# drives their verification lifecycle via PATCH /owners/:id {"action":...},
# asserting verification_status after each. Also validates the dispatcher rejects
# an unknown action (400) and the deprecated verb POSTs (owner verify/reject/
# identity + the four agreement lifecycle verbs) still serve with RFC 8594
# headers.
#
# Owner actions: verify → verification_status=verified; reject → rejected;
#                verify_identity → id_verification_status=verified.
#
# Also covers the newly-wired /agreements API (SetupAgreementRoutes was defined
# but never registered — a :owner_id vs :id wildcard clash crashed startup; fixed
# by aligning the owner-scoped route to :id). Agreement coverage is contract-level
# (GET live, PATCH dispatcher rejects unknown action, deprecated lifecycle POSTs
# carry RFC 8594 headers); a full submit→sign→terminate happy path needs a created
# management agreement and is a follow-up.
#
# Created entities are DELETED by default (DB-side; --keep to retain).
# Auto-detects podman/docker; override DB_CONTAINER / DB_USER_PG / DB_NAME / CONTAINER_CLI.
#
# Prerequisites: API at API_BASE (default http://localhost:8080); jq; a tenant-
# tier admin with owners:approve (dev seed: manager@maagi-demo.com).
#
# Usage:
#   bash scripts/ops/smoke-e2e-owner-transitions.sh          # runs + deletes entities
#   bash scripts/ops/smoke-e2e-owner-transitions.sh --keep   # runs + retains entities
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
oid() { jq -r '.data.id // .data.owner.id // empty' <<<"$1"; }
require_jq() { command -v jq >/dev/null || fail "jq not installed"; }

OWNER_IDS=()
# mk_owner echoes the id only; the CALLER appends to OWNER_IDS. (mk_owner runs in
# a $() subshell, so an append inside it would not reach the parent shell.)
mk_owner() {
    local tag=$1 resp
    resp=$(curl_json POST "$API_BASE/api/v1/owners" "{\"first_name\":\"E2E\",\"last_name\":\"$tag-$S\",\"email\":\"e2e-$tag-$S@smoke.maagi.test\",\"phone\":\"+225${2}${S:6:6}\",\"owner_type\":\"individual\",\"status\":\"active\"}")
    [[ "$(http_status "$resp")" =~ ^20[01]$ ]] || fail "POST /owners ($tag): $(http_body "$resp")"
    local id; id=$(oid "$(http_body "$resp")"); [[ -n "$id" ]] || fail "no owner id ($tag)"
    echo "$id"
}
# PATCH an owner action and assert a field=value on the response.
assert_owner() { # id action field want label
    local resp status got
    resp=$(curl_json PATCH "$API_BASE/api/v1/owners/$1" "{\"action\":\"$2\"}")
    status=$(http_status "$resp")
    [[ "$status" == "200" ]] || fail "$5: PATCH owners/$1 {action:$2} -> HTTP $status: $(http_body "$resp")"
    got=$(jq -r ".data.$3 // .data.owner.$3 // empty" <<<"$(http_body "$resp")")
    [[ "$got" == "$4" ]] && pass "$5 -> $3=$got" || fail "$5 -> $3=$got (expected $4)"
}
assert_status_code() { # method url body expected label
    local code; code=$(curl -s -o /dev/null -w '%{http_code}' -X "$1" "$2" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' ${3:+-d "$3"})
    [[ "$code" == "$5" ]] && pass "$4 -> HTTP $code" || fail "$4 -> HTTP $code (expected $5)"
}
assert_deprecated() { # method path
    local h; h=$(curl -s -D - -o /dev/null -X "$1" "$API_BASE$2" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{}')
    grep -iq '^deprecation: *true' <<<"$h" && pass "$1 $2 carries Deprecation: true" || fail "$1 $2 missing Deprecation header"
}

require_jq
step "Preflight"
curl -sf "$API_BASE/api/v1/rental/health" >/dev/null || curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable"
pass "API responding at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"
S="$(date -u +%Y%m%d%H%M%S)-$$"

step "1. Owner verification lifecycle via PATCH /owners/:id { action }"
A=$(mk_owner verify 1); OWNER_IDS+=("$A"); assert_owner "$A" verify          verification_status    verified "verify"
B=$(mk_owner reject 2); OWNER_IDS+=("$B"); assert_owner "$B" reject          verification_status    rejected "reject"
C=$(mk_owner ident 3);  OWNER_IDS+=("$C"); assert_owner "$C" verify_identity id_verification_status verified "verify_identity"

step "2. Dispatcher validation (invalid action rejected)"
assert_status_code PATCH "$API_BASE/api/v1/owners/$A" '{"action":"__bogus__"}' "owner PATCH {action:__bogus__}" 400

step "3. Owner deprecated verb POSTs carry RFC 8594 headers"
assert_deprecated POST "/api/v1/owners/$A/verify"
assert_deprecated POST "/api/v1/owners/$A/reject"
assert_deprecated POST "/api/v1/owners/$A/identity/verify"
assert_deprecated POST "/api/v1/owners/$A/identity/reject"

# --- agreements: newly WIRED in this change (SetupAgreementRoutes was defined but
#     never registered — the :owner_id vs :id wildcard clash crashed startup; fixed
#     by aligning to :id). Contract-level checks; full submit→sign→terminate needs a
#     management-agreement graph (a follow-up).
step "4. Agreement API is now live + PATCH-on-action wired"
FAKE=00000000-0000-0000-0000-000000000001
assert_status_code GET  "$API_BASE/api/v1/agreements" ""                        "GET /agreements (previously 404 — now wired)" 200
assert_status_code GET  "$API_BASE/api/v1/owners/$A/agreements" ""              "GET /owners/:id/agreements (param clash fixed)" 200
assert_status_code PATCH "$API_BASE/api/v1/agreements/$FAKE" '{"action":"__x__"}' "agreement PATCH {action:__x__} dispatcher" 400
assert_deprecated POST "/api/v1/agreements/$FAKE/submit"
assert_deprecated POST "/api/v1/agreements/$FAKE/sign/owner"
assert_deprecated POST "/api/v1/agreements/$FAKE/sign/agency"
assert_deprecated POST "/api/v1/agreements/$FAKE/terminate"
note "Full agreement submit→sign→terminate happy path (needs a created management agreement) is a follow-up."

step "5. Cleanup"
cleanup_sql() { printf 'BEGIN;\n'; for id in "${OWNER_IDS[@]}"; do printf "  DELETE FROM owner.owners WHERE id = '%s';\n" "$id"; done; printf 'COMMIT;\n'; }
if [[ "$KEEP" == "true" ]]; then
    note "(--keep) leaving ${#OWNER_IDS[@]} owners; to delete later run:"; cleanup_sql | sed 's/^/    /'
else
    cli="$CONTAINER_CLI"; [[ -z "$cli" ]] && { command -v podman >/dev/null && cli=podman || cli=docker; }
    if cleanup_sql | "$cli" exec -i "$DB_CONTAINER" psql -v ON_ERROR_STOP=1 -q -U "$DB_USER_PG" -d "$DB_NAME" >/dev/null 2>&1; then
        pass "Cleaned up ${#OWNER_IDS[@]} owners via $cli exec $DB_CONTAINER (pass --keep to retain)"
    else
        note "auto-cleanup failed — run the SQL below manually, or re-run with --keep:"; cleanup_sql | sed 's/^/    /'
    fi
fi

printf "\n\033[1;32mOwner transition smoke passed — all checks green.\033[0m\n\n"
