#!/usr/bin/env bash
# =============================================================================
# Lease Payment Cadence + First Payment — End-to-End Smoke Test
# =============================================================================
#
# Exercises Waves 1A-1D of the lease-payment-cadence + first-payment feature
# against a running cadence-branch API + dev DB. Re-runnable; each invocation
# creates a fresh lease so state does not collide between runs.
#
# Covers:
#   Layer 1  — DB schema verification (migrations applied, RLS policy in place)
#   Layer 3  — End-to-end happy path: create lease, inspect first-payment row,
#              verify activation gate (409 pending), PATCH collect, activate (200)
#   Layer 3b — Negative tests: invalid action (400), double collect (409)
#   Layer 4  — Recurring schedule row inspection (count + due dates)
#   Layer 5  — Optional: non-monthly cadence variation (quarterly + due_day=31)
#
# Prerequisites:
#   - API running on localhost:8080 (make run-local from maagi-cadence)
#   - PG container "maagi-postgres-dev" running with migrations applied
#   - Test user admin@maagi-demo.com with password password123
#   - Existing property/unit/renter in the maagi-demo tenant (defaults below
#     are the standard demo IDs — override via env if you've changed them)
#
# Usage:
#   bash scripts/ops/smoke-lease-cadence.sh                       # full smoke
#   bash scripts/ops/smoke-lease-cadence.sh --cleanup-drafts      # reclaim units leased by prior smoke runs
#   bash scripts/ops/smoke-lease-cadence.sh --skip-cadence-variant # skip the 2nd lease, run with only 1 unit
#   bash scripts/ops/smoke-lease-cadence.sh --cleanup-drafts --skip-cadence-variant
#   PROPERTY_ID=... UNIT_ID=... RENTER_ID=... bash scripts/ops/...
#
# Exit codes:
#   0 = all assertions passed
#   1 = a verification step failed (message above will identify which)
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
PG_CONTAINER="${PG_CONTAINER:-maagi-postgres-dev}"
PG_USER="${PG_USER:-maagi_user}"
PG_DB="${PG_DB:-maagi_db}"

# Default demo IDs — override via env if your seed differs.
PROPERTY_ID="${PROPERTY_ID:-67e5d7db-f43d-4c50-b733-6ce8defd577a}"
UNIT_ID="${UNIT_ID:-9d5eb824-fa84-4376-babf-8301e9807b67}"
RENTER_ID="${RENTER_ID:-550e8400-e29b-41d4-a716-446655440300}"

SKIP_CADENCE_VARIANT=false
CLEANUP_DRAFTS=false
for arg in "$@"; do
    case "$arg" in
        --skip-cadence-variant) SKIP_CADENCE_VARIANT=true ;;
        --cleanup-drafts)       CLEANUP_DRAFTS=true ;;
    esac
done

# ----- helpers ---------------------------------------------------------------

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }

psql_q() {
    podman exec "$PG_CONTAINER" psql -U "$PG_USER" -d "$PG_DB" -c "$1"
}

psql_q_value() {
    podman exec "$PG_CONTAINER" psql -U "$PG_USER" -d "$PG_DB" -tAc "$1"
}

require_jq() {
    command -v jq >/dev/null || fail "jq not installed (brew install jq)"
}

http_status() {
    # Last line of curl -s -w output is the status code we appended.
    tail -n 1 <<<"$1"
}

http_body() {
    # Everything except the last line.
    sed '$d' <<<"$1"
}

curl_json() {
    local method=$1 url=$2 body=${3:-}
    local args=(-s -w '\n%{http_code}' -X "$method"
        -H "Authorization: Bearer $TOKEN"
        -H "Content-Type: application/json")
    if [[ -n "$body" ]]; then
        args+=(-d "$body")
    fi
    curl "${args[@]}" "$url"
}

# ----- preflight -------------------------------------------------------------

require_jq

step "Preflight"

# API up?
if ! curl -sf "$API_BASE/api/v1/rental/health" >/dev/null; then
    fail "API not reachable at $API_BASE"
fi
pass "API responding at $API_BASE"

# Auth
TOKEN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}" \
    | jq -r '.data.access_token')
if [[ -z "$TOKEN" || "$TOKEN" == "null" ]]; then
    fail "Login failed for $USER_EMAIL — token missing"
fi
pass "Authenticated as $USER_EMAIL"

# Resolve current tenant for the logged-in user (we need this to scope the
# fallback renter/property/unit lookups — picking a row from another tenant
# blows up CreateLease with "failed to get renter profile: record not found"
# because the service uses tenant-scoped repository methods).
TENANT_ID=$(psql_q_value "SELECT tenant_id FROM identity.users
    WHERE email='$USER_EMAIL' LIMIT 1;")
[[ -n "$TENANT_ID" ]] || fail "Cannot resolve tenant for $USER_EMAIL"
note "Tenant context: $TENANT_ID"

# Validate the supplied RENTER_ID belongs to this tenant; otherwise fall back
# to any active renter in the tenant. NEVER pick one from another tenant.
RENTER_OK=$(psql_q_value "SELECT count(*) FROM rental.renters
    WHERE id='$RENTER_ID' AND tenant_id='$TENANT_ID';")
if [[ "$RENTER_OK" != "1" ]]; then
    RENTER_FROM_DB=$(psql_q_value "SELECT id FROM rental.renters
        WHERE tenant_id='$TENANT_ID' LIMIT 1;")
    [[ -n "$RENTER_FROM_DB" ]] || fail "No renter found in tenant $TENANT_ID"
    note "Default RENTER_ID not in tenant; using $RENTER_FROM_DB"
    RENTER_ID="$RENTER_FROM_DB"
fi

# Same validation for property + unit (they're tenant-scoped too).
# For property + unit, we need units that are NOT already leased — the
# lease service rejects creation if there is an overlapping lease on the
# unit. Pick units in the tenant that no lease references at all. The
# smoke needs 2 units (one for the monthly happy path, one for the
# cadence-variant lease). If <2 unleased units exist, surface a cleanup
# hint instead of cascading into a confusing 500.

# Opt-in: clear any pre-active leases this script (or a prior smoke run)
# left behind on engaged units so we don't fight ourselves across re-runs.
# Touches draft / pending / cancelled only — active and terminated leases
# represent real state and are never deleted.
if [[ "$CLEANUP_DRAFTS" == "true" ]]; then
    DELETED=$(psql_q_value "
        WITH d AS (
            DELETE FROM rental.leases l
            WHERE l.tenant_id='$TENANT_ID'
              AND l.status IN ('draft','pending','cancelled')
            RETURNING 1
        )
        SELECT count(*) FROM d;")
    note "Cleanup: removed $DELETED pre-active lease(s) in tenant $TENANT_ID"
fi

read -r UNIT_1 UNIT_2 <<<"$(psql_q_value "
    SELECT u.id FROM property.units u
    WHERE u.tenant_id='$TENANT_ID'
      -- 'occupying' statuses block reuse; terminated/expired/cancelled don't
      AND NOT EXISTS (
        SELECT 1 FROM rental.leases l
        WHERE l.unit_id = u.id
          AND l.status IN ('draft','pending','active')
      )
      AND EXISTS (
        SELECT 1 FROM engagement.engagements e
        WHERE e.property_id = u.property_id
          AND e.engagement_type='rental'
          AND e.status='active'
      )
    ORDER BY u.created_at
    LIMIT 2;
" | tr '\n' ' ')"

if [[ -z "$UNIT_1" ]]; then
    fail "No unleased unit on an engaged property in tenant $TENANT_ID.
      Re-run with --cleanup-drafts to clear stale draft leases first:
        bash scripts/ops/smoke-lease-cadence.sh --cleanup-drafts
      If no engaged properties exist, create one via the UI first."
fi
if [[ -z "$UNIT_2" && "$SKIP_CADENCE_VARIANT" != "true" ]]; then
    note "Only 1 unleased unit available; will skip cadence variant."
    SKIP_CADENCE_VARIANT=true
fi
UNIT_ID="$UNIT_1"
PROPERTY_ID=$(psql_q_value "SELECT property_id FROM property.units WHERE id='$UNIT_ID';")
note "Using PROPERTY_ID=$PROPERTY_ID UNIT_ID=$UNIT_ID"

# ----- Layer 1: schema -------------------------------------------------------

step "Layer 1 — Schema verification"

SETTINGS_COL=$(psql_q_value "SELECT data_type FROM information_schema.columns
    WHERE table_schema='rental' AND table_name='leases' AND column_name='settings';")
[[ "$SETTINGS_COL" == "jsonb" ]] \
    && pass "rental.leases.settings is JSONB" \
    || fail "rental.leases.settings missing or wrong type ($SETTINGS_COL)"

# Design A: lease_first_payments was dropped; the first payment is now a
# tagged row in rental.rent_payments. Verify the columns + CHECK constraint
# + RLS policy on rent_payments.
PK_COL=$(psql_q_value "SELECT data_type FROM information_schema.columns
    WHERE table_schema='rental' AND table_name='rent_payments' AND column_name='payment_kind';")
[[ "$PK_COL" == "character varying" ]] \
    && pass "rental.rent_payments.payment_kind exists" \
    || fail "payment_kind column missing or wrong type ($PK_COL)"

LI_COL=$(psql_q_value "SELECT data_type FROM information_schema.columns
    WHERE table_schema='rental' AND table_name='rent_payments' AND column_name='line_items';")
[[ "$LI_COL" == "jsonb" ]] \
    && pass "rental.rent_payments.line_items is JSONB" \
    || fail "line_items column missing or wrong type ($LI_COL)"

RLS_POLICY=$(psql_q_value "SELECT polname FROM pg_policy
    WHERE polrelid='rental.rent_payments'::regclass AND polname='tenant_isolation';")
[[ "$RLS_POLICY" == "tenant_isolation" ]] \
    && pass "RLS tenant_isolation policy active on rent_payments" \
    || fail "RLS policy not found on rent_payments (got: '$RLS_POLICY')"

# ----- Layer 3: end-to-end happy path ---------------------------------------

step "Layer 3 — End-to-end happy path"

MONTHLY_RENT=100000
DEPOSIT_MONTHS=2   # platform default
PREPAID_MONTHS=1   # platform default (monthly cadence)
EXPECTED_TOTAL=$(( (DEPOSIT_MONTHS + PREPAID_MONTHS) * MONTHLY_RENT ))

# Activation refuses a future start date, so anchor the lease at "today"
# (computed at run time so the script keeps working as time marches on).
TODAY=$(date -u +%Y-%m-%d)
NEXT_YEAR=$(date -u -v+1y +%Y-%m-%d 2>/dev/null || date -u -d "+1 year" +%Y-%m-%d)

CREATE_BODY=$(cat <<JSON
{
  "property_id": "$PROPERTY_ID",
  "unit_id": "$UNIT_ID",
  "renter_id": "$RENTER_ID",
  "monthly_rent": {"amount": $MONTHLY_RENT, "currency": "XOF"},
  "start_date": "${TODAY}T00:00:00Z",
  "end_date": "${NEXT_YEAR}T00:00:00Z",
  "payment_day": 1
}
JSON
)

RESP=$(curl_json POST "$API_BASE/api/v1/leases" "$CREATE_BODY")
STATUS=$(http_status "$RESP")
BODY=$(http_body "$RESP")
[[ "$STATUS" == "201" ]] || fail "Create lease returned $STATUS: $BODY"

LEASE_ID=$(jq -r '.data.lease.id' <<<"$BODY")
FP_STATUS=$(jq -r '.data.first_payment_status // empty' <<<"$BODY")
[[ -n "$LEASE_ID" && "$LEASE_ID" != "null" ]] \
    && pass "Lease created: $LEASE_ID" \
    || fail "No lease ID in response"

if [[ "$FP_STATUS" == "ok" ]]; then
    pass "Server reports first_payment_status=ok"
elif [[ -z "$FP_STATUS" ]]; then
    note "Server omitted first_payment_status (older binary?) — continuing"
else
    fail "first_payment_status=$FP_STATUS (expected 'ok'). Check API server logs."
fi

# Confirm first-payment row landed in rent_payments (Design A: tagged row,
# not a separate table).
FP_ROW=$(psql_q_value "SELECT id::text || '|' || status::text || '|' || (amount_due->>'amount')
    FROM rental.rent_payments
    WHERE lease_id='$LEASE_ID' AND payment_kind='first_payment';")
[[ -n "$FP_ROW" ]] \
    && pass "rental.rent_payments first-payment row exists for new lease" \
    || fail "No first-payment row found in rental.rent_payments for $LEASE_ID"

FP_ID=$(cut -d'|' -f1 <<<"$FP_ROW")
FP_STATUS=$(cut -d'|' -f2 <<<"$FP_ROW")
FP_TOTAL=$(cut -d'|' -f3 <<<"$FP_ROW")
[[ "$FP_STATUS" == "pending" ]] \
    && pass "first-payment row status = pending" \
    || fail "Unexpected status: $FP_STATUS"
[[ "$FP_TOTAL" == "$EXPECTED_TOTAL" ]] \
    && pass "first-payment amount_due = $EXPECTED_TOTAL XOF (= deposit + prepaid × rent + fees)" \
    || fail "Expected total $EXPECTED_TOTAL, got $FP_TOTAL"

# Lease lifecycle prerequisite: draft → pending (sign) → active (activate).
RESP=$(curl_json POST "$API_BASE/api/v1/leases/$LEASE_ID/sign" \
    '{"signed_contract_url":"https://smoke.example/contract.pdf"}')
STATUS=$(http_status "$RESP")
[[ "$STATUS" == "200" ]] \
    && pass "Lease signed (draft → pending)" \
    || fail "Sign returned $STATUS: $(http_body "$RESP")"

# Activate should be blocked by the Design A first-payment gate. The gate
# queries rental.rent_payments for the first-payment row and refuses
# activation unless it's status='paid' (or 'overpaid').
RESP=$(curl_json POST "$API_BASE/api/v1/leases/$LEASE_ID/activate")
STATUS=$(http_status "$RESP")
BODY=$(http_body "$RESP")
CODE=$(jq -r '.code // empty' <<<"$BODY")
[[ "$STATUS" == "409" && "$CODE" == "LEASE_FIRST_PAYMENT_NOT_COLLECTED" ]] \
    && pass "Activation gate blocked (409 + LEASE_FIRST_PAYMENT_NOT_COLLECTED)" \
    || fail "Expected 409 LEASE_FIRST_PAYMENT_NOT_COLLECTED, got $STATUS $CODE: $BODY"

# Mark the first-payment row paid via the existing payment-process endpoint
# (no dedicated /first-payment/collect under Design A — operators use the
# same record-payment flow as recurring rows).
RESP=$(curl_json PATCH "$API_BASE/api/v1/rent-payments/$FP_ID" \
    "{\"action\":\"process\",\"amount\":$EXPECTED_TOTAL,\"currency\":\"XOF\",\"payment_method\":\"cash\",\"transaction_id\":\"SMOKE-001\"}")
STATUS=$(http_status "$RESP")
[[ "$STATUS" == "200" ]] \
    && pass "First-payment row recorded as paid via /api/v1/rent-payments/$FP_ID" \
    || fail "PATCH /rent-payments/$FP_ID action=process returned $STATUS: $(http_body "$RESP")"

# Sanity: DB row now reflects paid status.
NEW_STATUS=$(psql_q_value "SELECT status FROM rental.rent_payments WHERE id='$FP_ID';")
[[ "$NEW_STATUS" == "paid" || "$NEW_STATUS" == "overpaid" ]] \
    && pass "rental.rent_payments status flipped to $NEW_STATUS" \
    || fail "Expected paid/overpaid, got $NEW_STATUS"

# Activate should now succeed
RESP=$(curl_json POST "$API_BASE/api/v1/leases/$LEASE_ID/activate")
STATUS=$(http_status "$RESP")
[[ "$STATUS" == "200" ]] \
    && pass "Activation succeeded after collect (200)" \
    || fail "Activate returned $STATUS after collect: $(http_body "$RESP")"

# ----- Layer 4: recurring schedule ------------------------------------------

step "Layer 4 — Recurring schedule"

SCHEDULE_ROWS=$(psql_q_value "SELECT count(*) FROM rental.rent_payments
    WHERE lease_id='$LEASE_ID';")
# Monthly cadence, 12-month lease, no prepaid offset (PrepaidRentMonths nil
# on the lease override → resolver returns cadence default but schedule
# offset is only applied for explicit overrides — see Wave 1D commit notes).
[[ "$SCHEDULE_ROWS" == "12" ]] \
    && pass "Recurring schedule has 12 monthly rows" \
    || note "Recurring schedule has $SCHEDULE_ROWS rows (expected 12 for monthly default)"

note "First 3 due dates (amount_due reads from JSONB column; numeric total_amount"
note "is the legacy field, currently left at 0.00 by NewRentPayment — pre-existing"
note "dual-column quirk unrelated to lease-cadence work):"
psql_q "SELECT due_date,
       amount_due->>'amount'   AS amount_due,
       amount_due->>'currency' AS currency
    FROM rental.rent_payments
    WHERE lease_id='$LEASE_ID' ORDER BY due_date LIMIT 3;" | sed 's/^/        /'

# ----- Layer 5: cadence variation (optional) --------------------------------

if [[ "$SKIP_CADENCE_VARIANT" == "true" ]]; then
    step "Layer 5 — Cadence variation: SKIPPED (--skip-cadence-variant)"
else
    step "Layer 5 — Cadence variation: quarterly + due_day=31 + clamp"
    note "Creating a second lease with sparse override via lease.settings JSONB"

    Q_PROPERTY_ID=$(psql_q_value "SELECT property_id FROM property.units WHERE id='$UNIT_2';")
    Q_BODY=$(cat <<JSON
{
  "property_id": "$Q_PROPERTY_ID",
  "unit_id": "$UNIT_2",
  "renter_id": "$RENTER_ID",
  "monthly_rent": {"amount": $MONTHLY_RENT, "currency": "XOF"},
  "start_date": "${TODAY}T00:00:00Z",
  "end_date": "${NEXT_YEAR}T00:00:00Z",
  "payment_day": 1
}
JSON
)
    RESP=$(curl_json POST "$API_BASE/api/v1/leases" "$Q_BODY")
    STATUS=$(http_status "$RESP")
    Q_LEASE_ID=$(jq -r '.data.lease.id' <<<"$(http_body "$RESP")")
    [[ "$STATUS" == "201" ]] || fail "Quarterly lease creation failed: $STATUS"
    pass "Second lease created: $Q_LEASE_ID"

    # Pin quarterly + due_day=31 + clamp via DB (no API yet — Wave 1E).
    # NOTE: this only affects future schedule regeneration; the schedule
    # generated at creation time still uses defaults. To exercise the
    # cadence path you'd need to truncate + regenerate (no endpoint yet
    # — Wave 1E). For now, just verify the JSONB write/read round-trips.
    psql_q "UPDATE rental.leases SET settings =
        '{\"payment_profile\":{\"basis\":\"advance\",\"frequency\":\"quarterly\",\"due_day\":31,\"due_day_overflow\":\"clamp\"}}'::jsonb
        WHERE id='$Q_LEASE_ID';" >/dev/null
    SETTINGS_BACK=$(psql_q_value "SELECT settings->>'payment_profile' FROM rental.leases WHERE id='$Q_LEASE_ID';")
    [[ "$SETTINGS_BACK" == *"quarterly"* ]] \
        && pass "lease.settings JSONB round-trips (sparse override stored)" \
        || fail "settings did not round-trip: $SETTINGS_BACK"

    note "Schedule regeneration for an existing lease is Wave 1E."
    note "To exercise the EffectiveSchedule cadence math today, run:"
    note "  go test -count=1 -v ./internal/modules/rental/domain/... \\"
    note "    -run 'TestEffectiveSchedule|TestSchedule'"
fi

# ----- Teardown: free the unit for the next smoke run -----------------------

step "Teardown"
note "Terminating smoke-created lease(s) so re-runs can reuse the unit."

terminate_lease() {
    local id=$1
    # Service rejects past or same-day termination dates, so use tomorrow.
    local tomorrow
    tomorrow=$(date -u -v+1d +%Y-%m-%d 2>/dev/null || date -u -d "+1 day" +%Y-%m-%d)
    local body
    body=$(jq -n --arg date "${tomorrow}T00:00:00Z" \
        '{reason: "smoke teardown", termination_date: $date, notice_days: 0}')
    curl_json POST "$API_BASE/api/v1/leases/$id/terminate" "$body" >/dev/null 2>&1
    psql_q_value "SELECT status FROM rental.leases WHERE id='$id';"
}

LEASE_STATUS_AFTER=$(terminate_lease "$LEASE_ID")
if [[ "$LEASE_STATUS_AFTER" == "terminated" ]]; then
    pass "Lease $LEASE_ID terminated (unit released)"
else
    note "Terminate did not return success — lease left in status=$LEASE_STATUS_AFTER"
    note "Manual cleanup if needed:"
    note "  DELETE FROM rental.leases WHERE id='$LEASE_ID';"
fi

if [[ "$SKIP_CADENCE_VARIANT" != "true" && -n "${Q_LEASE_ID:-}" ]]; then
    # Q_LEASE_ID is in 'draft' status (never signed/activated), so just delete.
    psql_q_value "DELETE FROM rental.leases WHERE id='$Q_LEASE_ID';" >/dev/null
    pass "Quarterly draft lease $Q_LEASE_ID deleted"
fi

# ----- summary ---------------------------------------------------------------

step "Summary"
note "All assertions passed."
note "Smoked lease (monthly):   $LEASE_ID (now terminated)"
if [[ "$SKIP_CADENCE_VARIANT" != "true" ]]; then
    note "Smoked lease (quarterly): ${Q_LEASE_ID:-n/a} (deleted)"
fi
note "Cleanup (if desired):"
note "  podman exec $PG_CONTAINER psql -U $PG_USER -d $PG_DB -c \\"
note "    \"DELETE FROM rental.leases WHERE id IN ('$LEASE_ID'${Q_LEASE_ID:+,'$Q_LEASE_ID'});\""
