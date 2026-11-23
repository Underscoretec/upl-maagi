#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — identity schema (auth + user_management -> identity MERGE validation)
# =============================================================================
#
# Validates the auth + user_management -> `identity` MERGE (schema-rename track,
# step 6, LAST) end-to-end THROUGH THE API: every identity-backed surface must
# work (not 500 from a stale auth.* / user_management.* reference, and not a
# "must be owner" / SECURITY DEFINER failure) after the merge. API-only — no DB.
#
#   - POST /api/v1/auth/login        (reads identity.users, writes identity.sessions,
#                                     loads perms via app.list_role_permissions +
#                                     identity.find_user_auth_context SECDEF)
#   - GET  /api/v1/users             (ListUsers        -> identity.users)
#   - GET  /api/v1/roles             (ListRoles        -> identity.roles + role_permissions
#                                     via identity.lookup_role_with_permissions SECDEF)
#   - GET  /api/v1/properties        (permission-gated -> exercises the permission loader)
#   - sysadmin login                 (cross-tenant / platform-admin path)
#
# This is the per-PR validator for the schema-rename series (runbook step 6).
#
# READ-ONLY — logs in and reads; creates no business data. Safe to re-run.
#
# Prerequisites: API at API_BASE (default http://localhost:8080) running THIS
# branch's build (with the identity merge applied — note the one-time superuser
# prerequisite in the migration header); jq; the dev seed users. Override via env.
#
# Usage:
#   bash scripts/ops/smoke-e2e-identity-schema.sh
#
# Exit: 0 = all checks passed; 1 = a step failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
SYSADMIN_EMAIL="${SYSADMIN_EMAIL:-sysadmin@maagi.com}"
SYSADMIN_PASSWORD="${SYSADMIN_PASSWORD:-password123}"

for arg in "$@"; do case "$arg" in
    -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac; done

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
warn() { printf "\033[33m  WARN\033[0m  %s\n" "$1"; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
http_status() { tail -n 1 <<<"$1"; }
http_body()   { sed '$d' <<<"$1"; }
curl_json() { curl -s -w '\n%{http_code}' -X "$1" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" "$2"; }
require_jq() { command -v jq >/dev/null || fail "jq not installed"; }

require_jq
step "Preflight"
curl -sf "$API_BASE/health" >/dev/null 2>&1 || curl -sf "$API_BASE/api/v1/rental/health" >/dev/null 2>&1 || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"

# -----------------------------------------------------------------------------
step "1. Login — POST /api/v1/auth/login (identity.users + sessions + perm loaders)"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // .access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL: $LOGIN"
pass "Authenticated as $USER_EMAIL (identity.users read + identity.sessions write + SECDEF perm load OK)"

# -----------------------------------------------------------------------------
step "2. Users — GET /api/v1/users (identity.users)"
RESP=$(curl_json GET "$API_BASE/api/v1/users")
[[ "$(http_status "$RESP")" == "200" ]] || fail "GET /users -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
COUNT=$(jq -r '((.data.items? // .data?) // []) | length' <<<"$(http_body "$RESP")")
pass "GET /users -> 200 (returned $COUNT row(s) from identity.users)"

# -----------------------------------------------------------------------------
step "3. Roles — GET /api/v1/roles (identity.roles + role_permissions via SECDEF)"
RESP=$(curl_json GET "$API_BASE/api/v1/roles")
[[ "$(http_status "$RESP")" == "200" ]] || fail "GET /roles -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
RCOUNT=$(jq -r '((.data.roles? // .data.items? // .data?) // []) | length' <<<"$(http_body "$RESP")")
pass "GET /roles -> 200 (returned $RCOUNT role(s) from identity.roles)"

# -----------------------------------------------------------------------------
step "4. Permission-gated read — GET /api/v1/properties (exercises app.list_role_permissions)"
RESP=$(curl_json GET "$API_BASE/api/v1/properties")
[[ "$(http_status "$RESP")" == "200" ]] || fail "GET /properties -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
pass "GET /properties -> 200 (permission loader over identity.* resolved access)"

# -----------------------------------------------------------------------------
step "5. Platform-admin login — cross-tenant path"
SL=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$SYSADMIN_EMAIL\",\"password\":\"$SYSADMIN_PASSWORD\"}")
STOK=$(jq -r '.data.access_token // .access_token // empty' <<<"$SL")
if [[ -n "$STOK" ]]; then
    pass "Platform admin ($SYSADMIN_EMAIL) authenticated (cross-tenant identity path OK)"
else
    warn "sysadmin login did not return a token (seed-dependent): $SL"
fi

# -----------------------------------------------------------------------------
step "Summary"
pass "identity schema validated end-to-end via the API (auth+user_management->identity merge is live and serving)"
echo
printf "\033[1;32mALL CHECKS PASSED\033[0m — the auth+user_management->identity merge is healthy.\n"
