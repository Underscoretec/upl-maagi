#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Unified Statements read layer + Renter Account Statement
# =============================================================================
#
# Exercises the read-only Statements surfaces end-to-end against a populated
# tenant:
#   - GET /api/v1/statements                     (unified list: owners + renters)
#   - GET /api/v1/statements?party_type=owner    (owner Source)
#   - GET /api/v1/statements?party_type=renter   (renter Source)
#   - GET /api/v1/statements/:party_type/:id      (single summary)
#   - GET /api/v1/renters/:id/account-statement   (computed cumulative ledger)
#   - GET /api/v1/tenants/current/renter-document-culture  (culture flag, Gap B)
#
# Tie-out check: a renter row's amount_due (outstanding, via LeaseArrearsResolver)
# must equal the account statement's closing_balance (via OutstandingByLease) for
# the same lease — the live equivalent of the reader's soft tie-out. (Holds for
# invoice-mode leases; KCRA is 100% invoice-mode.)
#
# READ-ONLY — creates nothing, deletes nothing. Safe to re-run.
#
# Prerequisites: API at API_BASE (default http://localhost:8080) running THIS
# branch's build; jq; a tenant-tier user with `agency_financials:view` on a
# tenant that has owner statements and renter leases (dev seed: admin@kcra.com,
# the KCRA tenant where the data + statement templates live). Override via env.
#
# Usage:
#   bash scripts/ops/smoke-e2e-statements.sh
#   API_BASE=http://localhost:8080 USER_EMAIL=admin@kcra.com bash scripts/ops/smoke-e2e-statements.sh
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
step "1. Unified list — GET /api/v1/statements"
RESP=$(curl_json GET "$API_BASE/api/v1/statements?limit=100")
[[ "$(http_status "$RESP")" == "200" ]] || fail "GET /statements -> HTTP $(http_status "$RESP"): $(http_body "$RESP")"
BODY=$(http_body "$RESP")
TOTAL=$(jq -r '.data.total_count // 0' <<<"$BODY")
LISTN=$(jq -r '(.data.statements // []) | length' <<<"$BODY")
jq -e '.data.statements | type == "array" or . == null' <<<"$BODY" >/dev/null || fail "statements is not an array/null"
pass "200 — total_count=$TOTAL, rows_returned=$LISTN"
[[ "$LISTN" -gt 0 ]] || warn "no statements on this tenant — contract checks pass, data-dependent steps will be skipped"

# -----------------------------------------------------------------------------
step "2. Party filters"
OW=$(curl_json GET "$API_BASE/api/v1/statements?party_type=owner&limit=100")
[[ "$(http_status "$OW")" == "200" ]] || fail "party_type=owner -> HTTP $(http_status "$OW")"
OWB=$(http_body "$OW")
jq -e '(.data.statements // []) | all(.party_type == "owner")' <<<"$OWB" >/dev/null || fail "owner filter returned a non-owner row"
pass "party_type=owner -> $(jq -r '(.data.statements // []) | length' <<<"$OWB") rows, all party_type=owner"

RN=$(curl_json GET "$API_BASE/api/v1/statements?party_type=renter&limit=100")
[[ "$(http_status "$RN")" == "200" ]] || fail "party_type=renter -> HTTP $(http_status "$RN")"
RNB=$(http_body "$RN")
jq -e '(.data.statements // []) | all(.party_type == "renter")' <<<"$RNB" >/dev/null || fail "renter filter returned a non-renter row"
pass "party_type=renter -> $(jq -r '(.data.statements // []) | length' <<<"$RNB") rows, all party_type=renter"

# -----------------------------------------------------------------------------
step "3. Single summary — GET /api/v1/statements/:party_type/:id"
OID=$(jq -r '(.data.statements // [])[0].id // empty' <<<"$OWB")
if [[ -n "$OID" ]]; then
    S=$(curl_json GET "$API_BASE/api/v1/statements/owner/$OID")
    [[ "$(http_status "$S")" == "200" ]] || fail "GET /statements/owner/$OID -> HTTP $(http_status "$S"): $(http_body "$S")"
    [[ "$(jq -r '.data.id // empty' <<<"$(http_body "$S")")" == "$OID" ]] || fail "owner summary id mismatch"
    pass "GET /statements/owner/$OID -> 200, id matches"
else
    note "no owner statements — skipped"
fi

# -----------------------------------------------------------------------------
step "4. Renter account statement + tie-out"
# Prefer a renter with a non-zero balance (exercises a real ledger + a meaningful
# tie-out); fall back to the first row if every lease is settled.
R_ROW=$(jq -c '(.data.statements // []) as $s | (($s | map(select(.amount_due > 0)) | sort_by(-.amount_due))[0]) // $s[0] // empty' <<<"$RNB")
R_PARTY=$(jq -r '.party_id // empty' <<<"$R_ROW")   # renter profile id
R_LEASE=$(jq -r '.id // empty' <<<"$R_ROW")         # lease id (Statement.id)
R_DUE=$(jq -r '.amount_due // empty' <<<"$R_ROW")   # outstanding from the list
if [[ -n "$R_PARTY" && -n "$R_LEASE" ]]; then
    note "sampled renter $(jq -r '.party_name // "?"' <<<"$R_ROW") (lease $R_LEASE, amount_due=$R_DUE)"
    # single-summary renter get keyed by lease id
    RS=$(curl_json GET "$API_BASE/api/v1/statements/renter/$R_LEASE")
    [[ "$(http_status "$RS")" == "200" ]] || fail "GET /statements/renter/$R_LEASE -> HTTP $(http_status "$RS"): $(http_body "$RS")"
    pass "GET /statements/renter/$R_LEASE -> 200"

    AS=$(curl_json GET "$API_BASE/api/v1/renters/$R_PARTY/account-statement?lease_id=$R_LEASE")
    [[ "$(http_status "$AS")" == "200" ]] || fail "GET /renters/$R_PARTY/account-statement -> HTTP $(http_status "$AS"): $(http_body "$AS")"
    ASB=$(http_body "$AS")
    jq -e '.data.transactions | type == "array" or . == null' <<<"$ASB" >/dev/null || fail "transactions not an array/null"
    CLOSE=$(jq -r '.data.closing_balance // empty' <<<"$ASB")
    OPEN=$(jq -r '.data.opening_balance // 0' <<<"$ASB")
    CHG=$(jq -r '.data.total_charged // 0' <<<"$ASB")
    PD=$(jq -r '.data.total_paid // 0' <<<"$ASB")
    TXN=$(jq -r '(.data.transactions // []) | length' <<<"$ASB")
    [[ -n "$CLOSE" ]] || fail "account statement missing closing_balance"
    pass "account-statement -> 200, opening=$OPEN, charged=$CHG, paid=$PD, txns=$TXN, closing=$CLOSE"
    # ledger invariant: opening + charged - paid == closing
    if [[ $((OPEN + CHG - PD)) -eq "$CLOSE" ]]; then
        pass "ledger consistent: opening+charged-paid == closing ($OPEN+$CHG-$PD=$CLOSE)"
    else
        fail "ledger inconsistent: $OPEN+$CHG-$PD != $CLOSE"
    fi
    # a non-zero balance must have at least one ledger row (the charge that created it)
    [[ "${R_DUE:-0}" -gt 0 && "$TXN" -eq 0 ]] && fail "amount_due=$R_DUE but 0 ledger transactions"
    # tie-out: list outstanding (amount_due) == ledger closing_balance for the lease
    if [[ -n "$R_DUE" ]]; then
        if [[ "$R_DUE" == "$CLOSE" ]]; then
            pass "tie-out: list amount_due ($R_DUE) == ledger closing_balance ($CLOSE)"
        else
            warn "tie-out mismatch: list amount_due=$R_DUE vs closing_balance=$CLOSE (expected equal for invoice-mode leases; schedule-mode may differ)"
        fi
    fi
else
    note "no renter statements — account-statement + tie-out skipped"
fi

# -----------------------------------------------------------------------------
step "5. Document-culture flag — GET /api/v1/tenants/current/renter-document-culture"
DC=$(curl_json GET "$API_BASE/api/v1/tenants/current/renter-document-culture")
[[ "$(http_status "$DC")" == "200" ]] || fail "GET renter-document-culture -> HTTP $(http_status "$DC"): $(http_body "$DC")"
DCB=$(http_body "$DC")
CULTURE=$(jq -r '.data.renter_document_culture // empty' <<<"$DCB")
SOURCE=$(jq -r '.data.source // empty' <<<"$DCB")
case "$CULTURE" in
    notice_first|invoice_first) pass "renter_document_culture=$CULTURE (source=$SOURCE)" ;;
    *) fail "unexpected renter_document_culture: '$CULTURE'" ;;
esac

printf "\n\033[1;32mStatements smoke passed — all checks green.\033[0m\n\n"
