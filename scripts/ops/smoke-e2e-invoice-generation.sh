#!/usr/bin/env bash
# =============================================================================
# Invoice-first generation smoke — force-run + idempotency (go-live validation)
# =============================================================================
#
# Validates the invoice-first go-forward generation end-to-end over the API, no
# UI required. Uses the admin force-run endpoint (POST /api/v1/invoices/runs) as
# the testable proxy for the rolling sweeper: it generates the renter invoices
# due through a period for the tenant (or a single renter), idempotently.
#
# What it checks:
#   1. Force a run for a period  → 200, errored == 0 (the renter sweeper path works).
#   2. Invoices exist for the period (GET /invoices window) — soft confirmation.
#   3. Re-run the same period     → 200, errored == 0, generated == 0 (IDEMPOTENT —
#      already-issued periods are skipped; re-running never double-bills).
#   4. Single-renter run          → 200, errored == 0, generated == 0 (scoped +
#      idempotent, using a renter id discovered from step 2).
#
# Owner statements run on the universal (River) scheduler, not a direct force
# endpoint, so they're out of scope here — validate those via the scheduler
# (see smoke-e2e-scheduling-river.sh) or an on-demand owner-statement run.
#
# Pure-API design: no podman / docker / psql dependency. Runs from any host that
# can reach API_BASE. Idempotent + read-mostly: the force-run only CREATES
# invoices that are due and not yet issued (the same work the hourly sweeper does
# when invoice_generation_enabled is ON), so it is safe to re-run.
#
# Prerequisites:
#   - API reachable at API_BASE (default http://localhost:8080)
#   - jq on PATH
#   - An agency-tier user with the financial:create permission. KCRA
#     (king@kcra.com) is 100% invoice-mode, so it exercises real generation;
#     manager@maagi-demo.com also works on the demo seed.
#
# Usage:
#   bash scripts/ops/smoke-e2e-invoice-generation.sh
#   PERIOD=2026-10 bash scripts/ops/smoke-e2e-invoice-generation.sh
#   API_BASE=https://maagi-app.tail3d46db.ts.net \
#     USER_EMAIL=king@kcra.com USER_PASSWORD=<actual> \
#     bash scripts/ops/smoke-e2e-invoice-generation.sh
#
# Exit codes:
#   0 = generation + idempotency verified
#   1 = a step failed (message above identifies which)
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-king@kcra.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"

# Target billing period (YYYY-MM). Defaults to the current calendar month.
PERIOD="${PERIOD:-$(date +%Y-%m)}"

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

require_jq() { command -v jq >/dev/null || fail "jq not installed (brew install jq)"; }

# ----- preflight -------------------------------------------------------------
require_jq
step "Preflight"

if ! curl -sf "$API_BASE/health" >/dev/null && \
   ! curl -sf "$API_BASE/api/v1/rental/health" >/dev/null; then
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
TENANT_ID=$(jq -r '.data.user.tenant_id // empty' <<<"$LOGIN_BODY")
pass "Authenticated as $USER_EMAIL"
note "Tenant context: $TENANT_ID"
note "Target period : $PERIOD"

# ----- 1. force a run for the period ----------------------------------------
step "1. Force-run invoice generation for $PERIOD (whole tenant)"
RUN1=$(curl_json POST "$API_BASE/api/v1/invoices/runs" "{\"period\":\"$PERIOD\"}")
RUN1_STATUS=$(http_status "$RUN1"); RUN1_BODY=$(http_body "$RUN1")
if [[ "$RUN1_STATUS" == "403" ]]; then
    note "Response: $(jq -c '{message,code}' <<<"$RUN1_BODY" 2>/dev/null || echo "$RUN1_BODY")"
    fail "403 — $USER_EMAIL lacks financial:create. Use an agency finance-tier user."
fi
if [[ "$RUN1_STATUS" == "503" ]]; then
    fail "503 — invoice generation not wired (invoice_generation_enabled OFF for this env). Enable it and restart the API."
fi
[[ "$RUN1_STATUS" == "200" ]] || fail "force-run returned HTTP $RUN1_STATUS: $(jq -c '{message,code}' <<<"$RUN1_BODY" 2>/dev/null || echo "$RUN1_BODY")"
GEN1=$(jq -r '.data.generated // 0' <<<"$RUN1_BODY")
SKIP1=$(jq -r '.data.skipped // 0' <<<"$RUN1_BODY")
ERR1=$(jq -r '.data.errored // 0' <<<"$RUN1_BODY")
note "generated=$GEN1  skipped=$SKIP1  errored=$ERR1"
[[ "$ERR1" == "0" ]] || fail "force-run reported $ERR1 errored lease(s)"
if [[ "$GEN1" == "0" && "$SKIP1" == "0" ]]; then
    note "nothing generated — either no invoice-mode leases are due for $PERIOD, or"
    note "every due period is already issued (steady state after catch-up)."
    note "On a tenant with a fresh backlog, expect generated > 0 on the first run."
fi
pass "force-run succeeded with 0 errors"

# ----- 2. confirm invoices exist -------------------------------------------
# The force-run response counts above are the authoritative generation signal;
# this is a soft cross-check against the invoice store (and sources a renter id
# for step 4). The list DTO (.data.items) doesn't expose period_start, so we read
# the tenant-wide total rather than a period window.
step "2. Confirm invoices exist in the store"
LIST=$(curl_json GET "$API_BASE/api/v1/invoices?limit=5")
LIST_STATUS=$(http_status "$LIST"); LIST_BODY=$(http_body "$LIST")
INV_COUNT=0
SAMPLE_CLIENT=""
if [[ "$LIST_STATUS" == "200" ]]; then
    INV_COUNT=$(jq -r '.data.total // (.data.items | length) // 0' <<<"$LIST_BODY" 2>/dev/null || echo 0)
    SAMPLE_CLIENT=$(jq -r '(.data.items[0].client_id) // empty' <<<"$LIST_BODY" 2>/dev/null)
    note "total invoices in tenant: $INV_COUNT"
    pass "invoice list query OK"
else
    note "(soft) GET /invoices returned $LIST_STATUS — skipping list confirmation"
fi

# ----- 3. idempotent re-run -------------------------------------------------
step "3. Re-run $PERIOD — must be idempotent (generated == 0)"
RUN2=$(curl_json POST "$API_BASE/api/v1/invoices/runs" "{\"period\":\"$PERIOD\"}")
RUN2_STATUS=$(http_status "$RUN2"); RUN2_BODY=$(http_body "$RUN2")
[[ "$RUN2_STATUS" == "200" ]] || fail "re-run returned HTTP $RUN2_STATUS"
GEN2=$(jq -r '.data.generated // 0' <<<"$RUN2_BODY")
SKIP2=$(jq -r '.data.skipped // 0' <<<"$RUN2_BODY")
ERR2=$(jq -r '.data.errored // 0' <<<"$RUN2_BODY")
note "generated=$GEN2  skipped=$SKIP2  errored=$ERR2"
[[ "$ERR2" == "0" ]] || fail "re-run reported $ERR2 errored lease(s)"
[[ "$GEN2" == "0" ]] || fail "NOT idempotent — re-run generated $GEN2 new invoice(s); expected 0"
pass "re-run generated 0 new invoices (idempotent)"

# ----- 4. single-renter run -------------------------------------------------
step "4. Single-renter force-run (scoped + idempotent)"
if [[ -n "$SAMPLE_CLIENT" ]]; then
    RUN3=$(curl_json POST "$API_BASE/api/v1/invoices/runs" "{\"period\":\"$PERIOD\",\"renter_id\":\"$SAMPLE_CLIENT\"}")
    RUN3_STATUS=$(http_status "$RUN3"); RUN3_BODY=$(http_body "$RUN3")
    [[ "$RUN3_STATUS" == "200" ]] || fail "single-renter run returned HTTP $RUN3_STATUS"
    GEN3=$(jq -r '.data.generated // 0' <<<"$RUN3_BODY")
    ERR3=$(jq -r '.data.errored // 0' <<<"$RUN3_BODY")
    note "renter_id=$SAMPLE_CLIENT  generated=$GEN3  errored=$ERR3"
    [[ "$ERR3" == "0" ]] || fail "single-renter run reported $ERR3 errored"
    [[ "$GEN3" == "0" ]] || fail "single-renter run generated $GEN3 (expected 0 — already issued)"
    pass "single-renter run scoped + idempotent"
else
    note "(skipped — no renter id discovered from the invoice list)"
fi

step "Summary"
pass "Invoice-first generation smoke passed for $PERIOD (tenant $TENANT_ID)"
note "generated this run: $GEN1   already-issued (skipped): $SKIP1   tenant invoices: $INV_COUNT"
note "Owner statements (universal scheduler) are validated separately — see smoke-e2e-scheduling-river.sh."
