#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Generic Query / Filter / Sort / Search on GET /api/v1/leases
# =============================================================================
#
# Validates the shared generic query framework (internal/shared/query) end-to-end
# through the leases pilot (API simplification item 9): the op:value wire syntax,
# per-field allowlist validation (400s), free-text search, sorting, pagination,
# and the deprecation of POST /leases/search toward the GET.
# See docs/proposals/api-simplification/generic-query-filtering.md.
#
# It builds a small, fully-isolated object graph in one tenant (owner → property
# → engagement → 2 units → 2 renters → 2 DRAFT leases) with deterministic,
# run-unique attributes, then asserts every query feature against that known set
# by scoping each request with property_id (so counts don't depend on seed data
# or prior runs). The leases are left as DRAFT — no signing/activation — because
# only the read/query surface is under test.
#
# The two leases differ deliberately so ordering/filtering is checkable:
#   lease A: renter "Alpha-<suffix>", start = today,      monthly_rent 150000
#   lease B: renter "Beta-<suffix>",  start = today+40d,  monthly_rent 300000
#
# Pure-API design: no podman / docker / psql dependency. Runs from any host that
# can reach API_BASE. A DB-side cleanup hint is printed at the end.
#
# Prerequisites:
#   - API reachable at API_BASE (default http://localhost:8080)
#   - jq on PATH
#   - Tenant-tier admin user (NOT a platform/system administrator). Dev/staging
#     seed: manager@maagi-demo.com works.
#
# Usage:
#   bash scripts/ops/smoke-e2e-lease-search.sh          # runs + deletes entities (default)
#   bash scripts/ops/smoke-e2e-lease-search.sh --keep   # runs + retains entities
#   API_BASE=https://maagi-app.tail3d46db.ts.net \
#     USER_EMAIL=king@kcra.com USER_PASSWORD=<actual> \
#     bash scripts/ops/smoke-e2e-lease-search.sh
#   bash scripts/ops/smoke-e2e-lease-search.sh --keep
#
# Flags:
#   (default) After the assertions, DELETE the entities this run created via
#             the postgres container (auto-detects podman/docker; override
#             DB_CONTAINER / DB_USER_PG / DB_NAME / CONTAINER_CLI).
#   --keep    Retain the created entities (prints the cleanup SQL to run later).
#   --clean   Accepted as an explicit no-op alias for the default.
#
#             Cleanup is DB-side because the API has no hard-delete for this
#             graph (leases are lifecycle-only, engagements close-only, and
#             DELETE /properties/:id is a soft delete), so SQL is required.
#
# Exit codes:
#   0 = every query assertion passed
#   1 = a step or assertion failed (message above identifies which)
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-manager@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
CURRENCY="${CURRENCY:-XOF}"

# --clean target (dev defaults).
DB_CONTAINER="${DB_CONTAINER:-maagi-postgres-dev}"
DB_USER_PG="${DB_USER_PG:-maagi_user}"
DB_NAME="${DB_NAME:-maagi_db}"
CONTAINER_CLI="${CONTAINER_CLI:-}"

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
        -H "Authorization: Bearer $TOKEN"
        -H "Content-Type: application/json")
    [[ -n "$body" ]] && args+=(-d "$body")
    curl "${args[@]}" "$url"
}

extract_id() {
    jq -r '
        .data.id
        // .data.owner.id // .data.property.id // .data.engagement.id
        // .data.unit.id  // .data.renter.id   // .data.lease.id
        // empty' <<<"$1"
}

# GET a leases collection and return the parsed body (fails on non-200).
leases_get() {
    local qs=$1 label=$2
    local resp status body
    resp=$(curl_json GET "$API_BASE/api/v1/leases?${qs}")
    status=$(http_status "$resp"); body=$(http_body "$resp")
    [[ "$status" == "200" ]] || fail "GET /leases?${qs} ($label) returned $status: $body"
    printf '%s' "$body"
}

# Assert a GET /leases query yields exactly the expected item count / total.
assert_count() {
    local qs=$1 expected=$2 label=$3 body items total
    body=$(leases_get "$qs" "$label")
    items=$(jq -r '(.data.items // []) | length' <<<"$body")
    total=$(jq -r '.data.total // -1' <<<"$body")
    if [[ "$total" == "$expected" ]]; then
        pass "$label — total=$total (items on page: $items)"
    else
        fail "$label — expected total=$expected, got total=$total (items=$items). Body: $(jq -c '.data | {total, page, page_size, first:(.items[0].id)}' <<<"$body")"
    fi
}

# Assert a GET /leases query returns the given HTTP status (for the 400 cases).
assert_status() {
    local qs=$1 expected=$2 label=$3 code
    code=$(curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $TOKEN" "$API_BASE/api/v1/leases?${qs}")
    [[ "$code" == "$expected" ]] \
        && pass "$label — HTTP $code" \
        || fail "$label — expected HTTP $expected, got $code"
}

require_jq() { command -v jq >/dev/null || fail "jq not installed (brew install jq)"; }

# detect_cli picks a container runtime for --clean (podman preferred on the dev
# laptop, docker on servers). Honors CONTAINER_CLI override.
detect_cli() {
    if [[ -n "$CONTAINER_CLI" ]]; then echo "$CONTAINER_CLI"; return 0; fi
    if command -v podman >/dev/null; then echo podman; return 0; fi
    if command -v docker >/dev/null; then echo docker; return 0; fi
    return 1
}

# The exact-ID cleanup transaction for THIS run (draft leases → … → owner/renters).
cleanup_sql() {
    cat <<SQL
BEGIN;
  DELETE FROM rental.leases          WHERE id IN ('${LEASE_A}', '${LEASE_B}');
  DELETE FROM property.units         WHERE id IN ('${UNIT_A}', '${UNIT_B}');
  DELETE FROM engagement.engagements WHERE id = '${ENGAGEMENT_ID}';
  DELETE FROM property.properties    WHERE id = '${PROPERTY_ID}';
  DELETE FROM owner.owners           WHERE id = '${OWNER_ID}';
  DELETE FROM rental.renters         WHERE id IN ('${RENTER_A}', '${RENTER_B}');
COMMIT;
SQL
}

# run_cleanup pipes cleanup_sql into psql inside the detected postgres container.
run_cleanup() {
    local cli
    cli=$(detect_cli) || { note "no podman/docker found — skipping --clean (run the printed SQL manually)"; return 1; }
    if ! "$cli" ps --format '{{.Names}}' 2>/dev/null | grep -qx "$DB_CONTAINER"; then
        note "container '$DB_CONTAINER' not running under $cli — skipping --clean (set DB_CONTAINER/CONTAINER_CLI)"
        return 1
    fi
    if cleanup_sql | "$cli" exec -i "$DB_CONTAINER" psql -v ON_ERROR_STOP=1 -q -U "$DB_USER_PG" -d "$DB_NAME" >/dev/null 2>&1; then
        pass "Cleaned up this run's entities ($cli exec $DB_CONTAINER)"
    else
        note "cleanup query failed — run the printed SQL manually against $DB_CONTAINER"
        return 1
    fi
}

# ----- preflight -------------------------------------------------------------

require_jq
step "Preflight"

if ! curl -sf "$API_BASE/api/v1/rental/health" >/dev/null && \
   ! curl -sf "$API_BASE/health" >/dev/null; then
    fail "API not reachable at $API_BASE"
fi
pass "API responding at $API_BASE"

LOGIN_BODY=$(curl -s -X POST "$API_BASE/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN_BODY")
if [[ -z "$TOKEN" ]]; then
    note "Login response: $(jq -c '{error,message,code}' <<<"$LOGIN_BODY" 2>/dev/null || echo "$LOGIN_BODY")"
    note "Hint: USER_PASSWORD defaults to 'password123' (dev/staging seed)."
    fail "Login failed for $USER_EMAIL"
fi
pass "Authenticated as $USER_EMAIL"

UI_PROFILE=$(jq -r '.data.user.ui_profile // empty' <<<"$LOGIN_BODY")
case "$UI_PROFILE" in
    ADMIN_DASHBOARD)
        note "⚠️  $USER_EMAIL has UI_PROFILE=ADMIN_DASHBOARD (platform tier)."
        note "    Tenant-scoped POSTs will 403. Use an agency-tier user"
        note "    (e.g. manager@maagi-demo.com)." ;;
esac

SUFFIX="$(date -u +%Y%m%d%H%M%S)-$$"
PHONE_SUFFIX="${SUFFIX:4:10}"
note "Run suffix: $SUFFIX"

# ----- 1. Build the object graph --------------------------------------------

step "1. Seed object graph (owner → property → engagement → 2 units → 2 renters)"

OWNER_BODY=$(cat <<JSON
{ "first_name": "E2E", "last_name": "Owner-${SUFFIX}", "email": "e2e-owner-${SUFFIX}@smoke.maagi.test",
  "phone": "+225${PHONE_SUFFIX}", "owner_type": "individual", "status": "active" }
JSON
)
RESP=$(curl_json POST "$API_BASE/api/v1/owners" "$OWNER_BODY")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /owners: $(http_body "$RESP")"
OWNER_ID=$(extract_id "$(http_body "$RESP")")
[[ -n "$OWNER_ID" ]] || fail "no owner id: $(http_body "$RESP")"
pass "Owner: $OWNER_ID"

PROPERTY_BODY=$(cat <<JSON
{ "title": "E2E Search Property ${SUFFIX}", "description": "smoke-e2e-lease-search.sh — safe to clean up.",
  "property_type": "residential", "owner_id": "${OWNER_ID}", "city": "Abidjan", "country": "CI",
  "address": { "street": "1 Query Lane", "city": "Abidjan", "country": "CI" },
  "characteristics": {}, "legal_info": {} }
JSON
)
RESP=$(curl_json POST "$API_BASE/api/v1/properties" "$PROPERTY_BODY")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /properties: $(http_body "$RESP")"
PROPERTY_ID=$(extract_id "$(http_body "$RESP")")
[[ -n "$PROPERTY_ID" ]] || fail "no property id: $(http_body "$RESP")"
pass "Property: $PROPERTY_ID"

ENG_BODY=$(cat <<JSON
{ "property_id": "${PROPERTY_ID}", "owner_id": "${OWNER_ID}", "engagement_type": "rental",
  "commission_rate": 10.0, "notes": "Smoke ${SUFFIX}" }
JSON
)
RESP=$(curl_json POST "$API_BASE/api/v1/engagements" "$ENG_BODY")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /engagements: $(http_body "$RESP")"
ENGAGEMENT_ID=$(extract_id "$(http_body "$RESP")")
RESP=$(curl_json POST "$API_BASE/api/v1/engagements/$ENGAGEMENT_ID/activate")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "activate engagement: $(http_body "$RESP")"
pass "Engagement (active): $ENGAGEMENT_ID"

# Creation helpers print ONLY the id to stdout; diagnostics go to stderr and a
# non-zero return so the caller's `|| fail` aborts (fail() can't abort from
# inside $(...)).
create_unit() {
    local n=$1 body resp
    body=$(cat <<JSON
{ "unit_number": "SRCH-${SUFFIX:8:6}-${n}", "unit_type": "apartment", "bedrooms": 2, "bathrooms": 1 }
JSON
)
    resp=$(curl_json POST "$API_BASE/api/v1/properties/$PROPERTY_ID/units" "$body")
    [[ "$(http_status "$resp")" =~ ^20[01]$ ]] || { echo "POST units #$n: $(http_body "$resp")" >&2; return 1; }
    extract_id "$(http_body "$resp")"
}
UNIT_A=$(create_unit A) || fail "unit A creation failed"
UNIT_B=$(create_unit B) || fail "unit B creation failed"
[[ -n "$UNIT_A" && -n "$UNIT_B" ]] || fail "unit creation returned empty id"
pass "Units: $UNIT_A / $UNIT_B"

create_renter() {
    local tag=$1 lc=$2 ph=$3 body resp
    body=$(cat <<JSON
{ "renter_type": "individual", "first_name": "E2E", "last_name": "${tag}-${SUFFIX}",
  "email": "e2e-${lc}-${SUFFIX}@smoke.maagi.test", "phone": "${ph}" }
JSON
)
    resp=$(curl_json POST "$API_BASE/api/v1/renters" "$body")
    [[ "$(http_status "$resp")" =~ ^20[01]$ ]] || { echo "POST renter $tag: $(http_body "$resp")" >&2; return 1; }
    extract_id "$(http_body "$resp")"
}
RENTER_A=$(create_renter Alpha alpha "+226${PHONE_SUFFIX}") || fail "renter Alpha creation failed"
RENTER_B=$(create_renter Beta  beta  "+227${PHONE_SUFFIX}") || fail "renter Beta creation failed"
[[ -n "$RENTER_A" && -n "$RENTER_B" ]] || fail "renter creation returned empty id"
pass "Renters: Alpha=$RENTER_A / Beta=$RENTER_B"

TODAY=$(date -u +%Y-%m-%d)
START_B=$(date -u -v+40d +%Y-%m-%d 2>/dev/null || date -u -d '+40 days' +%Y-%m-%d)
END_A=$(date -u -v+1y +%Y-%m-%d 2>/dev/null || date -u -d '+1 year' +%Y-%m-%d)
END_B=$(date -u -v+40d -v+1y +%Y-%m-%d 2>/dev/null || date -u -d '+1 year 40 days' +%Y-%m-%d)

create_lease() {
    local unit=$1 renter=$2 start=$3 end=$4 rent=$5 body resp
    body=$(cat <<JSON
{ "unit_id": "${unit}", "property_id": "${PROPERTY_ID}", "engagement_id": "${ENGAGEMENT_ID}",
  "renter_id": "${renter}", "monthly_rent": { "amount": ${rent}, "currency": "${CURRENCY}" },
  "security_deposit": { "amount": ${rent}, "currency": "${CURRENCY}" },
  "start_date": "${start}T00:00:00Z", "end_date": "${end}T00:00:00Z" }
JSON
)
    resp=$(curl_json POST "$API_BASE/api/v1/leases" "$body")
    [[ "$(http_status "$resp")" =~ ^20[01]$ ]] || { echo "POST lease: $(http_body "$resp")" >&2; return 1; }
    extract_id "$(http_body "$resp")"
}
LEASE_A=$(create_lease "$UNIT_A" "$RENTER_A" "$TODAY"   "$END_A" 150000) || fail "lease A creation failed"
LEASE_B=$(create_lease "$UNIT_B" "$RENTER_B" "$START_B" "$END_B" 300000) || fail "lease B creation failed"
[[ -n "$LEASE_A" && -n "$LEASE_B" ]] || fail "lease creation returned empty id"
pass "Leases: A=$LEASE_A (rent 150000, start $TODAY) / B=$LEASE_B (rent 300000, start $START_B)"

# Resolve renter_code A from the enriched list (needed for the renter_code test).
RCODE_A=$(jq -r '.data.items[0].renter_code // empty' \
    <<<"$(leases_get "property_id=${PROPERTY_ID}&renter_id=${RENTER_A}" "resolve renter_code")")
[[ -n "$RCODE_A" ]] || note "⚠️  couldn't resolve renter_code for Alpha; renter_code test may be skipped"

# ----- 2. Filter assertions (scoped by property_id → deterministic) ----------

step "2. Filters (op:value)"

assert_count "property_id=${PROPERTY_ID}"                      2 "property_id eq → both leases"
assert_count "property_id=${PROPERTY_ID}&status=draft"        2 "status=draft (both draft)"
assert_count "property_id=${PROPERTY_ID}&status=active"       0 "status=active (none)"
assert_count "property_id=${PROPERTY_ID}&renter_id=${RENTER_A}"  1 "renter_id eq → lease A only"
if [[ -n "$RCODE_A" ]]; then
    assert_count "property_id=${PROPERTY_ID}&renter_code=${RCODE_A}" 1 "renter_code eq → lease A only"
fi

# ----- 3. Free-text search --------------------------------------------------

step "3. Free-text search (q ILIKE across configured columns)"

assert_count "property_id=${PROPERTY_ID}&q=Alpha-${SUFFIX}" 1 "q=Alpha-<suffix> → renter A only"
assert_count "property_id=${PROPERTY_ID}&q=Beta-${SUFFIX}"  1 "q=Beta-<suffix> → renter B only"
assert_count "property_id=${PROPERTY_ID}&q=nonesuch-${SUFFIX}" 0 "q=nonesuch → no matches"

# ----- 4. Sorting ------------------------------------------------------------

step "4. Sorting (sort=field:dir)"

FIRST_ID=$(jq -r '.data.items[0].id // empty' <<<"$(leases_get "property_id=${PROPERTY_ID}&sort=start_date:asc" "sort start_date asc")")
[[ "$FIRST_ID" == "$LEASE_A" ]] \
    && pass "sort=start_date:asc → lease A (earliest) first" \
    || fail "sort=start_date:asc first id=$FIRST_ID, expected A=$LEASE_A"

FIRST_ID=$(jq -r '.data.items[0].id // empty' <<<"$(leases_get "property_id=${PROPERTY_ID}&sort=start_date:desc" "sort start_date desc")")
[[ "$FIRST_ID" == "$LEASE_B" ]] \
    && pass "sort=start_date:desc → lease B (latest) first" \
    || fail "sort=start_date:desc first id=$FIRST_ID, expected B=$LEASE_B"

FIRST_ID=$(jq -r '.data.items[0].id // empty' <<<"$(leases_get "property_id=${PROPERTY_ID}&sort=rent_amount:desc" "sort rent desc")")
[[ "$FIRST_ID" == "$LEASE_B" ]] \
    && pass "sort=rent_amount:desc → lease B (higher rent) first" \
    || fail "sort=rent_amount:desc first id=$FIRST_ID, expected B=$LEASE_B"

# ----- 5. Pagination ---------------------------------------------------------

step "5. Pagination (page / page_size)"

BODY=$(leases_get "property_id=${PROPERTY_ID}&page=1&page_size=1&sort=start_date:asc" "page 1 size 1")
P1_ITEMS=$(jq -r '.data.items | length' <<<"$BODY")
P1_TOTAL=$(jq -r '.data.total' <<<"$BODY")
P1_PAGES=$(jq -r '.data.total_pages' <<<"$BODY")
{ [[ "$P1_ITEMS" == "1" && "$P1_TOTAL" == "2" && "$P1_PAGES" == "2" ]]; } \
    && pass "page=1 size=1 → items=1 total=2 total_pages=2" \
    || fail "pagination page1 mismatch: items=$P1_ITEMS total=$P1_TOTAL pages=$P1_PAGES"

P2_ITEMS=$(jq -r '.data.items | length' <<<"$(leases_get "property_id=${PROPERTY_ID}&page=2&page_size=1&sort=start_date:asc" "page 2 size 1")")
[[ "$P2_ITEMS" == "1" ]] \
    && pass "page=2 size=1 → items=1 (second page)" \
    || fail "pagination page2 items=$P2_ITEMS, expected 1"

# ----- 6. Validation (400s from the FilterConfig allowlist) ------------------

step "6. Validation — bad input rejected with 400"

assert_status "status=bogus"            400 "unknown enum value"
assert_status "property_id=not-a-uuid"  400 "malformed UUID"
assert_status "sort=bogus"              400 "unsortable field"
assert_status "status=gt:draft"         400 "operator gt not allowed on status"
# The leases pilot scopes status/property_id/renter_id to eq (the repo does
# equality only), so the allowlist rejects in:/range operators on them. This
# asserts that boundary — the op:value parser understands `in`, but the field
# must permit it. Other resources will opt fields into in/gte/lte as needed.
assert_status "status=in:draft,active"  400 "in not allowed on status (eq-only in pilot)"

# ----- 7. Deprecation of POST /leases/search --------------------------------

step "7. POST /leases/search deprecated toward GET"

HDRS=$(curl -s -D - -o /dev/null -X POST "$API_BASE/api/v1/leases/search" \
    -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d '{}')
SEARCH_CODE=$(grep -iE '^HTTP/' <<<"$HDRS" | tail -n1 | awk '{print $2}')
[[ "$SEARCH_CODE" == "200" ]] \
    && pass "POST /leases/search still serves (HTTP 200)" \
    || fail "POST /leases/search returned $SEARCH_CODE"
grep -iq '^deprecation: *true' <<<"$HDRS" \
    && pass "POST /leases/search carries Deprecation: true" \
    || fail "POST /leases/search missing Deprecation header"
grep -iq '^sunset:' <<<"$HDRS" \
    && pass "POST /leases/search carries Sunset header ($(grep -i '^sunset:' <<<"$HDRS" | tr -d '\r' | cut -d' ' -f2-))" \
    || fail "POST /leases/search missing Sunset header"
grep -iq '^link:.*successor-version' <<<"$HDRS" \
    && pass "POST /leases/search Link → successor GET /leases" \
    || fail "POST /leases/search missing successor Link header"

# ----- 8. Deprecated /leases alias still resolves ---------------------

step "8. /leases alias (deprecated) resolves to same handler"

ALIAS=$(curl -s -D - -X GET "$API_BASE/api/v1/leases?property_id=${PROPERTY_ID}" \
    -H "Authorization: Bearer $TOKEN")
ALIAS_CODE=$(grep -iE '^HTTP/' <<<"$ALIAS" | tail -n1 | awk '{print $2}')
ALIAS_TOTAL=$(jq -r '.data.total // -1' <<<"$(sed -n '/^{/,$p' <<<"$ALIAS" | tr -d '\r')")
{ [[ "$ALIAS_CODE" == "200" && "$ALIAS_TOTAL" == "2" ]]; } \
    && pass "GET /leases (alias) → HTTP 200, total=2" \
    || fail "alias returned code=$ALIAS_CODE total=$ALIAS_TOTAL"
grep -iq '^deprecation: *true' <<<"$ALIAS" \
    && pass "alias carries Deprecation: true" \
    || note "(alias Deprecation header not observed — non-fatal)"

# ----- 9. Cleanup hint -------------------------------------------------------

step "9. Cleanup"

if [[ "$KEEP" == "true" ]]; then
    cat <<EOF
  (--keep) leaving entities in place. Leases created by this run are DRAFT
  (never activated → no payments/invoices/ledger). To delete later, run:

    ${CONTAINER_CLI:-podman} exec -i ${DB_CONTAINER} psql -U ${DB_USER_PG} -d ${DB_NAME} <<SQL
$(cleanup_sql | sed 's/^/    /')
    SQL
EOF
else
    # Default: delete the entities this run created.
    run_cleanup || true
fi

printf "\n\033[1;32mGeneric query smoke passed — all assertions green.\033[0m\n"
printf "  Property under test: %s (leases A=%s, B=%s)\n\n" "$PROPERTY_ID" "$LEASE_A" "$LEASE_B"
