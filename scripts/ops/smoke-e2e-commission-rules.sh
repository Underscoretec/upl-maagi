#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Commission-override authoring (/api/v1/commission-rules)
# =============================================================================
#
# Exercises the §14 Phase-5 authoring API end-to-end, pure-API (no DB): an
# agency admin creates per-unit and tenant-default commission overrides, reads
# them back, resolves the effective rule for a scope chain, edits, and deletes —
# plus the validation guards (stable error codes) and the resolver precedence
# (a unit rule wins for its unit; a tenant rule is the fallback for any lease).
#
# commission_rules.scope_id has NO foreign key, so the smoke uses random UUIDs
# for the unit/lease ids — no real object graph needed, and teardown is API-only
# (DELETE endpoint), so this is safe to run repeatedly against any dev/staging.
#
# Prerequisites: API at API_BASE (default http://localhost:8080); jq; an agency
# ADMIN (writes the agency default, which is admin-only — dev seed: admin@maagi-demo.com).
#
# Usage:
#   bash scripts/ops/smoke-e2e-commission-rules.sh
#
# Exit: 0 = all checks passed; 1 = a step failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"

for arg in "$@"; do case "$arg" in
    -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac; done

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }
http_status() { tail -n 1 <<<"$1"; }
http_body()   { sed '$d' <<<"$1"; }
uuid() { uuidgen | tr 'A-Z' 'a-z'; }

curl_json() {
    local method=$1 url=$2 body=${3:-}
    local args=(-s -w '\n%{http_code}' -X "$method" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json")
    [[ -n "$body" ]] && args+=(-d "$body")
    curl "${args[@]}" "$url"
}

command -v jq >/dev/null || fail "jq not installed"
command -v uuidgen >/dev/null || fail "uuidgen not installed"

step "Preflight + login ($USER_EMAIL)"
curl -sf "$API_BASE/api/v1/rental/health" >/dev/null || curl -sf "$API_BASE/health" >/dev/null \
    || fail "API not reachable at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "login failed: $(jq -c '.message // .' <<<"$LOGIN")"
pass "authenticated"

RULES_URL="$API_BASE/api/v1/commission-rules"
UNIT_ID=$(uuid); LEASE_ID=$(uuid)

# ── create a unit-scope percentage override ──────────────────────────────────
step "Create a unit override (15%)"
resp=$(curl_json POST "$RULES_URL" \
    "{\"scope\":\"unit\",\"scope_id\":\"$UNIT_ID\",\"calc_type\":\"percentage\",\"rate_percent\":15,\"notes\":\"smoke\"}")
[[ "$(http_status "$resp")" == "201" ]] || fail "create unit rule -> HTTP $(http_status "$resp"): $(http_body "$resp")"
RULE_ID=$(jq -r '.data.id // empty' <<<"$(http_body "$resp")")
[[ -n "$RULE_ID" ]] || fail "create unit rule: no id returned"
[[ "$(jq -r '.data.rate_percent' <<<"$(http_body "$resp")")" == "15" ]] || fail "unit rule rate != 15"
pass "created unit rule $RULE_ID"

# ── read back ────────────────────────────────────────────────────────────────
step "Read back + list"
resp=$(curl_json GET "$RULES_URL/$RULE_ID")
[[ "$(http_status "$resp")" == "200" ]] || fail "get rule -> HTTP $(http_status "$resp")"
[[ "$(jq -r '.data.scope' <<<"$(http_body "$resp")")" == "unit" ]] || fail "get rule: scope != unit"
pass "GET /:id returns the rule"

resp=$(curl_json GET "$RULES_URL?scope=unit")
jq -e --arg id "$RULE_ID" '.data | map(.id) | index($id)' <<<"$(http_body "$resp")" >/dev/null \
    || fail "list(scope=unit) does not contain $RULE_ID"
pass "GET / (scope=unit) lists the rule"

# ── effective resolution: the unit rule wins for its unit ────────────────────
step "Resolve effective rule"
resp=$(curl_json GET "$RULES_URL/effective?unit_id=$UNIT_ID")
got=$(jq -r '.data.id // empty' <<<"$(http_body "$resp")")
[[ "$got" == "$RULE_ID" ]] || fail "effective(unit_id) resolved $got, expected $RULE_ID"
pass "effective(unit_id) resolves the unit override"

# ── update the rate ──────────────────────────────────────────────────────────
step "Update the rate to 12%"
resp=$(curl_json PATCH "$RULES_URL/$RULE_ID" '{"rate_percent":12}')
[[ "$(http_status "$resp")" == "200" ]] || fail "update rule -> HTTP $(http_status "$resp"): $(http_body "$resp")"
[[ "$(jq -r '.data.rate_percent' <<<"$(http_body "$resp")")" == "12" ]] || fail "update: rate != 12"
pass "PATCH updated the rate"

# ── a tenant-default fixed rule + fallback resolution ────────────────────────
step "Create a tenant-default fixed rule + fallback resolution"
resp=$(curl_json POST "$RULES_URL" \
    "{\"scope\":\"tenant\",\"calc_type\":\"fixed\",\"amount\":{\"amount\":25000,\"currency\":\"XOF\"}}")
[[ "$(http_status "$resp")" == "201" ]] || fail "create tenant fixed rule -> HTTP $(http_status "$resp"): $(http_body "$resp")"
TENANT_RULE_ID=$(jq -r '.data.id' <<<"$(http_body "$resp")")
[[ "$(jq -r '.data.amount.amount' <<<"$(http_body "$resp")")" == "25000" ]] || fail "tenant fixed rule amount != 25000"
pass "created tenant fixed rule $TENANT_RULE_ID"

resp=$(curl_json GET "$RULES_URL/effective?lease_id=$LEASE_ID")
got=$(jq -r '.data.id // empty' <<<"$(http_body "$resp")")
[[ "$got" == "$TENANT_RULE_ID" ]] || fail "effective(lease_id) resolved $got, expected the tenant fallback $TENANT_RULE_ID"
pass "effective(lease_id) falls back to the tenant default"

# ── validation guards (stable error codes) ───────────────────────────────────
step "Validation guards"
assert_code() {
    local label=$1 body=$2 want_code=$3 resp status code
    resp=$(curl_json POST "$RULES_URL" "$body")
    status=$(http_status "$resp"); code=$(jq -r '.code // empty' <<<"$(http_body "$resp")")
    [[ "$status" == "400" && "$code" == "$want_code" ]] \
        && pass "$label -> 400 $code" \
        || fail "$label -> HTTP $status code=$code (want 400 $want_code)"
}
assert_code "percentage without a rate" '{"scope":"tenant","calc_type":"percentage"}' "COMMISSION_RULE_RATE_REQUIRED"
assert_code "unit scope without scope_id" '{"scope":"unit","calc_type":"percentage","rate_percent":10}' "COMMISSION_RULE_SCOPE_ID_REQUIRED"
assert_code "fixed without an amount" '{"scope":"tenant","calc_type":"fixed"}' "COMMISSION_RULE_AMOUNT_REQUIRED"

# ── teardown (API-only) ──────────────────────────────────────────────────────
step "Teardown"
for id in "$RULE_ID" "$TENANT_RULE_ID"; do
    [[ "$(http_status "$(curl_json DELETE "$RULES_URL/$id")")" == "200" ]] || fail "delete $id failed"
done
pass "deleted both rules"
[[ "$(http_status "$(curl_json GET "$RULES_URL/$RULE_ID")")" == "404" ]] || fail "deleted rule still resolves"
pass "GET deleted rule -> 404"

printf "\n\033[1;32mAll commission-rule authoring checks passed.\033[0m\n"
