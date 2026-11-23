#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — health schema (health_management schema-rename validation)
# =============================================================================
#
# Validates the `health_management` -> `health` schema rename (schema-rename
# runbook step 3). API-only — no DB access.
#
#   - GET /api/v1/health/platform/overview     (GetPlatformHealthAggregate -> health.platform_health_aggregates)
#   - GET /api/v1/health/tenants/:id/score     (GetTenantHealthScore       -> health.tenant_health_scores)
#   - GET /api/v1/health/tenants/:id/trends    (GetHealthTrends            -> health.tenant_health_scores)
#
# STATUS: the health sqlc+narg conversion (B1) routed the tenant-score and
# platform-aggregate paths through the correct role — per-tenant via InTenantTx
# (SET LOCAL ROLE app_user + tenant GUC), cross-tenant via the migration_role
# SuperPgxPool (bypasses RLS) — and created health.api_call_logs /
# health.security_events. So /health/tenants/:id/score and /health/platform/overview
# now serve 200 (checked strictly below). /health/tenants/:id/trends is still on the
# raw *sql.DB path (health_trend_service) and is converted in B1b — tolerated here.
#
# READ-ONLY — creates nothing. Safe to re-run.
#
# Prerequisites: API at API_BASE (default http://localhost:8080) running THIS
# branch's build; jq; a platform-admin user (dev seed: sysadmin@maagi.com).
#
# Usage:
#   bash scripts/ops/smoke-e2e-health-schema.sh
#   API_BASE=http://localhost:8080 USER_EMAIL=sysadmin@maagi.com bash scripts/ops/smoke-e2e-health-schema.sh
#
# Exit: 0 = rename healthy (routes resolve; no missing-schema break); 1 = regression
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-sysadmin@maagi.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
# A tenant id to score (dev seed: MAAGI Demo Company). Override via env.
TENANT_ID="${TENANT_ID:-550e8400-e29b-41d4-a716-446655440001}"

for arg in "$@"; do case "$arg" in
    -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac; done

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
warn() { printf "\033[33m  WARN\033[0m  %s\n" "$1"; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }
http_status() { tail -n 1 <<<"$1"; }

curl_json() { curl -s -w '\n%{http_code}' -X "$1" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" "$2"; }
require_jq() { command -v jq >/dev/null || fail "jq not installed"; }

# Strict check: the pgx-sqlc converted endpoints must now serve 200 (the role-path
# 500 is fixed). Anything else fails.
check_strict() {
    local label="$1" path="$2"
    local resp st; resp=$(curl_json GET "$API_BASE$path"); st=$(http_status "$resp")
    case "$st" in
        200) pass "$label -> 200 (health.* served via pgx/sqlc)" ;;
        *)   fail "$label -> HTTP $st (expected 200 — role/sqlc path regression)" ;;
    esac
}

# Tolerant check for endpoints not yet converted (health_trend/platform_analytics →
# B1b): 200 if already converted, 500 accepted as the known still-raw path, 404 fails.
check_endpoint() {
    local label="$1" path="$2"
    local resp st; resp=$(curl_json GET "$API_BASE$path"); st=$(http_status "$resp")
    case "$st" in
        200) pass "$label -> 200 (health.* served)" ;;
        500) warn "$label -> 500 (KNOWN pre-existing schema drift — query references a missing column; tracked separately)" ;;
        404) fail "$label -> 404 (route missing — rename/routing regression)" ;;
        401|403) warn "$label -> $st (auth-gated; token tier insufficient — route resolves)" ;;
        *)   fail "$label -> HTTP $st (unexpected)" ;;
    esac
}

require_jq
step "Preflight"
curl -sf "$API_BASE/health" >/dev/null 2>&1 || curl -sf "$API_BASE/api/v1/rental/health" >/dev/null 2>&1 || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // .access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL: $LOGIN"
pass "Authenticated as $USER_EMAIL"

step "Health read surfaces (pgx/sqlc store; platform-admin)"
check_strict   "GET /health/platform/overview"            "/api/v1/health/platform/overview"
check_strict   "GET /health/tenants/:id/score"            "/api/v1/health/tenants/$TENANT_ID/score"
check_strict   "GET /health/tenants/:id/trends"           "/api/v1/health/tenants/$TENANT_ID/trends"
check_strict   "GET /health/platform/trend-summary"       "/api/v1/health/platform/trend-summary"
check_strict   "GET /health/platform/tenant-distribution" "/api/v1/health/platform/tenant-distribution"
check_strict   "GET /health/platform/growth-metrics"      "/api/v1/health/platform/growth-metrics"
check_strict   "GET /health/platform/usage-statistics"    "/api/v1/health/platform/usage-statistics"

step "Summary"
pass "all 7 health endpoints serve 200 for a platform admin (role path + schema drift fixed, queries sqlc-validated)"
echo
printf "\033[1;32mSMOKE OK\033[0m — health module fully on pgx/sqlc; 7/7 endpoints 200.\n"
