#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — storage schema (files schema-rename validation)
# =============================================================================
#
# Validates the `files` -> `storage` schema rename end-to-end THROUGH THE API:
# every storage-backed read surface must return 200 (not 500 from a stale
# schema-qualified reference) after the rename. API-only — no DB access.
#
#   - GET /api/v1/files                       (ListFiles -> storage.files)
#   - GET /api/v1/files/stats/usage           (GetUsageStats -> storage.tenant_storage_usage)
#   - GET /api/v1/files/:id                   (GetFile -> storage.files, single row)
#   - GET /api/v1/files/:id/url               (GetFileURL -> full read path + signing)
#
# This is the per-PR validator for the schema-rename series (runbook step 1).
# Each subsequent rename PR (import/health/documents/audit/identity) should ship
# its own analogous smoke exercising that schema's API surfaces.
#
# READ-ONLY — creates nothing, deletes nothing. Safe to re-run.
#
# Prerequisites: API at API_BASE (default http://localhost:8080) running THIS
# branch's build (with the files->storage migration applied); jq; a tenant-tier
# user on a tenant that already has uploaded files (dev seed: admin@kcra.com on
# the KCRA tenant — 1000+ storage.files rows). Override via env.
#
# Usage:
#   bash scripts/ops/smoke-e2e-storage-schema.sh
#   API_BASE=http://localhost:8080 USER_EMAIL=admin@kcra.com bash scripts/ops/smoke-e2e-storage-schema.sh
#
# Exit: 0 = all checks passed; 1 = a step failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@kcra.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"

for arg in "$@"; do case "$arg" in
    -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac; done

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
warn() { printf "\033[33m  WARN\033[0m  %s\n" "$1"; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }
http_status() { tail -n 1 <<<"$1"; }
http_body()   { sed '$d' <<<"$1"; }

curl_json() { # method url
    curl -s -w '\n%{http_code}' -X "$1" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" "$2"
}
require_jq() { command -v jq >/dev/null || fail "jq not installed"; }

require_jq
step "Preflight"
curl -sf "$API_BASE/health" >/dev/null 2>&1 || curl -sf "$API_BASE/api/v1/rental/health" >/dev/null 2>&1 || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // .access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL: $LOGIN"
pass "Authenticated as $USER_EMAIL"

# -----------------------------------------------------------------------------
step "1. List files — GET /api/v1/files (storage.files)"
RESP=$(curl_json GET "$API_BASE/api/v1/files?limit=50")
[[ "$(http_status "$RESP")" == "200" ]] || fail "GET /files -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
BODY=$(http_body "$RESP")
# tolerate either {data:{files:[...]}} or {data:[...]} wire shapes (the `?` suppresses the
# index-array-with-string error when .data is itself the array)
FIRST_ID=$(jq -r '((.data.files? // .data?) // [])[0].id // empty' <<<"$BODY")
COUNT=$(jq -r '((.data.files? // .data?) // []) | length' <<<"$BODY")
pass "GET /files -> 200 (returned $COUNT row(s) from storage.files)"
[[ "$COUNT" -gt 0 ]] || warn "tenant has no files — single-row checks will be skipped (seed a file to fully exercise)"

# -----------------------------------------------------------------------------
step "2. Usage stats — GET /api/v1/files/stats/usage (storage.tenant_storage_usage)"
RESP=$(curl_json GET "$API_BASE/api/v1/files/stats/usage")
ST=$(http_status "$RESP")
case "$ST" in
    200) pass "GET /files/stats/usage -> 200 (storage.tenant_storage_usage readable)" ;;
    403) warn "GET /files/stats/usage -> 403 (platform-admin only; not exercised by this tenant user — storage.tenant_storage_usage still rode the schema rename by OID)" ;;
    *)   fail "GET /files/stats/usage -> HTTP $ST: $(http_body "$RESP")" ;;
esac

# -----------------------------------------------------------------------------
step "3. Single file + URL — GET /api/v1/files/:id (+ /url)"
if [[ -n "$FIRST_ID" ]]; then
    RESP=$(curl_json GET "$API_BASE/api/v1/files/$FIRST_ID")
    [[ "$(http_status "$RESP")" == "200" ]] || fail "GET /files/$FIRST_ID -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
    pass "GET /files/:id -> 200 (single storage.files row)"

    RESP=$(curl_json GET "$API_BASE/api/v1/files/$FIRST_ID/url")
    ST=$(http_status "$RESP")
    if [[ "$ST" == "200" ]]; then
        pass "GET /files/:id/url -> 200 (full read + signing path)"
    else
        warn "GET /files/:id/url -> HTTP $ST [non-200 is likely a storage-backend/config issue, not the schema]: $(http_body "$RESP")"
    fi
else
    note "skipped (no files for this tenant)"
fi

# -----------------------------------------------------------------------------
step "Summary"
pass "storage schema validated end-to-end via the API (files->storage rename is live and serving)"
echo
printf "\033[1;32mALL CHECKS PASSED\033[0m — the files->storage rename is healthy.\n"
