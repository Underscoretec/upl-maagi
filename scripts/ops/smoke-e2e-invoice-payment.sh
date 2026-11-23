#!/usr/bin/env bash
# =============================================================================
# E2E — Agency records a payment on an invoice-mode lease (invoice-settlement)
# =============================================================================
#
# Exercises the exact path the agency "Record Payment" modal uses for an
# invoice-mode lease, guarding two recently-fixed bugs:
#
#   1) GET /api/v1/rent-payments?lease_id=… must return each invoice-backed row
#      WITH a non-empty `invoice_id`. Without it the FE modal falls back to the
#      schedule-mode processRentPayment(row.id) path, which 404s with
#      "Payment not found" (row.id is the invoice id, not a rent_payments row).
#
#   2) POST /api/v1/payments/invoice-settlement must settle the invoice AND the
#      invoice must STAY settled (status=paid / outstanding=0). The earlier #6
#      bug let an async avis/PDF render clobber the settlement back to unpaid.
#
# Pure-API: no podman / docker / psql. jq required.
#
# Target lease: pass LEASE_ID (invoice-mode lease with an open invoice). If
# omitted, the script scans the tenant's leases for a candidate and reports one.
#
# Usage:
#   LEASE_ID=<uuid> USER_EMAIL=king@kcra.com bash scripts/ops/smoke-e2e-invoice-payment.sh
#   # Only assert the row shape (invoice_id present) — DO NOT record a payment:
#   LEASE_ID=<uuid> bash scripts/ops/smoke-e2e-invoice-payment.sh --check-only
#   # Override amount / method:
#   LEASE_ID=<uuid> AMOUNT=634150 METHOD=cash bash scripts/ops/smoke-e2e-invoice-payment.sh
#
# Env:
#   API_BASE      (default http://localhost:8080)
#   USER_EMAIL    (default king@kcra.com — a tenant with invoice-mode leases)
#   USER_PASSWORD (default password123)
#   LEASE_ID      target invoice-mode lease (recommended; else auto-discover)
#   AMOUNT        settle amount in minor units (default = the row's outstanding)
#   METHOD        payment method (default cash)
#   CURRENCY      (default XOF)
#
# Exit codes: 0 = all assertions passed; 1 = a step failed.
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-king@kcra.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
CURRENCY="${CURRENCY:-XOF}"
METHOD="${METHOD:-cash}"
LEASE_ID="${LEASE_ID:-}"
AMOUNT="${AMOUNT:-}"

CHECK_ONLY=false
for arg in "$@"; do
    case "$arg" in
        --check-only) CHECK_ONLY=true ;;
        -h|--help) sed -n '/^# E2E —/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
        *) [[ -z "$LEASE_ID" && "$arg" != --* ]] && LEASE_ID="$arg" ;;
    esac
done

# ----- helpers ---------------------------------------------------------------
pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }
http_status() { tail -n 1 <<<"$1"; }
http_body()   { sed '$d' <<<"$1"; }
require_jq() { command -v jq >/dev/null || fail "jq not installed (brew install jq)"; }

curl_json() {
    local method=$1 url=$2 body=${3:-}
    local args=(-s -w '\n%{http_code}' -X "$method"
        -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json")
    [[ -n "$body" ]] && args+=(-d "$body")
    curl "${args[@]}" "$url"
}

# The invoice-backed row for a lease: first open (overdue/pending/partial) row
# that carries an invoice_id, else the first row with an invoice_id.
pick_invoice_row() {
    jq -c '
        (.data.payments // .data.items // .data // [])
        | (map(select(.invoice_id and (.status=="overdue" or .status=="pending" or .status=="partial"))) | .[0])
          // (map(select(.invoice_id)) | .[0])
          // empty' <<<"$1"
}

# ----- preflight -------------------------------------------------------------
require_jq
step "Preflight"
curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"

LOGIN_BODY=$(curl -s -X POST "$API_BASE/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN_BODY")
[[ -n "$TOKEN" ]] || { note "$(jq -c '{error,message,code}' <<<"$LOGIN_BODY" 2>/dev/null || echo "$LOGIN_BODY")"; fail "Login failed for $USER_EMAIL"; }
pass "Authenticated as $USER_EMAIL"

# ----- resolve target lease --------------------------------------------------
step "Resolve invoice-mode lease"
if [[ -z "$LEASE_ID" ]]; then
    note "No LEASE_ID given — scanning leases for an invoice-mode lease with an open invoice…"
    LEASES_RESP=$(curl_json GET "$API_BASE/api/v1/leases?limit=100")
    mapfile -t CANDIDATES < <(jq -r '(.data.leases // .data.items // .data // [])[].id // empty' <<<"$(http_body "$LEASES_RESP")")
    for cand in "${CANDIDATES[@]}"; do
        RP=$(curl_json GET "$API_BASE/api/v1/rent-payments?lease_id=$cand")
        [[ "$(http_status "$RP")" == "200" ]] || continue
        ROW=$(pick_invoice_row "$(http_body "$RP")")
        if [[ -n "$ROW" ]]; then LEASE_ID="$cand"; break; fi
    done
    [[ -n "$LEASE_ID" ]] || fail "No invoice-mode lease with an invoice-backed row found — pass LEASE_ID explicitly."
fi
pass "Target lease: $LEASE_ID"

# ----- assertion 1: the row carries invoice_id (THE fix) ---------------------
step "GET /rent-payments — invoice_id must be present"
RP_RESP=$(curl_json GET "$API_BASE/api/v1/rent-payments?lease_id=$LEASE_ID")
RP_STATUS=$(http_status "$RP_RESP"); RP_BODY=$(http_body "$RP_RESP")
[[ "$RP_STATUS" == "200" ]] || fail "GET /rent-payments returned $RP_STATUS"

ROW=$(pick_invoice_row "$RP_BODY")
[[ -n "$ROW" ]] || fail "No invoice-backed row returned for lease $LEASE_ID (is it invoice-mode with an open invoice?)"

INVOICE_ID=$(jq -r '.invoice_id // empty' <<<"$ROW")
INVOICE_NUMBER=$(jq -r '.invoice_number // empty' <<<"$ROW")
ROW_STATUS=$(jq -r '.status // empty' <<<"$ROW")
DUE=$(jq -r '.amount_due.amount // 0' <<<"$ROW")
PAID=$(jq -r '.amount_paid.amount // 0' <<<"$ROW")
OUTSTANDING=$(( DUE - PAID ))

[[ -n "$INVOICE_ID" ]] || fail "Row is MISSING invoice_id → FE modal would 404 with 'Payment not found' (regression)."
pass "Row carries invoice_id=$INVOICE_ID ($INVOICE_NUMBER), status=$ROW_STATUS, outstanding=$OUTSTANDING"

if $CHECK_ONLY; then
    note "--check-only: not recording a payment. Shape assertion passed."
    exit 0
fi
if [[ "$ROW_STATUS" == "paid" || "$OUTSTANDING" -le 0 ]]; then
    pass "Invoice already fully settled — nothing to record. (Shape assertion passed.)"
    exit 0
fi

# ----- resolve client_id (renter profile id) ---------------------------------
step "Resolve client_id (renter) for settlement"
LEASE_RESP=$(curl_json GET "$API_BASE/api/v1/leases/$LEASE_ID")
CLIENT_ID=$(jq -r '.data.lease.renter_id // .data.renter_id // .data.lease.renterId // empty' <<<"$(http_body "$LEASE_RESP")")
[[ -n "$CLIENT_ID" ]] || fail "Could not resolve renter_id (client_id) from GET /leases/$LEASE_ID"
pass "client_id=$CLIENT_ID"

# ----- assertion 2: settle via invoice-settlement, must STAY paid (#6) -------
step "POST /payments/invoice-settlement"
SETTLE_AMOUNT="${AMOUNT:-$OUTSTANDING}"
RECEIPT="E2E-INVPAY-$(date -u +%Y%m%d%H%M%S)-$$"
SETTLE_BODY=$(jq -nc \
    --arg cid "$CLIENT_ID" --argjson amt "$SETTLE_AMOUNT" --arg cur "$CURRENCY" \
    --arg m "$METHOD" --arg r "$RECEIPT" \
    '{client_id:$cid, amount:{amount:$amt, currency:$cur}, method:$m, receipt_ref:$r, description:"E2E invoice-payment smoke"}')
note "payload: $SETTLE_BODY"
SETTLE_RESP=$(curl_json POST "$API_BASE/api/v1/payments/invoice-settlement" "$SETTLE_BODY")
SETTLE_STATUS=$(http_status "$SETTLE_RESP")
[[ "$SETTLE_STATUS" == "201" || "$SETTLE_STATUS" == "200" ]] \
    || fail "invoice-settlement returned $SETTLE_STATUS: $(jq -c '{code,error,message}' <<<"$(http_body "$SETTLE_RESP")" 2>/dev/null)"
pass "Payment recorded (receipt $RECEIPT)"

step "Re-read — invoice must be paid AND stay paid (no PDF-render clobber)"
# small settle time; the clobber (if present) lands ~1-2s later via the async render.
sleep 3
RP2=$(curl_json GET "$API_BASE/api/v1/rent-payments?lease_id=$LEASE_ID")
ROW2=$(jq -c --arg id "$INVOICE_ID" '
    (.data.payments // .data.items // .data // [])
    | map(select(.invoice_id==$id)) | .[0] // empty' <<<"$(http_body "$RP2")")
[[ -n "$ROW2" ]] || fail "Settled invoice row vanished from the lease payment list"
S2=$(jq -r '.status // empty' <<<"$ROW2")
DUE2=$(jq -r '.amount_due.amount // 0' <<<"$ROW2")
PAID2=$(jq -r '.amount_paid.amount // 0' <<<"$ROW2")
OUT2=$(( DUE2 - PAID2 ))
note "post-settle: status=$S2, paid=$PAID2, outstanding=$OUT2"
[[ "$S2" == "paid" && "$OUT2" -le 0 ]] \
    || fail "Invoice did NOT settle (status=$S2, outstanding=$OUT2) — #6 clobber or settlement failure."
pass "Invoice settled and stayed paid ✅"

step "Done"
pass "Invoice-mode agency payment flow works end-to-end."
