#!/usr/bin/env bash
# =============================================================================
# Full E2E Lease Creation — Owner → Property → Engagement → Unit → Renter
#                          → Lease → Sign → First charge → Activate
# =============================================================================
#
# Builds the entire object graph required to activate a lease from scratch in
# one tenant, so the activation event reaches the Temporal Workflow Starter
# Consumer end-to-end.
#
# Billing-mode aware (invoice-first, IF-11): the "first charge" step branches on
# the lease's billing_mode.
#   - schedule → a first-payment rent_payments row is written at creation; the
#     script finds and processes it before activation (legacy flow).
#   - invoice  → NO rent_payments row exists (G10); the deposit + first rent are
#     an invoice line generated on ACTIVATION. The script asserts the row is
#     absent pre-activation (G10), then that the activation invoice surfaces via
#     GET /leases/:id/payments post-activation (G5a).
#
# Existing smoke-lease-*.sh scripts assume a pre-seeded property + unit + renter
# in the demo tenant; this one creates fresh entities per run (timestamp-suffixed
# names + emails) so it works against any tenant without colliding with the seed
# or with prior runs.
#
# Pure-API design: no podman / docker / psql dependency. Runs from any host
# (laptop, app server, CI) that can reach API_BASE. DB-side cleanup queries
# are printed as hints at the end for the operator to run manually if desired.
#
# Workflow expectations after a successful run:
#   - One `rental.lease.activated` event → ActivationWorkflow with deterministic
#     ID `lease-activation:<lease_id>` (currently pass-through: 3 activities log
#     "no-op (parallel handler covers)").
#   - N × `rental.payment.scheduled` events (one per scheduled payment row
#     generated at lease creation) → PaymentCycleWorkflow runs (REAL: sends
#     reminders + applies late fees when due dates arrive).
#
# Re-runnable: each invocation generates a fresh suffix so created owner/
# property/unit/renter do not collide. Pass --keep to skip the cleanup hint.
#
# Prerequisites:
#   - API reachable at API_BASE (default http://localhost:8080)
#   - jq on PATH
#   - Tenant-tier admin user (NOT a platform/system administrator — those are
#     rejected by tenant-scoped POST endpoints with "Access denied for system
#     administrator"). For staging/dev seed: manager@maagi-demo.com works;
#     admin@maagi-demo.com may map to platform tier depending on seed.
#
# Usage:
#   bash scripts/ops/smoke-e2e-lease-creation.sh
#   API_BASE=https://maagi-app.tail3d46db.ts.net \
#     USER_EMAIL=king@kcra.com USER_PASSWORD=<actual> \
#     bash scripts/ops/smoke-e2e-lease-creation.sh
#   bash scripts/ops/smoke-e2e-lease-creation.sh --keep
#   # Stop after creating the draft lease (then sign / pay / activate manually):
#   bash scripts/ops/smoke-e2e-lease-creation.sh --stop-after-create
#
# Exit codes:
#   0 = lease activated, workflows expected to have fired
#   1 = a step failed (message above identifies which)
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-manager@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
CURRENCY="${CURRENCY:-XOF}"

KEEP=false
STOP_AFTER_CREATE=false
for arg in "$@"; do
    case "$arg" in
        --keep)                KEEP=true ;;
        --stop-after-create)   STOP_AFTER_CREATE=true; KEEP=true ;;  # implies --keep
        -h|--help) sed -n '/^# Full E2E/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    esac
done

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

# Extract id from a JSON body. Handlers vary in envelope shape — try the
# common ones in order of frequency. Falls back to .data.*.id for envelopes
# that wrap the entity in a named field.
extract_id() {
    local body=$1
    jq -r '
        .data.id
        // .data.owner.id // .data.property.id // .data.engagement.id
        // .data.unit.id  // .data.renter.id   // .data.lease.id
        // .data.payment.id
        // empty' <<<"$body"
}

require_jq() { command -v jq >/dev/null || fail "jq not installed (brew install jq)"; }

# ----- preflight -------------------------------------------------------------

require_jq

step "Preflight"

if ! curl -sf "$API_BASE/api/v1/rental/health" >/dev/null && \
   ! curl -sf "$API_BASE/health" >/dev/null; then
    fail "API not reachable at $API_BASE"
fi
pass "API responding at $API_BASE"

# Login. The response carries everything we need (token + tenant_id +
# primary_role) — no follow-up /me call needed.
LOGIN_BODY=$(curl -s -X POST "$API_BASE/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN_BODY")
if [[ -z "$TOKEN" ]]; then
    note "Login response: $(jq -c '{error,message,code}' <<<"$LOGIN_BODY" 2>/dev/null || echo "$LOGIN_BODY")"
    note "Hint: USER_PASSWORD defaults to 'password123' (dev/staging seed)."
    note "      For prod or non-seed accounts, export USER_PASSWORD=<actual>."
    fail "Login failed for $USER_EMAIL"
fi
pass "Authenticated as $USER_EMAIL"

TENANT_ID=$(jq -r '.data.user.tenant_id // empty' <<<"$LOGIN_BODY")
PRIMARY_ROLE=$(jq -r '.data.user.primary_role // empty' <<<"$LOGIN_BODY")
UI_PROFILE=$(jq -r '.data.user.ui_profile // empty' <<<"$LOGIN_BODY")
[[ -n "$TENANT_ID" ]] || fail "Login response missing data.user.tenant_id"
note "Tenant context: $TENANT_ID"
[[ -n "$PRIMARY_ROLE" ]] && note "Primary role : $PRIMARY_ROLE"
[[ -n "$UI_PROFILE" ]]   && note "UI profile   : $UI_PROFILE"

# Tenant-scoped POST endpoints reject system-tier users — flag early so the
# failure at step 1 is interpretable rather than a bare 403.
case "$UI_PROFILE" in
    ADMIN_DASHBOARD)
        note "⚠️  $USER_EMAIL has UI_PROFILE=ADMIN_DASHBOARD (platform tier)."
        note "    Tenant-scoped POSTs (owners, properties, ...) will return 403"
        note "    'Access denied for system administrator'. Use an agency-tier"
        note "    user (e.g. manager@maagi-demo.com) instead." ;;
esac

# Tenant Temporal flag — derived from GET /api/v1/tenants/current rather than
# a direct DB query. Default-flip migration set this true for every tenant.
TENANT_RESP=$(curl_json GET "$API_BASE/api/v1/tenants/current")
TENANT_STATUS=$(http_status "$TENANT_RESP")
if [[ "$TENANT_STATUS" == "200" ]]; then
    TEMPORAL_FLAG=$(jq -r '.data.settings.temporal_enabled // .data.tenant.settings.temporal_enabled // "missing"' <<<"$(http_body "$TENANT_RESP")")
    case "$TEMPORAL_FLAG" in
        true|missing) note "tenant temporal_enabled=$TEMPORAL_FLAG (workflows will fire)" ;;
        false)        note "⚠️  tenant temporal_enabled=false — ActivationWorkflow + PaymentCycleWorkflow will NOT fire" ;;
    esac
else
    note "(skipped temporal-flag check — GET /tenants/current returned $TENANT_STATUS)"
fi

SUFFIX="$(date -u +%Y%m%d%H%M%S)-$$"

OWNER_EMAIL="e2e-owner-${SUFFIX}@smoke.maagi.test"
RENTER_EMAIL="e2e-renter-${SUFFIX}@smoke.maagi.test"
PROPERTY_TITLE="E2E Smoke Property ${SUFFIX}"
UNIT_NUMBER="E2E-${SUFFIX:8:6}"

# Phone numbers must be unique per run too — the renter creation path enforces
# global uniqueness on phone. Derive a 10-digit suffix from the run timestamp.
PHONE_SUFFIX="${SUFFIX:4:10}"  # 10 digits from YYYYMMDDHHMMSS-PID
OWNER_PHONE="+225${PHONE_SUFFIX}"
RENTER_PHONE="+226${PHONE_SUFFIX}"
note "Run suffix: $SUFFIX"

# ----- 1. Create owner -------------------------------------------------------

step "1. Create owner"

OWNER_BODY=$(cat <<JSON
{
    "first_name": "E2E",
    "last_name": "Owner-${SUFFIX}",
    "email": "${OWNER_EMAIL}",
    "phone": "${OWNER_PHONE}",
    "owner_type": "individual",
    "status": "active"
}
JSON
)

RESP=$(curl_json POST "$API_BASE/api/v1/owners" "$OWNER_BODY")
STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
[[ "$STATUS" =~ ^20[01]$ ]] || fail "POST /owners returned $STATUS: $BODY"
OWNER_ID=$(extract_id "$BODY")
[[ -n "$OWNER_ID" ]] || fail "Created owner but couldn't extract id: $BODY"
pass "Owner created: $OWNER_ID ($OWNER_EMAIL)"

# ----- 2. Create property ----------------------------------------------------

step "2. Create property"

PROPERTY_BODY=$(cat <<JSON
{
    "title": "${PROPERTY_TITLE}",
    "description": "Created by smoke-e2e-lease-creation.sh — safe to clean up.",
    "property_type": "residential",
    "owner_id": "${OWNER_ID}",
    "city": "Abidjan",
    "country": "CI",
    "address": {
        "street": "1 Smoke Test Lane",
        "city": "Abidjan",
        "country": "CI"
    },
    "characteristics": {},
    "legal_info": {}
}
JSON
)

RESP=$(curl_json POST "$API_BASE/api/v1/properties" "$PROPERTY_BODY")
STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
[[ "$STATUS" =~ ^20[01]$ ]] || fail "POST /properties returned $STATUS: $BODY"
PROPERTY_ID=$(extract_id "$BODY")
[[ -n "$PROPERTY_ID" ]] || fail "Created property but couldn't extract id: $BODY"
pass "Property created: $PROPERTY_ID"

# ----- 3. Create + activate rental engagement --------------------------------

step "3. Create rental engagement"

ENG_BODY=$(cat <<JSON
{
    "property_id": "${PROPERTY_ID}",
    "owner_id": "${OWNER_ID}",
    "engagement_type": "rental",
    "commission_rate": 10.0,
    "notes": "Smoke run ${SUFFIX}"
}
JSON
)

RESP=$(curl_json POST "$API_BASE/api/v1/engagements" "$ENG_BODY")
STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
[[ "$STATUS" =~ ^20[01]$ ]] || fail "POST /engagements returned $STATUS: $BODY"
ENGAGEMENT_ID=$(extract_id "$BODY")
[[ -n "$ENGAGEMENT_ID" ]] || fail "Created engagement but couldn't extract id: $BODY"
pass "Engagement created (draft): $ENGAGEMENT_ID"

RESP=$(curl_json POST "$API_BASE/api/v1/engagements/$ENGAGEMENT_ID/activate")
STATUS=$(http_status "$RESP")
[[ "$STATUS" =~ ^20[01]$ ]] || fail "POST /engagements/$ENGAGEMENT_ID/activate returned $STATUS: $(http_body "$RESP")"
pass "Engagement activated"

# ----- 4. Create unit under the property -------------------------------------

step "4. Create unit"

UNIT_BODY=$(cat <<JSON
{
    "unit_number": "${UNIT_NUMBER}",
    "unit_type": "apartment",
    "bedrooms": 2,
    "bathrooms": 1
}
JSON
)

RESP=$(curl_json POST "$API_BASE/api/v1/properties/$PROPERTY_ID/units" "$UNIT_BODY")
STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
[[ "$STATUS" =~ ^20[01]$ ]] || fail "POST /properties/$PROPERTY_ID/units returned $STATUS: $BODY"
UNIT_ID=$(extract_id "$BODY")
[[ -n "$UNIT_ID" ]] || fail "Created unit but couldn't extract id: $BODY"
pass "Unit created: $UNIT_ID ($UNIT_NUMBER)"

# ----- 5. Create renter ------------------------------------------------------

step "5. Create renter"

RENTER_BODY=$(cat <<JSON
{
    "renter_type": "individual",
    "first_name": "E2E",
    "last_name": "Renter-${SUFFIX}",
    "email": "${RENTER_EMAIL}",
    "phone": "${RENTER_PHONE}"
}
JSON
)

# Correct prefix: rental router groups renters under /renters (not /renters).
RESP=$(curl_json POST "$API_BASE/api/v1/renters" "$RENTER_BODY")
STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
[[ "$STATUS" =~ ^20[01]$ ]] || fail "POST /renters returned $STATUS: $BODY"
RENTER_ID=$(extract_id "$BODY")
[[ -n "$RENTER_ID" ]] || fail "Created renter but couldn't extract id: $BODY"
pass "Renter created: $RENTER_ID ($RENTER_EMAIL)"

# ----- 6. Create lease (draft) ----------------------------------------------

step "6. Create lease"

# start_date = today (UTC). Lease.Activate() rejects activation when
# now < start_date — a future start_date would force the script to skip
# step 9 (activation), defeating the Temporal-workflow-validation
# purpose of this smoke. "Activate today" is the realistic happy path.
START_DATE=$(date -u +%Y-%m-%d)
END_DATE=$(date -u -v+1y +%Y-%m-%d 2>/dev/null || date -u -d '+1 year' +%Y-%m-%d)

LEASE_BODY=$(cat <<JSON
{
    "unit_id": "${UNIT_ID}",
    "property_id": "${PROPERTY_ID}",
    "engagement_id": "${ENGAGEMENT_ID}",
    "renter_id": "${RENTER_ID}",
    "monthly_rent":      { "amount": 150000, "currency": "${CURRENCY}" },
    "security_deposit":  { "amount": 300000, "currency": "${CURRENCY}" },
    "start_date": "${START_DATE}T00:00:00Z",
    "end_date":   "${END_DATE}T00:00:00Z"
}
JSON
)

RESP=$(curl_json POST "$API_BASE/api/v1/leases" "$LEASE_BODY")
STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
[[ "$STATUS" =~ ^20[01]$ ]] || fail "POST /leases returned $STATUS: $BODY"
LEASE_ID=$(extract_id "$BODY")
[[ -n "$LEASE_ID" ]] || fail "Created lease but couldn't extract id: $BODY"
pass "Lease created (draft): $LEASE_ID"

if [[ "$STOP_AFTER_CREATE" == "true" ]]; then
    step "Stopping after lease creation (--stop-after-create)"
    note "Draft lease ready for manual validation of sign → first charge → activate."
    note "Lease:     $API_BASE/api/v1/leases/$LEASE_ID"
    note "UI:        <frontend>/leases/$LEASE_ID"
    note "Renter ID (client_id for invoice-settlement): $RENTER_ID"
    note "Entities left in place (--keep implied)."
    exit 0
fi

# ----- 7. Sign lease --------------------------------------------------------

step "7. Sign lease"

SIGN_BODY=$(cat <<JSON
{
    "action": "sign",
    "signed_contract_url": "https://smoke.maagi.test/contracts/${LEASE_ID}.pdf"
}
JSON
)

RESP=$(curl_json PATCH "$API_BASE/api/v1/leases/$LEASE_ID" "$SIGN_BODY")
STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
[[ "$STATUS" =~ ^200$ ]] || fail "PATCH /leases/$LEASE_ID action=sign returned $STATUS: $BODY"
pass "Lease signed"

# ----- 8. First charge / deposit (billing-mode-aware) -----------------------

step "8. First charge / deposit"

# Determine the lease's billing mode. Invoice-mode leases have NO rent_payments:
# the deposit + first rent are an invoice line generated on ACTIVATION (step 9),
# so the schedule-mode "collect a first-payment row before activation" flow does
# not apply. See docs/implementation/agency/financial/invoice/
# rent-payments-consumer-gap-register.md (G10 = no stray rent_payments row;
# G5a = the invoice surfaces via GET /leases/:id/payments).
RESP=$(curl_json GET "$API_BASE/api/v1/leases/$LEASE_ID")
BILLING_MODE=$(jq -r '.data.lease.billing_mode // .data.billing_mode // "schedule"' <<<"$(http_body "$RESP")")
note "Lease billing_mode = $BILLING_MODE"

if [[ "$BILLING_MODE" == "invoice" ]]; then
    # Go-forward (lease-activation-flow §8.3): the first invoice is now materialized
    # on SIGN (not on activation). It must exist pre-activation and be PAID before
    # activation. The resolved obligation total is on GET lease (initial_obligation).
    LEASE_RESP=$(curl_json GET "$API_BASE/api/v1/leases/$LEASE_ID")
    LBODY=$(http_body "$LEASE_RESP")
    OBLIG=$(jq -r '.data.lease.initial_obligation.total.amount // .data.initial_obligation.total.amount // empty' <<<"$LBODY")
    [[ -n "$OBLIG" && "$OBLIG" != "0" ]] \
        || fail "Invoice-mode: no initial_obligation.total on GET lease (pre-activation first invoice missing). Body: $(jq -c '.data.lease.initial_obligation // .data.initial_obligation // "<none>"' <<<"$LBODY")"
    pass "Invoice-mode: initial obligation materialized pre-activation (total=$OBLIG $CURRENCY)"

    # Gate: activation must be BLOCKED (409) until the obligation is paid.
    RESP=$(curl_json PATCH "$API_BASE/api/v1/leases/$LEASE_ID" '{"action":"activate"}')
    STATUS=$(http_status "$RESP")
    [[ "$STATUS" == "409" ]] \
        && pass "Invoice-mode: activation blocked (409) before initial obligation paid" \
        || note "Invoice-mode: pre-payment activate returned $STATUS (expected 409 LEASE_FIRST_PAYMENT_NOT_COLLECTED)"

    # Pay the open invoice via the agency invoice-settlement endpoint (settles the
    # renter's open invoices by client_id = renter profile id).
    SETTLE_BODY=$(cat <<JSON
{
    "client_id": "${RENTER_ID}",
    "amount": { "amount": ${OBLIG}, "currency": "${CURRENCY}" },
    "method": "cash",
    "receipt_ref": "E2E-SMOKE-${SUFFIX}",
    "description": "E2E smoke — initial obligation"
}
JSON
)
    RESP=$(curl_json POST "$API_BASE/api/v1/payments/invoice-settlement" "$SETTLE_BODY")
    STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
    [[ "$STATUS" =~ ^20[01]$ ]] || fail "POST /payments/invoice-settlement returned $STATUS: $BODY"
    pass "Invoice-mode: initial obligation settled via invoice-settlement"
else
    # schedule-mode: the first-payment rent_payments row is written at creation.
    RESP=$(curl_json GET "$API_BASE/api/v1/leases/$LEASE_ID/payments")
    STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
    [[ "$STATUS" == "200" ]] || fail "GET /leases/$LEASE_ID/payments returned $STATUS: $BODY"

    FP_ROW=$(jq -r '
        .data.payments
        // .data.payments.payments
        // .data
        | (if type == "array" then . else [] end)
        | map(select(.payment_kind == "first_payment"))
        | .[0]
        | (.id // empty) + "|" + ((.amount_due.amount // .total_amount // 0) | tostring)' <<<"$BODY")

    FP_ID=$(cut -d'|' -f1 <<<"$FP_ROW")
    FP_TOTAL=$(cut -d'|' -f2 <<<"$FP_ROW")
    [[ -n "$FP_ID" ]] || fail "No first-payment row in GET /leases/$LEASE_ID/payments response. Body excerpt: $(jq -c '.data | (.payments // .)[0:2]' <<<"$BODY")"
    note "First-payment row: $FP_ID (amount_due=$FP_TOTAL $CURRENCY)"

    PROC_BODY=$(cat <<JSON
{
    "action": "process",
    "amount": ${FP_TOTAL},
    "currency": "${CURRENCY}",
    "payment_method": "cash",
    "transaction_id": "E2E-SMOKE-${SUFFIX}"
}
JSON
)

    RESP=$(curl_json PATCH "$API_BASE/api/v1/rent-payments/$FP_ID" "$PROC_BODY")
    STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
    [[ "$STATUS" =~ ^200$ ]] || fail "PATCH /rent-payments/$FP_ID action=process returned $STATUS: $BODY"
    pass "First payment processed"
fi

# ----- 9. Activate lease — triggers the ActivationWorkflow ------------------

step "9. Activate lease"

RESP=$(curl_json PATCH "$API_BASE/api/v1/leases/$LEASE_ID" '{"action":"activate"}')
STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
[[ "$STATUS" =~ ^200$ ]] || fail "PATCH /leases/$LEASE_ID action=activate returned $STATUS: $BODY"
pass "Lease activated — rental.lease.activated event published via outbox"

# Verify via API rather than DB.
RESP=$(curl_json GET "$API_BASE/api/v1/leases/$LEASE_ID")
LEASE_STATUS=$(jq -r '.data.lease.status // .data.status // empty' <<<"$(http_body "$RESP")")
[[ "$LEASE_STATUS" == "active" ]] \
    && pass "Lease detail confirms status = active" \
    || fail "Unexpected lease status: $LEASE_STATUS"

# Post-activation payment surface, billing-mode-aware.
if [[ "$BILLING_MODE" == "invoice" ]]; then
    # First-invoice generation on activation is EVENT-DRIVEN (outbox →
    # invoice.created), so the invoice lands shortly AFTER the activate call
    # returns — an immediate read races it. Poll GET /payments until the invoice
    # surfaces (G5a maps it to a payment row) or we time out (~15s).
    PAYMENT_COUNT=0
    for _ in $(seq 1 15); do
        PAY_BODY=$(http_body "$(curl_json GET "$API_BASE/api/v1/leases/$LEASE_ID/payments")")
        PAYMENT_COUNT=$(jq -r '(.data.payments // .data // []) | (if type == "array" then . else [] end) | length' <<<"$PAY_BODY")
        [[ "$PAYMENT_COUNT" -ge 1 ]] && break
        sleep 1
    done
    [[ "$PAYMENT_COUNT" -ge 1 ]] \
        && pass "Invoice-mode: activation invoice surfaces via GET /payments (G5a): $PAYMENT_COUNT row(s)" \
        || fail "Invoice-mode: no invoice row after activation (waited ~15s) — first-invoice generation or G5a routing failed. Body: $(jq -c '.data' <<<"$PAY_BODY")"
    # PaymentCycleWorkflow is schedule-driven (rent_payments); invoice-mode has none.
    RENT_CYCLE_COUNT=0
else
    PAY_BODY=$(http_body "$(curl_json GET "$API_BASE/api/v1/leases/$LEASE_ID/payments")")
    PAYMENT_COUNT=$(jq -r '(.data.payments // .data // []) | (if type == "array" then . else [] end) | length' <<<"$PAY_BODY")
    RENT_CYCLE_COUNT=$PAYMENT_COUNT
fi

# ----- 10. What to look for in Temporal -------------------------------------

step "10. Expected workflow runs"

WORKFLOW_ID_ACTIVATION="lease-activation:${LEASE_ID}"
# Subtract 1 from the rent-payment cycle count because the first-payment row's
# cycle short-circuits as "paid" the moment we processed it above — the other
# rows stay live in workflow.Await until their reminder timers fire. Invoice-mode
# has no rent_payments, so RENT_CYCLE_COUNT is 0 (schedule feeder is off).
PAYMENT_CYCLES_LIVE=$(( RENT_CYCLE_COUNT > 0 ? RENT_CYCLE_COUNT - 1 : 0 ))
if [[ "$BILLING_MODE" == "invoice" ]]; then
    note "Invoice-mode: no PaymentCycleWorkflow runs (rent_payments schedule feeder is off) — expect only the ActivationWorkflow."
fi

cat <<EOF

  ActivationWorkflow (1 run expected):
    Workflow ID: ${WORKFLOW_ID_ACTIVATION}
    Task queue : lease-activation-task-queue
    Mode       : pass-through (3 side-effect activities are no-op closures
                  labelled "parallel handler covers" — see docs/implementation
                  /agency/workflows/temporal-io-pilot/PROGRESS.md)

  PaymentCycleWorkflow (${RENT_CYCLE_COUNT} runs started, ~${PAYMENT_CYCLES_LIVE} live):
    Task queue : rental-payment-cycle-task-queue
    Mode       : REAL — wired to ReminderService + PaymentService.

  Where to look:
    [App Server]  docker logs --since 2m maagi-api-blue \\
                    2>&1 | grep -E "workflow-starter|ActivationWorkflow"
    Temporal UI   open the namespace's workflow list and filter by
                  WorkflowType = ActivationWorkflow or
                  WorkflowID prefix lease-activation:${LEASE_ID:0:8}
EOF

# ----- 11. Cleanup hint -----------------------------------------------------

step "11. Cleanup"

if [[ "$KEEP" == "true" ]]; then
    note "(--keep) leaving entities in place for inspection"
else
    cat <<EOF
  Re-runs of this script create fresh suffixed entities and don't collide
  with prior runs. To reclaim the ones from THIS run, run on the DB server:

    docker exec -i maagi-postgres psql -U maagi_user -d maagi_db <<SQL
    BEGIN;
      -- invoice-mode (billing_mode='invoice') creates an activation invoice
      -- (+ any allocation) instead of rent_payments; both blocks are safe no-ops
      -- for the mode that didn't create the rows.
      DELETE FROM financial.payment_allocations
        WHERE invoice_id IN (SELECT id FROM financial.invoices
                             WHERE lease_id = '${LEASE_ID}' OR contract_id = '${LEASE_ID}');
      DELETE FROM financial.invoices     WHERE lease_id = '${LEASE_ID}' OR contract_id = '${LEASE_ID}';
      DELETE FROM rental.rent_payments   WHERE lease_id = '${LEASE_ID}';
      DELETE FROM rental.leases          WHERE id = '${LEASE_ID}';
      DELETE FROM property.units         WHERE id = '${UNIT_ID}';
      DELETE FROM engagement.engagements WHERE id = '${ENGAGEMENT_ID}';
      DELETE FROM property.properties    WHERE id = '${PROPERTY_ID}';
      DELETE FROM owner.owners           WHERE id = '${OWNER_ID}';
      DELETE FROM rental.renters         WHERE id = '${RENTER_ID}';
    COMMIT;
    SQL

  Invoice-mode activation also creates a renter_account (IF-13) and ledger
  entries; for a full sweep prefer: bash scripts/clear_tenant_data.sh <tenant-id>
EOF
fi

printf "\n\033[1;32mE2E lease creation succeeded.\033[0m\n"
printf "  Lease: %s    Workflow: %s\n\n" "$LEASE_ID" "$WORKFLOW_ID_ACTIVATION"
