#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Generic Query / Filter / Search on GET /api/v1/renters
# =============================================================================
#
# Validates the shared generic query framework (internal/shared/query) through
# the renters rollout (API simplification item 9): the op:value wire syntax,
# per-field allowlist validation (400s), free-text search, pagination, and the
# deprecation of POST /renters/search toward the GET. The renter list read path
# is served by pgx (renter_pgx_reader.go) when the RLS pilot pool is wired.
#
# Renters are standalone entities (no owner/property graph needed). The script
# creates 3 renters with a run-unique suffix in their names/emails, then scopes
# every assertion with q=<suffix> so counts are deterministic regardless of seed
# data or prior runs.
#
# Pure-API design, including cleanup: renters expose DELETE /renters/:id
# (a hard delete), so --clean removes this run's renters via the API — no
# container/DB dependency at all.
#
# Prerequisites:
#   - API reachable at API_BASE (default http://localhost:8080)
#   - jq on PATH
#   - Tenant-tier admin user (NOT a platform/system administrator). Dev/staging
#     seed: manager@maagi-demo.com works.
#
# Usage:
#   bash scripts/ops/smoke-e2e-renter-search.sh          # runs + deletes renters (default)
#   bash scripts/ops/smoke-e2e-renter-search.sh --keep   # runs + retains renters
#   API_BASE=https://maagi-app.tail3d46db.ts.net \
#     USER_EMAIL=king@kcra.com USER_PASSWORD=<actual> \
#     bash scripts/ops/smoke-e2e-renter-search.sh
#
# Flags:
#   (default) After the assertions, DELETE the renters this run created via the
#             API (DELETE /renters/:id, a hard delete).
#   --keep    Retain them (also prints the DELETE URLs).
#   --clean   Accepted as an explicit no-op alias for the default.
#
# Exit codes:
#   0 = every assertion passed
#   1 = a step or assertion failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-manager@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"

KEEP=false
CLEAN=false
for arg in "$@"; do
    case "$arg" in
        --clean)   CLEAN=true ;;
        --keep)    KEEP=true ;;
        -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    esac
done

# ----- helpers ---------------------------------------------------------------

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }

http_status() { tail -n 1 <<<"$1"; }
http_body()   { sed '$d' <<<"$1"; }

curl_json() {
    local method=$1 url=$2 body=${3:-}
    local args=(-s -w '\n%{http_code}' -X "$method"
        -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json")
    [[ -n "$body" ]] && args+=(-d "$body")
    curl "${args[@]}" "$url"
}

extract_id() { jq -r '.data.id // .data.renter.id // empty' <<<"$1"; }

renters_get() {
    local qs=$1 label=$2 resp status body
    resp=$(curl_json GET "$API_BASE/api/v1/renters?${qs}")
    status=$(http_status "$resp"); body=$(http_body "$resp")
    [[ "$status" == "200" ]] || fail "GET /renters?${qs} ($label) returned $status: $body"
    printf '%s' "$body"
}

assert_count() {
    local qs=$1 expected=$2 label=$3 body total
    body=$(renters_get "$qs" "$label")
    total=$(jq -r '.data.total // -1' <<<"$body")
    [[ "$total" == "$expected" ]] \
        && pass "$label — total=$total" \
        || fail "$label — expected total=$expected, got $total. Body: $(jq -c '.data | {total, page}' <<<"$body")"
}

assert_status() {
    local qs=$1 expected=$2 label=$3 code
    code=$(curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $TOKEN" "$API_BASE/api/v1/renters?${qs}")
    [[ "$code" == "$expected" ]] && pass "$label — HTTP $code" || fail "$label — expected HTTP $expected, got $code"
}

require_jq() { command -v jq >/dev/null || fail "jq not installed (brew install jq)"; }

# ----- preflight -------------------------------------------------------------

require_jq
step "Preflight"

if ! curl -sf "$API_BASE/api/v1/rental/health" >/dev/null && ! curl -sf "$API_BASE/health" >/dev/null; then
    fail "API not reachable at $API_BASE"
fi
pass "API responding at $API_BASE"

LOGIN_BODY=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN_BODY")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL (USER_PASSWORD defaults to 'password123')"
pass "Authenticated as $USER_EMAIL"

SUFFIX="$(date -u +%Y%m%d%H%M%S)-$$"
PHONE_SUFFIX="${SUFFIX:4:10}"
note "Run suffix: $SUFFIX"

# ----- 1. Create 3 renters ---------------------------------------------------

step "1. Create 3 renters (unique suffix)"

CREATED_IDS=()
create_renter() {
    local tag=$1 lc=$2 phprefix=$3 body resp
    body=$(cat <<JSON
{ "renter_type": "individual", "first_name": "E2E", "last_name": "${tag}-${SUFFIX}",
  "email": "e2e-${lc}-${SUFFIX}@smoke.maagi.test", "phone": "${phprefix}${PHONE_SUFFIX}" }
JSON
)
    resp=$(curl_json POST "$API_BASE/api/v1/renters" "$body")
    [[ "$(http_status "$resp")" =~ ^20[01]$ ]] || { echo "POST renter $tag: $(http_body "$resp")" >&2; return 1; }
    extract_id "$(http_body "$resp")"
}

for spec in "Alpha alpha +226" "Beta beta +227" "Gamma gamma +228"; do
    set -- $spec
    id=$(create_renter "$1" "$2" "$3") || fail "renter $1 creation failed"
    [[ -n "$id" ]] || fail "renter $1 returned empty id"
    CREATED_IDS+=("$id")
    pass "Renter $1: $id"
done

# ----- 2. Free-text search scoping -------------------------------------------

step "2. Free-text search (q ILIKE across name/email/phone/renter_code)"

assert_count "q=${SUFFIX}"                 3 "q=<suffix> → all 3 of this run"
assert_count "q=Alpha-${SUFFIX}"           1 "q=Alpha-<suffix> → renter Alpha only"
assert_count "q=nomatch-${SUFFIX}"         0 "q=nomatch → none"

# ----- 3. Filters (AND'd with the q scope) -----------------------------------

step "3. Filters (op:value, scoped by q=<suffix>)"

assert_count "q=${SUFFIX}&type=individual"            3 "type=individual → all 3"
assert_count "q=${SUFFIX}&type=company"               0 "type=company → none"
assert_count "q=${SUFFIX}&verification_status=pending" 3 "verification_status=pending → all 3 (new renters)"
assert_count "q=${SUFFIX}&verification_status=verified" 0 "verification_status=verified → none"

# ----- 4. Pagination ---------------------------------------------------------

step "4. Pagination"

BODY=$(renters_get "q=${SUFFIX}&page=1&page_size=2" "page1 size2")
P1=$(jq -r '.data.items | length' <<<"$BODY"); TOT=$(jq -r '.data.total' <<<"$BODY"); PG=$(jq -r '.data.total_pages' <<<"$BODY")
{ [[ "$P1" == "2" && "$TOT" == "3" && "$PG" == "2" ]]; } \
    && pass "page=1 size=2 → items=2 total=3 total_pages=2" \
    || fail "pagination mismatch: items=$P1 total=$TOT pages=$PG"
P2=$(jq -r '.data.items | length' <<<"$(renters_get "q=${SUFFIX}&page=2&page_size=2" "page2 size2")")
[[ "$P2" == "1" ]] && pass "page=2 size=2 → items=1" || fail "page2 items=$P2, expected 1"

# ----- 5. Validation (400s from the FilterConfig allowlist) ------------------

step "5. Validation — bad input rejected with 400"

assert_status "type=bogus"        400 "unknown enum value on type"
assert_status "status=gt:active"  400 "operator gt not allowed on status (eq-only)"
assert_status "sort=created_at"   400 "sort not supported on renters (no Sortable)"

# ----- 6. Deprecation of POST /renters/search -------------------------------

step "6. POST /renters/search deprecated toward GET"

HDRS=$(curl -s -D - -o /dev/null -X POST "$API_BASE/api/v1/renters/search" \
    -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d '{}')
CODE=$(grep -iE '^HTTP/' <<<"$HDRS" | tail -n1 | awk '{print $2}')
[[ "$CODE" == "200" ]] && pass "POST /renters/search still serves (HTTP 200)" || fail "POST /renters/search returned $CODE"
grep -iq '^deprecation: *true' <<<"$HDRS" && pass "carries Deprecation: true" || fail "missing Deprecation header"
grep -iq '^sunset:' <<<"$HDRS" && pass "carries Sunset ($(grep -i '^sunset:' <<<"$HDRS" | tr -d '\r' | cut -d' ' -f2-))" || fail "missing Sunset header"
grep -iq '^link:.*successor-version' <<<"$HDRS" && pass "Link → successor GET /renters" || fail "missing successor Link header"

# ----- 7. Cleanup (pure-API) -------------------------------------------------

step "7. Cleanup"

if [[ "$KEEP" == "true" ]]; then
    note "(--keep) leaving renters in place. To delete via API:"
    for id in "${CREATED_IDS[@]}"; do note "  DELETE $API_BASE/api/v1/renters/$id"; done
else
    # Default: delete the renters this run created (pure-API — hard DELETE).
    ok=0
    for id in "${CREATED_IDS[@]}"; do
        code=$(curl -s -o /dev/null -w '%{http_code}' -X DELETE "$API_BASE/api/v1/renters/$id" -H "Authorization: Bearer $TOKEN")
        [[ "$code" =~ ^20[0-9]$ ]] && ok=$((ok+1)) || note "DELETE renter $id -> $code"
    done
    [[ "$ok" == "${#CREATED_IDS[@]}" ]] \
        && pass "Deleted ${ok}/${#CREATED_IDS[@]} renters via API (pass --keep to retain)" \
        || note "Deleted ${ok}/${#CREATED_IDS[@]} — the rest linger harmlessly (re-run or delete manually)"
fi

printf "\n\033[1;32mRenter query smoke passed — all assertions green.\033[0m\n\n"
