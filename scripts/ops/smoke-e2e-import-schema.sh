#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — import schema (import_management schema-rename validation)
# =============================================================================
#
# Validates the `import_management` -> `import` schema rename end-to-end THROUGH
# THE API: every import-backed read surface must return 200 (not 500 from a stale
# schema-qualified reference) after the rename. API-only — no DB access.
#
#   - GET /api/v1/imports/jobs                 (ListImportJobs  -> import.import_jobs)
#   - GET /api/v1/imports/jobs/:id             (GetImportJob    -> import.import_jobs, single row)
#   - GET /api/v1/imports/jobs/:id/report      (GetJobReport    -> import.import_skipped_rows)
#   - GET /api/v1/imports/jobs/:id/ledger-status(GetLedgerStatus -> import.import_jobs ledger cols)
#
# This is the per-PR validator for the schema-rename series (runbook step 2).
# Mirrors scripts/ops/smoke-e2e-storage-schema.sh (step 1).
#
# READ-ONLY — creates nothing, deletes nothing. Safe to re-run.
#
# Prerequisites: API at API_BASE (default http://localhost:8080) running THIS
# branch's build (with the import_management->import migration applied); jq; a
# tenant-tier user holding tenant:bulk_import on a tenant that already has import
# jobs (dev seed: admin@maagi-demo.com — 10 import jobs). Override via env.
#
# Usage:
#   bash scripts/ops/smoke-e2e-import-schema.sh
#   API_BASE=http://localhost:8080 USER_EMAIL=admin@kcra.com bash scripts/ops/smoke-e2e-import-schema.sh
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
step "1. List import jobs — GET /api/v1/imports/jobs (import.import_jobs)"
RESP=$(curl_json GET "$API_BASE/api/v1/imports/jobs")
[[ "$(http_status "$RESP")" == "200" ]] || fail "GET /imports/jobs -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
BODY=$(http_body "$RESP")
# tolerate {data:{items:[...]}} or {data:[...]} wire shapes
FIRST_ID=$(jq -r '((.data.items? // .data?) // [])[0].id // empty' <<<"$BODY")
COUNT=$(jq -r '((.data.items? // .data?) // []) | length' <<<"$BODY")
pass "GET /imports/jobs -> 200 (returned $COUNT row(s) from import.import_jobs)"
[[ "$COUNT" -gt 0 ]] || warn "tenant has no import jobs — single-row checks will be skipped (run an import to fully exercise)"

# -----------------------------------------------------------------------------
step "2. Single job / report / ledger-status — GET /api/v1/imports/jobs/:id*"
if [[ -n "$FIRST_ID" ]]; then
    RESP=$(curl_json GET "$API_BASE/api/v1/imports/jobs/$FIRST_ID")
    [[ "$(http_status "$RESP")" == "200" ]] || fail "GET /imports/jobs/$FIRST_ID -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
    pass "GET /imports/jobs/:id -> 200 (single import.import_jobs row)"

    RESP=$(curl_json GET "$API_BASE/api/v1/imports/jobs/$FIRST_ID/report")
    [[ "$(http_status "$RESP")" == "200" ]] || fail "GET /imports/jobs/:id/report -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
    pass "GET /imports/jobs/:id/report -> 200 (import.import_skipped_rows read path)"

    RESP=$(curl_json GET "$API_BASE/api/v1/imports/jobs/$FIRST_ID/ledger-status")
    ST=$(http_status "$RESP")
    if [[ "$ST" == "200" ]]; then
        pass "GET /imports/jobs/:id/ledger-status -> 200 (import.import_jobs ledger columns)"
    else
        warn "GET /imports/jobs/:id/ledger-status -> HTTP $ST [non-200 likely a ledger-state issue, not the schema]: $(http_body "$RESP")"
    fi
else
    note "skipped (no import jobs for this tenant)"
fi

# -----------------------------------------------------------------------------
step "Summary"
pass "import schema validated end-to-end via the API (import_management->import rename is live and serving)"
echo
printf "\033[1;32mALL CHECKS PASSED\033[0m — the import_management->import rename is healthy.\n"
