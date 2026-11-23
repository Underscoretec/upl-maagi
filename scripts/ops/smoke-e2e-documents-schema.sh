#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — documents schema (documents_management schema-rename validation)
# =============================================================================
#
# Validates the `documents_management` -> `documents` schema rename end-to-end
# THROUGH THE API: every documents-backed read surface must return 200 (not 500
# from a stale schema-qualified reference) after the rename. API-only — no DB
# access.
#
#   - GET /api/v1/documents                      (ListDocuments        -> documents.documents)
#   - GET /api/v1/documents/:id                  (GetDocument          -> documents.documents, single row)
#   - GET /api/v1/documents/by-number/:number    (GetDocumentByNumber  -> documents.documents)
#   - GET /api/v1/documents/templates            (ListTemplates        -> documents.templates)
#   - GET /api/v1/documents/templates/:id        (GetTemplate          -> documents.templates, single row)
#   - GET /api/v1/documents/templates/:id/versions(ListTemplateVersions-> documents.template_versions)
#   - GET /api/v1/documents/brand-settings       (GetBrandSettings     -> documents.brand_settings)
#   - GET /api/v1/documents/automation-settings  (GetAutomationSettings-> documents.document_automation_settings)
#
# This is the per-PR validator for the schema-rename series (runbook step 4).
# Mirrors scripts/ops/smoke-e2e-import-schema.sh (step 2).
#
# READ-ONLY — creates nothing, deletes nothing. Safe to re-run.
#
# Prerequisites: API at API_BASE (default http://localhost:8080) running THIS
# branch's build (with the documents_management->documents migration applied);
# jq; a tenant-tier user on a tenant that already has documents (dev seed:
# admin@maagi-demo.com). Override via env.
#
# Usage:
#   bash scripts/ops/smoke-e2e-documents-schema.sh
#   API_BASE=http://localhost:8080 USER_EMAIL=admin@kcra.com bash scripts/ops/smoke-e2e-documents-schema.sh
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
step "1. List documents — GET /api/v1/documents (documents.documents)"
RESP=$(curl_json GET "$API_BASE/api/v1/documents")
[[ "$(http_status "$RESP")" == "200" ]] || fail "GET /documents -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
BODY=$(http_body "$RESP")
FIRST_ID=$(jq -r '((.data.items? // .data?) // [])[0].id // empty' <<<"$BODY")
FIRST_NUM=$(jq -r '((.data.items? // .data?) // [])[0].document_number // empty' <<<"$BODY")
COUNT=$(jq -r '((.data.items? // .data?) // []) | length' <<<"$BODY")
pass "GET /documents -> 200 (returned $COUNT row(s) from documents.documents)"
[[ "$COUNT" -gt 0 ]] || warn "tenant has no documents — single-row checks will be skipped"

# -----------------------------------------------------------------------------
step "2. Single document / by-number — GET /api/v1/documents/:id*"
if [[ -n "$FIRST_ID" ]]; then
    RESP=$(curl_json GET "$API_BASE/api/v1/documents/$FIRST_ID")
    [[ "$(http_status "$RESP")" == "200" ]] || fail "GET /documents/$FIRST_ID -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
    pass "GET /documents/:id -> 200 (single documents.documents row)"
else
    note "skipped (no documents for this tenant)"
fi
if [[ -n "$FIRST_NUM" ]]; then
    RESP=$(curl_json GET "$API_BASE/api/v1/documents/by-number/$FIRST_NUM")
    [[ "$(http_status "$RESP")" == "200" ]] || fail "GET /documents/by-number/$FIRST_NUM -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
    pass "GET /documents/by-number/:number -> 200 (documents.documents lookup)"
else
    note "by-number skipped (no document_number on first row)"
fi

# -----------------------------------------------------------------------------
step "3. Templates — GET /api/v1/documents/templates* (documents.templates, documents.template_versions)"
RESP=$(curl_json GET "$API_BASE/api/v1/documents/templates")
[[ "$(http_status "$RESP")" == "200" ]] || fail "GET /documents/templates -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
TBODY=$(http_body "$RESP")
TPL_ID=$(jq -r '((.data.templates? // .data.items? // .data?) // [])[0].id // empty' <<<"$TBODY")
TCOUNT=$(jq -r '((.data.templates? // .data.items? // .data?) // []) | length' <<<"$TBODY")
pass "GET /documents/templates -> 200 (returned $TCOUNT row(s) from documents.templates)"
if [[ -n "$TPL_ID" ]]; then
    RESP=$(curl_json GET "$API_BASE/api/v1/documents/templates/$TPL_ID")
    [[ "$(http_status "$RESP")" == "200" ]] || fail "GET /documents/templates/$TPL_ID -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
    pass "GET /documents/templates/:id -> 200 (single documents.templates row)"

    RESP=$(curl_json GET "$API_BASE/api/v1/documents/templates/$TPL_ID/versions")
    [[ "$(http_status "$RESP")" == "200" ]] || fail "GET /documents/templates/:id/versions -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
    pass "GET /documents/templates/:id/versions -> 200 (documents.template_versions read path)"
else
    note "single-template checks skipped (no templates for this tenant)"
fi

# -----------------------------------------------------------------------------
step "4. Brand + automation settings — GET /api/v1/documents/{brand,automation}-settings"
RESP=$(curl_json GET "$API_BASE/api/v1/documents/brand-settings")
[[ "$(http_status "$RESP")" == "200" ]] || fail "GET /documents/brand-settings -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
pass "GET /documents/brand-settings -> 200 (documents.brand_settings read path)"

RESP=$(curl_json GET "$API_BASE/api/v1/documents/automation-settings")
[[ "$(http_status "$RESP")" == "200" ]] || fail "GET /documents/automation-settings -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
pass "GET /documents/automation-settings -> 200 (documents.document_automation_settings read path)"

# -----------------------------------------------------------------------------
step "Summary"
pass "documents schema validated end-to-end via the API (documents_management->documents rename is live and serving)"
echo
printf "\033[1;32mALL CHECKS PASSED\033[0m — the documents_management->documents rename is healthy.\n"
