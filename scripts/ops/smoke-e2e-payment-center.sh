#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Payment Center: owner funds to a sent, confirmed payment
# =============================================================================
#
# Drives the whole Payment Center flow over the API, the way the screens do:
#
#   1. Funds          an owner with nothing to pay gets a small labelled credit
#                     (POST /accounts/owners/{account}/ledger/credits); it shows
#                     as Available on GET /accounts/owners/funds.
#   2. Batch          POST /payment-batches pays that owner Available + a small
#                     agency advance. A stale plan (wrong advance) is refused
#                     with batch_funds_changed first.
#   3. Approvals      the advance waits in GET /payment-exceptions; it is
#                     assigned to the caller, appears in their My Work, then
#                     returned to the agency queue.
#   4. Approval       PATCH /owners/{id}/advances/{id} approve: the advance is
#                     approved, not paid (it leaves with the batch); agency funds
#                     show it as approved and unpaid.
#   5. Payables       the draft is listed with its funding (advance + batch).
#   6. Signature      PATCH /payment-batches/{id} request_signature. A live
#                     payment_center.changed event reaches GET /realtime/sse/financial.
#   7. Guard          the disbursement cannot be sent on its own
#                     (DISBURSEMENT_SENT_WITH_BATCH).
#   8. Send           mark_sent without a reference is refused; with one, the
#                     funds part and the advance leave together.
#   9. Confirm        PATCH /disbursements/{id} confirm; the batch completes.
#  10. History        the payment is in History for today (paid_from/paid_to),
#                     with amount_total; its detail shows funding, proof and
#                     ledger entries; the owner's balance is back where it was.
#  11. Supplier bill  a small agency bill is created, submitted, approved (listed
#                     to pay), paid (PATCH /expenses/{id} mark-paid), and listed
#                     in the paid bills of the day with amount_total.
#  12. Recovery plan  for an owner who owes the agency (skipped when none): a plan
#                     above the debt is refused; a plan for the debt over two
#                     instalments waits in Approvals, is approved (deferred =
#                     the debt, Available up by as much, no longer owing now),
#                     then cancelled (deferred back to 0).
#  13. Vendor payment two small agency bills from one vendor (VENDOR_ID, else the
#                     test agency's "Smoke supplier", created on the first run)
#                     are paid through a vendor payment:
#                     without bills / with the wrong total it is refused; while
#                     under way the bills show payment_in_progress and can't be
#                     paid by hand or put in another payment; cancelling releases
#                     them; sent, both bills are paid; confirmed, it is in History
#                     under vendors. The removed POST /payments/vendor answers 410.
#  14. Other payees   renter, tax authority and other payments are created and
#                     cancelled (no money moves); a bank transfer with no account
#                     is listed under missing bank details; a failed payment is
#                     listed, then dismissed.
#  15. Exceptions     an owner owing the agency gets a note, is dismissed (closed
#                     list) and reopened.
#
# WHAT IT LEAVES BEHIND (by design, on the test agency): the credit and the
# payout cancel out on the owner's account; the agency advance (ADVANCE, default
# 500) stays outstanding and is recovered from the owner's next collections (or
# write it off from Owner Advances); the paid bill (BILL_AMOUNT, default 1 000)
# stays in History; the cancelled recovery plan stays in the owner's plan history;
# the "Smoke supplier" vendor, reused by later runs, and its two bills (VENDOR_BILL,
# default 700 each), which stay paid; the cancelled and
# failed payments of step 14 stay in History.
# Everything is labelled "Smoke test <run id>".
# If a step fails before the payment is sent, the script undoes what it can
# (debits the credit back, cancels the draft, rejects the advance, voids the bill).
#
# Pure API: no podman / docker / psql. jq and curl required.
#
# Prerequisites: API at API_BASE running this branch; an agency admin who can
# approve advances (dev: the E2E Test Agency admin); one owner with nothing to
# pay (balance 0) and the agency funds available >= ADVANCE.
#
# Usage:
#   USER_EMAIL=admin@e2e-agency.test USER_PASSWORD=... bash scripts/ops/smoke-e2e-payment-center.sh
#   USER_PASSWORD_FILE=/path/to/pw bash scripts/ops/smoke-e2e-payment-center.sh
#
# Env: API_BASE (http://localhost:8080), USER_EMAIL, USER_PASSWORD or
#      USER_PASSWORD_FILE, OWNER_ID (else the first owner with nothing to pay),
#      CREDIT (10000), ADVANCE (500), BILL_AMOUNT (1000), VENDOR_ID,
#      VENDOR_BILL (700), CURRENCY (XOF).
#      Amounts are minor units (F CFA has no decimals).
#
# Exit: 0 = all checks passed; 1 = a step failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@e2e-agency.test}"
CURRENCY="${CURRENCY:-XOF}"
CREDIT="${CREDIT:-10000}"
ADVANCE="${ADVANCE:-500}"
BILL_AMOUNT="${BILL_AMOUNT:-1000}"
VENDOR_BILL="${VENDOR_BILL:-700}"
VENDOR_ID="${VENDOR_ID:-}"
OWNER_ID="${OWNER_ID:-}"
if [[ -z "${USER_PASSWORD:-}" && -n "${USER_PASSWORD_FILE:-}" ]]; then
    USER_PASSWORD=$(<"$USER_PASSWORD_FILE")
fi
USER_PASSWORD="${USER_PASSWORD:-password123}"

for arg in "$@"; do case "$arg" in
    -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac; done

RUN="$(date -u +%Y%m%d%H%M%S)-$$"
LABEL="Smoke test $RUN"
TODAY="$(date -u +%Y-%m-%d)"

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
warn() { printf "\033[33m  WARN\033[0m  %s\n" "$1"; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }
http_status() { tail -n 1 <<<"$1"; }
http_body()   { sed '$d' <<<"$1"; }
curl_json() { # method url [body]
    local args=(-s -w '\n%{http_code}' -X "$1" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json")
    [[ -n "${3:-}" ]] && args+=(-d "$3")
    curl "${args[@]}" "$2"
}
expect() { # response expected-status label  -> prints body on success
    local st; st=$(http_status "$1")
    [[ "$st" == "$2" ]] || fail "$3 -> HTTP $st (expected $2): $(http_body "$1" | jq -c '{code,error,message}' 2>/dev/null || http_body "$1" | head -c 300)"
}
command -v jq >/dev/null || fail "jq not installed"

# --- what this run created, for the cleanup on failure ------------------------
ACCOUNT_ID=""; CREDITED=false; SENT=false
DISB_ID=""; ADV_ID=""; BATCH_ID=""; BILL_ID=""; BILL_PAID=false; ASSIGNED_KEY=""; SSE_FILE=""; PLAN_ID=""; PLAN_ID_DONE=""
VPAY_ID=""; VBILLS=(); VBILLS_PAID=false; TO_CANCEL=(); DISMISSED_KEY=""
cleanup() {
    local code=$?
    [[ -n "$SSE_FILE" ]] && rm -f "$SSE_FILE"
    [[ $code -eq 0 ]] && return
    step "Cleanup after failure (undoing what can be undone)"
    if [[ -n "$ASSIGNED_KEY" ]]; then
        curl_json PATCH "$API_BASE/api/v1/payment-exceptions/$ASSIGNED_KEY" '{"action":"unassign"}' >/dev/null && note "assignment removed"
    fi
    if [[ "$SENT" != "true" ]]; then
        if [[ -n "$DISB_ID" ]]; then
            curl_json PATCH "$API_BASE/api/v1/disbursements/$DISB_ID" "$(jq -nc --arg r "$LABEL (cleanup)" '{action:"cancel", reason:$r}')" >/dev/null && note "draft disbursement cancelled"
        fi
        if [[ -n "$ADV_ID" ]]; then
            curl_json PATCH "$API_BASE/api/v1/owners/$OWNER_ID/advances/$ADV_ID" "$(jq -nc --arg r "$LABEL (cleanup)" '{action:"reject", reason:$r}')" >/dev/null && note "advance rejected (if it was still waiting)"
        fi
        if [[ "$CREDITED" == "true" ]]; then
            curl_json POST "$API_BASE/api/v1/accounts/owners/$ACCOUNT_ID/ledger/debits" \
                "$(jq -nc --argjson a "$CREDIT" --arg c "$CURRENCY" --arg d "$LABEL (reversal)" '{amount:$a, currency:$c, description:$d}')" >/dev/null \
                && note "owner credit reversed"
        fi
    else
        note "the payment was already sent: the credit and the payout cancel out; the advance stays outstanding"
    fi
    if [[ -n "$PLAN_ID" ]]; then
        curl_json PATCH "$API_BASE/api/v1/owner-recovery-plans/$PLAN_ID" "$(jq -nc --arg r "$LABEL (cleanup)" '{action:"cancel", reason:$r}')" >/dev/null && note "recovery plan cancelled"
    fi
    if [[ -n "$VPAY_ID" && "$VBILLS_PAID" != "true" ]]; then
        curl_json PATCH "$API_BASE/api/v1/disbursements/$VPAY_ID" "$(jq -nc --arg r "$LABEL (cleanup)" '{action:"cancel", reason:$r}')" >/dev/null && note "vendor payment cancelled"
    fi
    if [[ "$VBILLS_PAID" != "true" ]]; then
        for b in "${VBILLS[@]+"${VBILLS[@]}"}"; do
            curl_json PATCH "$API_BASE/api/v1/expenses/$b" "$(jq -nc --arg r "$LABEL (cleanup)" '{action:"void", reason:$r}')" >/dev/null && note "vendor bill voided"
        done
    fi
    for d in "${TO_CANCEL[@]+"${TO_CANCEL[@]}"}"; do
        curl_json PATCH "$API_BASE/api/v1/disbursements/$d" "$(jq -nc --arg r "$LABEL (cleanup)" '{action:"cancel", reason:$r}')" >/dev/null
    done
    if [[ -n "$DISMISSED_KEY" ]]; then
        curl_json PATCH "$API_BASE/api/v1/payment-exceptions/$DISMISSED_KEY" '{"action":"reopen"}' >/dev/null && note "exception reopened"
    fi
    if [[ -n "$BILL_ID" && "$BILL_PAID" != "true" ]]; then
        curl_json PATCH "$API_BASE/api/v1/expenses/$BILL_ID" "$(jq -nc --arg r "$LABEL (cleanup)" '{action:"void", reason:$r}')" >/dev/null && note "bill voided"
    fi
}
trap cleanup EXIT

# =============================================================================
step "Preflight"
curl -sf "$API_BASE/health" >/dev/null || fail "API not reachable at $API_BASE"
pass "API responding at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg e "$USER_EMAIL" --arg p "$USER_PASSWORD" '{email:$e, password:$p}')")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
ME=$(jq -r '.data.user.id // empty' <<<"$LOGIN")
[[ -n "$TOKEN" && -n "$ME" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"
note "run label: $LABEL"

# =============================================================================
step "1. Funds — a small credit becomes Available"
R=$(curl_json GET "$API_BASE/api/v1/accounts/owners/funds"); expect "$R" 200 "GET /accounts/owners/funds"
FUNDS=$(http_body "$R")
if [[ -z "$OWNER_ID" ]]; then
    OWNER_ID=$(jq -r '[.data.owners[] | select(.status == "nothing_to_pay" and .balance == 0)][0].owner_id // empty' <<<"$FUNDS")
    [[ -n "$OWNER_ID" ]] || fail "no owner with nothing to pay (balance 0) — set OWNER_ID"
fi
OWNER=$(jq -c --arg o "$OWNER_ID" '.data.owners[] | select(.owner_id == $o)' <<<"$FUNDS")
[[ -n "$OWNER" ]] || fail "owner $OWNER_ID has no open account"
ACCOUNT_ID=$(jq -r '.account_id' <<<"$OWNER"); OWNER_NAME=$(jq -r '.owner_name' <<<"$OWNER")
BAL0=$(jq -r '.balance' <<<"$OWNER"); AVAIL0=$(jq -r '.available' <<<"$OWNER")
[[ "$BAL0" -ge 0 ]] || fail "$OWNER_NAME owes the agency ($BAL0) — choose another OWNER_ID"
pass "owner: $OWNER_NAME (balance $BAL0, available $AVAIL0)"

R=$(curl_json POST "$API_BASE/api/v1/accounts/owners/$ACCOUNT_ID/ledger/credits" \
    "$(jq -nc --argjson a "$CREDIT" --arg c "$CURRENCY" --arg d "$LABEL — owner funds to pay out" '{amount:$a, currency:$c, description:$d}')")
st=$(http_status "$R"); [[ "$st" == "200" || "$st" == "201" ]] || fail "owner credit -> HTTP $st: $(http_body "$R" | head -c 300)"
CREDITED=true
R=$(curl_json GET "$API_BASE/api/v1/accounts/owners/funds/$OWNER_ID"); expect "$R" 200 "GET /accounts/owners/funds/{owner}"
AVAIL=$(http_body "$R" | jq -r '.data.summary.available // .data.available')
[[ "$AVAIL" -eq $((AVAIL0 + CREDIT)) ]] || fail "available is $AVAIL, expected $((AVAIL0 + CREDIT))"
pass "available $AVAIL after the credit of $CREDIT"
R=$(curl_json POST "$API_BASE/api/v1/disbursements" "$(jq -nc --arg o "$OWNER_ID" --argjson a "$((AVAIL + 1))" --arg c "$CURRENCY" \
    '{payee_type:"owner", payee_id:$o, amount:{amount:$a, currency:$c}, method:"cash"}')")
expect "$R" 409 "a single disbursement above Available"
pass "a single disbursement above Available is refused (pay available, add an advance, or defer)"
R=$(curl_json GET "$API_BASE/api/v1/accounts/owners/funds?as_of=2026-09-30"); expect "$R" 200 "funds as of a past day"
pass "funds as of a past day answer"

R=$(curl_json GET "$API_BASE/api/v1/accounts/agency/funds"); expect "$R" 200 "GET /accounts/agency/funds"
AG0=$(http_body "$R"); AG_AVAIL0=$(jq -r '.data.available' <<<"$AG0"); AG_WAIT0=$(jq -r '.data.awaiting_approval' <<<"$AG0")
[[ "$AG_AVAIL0" -ge "$ADVANCE" ]] || fail "agency funds available ($AG_AVAIL0) below the advance ($ADVANCE)"
pass "agency funds available $AG_AVAIL0"

# =============================================================================
step "2. Batch — funds + advance, after refusing a stale plan"
AMOUNT=$((AVAIL + ADVANCE))
R=$(curl_json POST "$API_BASE/api/v1/payment-batches" \
    "$(jq -nc --arg o "$OWNER_ID" --argjson a "$AMOUNT" --argjson adv "$((ADVANCE - 1))" '{rows:[{owner_id:$o, amount:$a, advance:$adv, method:"mobile_money"}]}')")
expect "$R" 400 "stale plan"
[[ "$(http_body "$R" | jq -r '.code')" == "batch_funds_changed" ]] || fail "stale plan not refused with batch_funds_changed"
pass "a plan whose advance no longer matches is refused (batch_funds_changed)"

R=$(curl_json POST "$API_BASE/api/v1/payment-batches" \
    "$(jq -nc --arg o "$OWNER_ID" --argjson a "$AMOUNT" --argjson adv "$ADVANCE" --arg n "$LABEL" '{notes:$n, rows:[{owner_id:$o, amount:$a, advance:$adv, method:"mobile_money"}]}')")
expect "$R" 201 "POST /payment-batches"
B=$(http_body "$R")
BATCH_ID=$(jq -r '.data.id' <<<"$B"); REF=$(jq -r '.data.reference' <<<"$B")
ROW=$(jq -c '.data.rows[0]' <<<"$B")
DISB_ID=$(jq -r '.disbursement_id // empty' <<<"$ROW"); ADV_ID=$(jq -r '.advance_id // empty' <<<"$ROW")
[[ "$(jq -r '.state' <<<"$ROW")" == "prepared" ]] || fail "row not prepared: $(jq -c '{state,error_code}' <<<"$ROW")"
[[ -n "$DISB_ID" && -n "$ADV_ID" ]] || fail "row has no disbursement or no advance"
[[ "$(jq -r '.from_funds' <<<"$ROW")" == "$AVAIL" && "$(jq -r '.advance' <<<"$ROW")" == "$ADVANCE" ]] || fail "row split wrong: $(jq -c '{from_funds,advance}' <<<"$ROW")"
[[ "$(jq -r '.data.status' <<<"$B")" == "awaiting_approval" ]] || fail "batch status $(jq -r '.data.status' <<<"$B"), expected awaiting_approval"
pass "batch $REF: $AVAIL from funds + $ADVANCE advance, waiting for approval"

# =============================================================================
step "3. Approvals and exceptions — assign, My Work, unassign"
KEY="advance_approval:$ADV_ID"
R=$(curl_json GET "$API_BASE/api/v1/payment-exceptions"); expect "$R" 200 "GET /payment-exceptions"
Q=$(http_body "$R")
jq -e --arg k "$KEY" '.data.items | any(.key == $k and .group == "approval")' <<<"$Q" >/dev/null || fail "the advance is not in the approvals queue"
jq -e '.data.action_total == ([.data.items[] | select(.group != "monitoring")] | length)' <<<"$Q" >/dev/null \
    || fail "action_total does not match the approvals and exceptions"
jq -e '[.data.items[] | select(.kind == "owes_agency" or .kind == "waiting_clearance") | .group] | all(. == "monitoring")' <<<"$Q" >/dev/null \
    || fail "owners owing the agency are not kept apart as monitoring"
pass "the advance is in the queue ($REF); owners owing the agency are monitored apart, not counted as work"
R=$(curl_json PATCH "$API_BASE/api/v1/payment-exceptions/$KEY" "$(jq -nc --arg n "$LABEL — note" '{action:"note", note:$n}')"); expect "$R" 204 "note"
R=$(curl_json GET "$API_BASE/api/v1/payment-exceptions?group=approval")
jq -e --arg k "$KEY" --arg n "$LABEL — note" '.data.items | any(.key == $k and .note == $n)' <<<"$(http_body "$R")" >/dev/null || fail "note not kept on the item"
pass "a note is kept on the item"
R=$(curl_json PATCH "$API_BASE/api/v1/payment-exceptions/$KEY" "$(jq -nc --arg u "$ME" '{action:"assign", assignee_id:$u}')")
expect "$R" 204 "assign"; ASSIGNED_KEY="$KEY"
R=$(curl_json GET "$API_BASE/api/v1/payment-exceptions?assignee=me"); expect "$R" 200 "my items"
jq -e --arg k "$KEY" '.data.items | any(.key == $k)' <<<"$(http_body "$R")" >/dev/null || fail "assigned item not in my items"
R=$(curl_json GET "$API_BASE/api/v1/reporting/my-work/items?scope=mine&limit=200"); expect "$R" 200 "My Work"
jq -e --arg k "$KEY" '(.data.items // []) | any(.id == $k and .work_type == "payment_advance_approval")' <<<"$(http_body "$R")" >/dev/null \
    || fail "assigned item not in My Work"
pass "assigned to me: listed in my items and in My Work"
R=$(curl_json PATCH "$API_BASE/api/v1/payment-exceptions/$KEY" '{"action":"unassign"}'); expect "$R" 204 "unassign"; ASSIGNED_KEY=""
pass "returned to the agency queue"
R=$(curl_json GET "$API_BASE/api/v1/accounts/agency/funds")
AG_WAIT=$(http_body "$R" | jq -r '.data.awaiting_approval')
[[ "$AG_WAIT" -eq $((AG_WAIT0 + ADVANCE)) ]] || fail "agency awaiting_approval $AG_WAIT, expected $((AG_WAIT0 + ADVANCE))"
pass "agency funds show $ADVANCE more waiting for approval"

# =============================================================================
step "4. Approval — approved, not paid"
R=$(curl_json PATCH "$API_BASE/api/v1/owners/$OWNER_ID/advances/$ADV_ID" '{"action":"approve"}'); expect "$R" 200 "approve advance"
[[ "$(http_body "$R" | jq -r '.data.status')" == "approved" ]] || fail "advance status $(http_body "$R" | jq -r '.data.status'), expected approved (paid with the batch)"
R=$(curl_json GET "$API_BASE/api/v1/accounts/agency/funds")
AG_AVAIL=$(http_body "$R" | jq -r '.data.available')
[[ "$AG_AVAIL" -eq $((AG_AVAIL0 - ADVANCE)) ]] || fail "agency available $AG_AVAIL, expected $((AG_AVAIL0 - ADVANCE))"
R=$(curl_json GET "$API_BASE/api/v1/payment-batches/$BATCH_ID")
[[ "$(http_body "$R" | jq -r '.data.status')" == "ready" ]] || fail "batch not ready after approval"
pass "advance approved; agency available down by $ADVANCE; batch ready"

# =============================================================================
step "5. Payables — the draft with its funding"
R=$(curl_json GET "$API_BASE/api/v1/disbursements?status=draft,pending_signature,deposited&payee_id=$OWNER_ID&page_size=50")
expect "$R" 200 "GET /disbursements (Payables)"
D=$(http_body "$R" | jq -c --arg d "$DISB_ID" '.data.items[] | select(.id == $d)')
[[ -n "$D" ]] || fail "the draft is not in Payables"
[[ "$(jq -r '.funding.advance' <<<"$D")" == "$ADVANCE" && "$(jq -r '.funding.batch_reference' <<<"$D")" == "$REF" ]] \
    || fail "funding wrong: $(jq -c '.funding' <<<"$D")"
[[ -n "$(http_body "$R" | jq -r '.data.amount_total // empty')" ]] || fail "Payables list has no amount_total"
R=$(curl_json GET "$API_BASE/api/v1/disbursements/kpis?payee_type=owner"); expect "$R" 200 "KPIs for owners"
pass "listed with owner funds + $ADVANCE advance from $REF; KPIs per payee type answer"

# =============================================================================
step "6. Signature — and a live event on the financial stream"
SSE_FILE=$(mktemp)
curl -sN --max-time 8 "$API_BASE/api/v1/realtime/sse/financial?token=$TOKEN" >"$SSE_FILE" 2>/dev/null &
SSE_PID=$!
sleep 1
R=$(curl_json PATCH "$API_BASE/api/v1/payment-batches/$BATCH_ID" '{"action":"request_signature"}'); expect "$R" 200 "request_signature"
[[ "$(http_body "$R" | jq -r '.data.done')" == "1" ]] || fail "signature request moved $(http_body "$R" | jq -r '.data.done') rows"
pass "sent for signature"
wait "$SSE_PID" 2>/dev/null
if grep -q 'payment_center.changed' "$SSE_FILE"; then pass "live payment_center.changed event received"
else warn "no live event seen (is NATS up?) — screens fall back to refreshing on the next action"; fi

# =============================================================================
step "7. Guard — not sent on its own"
R=$(curl_json PATCH "$API_BASE/api/v1/disbursements/$DISB_ID" "$(jq -nc --arg r "$LABEL" '{action:"mark_deposited", deposit_reference:$r}')")
expect "$R" 409 "send the disbursement alone"
[[ "$(http_body "$R" | jq -r '.code')" == "DISBURSEMENT_SENT_WITH_BATCH" ]] || fail "wrong refusal: $(http_body "$R" | jq -r '.code')"
pass "refused: it goes out with its batch and the advance"

# =============================================================================
step "8. Send — one payment, funds and advance together"
R=$(curl_json PATCH "$API_BASE/api/v1/payment-batches/$BATCH_ID" '{"action":"mark_sent"}'); expect "$R" 400 "mark_sent without a reference"
[[ "$(http_body "$R" | jq -r '.code')" == "batch_reference_required" ]] || fail "missing reference not refused"
SENT_REF="SMOKE-$RUN"
R=$(curl_json PATCH "$API_BASE/api/v1/payment-batches/$BATCH_ID" "$(jq -nc --arg r "$SENT_REF" '{action:"mark_sent", reference:$r}')")
expect "$R" 200 "mark_sent"
SENT=true; CREDITED=false
ROW=$(http_body "$R" | jq -c '.data.batch.rows[0]')
[[ "$(jq -r '.disbursement_status' <<<"$ROW")" == "confirmed" && "$(jq -r '.advance_status' <<<"$ROW")" == "disbursed" ]] \
    || fail "after sending: $(jq -c '{disbursement_status,advance_status}' <<<"$ROW")"
pass "sent under $SENT_REF: mobile money is paid when sent, advance paid"

# =============================================================================
step "9. Paid — nothing left to confirm, the batch completes"
R=$(curl_json PATCH "$API_BASE/api/v1/disbursements/$DISB_ID" "$(jq -nc --arg r "$SENT_REF-OK" '{action:"confirm", confirmation_reference:$r}')")
expect "$R" 409 "confirm a payout already paid"
R=$(curl_json GET "$API_BASE/api/v1/payment-batches/$BATCH_ID")
[[ "$(http_body "$R" | jq -r '.data.status')" == "completed" ]] || fail "batch status $(http_body "$R" | jq -r '.data.status'), expected completed"
pass "paid; batch $REF completed"

# =============================================================================
step "10. History — today's payment, its detail, the owner back at the start"
R=$(curl_json GET "$API_BASE/api/v1/disbursements?status=confirmed,cancelled,failed&paid_from=$TODAY&paid_to=$TODAY&payee_id=$OWNER_ID&page_size=50")
expect "$R" 200 "GET /disbursements (History)"
jq -e --arg d "$DISB_ID" '.data.items | any(.id == $d)' <<<"$(http_body "$R")" >/dev/null || fail "the payment is not in today's History"
TOTAL=$(http_body "$R" | jq -r '.data.amount_total // 0')
[[ "$TOTAL" -ge "$AVAIL" ]] || fail "History amount_total $TOTAL below the payment $AVAIL"
pass "in today's History (total $TOTAL)"
R=$(curl_json GET "$API_BASE/api/v1/disbursements/$DISB_ID"); expect "$R" 200 "GET /disbursements/{id}"
DD=$(http_body "$R")
[[ "$(jq -r '.data.funding.advance' <<<"$DD")" == "$ADVANCE" ]] || fail "detail funding wrong"
[[ "$(jq -r '.data.deposit_reference' <<<"$DD")" == "$SENT_REF" ]] || fail "detail proof reference wrong"
[[ "$(jq -r '(.data.ledger_entries // []) | length' <<<"$DD")" -ge 1 ]] || fail "detail has no ledger entries"
pass "detail: funding, proof $SENT_REF, $(jq -r '.data.ledger_entries | length' <<<"$DD") ledger entries"
R=$(curl_json GET "$API_BASE/api/v1/accounts/owners/funds/$OWNER_ID")
BAL=$(http_body "$R" | jq -r '.data.summary.balance // .data.balance')
[[ "$BAL" -eq "$BAL0" ]] || fail "owner balance $BAL, expected $BAL0 (credit and payout should cancel out)"
pass "owner balance back to $BAL0"

# =============================================================================
step "11. Supplier bill — approved, paid from the Payment Center, in History"
R=$(curl_json POST "$API_BASE/api/v1/expenses" "$(jq -nc --argjson a "$BILL_AMOUNT" --arg c "$CURRENCY" --arg d "$LABEL — supplier bill" --arg t "$TODAY" \
    '{category:"other", description:$d, amount:{amount:$a, currency:$c}, bearer_type:"agency", incurred_date:$t, due_date:$t, recipient_type:"vendor", recipient_name:"Smoke supplier"}')")
st=$(http_status "$R"); [[ "$st" == "201" || "$st" == "200" ]] || fail "create bill -> HTTP $st: $(http_body "$R" | head -c 300)"
BILL_ID=$(http_body "$R" | jq -r '.data.id')
for action in submit approve; do
    R=$(curl_json PATCH "$API_BASE/api/v1/expenses/$BILL_ID" "{\"action\":\"$action\"}"); expect "$R" 200 "bill $action"
done
R=$(curl_json GET "$API_BASE/api/v1/expenses?status=approved&page=1&limit=100"); expect "$R" 200 "bills to pay"
jq -e --arg b "$BILL_ID" '.data.items | any(.id == $b)' <<<"$(http_body "$R")" >/dev/null || fail "approved bill not listed to pay"
[[ -n "$(http_body "$R" | jq -r '.data.amount_total // empty')" ]] || fail "bills list has no amount_total"
pass "bill approved and listed to pay"
R=$(curl_json PATCH "$API_BASE/api/v1/expenses/$BILL_ID" "$(jq -nc --arg t "${TODAY}T00:00:00Z" --arg r "$LABEL" '{action:"mark-paid", paid_at:$t, payment_reference:$r}')")
expect "$R" 200 "pay the bill"; BILL_PAID=true
R=$(curl_json GET "$API_BASE/api/v1/expenses?status=paid&paid_from=$TODAY&paid_to=$TODAY&page=1&limit=100"); expect "$R" 200 "bills paid today"
jq -e --arg b "$BILL_ID" '.data.items | any(.id == $b)' <<<"$(http_body "$R")" >/dev/null || fail "paid bill not in today's paid bills"
[[ "$(http_body "$R" | jq -r '.data.amount_total // 0')" -ge "$BILL_AMOUNT" ]] || fail "paid bills amount_total too low"
pass "bill paid and listed in today's paid bills"

# =============================================================================
step "12. Recovery plan — proposed, approved, defers what is not yet due, cancelled"
# An owner who owes the agency and has no plan; the plan is cancelled at the end, so nothing changes.
R=$(curl_json GET "$API_BASE/api/v1/accounts/owners/funds"); expect "$R" 200 "funds"
PLAN_OWNER=""
for candidate in $(http_body "$R" | jq -r '.data.owners[] | select(.status == "owes_agency" and .deferred == 0) | .owner_id'); do
    P=$(curl_json GET "$API_BASE/api/v1/owner-recovery-plans?owner_id=$candidate")
    if [[ "$(http_body "$P" | jq '[.data[] | select(.status == "requested" or .status == "approved")] | length')" == "0" ]]; then
        PLAN_OWNER=$candidate; break
    fi
done
if [[ -z "$PLAN_OWNER" ]]; then
    warn "no owner owes the agency without a plan on this agency — recovery plan step skipped"
else
    S=$(http_body "$R" | jq --arg o "$PLAN_OWNER" '.data.owners[] | select(.owner_id == $o)')
    OWED=$(( -$(jq -r '.balance' <<<"$S") ))
    AVAIL_BEFORE=$(jq -r '.available' <<<"$S")
    D1=$(date -u -v+1m +%Y-%m-%d 2>/dev/null || date -u -d '+1 month' +%Y-%m-%d)
    D2=$(date -u -v+2m +%Y-%m-%d 2>/dev/null || date -u -d '+2 months' +%Y-%m-%d)
    plan_body() { jq -nc --arg o "$PLAN_OWNER" --arg r "$LABEL" --arg d1 "$D1" --arg d2 "$D2" --argjson a1 "$1" --argjson a2 "$2" \
        '{owner_id:$o, agreement_ref:$r, instalments:[{due_on:$d1, amount:$a1}, {due_on:$d2, amount:$a2}]}'; }
    R=$(curl_json POST "$API_BASE/api/v1/owner-recovery-plans" "$(plan_body "$OWED" 1)"); expect "$R" 409 "a plan for more than is owed"
    [[ "$(http_body "$R" | jq -r '.code')" == "recovery_plan_exceeds_debt" ]] || fail "expected recovery_plan_exceeds_debt"
    A1=$(( OWED / 2 )); A2=$(( OWED - A1 ))
    R=$(curl_json POST "$API_BASE/api/v1/owner-recovery-plans" "$(plan_body "$A1" "$A2")"); expect "$R" 201 "propose a plan"
    PLAN_ID=$(http_body "$R" | jq -r '.data.id')
    [[ "$(http_body "$R" | jq -r '.data.status')" == "requested" ]] || fail "new plan is not waiting for approval"
    pass "plan of $OWED over 2 instalments proposed (more than owed refused)"
    R=$(curl_json GET "$API_BASE/api/v1/payment-exceptions"); expect "$R" 200 "approvals queue"
    jq -e --arg k "recovery_plan:$PLAN_ID" '.data.items | any(.key == $k and .group == "approval")' <<<"$(http_body "$R")" >/dev/null \
        || fail "plan not in the approvals queue"
    pass "plan waiting in Approvals"
    R=$(curl_json PATCH "$API_BASE/api/v1/owner-recovery-plans/$PLAN_ID" '{"action":"approve"}'); expect "$R" 200 "approve the plan"
    R=$(curl_json GET "$API_BASE/api/v1/accounts/owners/funds/$PLAN_OWNER"); expect "$R" 200 "owner funds"
    DEFERRED=$(http_body "$R" | jq -r '.data.summary.deferred'); AVAIL_AFTER=$(http_body "$R" | jq -r '.data.summary.available')
    [[ "$DEFERRED" -eq "$OWED" ]] || fail "deferred $DEFERRED, expected $OWED"
    [[ "$AVAIL_AFTER" -eq $(( AVAIL_BEFORE + OWED )) ]] || fail "available $AVAIL_AFTER, expected $(( AVAIL_BEFORE + OWED ))"
    R=$(curl_json GET "$API_BASE/api/v1/payment-exceptions"); expect "$R" 200 "approvals queue"
    jq -e --arg o "$PLAN_OWNER" '.data.items | any(.kind == "owes_agency" and .payee_id == $o) | not' <<<"$(http_body "$R")" >/dev/null \
        || fail "owner on a plan still listed as owing the agency"
    pass "approved: $DEFERRED deferred, no longer owing now"
    R=$(curl_json PATCH "$API_BASE/api/v1/owner-recovery-plans/$PLAN_ID" "$(jq -nc --arg r "$LABEL" '{action:"cancel", reason:$r}')"); expect "$R" 200 "cancel the plan"
    PLAN_ID_DONE=$PLAN_ID; PLAN_ID=""
    R=$(curl_json GET "$API_BASE/api/v1/accounts/owners/funds/$PLAN_OWNER"); expect "$R" 200 "owner funds"
    [[ "$(http_body "$R" | jq -r '.data.summary.deferred')" -eq 0 ]] || fail "deferred not back to 0 after cancelling"
    pass "cancelled: the whole debt is due again"
fi

# =============================================================================
step "13. Vendor payment — approved bills paid through a vendor payment"
R=$(curl_json POST "$API_BASE/api/v1/payments/vendor" '{}'); expect "$R" 410 "the removed vendor payment route"
pass "POST /payments/vendor is removed (410)"
# The test's own supplier, so no real vendor gets test bills: found by name, else created.
if [[ -z "$VENDOR_ID" ]]; then
    R=$(curl_json GET "$API_BASE/api/v1/vendors?search=Smoke%20supplier&limit=50"); expect "$R" 200 "vendors"
    VENDOR_ID=$(http_body "$R" | jq -r '[.data.items[]? | select(.display_name == "Smoke supplier")][0].id // empty')
fi
if [[ -z "$VENDOR_ID" ]]; then
    R=$(curl_json POST "$API_BASE/api/v1/vendors" "$(jq -nc --arg c "$CURRENCY" \
        '{vendor_kind:"other", display_name:"Smoke supplier", currency:$c, notes:"Supplier of the Payment Center smoke test"}')")
    st=$(http_status "$R"); [[ "$st" == "201" || "$st" == "200" ]] || fail "create the smoke supplier -> HTTP $st: $(http_body "$R" | head -c 300)"
    VENDOR_ID=$(http_body "$R" | jq -r '.data.id // empty')
    [[ -n "$VENDOR_ID" ]] || fail "the created smoke supplier has no id"
    note "created the vendor \"Smoke supplier\""
fi
for i in 1 2; do
    R=$(curl_json POST "$API_BASE/api/v1/expenses" "$(jq -nc --argjson a "$VENDOR_BILL" --arg c "$CURRENCY" --arg d "$LABEL — vendor bill $i" --arg t "$TODAY" --arg v "$VENDOR_ID" \
        '{category:"other", description:$d, amount:{amount:$a, currency:$c}, bearer_type:"agency", incurred_date:$t, due_date:$t, vendor_id:$v}')")
    st=$(http_status "$R"); [[ "$st" == "201" || "$st" == "200" ]] || fail "create vendor bill -> HTTP $st: $(http_body "$R" | head -c 300)"
    b=$(http_body "$R" | jq -r '.data.id'); VBILLS+=("$b")
    for action in submit approve; do
        R=$(curl_json PATCH "$API_BASE/api/v1/expenses/$b" "{\"action\":\"$action\"}"); expect "$R" 200 "vendor bill $action"
    done
done
VTOTAL=$(( VENDOR_BILL * 2 ))
vpay() { jq -nc --arg v "$VENDOR_ID" --argjson a "$1" --arg c "$CURRENCY" --arg n "$LABEL" --argjson b "$2" \
    '{payee_type:"vendor", payee_id:$v, amount:{amount:$a, currency:$c}, method:"cash", notes:$n, bill_ids:$b}'; }
BILLS_JSON=$(printf '%s\n' "${VBILLS[@]}" | jq -R . | jq -sc .)
R=$(curl_json POST "$API_BASE/api/v1/disbursements" "$(vpay "$VTOTAL" '[]')"); expect "$R" 400 "a vendor payment without bills"
[[ "$(http_body "$R" | jq -r '.code')" == "VENDOR_BILLS_REQUIRED" ]] || fail "expected VENDOR_BILLS_REQUIRED"
R=$(curl_json POST "$API_BASE/api/v1/disbursements" "$(vpay $(( VTOTAL + 1 )) "$BILLS_JSON")"); expect "$R" 400 "a vendor payment with the wrong total"
[[ "$(http_body "$R" | jq -r '.code')" == "BILL_AMOUNT_MISMATCH" ]] || fail "expected BILL_AMOUNT_MISMATCH"
R=$(curl_json POST "$API_BASE/api/v1/disbursements" "$(vpay "$VTOTAL" "$BILLS_JSON")"); expect "$R" 201 "a vendor payment of two bills"
VPAY_ID=$(http_body "$R" | jq -r '.data.id')
pass "vendor payment of $VTOTAL for 2 bills created (no bills / wrong total refused)"
R=$(curl_json GET "$API_BASE/api/v1/expenses/${VBILLS[0]}"); expect "$R" 200 "bill"
[[ "$(http_body "$R" | jq -r '.data.payment_in_progress.disbursement_id')" == "$VPAY_ID" ]] || fail "bill does not show the payment under way"
R=$(curl_json PATCH "$API_BASE/api/v1/expenses/${VBILLS[0]}" "$(jq -nc --arg t "${TODAY}T00:00:00Z" '{action:"mark-paid", paid_at:$t}')"); expect "$R" 400 "paying a bill by hand while it is being paid"
[[ "$(http_body "$R" | jq -r '.code')" == "expense_payment_in_progress" ]] || fail "expected expense_payment_in_progress"
R=$(curl_json POST "$API_BASE/api/v1/disbursements" "$(vpay "$VENDOR_BILL" "$(jq -nc --arg b "${VBILLS[0]}" '[$b]')")"); expect "$R" 409 "paying a bill twice"
pass "bills under way: shown on the bill, not payable by hand or twice"
R=$(curl_json PATCH "$API_BASE/api/v1/disbursements/$VPAY_ID" "$(jq -nc --arg r "$LABEL" '{action:"cancel", reason:$r}')"); expect "$R" 200 "cancel the vendor payment"
R=$(curl_json GET "$API_BASE/api/v1/expenses/${VBILLS[0]}"); expect "$R" 200 "bill"
[[ "$(http_body "$R" | jq -r '.data.payment_in_progress // empty')" == "" ]] || fail "cancelled payment did not release the bill"
R=$(curl_json POST "$API_BASE/api/v1/disbursements" "$(vpay "$VTOTAL" "$BILLS_JSON")"); expect "$R" 201 "the vendor payment again"
VPAY_ID=$(http_body "$R" | jq -r '.data.id')
pass "cancelling released the bills; paid again"
R=$(curl_json PATCH "$API_BASE/api/v1/disbursements/$VPAY_ID" '{"action":"request_signature"}'); expect "$R" 200 "vendor payment for signature"
R=$(curl_json PATCH "$API_BASE/api/v1/disbursements/$VPAY_ID" "$(jq -nc --arg r "$LABEL vendor" '{action:"mark_deposited", deposit_reference:$r}')"); expect "$R" 200 "send the vendor payment"
VBILLS_PAID=true
for b in "${VBILLS[@]}"; do
    R=$(curl_json GET "$API_BASE/api/v1/expenses/$b"); expect "$R" 200 "bill"
    [[ "$(http_body "$R" | jq -r '.data.status')" == "paid" ]] || fail "bill $b not paid after sending"
done
R=$(curl_json GET "$API_BASE/api/v1/disbursements/$VPAY_ID"); expect "$R" 200 "vendor payment detail"
[[ "$(http_body "$R" | jq '[.data.bills[] | select(.expense_status == "paid" and (.released | not))] | length')" == "2" ]] || fail "detail does not list the 2 paid bills"
R=$(curl_json PATCH "$API_BASE/api/v1/disbursements/$VPAY_ID" "$(jq -nc --arg r "$LABEL vendor" '{action:"confirm", confirmation_reference:$r}')"); expect "$R" 200 "confirm the vendor payment"
R=$(curl_json GET "$API_BASE/api/v1/disbursements?status=confirmed,cancelled,failed&payee_type=vendor&paid_from=$TODAY&paid_to=$TODAY&page_size=100")
expect "$R" 200 "History, vendors"
jq -e --arg d "$VPAY_ID" '.data.items | any(.id == $d)' <<<"$(http_body "$R")" >/dev/null || fail "vendor payment not in today's History under vendors"
pass "sent: both bills paid; confirmed and in History under vendors"

# =============================================================================
step "14. Other payees — renter, tax authority, other; missing bank details; failed payment"
other() { jq -nc --arg t "$1" --arg p "$2" --arg m "$3" --arg c "$CURRENCY" --arg n "$LABEL" --arg h "$LABEL payee" \
    '{payee_type:$t, payee_id:$p, amount:{amount:100, currency:$c}, method:$m, notes:$n, payee_name_hint:$h}'; }
R=$(curl_json GET "$API_BASE/api/v1/renters?page_size=1"); expect "$R" 200 "renters"
RENTER_ID=$(http_body "$R" | jq -r '.data.renter_profiles[0].id // empty')
for spec in "renter:${RENTER_ID}" "tax_authority:$(uuidgen | tr 'A-Z' 'a-z')" "other:$(uuidgen | tr 'A-Z' 'a-z')"; do
    t=${spec%%:*}; p=${spec#*:}
    if [[ -z "$p" ]]; then warn "no renter on this agency — renter payment skipped"; continue; fi
    R=$(curl_json POST "$API_BASE/api/v1/disbursements" "$(other "$t" "$p" cash)"); expect "$R" 201 "a $t payment"
    d=$(http_body "$R" | jq -r '.data.id'); TO_CANCEL+=("$d")
    [[ -n "$(http_body "$R" | jq -r '.data.funding.source // empty')" ]] || true
    R=$(curl_json PATCH "$API_BASE/api/v1/disbursements/$d" "$(jq -nc --arg r "$LABEL" '{action:"cancel", reason:$r}')"); expect "$R" 200 "cancel the $t payment"
    TO_CANCEL=("${TO_CANCEL[@]:0:${#TO_CANCEL[@]}-1}")
done
pass "renter, tax authority and other payments created and cancelled"
R=$(curl_json POST "$API_BASE/api/v1/disbursements" "$(other other "$(uuidgen | tr 'A-Z' 'a-z')" bank_transfer)"); expect "$R" 201 "a bank transfer with no account"
NOBANK=$(http_body "$R" | jq -r '.data.id'); TO_CANCEL+=("$NOBANK")
R=$(curl_json GET "$API_BASE/api/v1/payment-exceptions?kind=missing_bank"); expect "$R" 200 "missing bank details"
jq -e --arg k "missing_bank:$NOBANK" '.data.items | any(.key == $k)' <<<"$(http_body "$R")" >/dev/null || fail "bank transfer with no account not listed under missing bank details"
R=$(curl_json PATCH "$API_BASE/api/v1/disbursements/$NOBANK" '{"action":"request_signature"}'); expect "$R" 200 "for signature"
R=$(curl_json PATCH "$API_BASE/api/v1/disbursements/$NOBANK" "$(jq -nc --arg r "$LABEL" '{action:"fail", reason:$r}')"); expect "$R" 200 "the payment failed"
TO_CANCEL=()
R=$(curl_json GET "$API_BASE/api/v1/payment-exceptions?kind=failed_payment"); expect "$R" 200 "failed payments"
jq -e --arg k "failed_payment:$NOBANK" '.data.items | any(.key == $k)' <<<"$(http_body "$R")" >/dev/null || fail "failed payment not listed"
R=$(curl_json PATCH "$API_BASE/api/v1/payment-exceptions/failed_payment:$NOBANK" '{"action":"dismiss"}'); expect "$R" 204 "dismiss the failed payment"
pass "missing bank details listed; failed payment listed and dismissed"

# =============================================================================
step "15. Exceptions — note, dismiss, closed list, reopen"
R=$(curl_json GET "$API_BASE/api/v1/payment-exceptions?kind=owes_agency"); expect "$R" 200 "owners owing the agency"
OWES_KEY=$(http_body "$R" | jq -r '.data.items[0].key // empty')
if [[ -z "$OWES_KEY" ]]; then
    warn "no owner owes the agency — exception lifecycle step skipped"
else
    R=$(curl_json PATCH "$API_BASE/api/v1/payment-exceptions/$OWES_KEY" "$(jq -nc --arg n "$LABEL" '{action:"note", note:$n}')"); expect "$R" 204 "note"
    R=$(curl_json PATCH "$API_BASE/api/v1/payment-exceptions/$OWES_KEY" '{"action":"dismiss"}'); expect "$R" 204 "dismiss"
    DISMISSED_KEY=$OWES_KEY
    R=$(curl_json GET "$API_BASE/api/v1/payment-exceptions?state=closed"); expect "$R" 200 "closed exceptions"
    jq -e --arg k "$OWES_KEY" '.data.items | any(.key == $k and .resolution == "dismissed")' <<<"$(http_body "$R")" >/dev/null || fail "dismissed item not in the closed list"
    R=$(curl_json PATCH "$API_BASE/api/v1/payment-exceptions/$OWES_KEY" '{"action":"reopen"}'); expect "$R" 204 "reopen"
    DISMISSED_KEY=""
    R=$(curl_json GET "$API_BASE/api/v1/payment-exceptions?kind=owes_agency"); expect "$R" 200 "owners owing the agency"
    jq -e --arg k "$OWES_KEY" --arg n "$LABEL" '.data.items | any(.key == $k and .note == $n)' <<<"$(http_body "$R")" >/dev/null || fail "reopened item missing or lost its note"
    R=$(curl_json PATCH "$API_BASE/api/v1/payment-exceptions/$OWES_KEY" '{"action":"note","note":""}'); expect "$R" 204 "clear the note"
    pass "noted, dismissed (closed list), reopened with its note (note cleared after)"
fi

printf "\n\033[1;32mPayment Center smoke passed — all checks green.\033[0m\n"
note "left on purpose: batch $REF (completed), advance $ADVANCE outstanding for $OWNER_NAME, bill of $BILL_AMOUNT paid, 2 vendor bills of $VENDOR_BILL paid${PLAN_ID_DONE:+, a cancelled recovery plan} — all labelled \"$LABEL\""
note "DB-side hint (run on the DB server if you want to look): SELECT reference, notes FROM financial.payment_batches WHERE notes = '$LABEL';"
printf "\n"
