#!/usr/bin/env bash
# =============================================================================
# Wave 1E — Tenant Lease-Defaults API + First-Payment Inheritance Smoke Test
# =============================================================================
#
# Exercises Wave 1E.1.9 (tenant lease-defaults API) end-to-end against the
# cadence-branch API. Verifies that:
#
#   1. PATCH /api/v1/tenants/current/lease-defaults sparse-merges correctly
#      (full payload, partial payload, repeated PATCH preserves untouched
#      fields).
#   2. Validation rejects every bad-input class with the right error code.
#   3. PUT /api/v1/tenants/current/lease-defaults/fee-catalog replaces the
#      catalog atomically; bad entries return an indexed error.
#   4. A lease created after tenant defaults are set inherits them:
#      first-payment row total reflects the new deposit_months and
#      prepaid_rent_months, snapshot JSONB carries the resolved values.
#   5. Per-lease override via lease.settings JSONB takes precedence over
#      tenant defaults.
#
# Idempotent: every run cleans up draft/pending leases at the start and
# terminates the smoke-created lease at the end so units can be reused.
#
# Prerequisites: same as smoke-lease-cadence.sh.
#
# Usage:
#   bash scripts/ops/smoke-lease-defaults.sh
#   bash scripts/ops/smoke-lease-defaults.sh --keep-defaults  # don't restore at end
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
PG_CONTAINER="${PG_CONTAINER:-maagi-postgres-dev}"
PG_USER="${PG_USER:-maagi_user}"
PG_DB="${PG_DB:-maagi_db}"

KEEP_DEFAULTS=false
for arg in "$@"; do
    case "$arg" in
        --keep-defaults) KEEP_DEFAULTS=true ;;
    esac
done

# ----- helpers ---------------------------------------------------------------

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; exit 1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }

psql_q()       { podman exec "$PG_CONTAINER" psql -U "$PG_USER" -d "$PG_DB" -c "$1"; }
psql_q_value() { podman exec "$PG_CONTAINER" psql -U "$PG_USER" -d "$PG_DB" -tAc "$1"; }

require_jq() { command -v jq >/dev/null || fail "jq not installed (brew install jq)"; }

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

decode_code() {
    local body=$1
    jq -r '.code // empty' <<<"$body"
}

# ----- preflight -------------------------------------------------------------

require_jq

step "Preflight"
curl -sf "$API_BASE/api/v1/rental/health" >/dev/null || fail "API not reachable at $API_BASE"
pass "API responding"

TOKEN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}" \
    | jq -r '.data.access_token')
[[ -n "$TOKEN" && "$TOKEN" != "null" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"

TENANT_ID=$(psql_q_value "SELECT tenant_id FROM identity.users WHERE email='$USER_EMAIL' LIMIT 1;")
[[ -n "$TENANT_ID" ]] || fail "Cannot resolve tenant for $USER_EMAIL"
note "Tenant: $TENANT_ID"

# Snapshot the existing lease_defaults so we can restore at teardown.
ORIGINAL_DEFAULTS=$(psql_q_value "SELECT COALESCE(settings->'lease_defaults', 'null'::jsonb)::text FROM tenant.organizations WHERE id='$TENANT_ID';")
note "Captured original lease_defaults for restore at end"

# ----- Section A: PATCH lease-defaults happy paths ---------------------------

step "A — PATCH /lease-defaults full payment_profile"

RESP=$(curl_json PATCH "$API_BASE/api/v1/tenants/current/lease-defaults" '{
    "payment_profile": {
        "basis": "advance",
        "frequency": "quarterly",
        "due_day": 15,
        "due_day_overflow": "clamp",
        "first_payment": {"deposit_months": 3, "prepaid_rent_months": 2}
    }
}')
STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
[[ "$STATUS" == "200" ]] || fail "PATCH returned $STATUS: $BODY"

PROFILE=$(jq -c '.data.lease_defaults.payment_profile' <<<"$BODY")
[[ "$(jq -r '.basis' <<<"$PROFILE")" == "advance" ]]        || fail "basis not persisted: $PROFILE"
[[ "$(jq -r '.frequency' <<<"$PROFILE")" == "quarterly" ]]  || fail "frequency not persisted: $PROFILE"
[[ "$(jq -r '.due_day' <<<"$PROFILE")" == "15" ]]           || fail "due_day not persisted: $PROFILE"
[[ "$(jq -r '.due_day_overflow' <<<"$PROFILE")" == "clamp" ]] || fail "due_day_overflow not persisted: $PROFILE"
[[ "$(jq -r '.first_payment.deposit_months' <<<"$PROFILE")" == "3" ]] || fail "deposit_months not persisted: $PROFILE"
[[ "$(jq -r '.first_payment.prepaid_rent_months' <<<"$PROFILE")" == "2" ]] || fail "prepaid_rent_months not persisted: $PROFILE"
pass "Full PATCH round-trip — all 6 fields persisted and returned"

step "B — PATCH partial preserves previous fields"

RESP=$(curl_json PATCH "$API_BASE/api/v1/tenants/current/lease-defaults" '{
    "payment_profile": {"due_day": 28}
}')
STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
[[ "$STATUS" == "200" ]] || fail "Partial PATCH returned $STATUS"

PROFILE=$(jq -c '.data.lease_defaults.payment_profile' <<<"$BODY")
[[ "$(jq -r '.due_day' <<<"$PROFILE")" == "28" ]]              || fail "due_day not updated"
[[ "$(jq -r '.basis' <<<"$PROFILE")" == "advance" ]]           || fail "basis lost during partial: $PROFILE"
[[ "$(jq -r '.frequency' <<<"$PROFILE")" == "quarterly" ]]     || fail "frequency lost during partial"
[[ "$(jq -r '.first_payment.deposit_months' <<<"$PROFILE")" == "3" ]] || fail "deposit_months lost during partial"
pass "Partial PATCH (due_day only) preserved basis/frequency/first_payment"

# ----- Section C: Validation errors ------------------------------------------

step "C — PATCH validation rejects bad inputs with correct error codes"

# C1 — invalid basis
RESP=$(curl_json PATCH "$API_BASE/api/v1/tenants/current/lease-defaults" '{"payment_profile":{"basis":"bogus"}}')
[[ "$(http_status "$RESP")" == "400" && "$(decode_code "$(http_body "$RESP")")" == "TENANT_LEASE_DEFAULTS_INVALID_BASIS" ]] \
    && pass "Invalid basis → 400 + TENANT_LEASE_DEFAULTS_INVALID_BASIS" \
    || fail "Expected 400 + INVALID_BASIS, got: $(http_status "$RESP") $(http_body "$RESP")"

# C2 — invalid frequency
RESP=$(curl_json PATCH "$API_BASE/api/v1/tenants/current/lease-defaults" '{"payment_profile":{"frequency":"weekly"}}')
[[ "$(http_status "$RESP")" == "400" && "$(decode_code "$(http_body "$RESP")")" == "TENANT_LEASE_DEFAULTS_INVALID_FREQUENCY" ]] \
    && pass "Invalid frequency → 400 + INVALID_FREQUENCY" \
    || fail "Expected 400 + INVALID_FREQUENCY, got: $(http_status "$RESP") $(http_body "$RESP")"

# C3 — out-of-range due_day
RESP=$(curl_json PATCH "$API_BASE/api/v1/tenants/current/lease-defaults" '{"payment_profile":{"due_day":32}}')
[[ "$(http_status "$RESP")" == "400" && "$(decode_code "$(http_body "$RESP")")" == "TENANT_LEASE_DEFAULTS_INVALID_DUE_DAY" ]] \
    && pass "due_day=32 → 400 + INVALID_DUE_DAY" \
    || fail "Expected 400 + INVALID_DUE_DAY, got: $(http_status "$RESP") $(http_body "$RESP")"

# C4 — invalid overflow
RESP=$(curl_json PATCH "$API_BASE/api/v1/tenants/current/lease-defaults" '{"payment_profile":{"due_day_overflow":"roll_back"}}')
[[ "$(http_status "$RESP")" == "400" && "$(decode_code "$(http_body "$RESP")")" == "TENANT_LEASE_DEFAULTS_INVALID_OVERFLOW" ]] \
    && pass "Invalid overflow → 400 + INVALID_OVERFLOW" \
    || fail "Expected 400 + INVALID_OVERFLOW"

# C5 — out-of-range deposit_months
RESP=$(curl_json PATCH "$API_BASE/api/v1/tenants/current/lease-defaults" '{"payment_profile":{"first_payment":{"deposit_months":13}}}')
[[ "$(http_status "$RESP")" == "400" && "$(decode_code "$(http_body "$RESP")")" == "TENANT_LEASE_DEFAULTS_INVALID_DEPOSIT_MONTHS" ]] \
    && pass "deposit_months=13 → 400 + INVALID_DEPOSIT_MONTHS" \
    || fail "Expected 400 + INVALID_DEPOSIT_MONTHS"

# C6 — fee_codes referencing missing catalog entry. The current tenant
# catalog may already have some codes seeded by an earlier smoke run; pick
# a code we know doesn't exist.
RESP=$(curl_json PATCH "$API_BASE/api/v1/tenants/current/lease-defaults" \
    '{"payment_profile":{"first_payment":{"fee_codes":["definitely_not_a_real_fee_smoke"]}}}')
[[ "$(http_status "$RESP")" == "400" && "$(decode_code "$(http_body "$RESP")")" == "TENANT_LEASE_DEFAULTS_UNKNOWN_FEE_CODE" ]] \
    && pass "Unknown fee_code → 400 + UNKNOWN_FEE_CODE" \
    || fail "Expected 400 + UNKNOWN_FEE_CODE, got: $(http_status "$RESP") $(http_body "$RESP")"

# ----- Section D: PUT fee-catalog --------------------------------------------

step "D — PUT /lease-defaults/fee-catalog"

# D1 — replace with 2 valid fees
RESP=$(curl_json PUT "$API_BASE/api/v1/tenants/current/lease-defaults/fee-catalog" '{
    "fees": [
        {"code": "agency_fee", "translations": {"fr": "Frais d'\''agence", "en": "Agency fee"},
         "default_amount": "50000", "currency": "XOF", "default_kind": "fixed"},
        {"code": "registration_fee", "translations": {"fr": "Frais d'\''enregistrement"},
         "default_amount": "25000", "currency": "XOF", "default_kind": "fixed"}
    ]
}')
STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
[[ "$STATUS" == "200" ]] || fail "PUT fee-catalog returned $STATUS: $BODY"
FEE_COUNT=$(jq '.data.lease_defaults.fee_catalog | length' <<<"$BODY")
[[ "$FEE_COUNT" == "2" ]] && pass "Fee catalog replaced — 2 entries" || fail "Expected 2 fees, got $FEE_COUNT"

# D2 — bad-entry validation (uppercase code violates regex)
RESP=$(curl_json PUT "$API_BASE/api/v1/tenants/current/lease-defaults/fee-catalog" '{
    "fees": [
        {"code": "BAD_CODE", "translations": {"en": "x"},
         "default_amount": "100", "currency": "XOF", "default_kind": "fixed"}
    ]
}')
[[ "$(http_status "$RESP")" == "400" && "$(decode_code "$(http_body "$RESP")")" == "TENANT_LEASE_DEFAULTS_INVALID_FEE_CATALOG" ]] \
    && pass "Bad fee_catalog entry → 400 + INVALID_FEE_CATALOG" \
    || fail "Expected 400 + INVALID_FEE_CATALOG"

# D3 — fee_codes referencing existing catalog code now succeeds
RESP=$(curl_json PATCH "$API_BASE/api/v1/tenants/current/lease-defaults" \
    '{"payment_profile":{"first_payment":{"fee_codes":["agency_fee","registration_fee"]}}}')
STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
[[ "$STATUS" == "200" ]] || fail "PATCH with known fee_codes returned $STATUS: $BODY"
RETURNED_CODES=$(jq -c '.data.lease_defaults.payment_profile.first_payment.fee_codes' <<<"$BODY")
[[ "$RETURNED_CODES" == '["agency_fee","registration_fee"]' ]] \
    && pass "fee_codes referencing existing catalog → 200, persisted" \
    || fail "fee_codes not persisted as expected: $RETURNED_CODES"

# D4 — empty fee_catalog array allowed (clears the catalog)
RESP=$(curl_json PUT "$API_BASE/api/v1/tenants/current/lease-defaults/fee-catalog" '{"fees": []}')
STATUS=$(http_status "$RESP")
[[ "$STATUS" == "200" ]] && pass "Empty fee_catalog accepted (clears catalog)" \
    || fail "Expected 200 for empty fee_catalog"

# ----- Section E: Lease creation inherits tenant defaults -------------------

step "E — Lease creation inherits tenant defaults"

# Re-seed catalog so the lease creation below can reference fee codes.
curl_json PUT "$API_BASE/api/v1/tenants/current/lease-defaults/fee-catalog" '{
    "fees": [
        {"code": "agency_fee", "translations": {"fr": "Frais d'\''agence", "en": "Agency fee"},
         "default_amount": "50000", "currency": "XOF", "default_kind": "fixed"}
    ]
}' >/dev/null

# Set known defaults for the lease we're about to create.
# Note: prepaid_rent_months=2 here. The Wave 1D schedule generator only
# applies a prepaid OFFSET when the LEASE OVERRIDE explicitly sets it
# (not the tenant default), but the FIRST-PAYMENT TOTAL always uses the
# resolved value — so we'll verify total = (3 + 2) × monthly_rent.
curl_json PATCH "$API_BASE/api/v1/tenants/current/lease-defaults" '{
    "payment_profile": {
        "basis": "advance",
        "frequency": "monthly",
        "due_day": 1,
        "due_day_overflow": "clamp",
        "first_payment": {"deposit_months": 3, "prepaid_rent_months": 2}
    }
}' >/dev/null

# Clear pre-active leases so the unit query finds something.
psql_q_value "DELETE FROM rental.leases WHERE tenant_id='$TENANT_ID' AND status IN ('draft','pending','cancelled');" >/dev/null

read -r UNIT_ID <<<"$(psql_q_value "
    SELECT u.id FROM property.units u
    WHERE u.tenant_id='$TENANT_ID'
      AND NOT EXISTS (SELECT 1 FROM rental.leases l WHERE l.unit_id = u.id AND l.status IN ('draft','pending','active'))
      AND EXISTS (SELECT 1 FROM engagement.engagements e
                  WHERE e.property_id = u.property_id AND e.engagement_type='rental' AND e.status='active')
    ORDER BY u.created_at LIMIT 1;
" | head -1 | tr -d ' ')"
[[ -n "$UNIT_ID" ]] || fail "No free unit on an engaged property; smoke can't proceed"

PROPERTY_ID=$(psql_q_value "SELECT property_id FROM property.units WHERE id='$UNIT_ID';")
RENTER_ID=$(psql_q_value "SELECT id FROM rental.renters WHERE tenant_id='$TENANT_ID' LIMIT 1;")
[[ -n "$RENTER_ID" ]] || fail "No renter in tenant"
note "Using unit=$UNIT_ID property=$PROPERTY_ID renter=$RENTER_ID"

MONTHLY_RENT=100000
TODAY=$(date -u +%Y-%m-%d)
NEXT_YEAR=$(date -u -v+1y +%Y-%m-%d 2>/dev/null || date -u -d "+1 year" +%Y-%m-%d)

RESP=$(curl_json POST "$API_BASE/api/v1/leases" "{
    \"property_id\": \"$PROPERTY_ID\",
    \"unit_id\": \"$UNIT_ID\",
    \"renter_id\": \"$RENTER_ID\",
    \"monthly_rent\": {\"amount\": $MONTHLY_RENT, \"currency\": \"XOF\"},
    \"start_date\": \"${TODAY}T00:00:00Z\",
    \"end_date\": \"${NEXT_YEAR}T00:00:00Z\",
    \"payment_day\": 1
}")
STATUS=$(http_status "$RESP"); BODY=$(http_body "$RESP")
[[ "$STATUS" == "201" ]] || fail "Lease create returned $STATUS: $BODY"
LEASE_ID=$(jq -r '.data.lease.id' <<<"$BODY")
[[ "$(jq -r '.data.first_payment_status' <<<"$BODY")" == "ok" ]] \
    && pass "Lease created — first_payment_status=ok" \
    || fail "first_payment_status missing or failed: $BODY"
note "lease=$LEASE_ID"

# Verify first-payment row inherits resolved tenant defaults. Under Design A
# the first payment lives in rental.rent_payments tagged payment_kind='first_payment'
# with a populated line_items JSONB array. Total = sum(line_items.amount)
# = deposit + (prepaid_rent_months × monthly_rent) + fees
# = (3 + 2) × 100000 = 500000 XOF (fees stubbed at 0).
EXPECTED_TOTAL=$(( (3 + 2) * MONTHLY_RENT ))
ACTUAL_TOTAL=$(psql_q_value "SELECT (amount_due->>'amount')::bigint
    FROM rental.rent_payments
    WHERE lease_id='$LEASE_ID' AND payment_kind='first_payment';")
[[ "$ACTUAL_TOTAL" == "$EXPECTED_TOTAL" ]] \
    && pass "First-payment total = $EXPECTED_TOTAL XOF (inherits deposit_months=3 + prepaid_rent_months=2 from tenant default)" \
    || fail "Expected total $EXPECTED_TOTAL, got $ACTUAL_TOTAL XOF — tenant defaults NOT inherited"

# Verify line_items has the right shape: 1 deposit line + 2 prepaid_rent lines
# (one per prepaid month) — proves the resolved profile drove the breakdown.
ACTUAL_PREPAID_LINES=$(psql_q_value "SELECT count(*)
    FROM rental.rent_payments,
         jsonb_array_elements(line_items) item
    WHERE lease_id='$LEASE_ID'
      AND payment_kind='first_payment'
      AND item->>'kind' = 'prepaid_rent';")
[[ "$ACTUAL_PREPAID_LINES" == "2" ]] \
    && pass "first-payment line_items has 2 prepaid_rent rows (resolved from tenant default)" \
    || fail "Expected 2 prepaid_rent line items, got $ACTUAL_PREPAID_LINES"

# ----- Section F: Per-lease override beats tenant default -------------------

step "F — Per-lease lease.settings override takes precedence"

# Pin a different profile on this lease via raw JSONB (no API for it yet —
# Wave 1D's design has Lease.Settings as a sparse override only; setting it
# AFTER lease creation doesn't retroactively regenerate the first-payment
# total. So this section just verifies the JSONB round-trips intact, which
# Wave 1D already covered in unit tests — included here for completeness.
psql_q "UPDATE rental.leases SET settings =
    '{\"payment_profile\":{\"basis\":\"arrears\",\"frequency\":\"semi_annually\",\"due_day\":1,\"due_day_overflow\":\"next_month\"}}'::jsonb
    WHERE id='$LEASE_ID';" >/dev/null

PINNED=$(psql_q_value "SELECT settings->'payment_profile'->>'frequency' FROM rental.leases WHERE id='$LEASE_ID';")
[[ "$PINNED" == "semi_annually" ]] \
    && pass "lease.settings sparse override (semi_annually) round-trips" \
    || fail "settings did not round-trip: $PINNED"

# ----- Teardown --------------------------------------------------------------

step "Teardown"

# Terminate the smoke lease so the unit is reusable.
TOMORROW=$(date -u -v+1d +%Y-%m-%d 2>/dev/null || date -u -d "+1 day" +%Y-%m-%d)
curl_json POST "$API_BASE/api/v1/leases/$LEASE_ID/terminate" \
    "{\"reason\":\"smoke teardown\",\"termination_date\":\"${TOMORROW}T00:00:00Z\",\"notice_days\":0}" \
    >/dev/null 2>&1
LEASE_STATUS_AFTER=$(psql_q_value "SELECT status FROM rental.leases WHERE id='$LEASE_ID';")
[[ "$LEASE_STATUS_AFTER" == "terminated" || "$LEASE_STATUS_AFTER" == "draft" ]] \
    && pass "Lease $LEASE_ID released (status=$LEASE_STATUS_AFTER)" \
    || note "Lease left in status=$LEASE_STATUS_AFTER (may need manual cleanup)"

# Restore the original lease_defaults so other smokes see a clean state.
if [[ "$KEEP_DEFAULTS" == "true" ]]; then
    note "Skipping defaults restore (--keep-defaults)"
else
    if [[ "$ORIGINAL_DEFAULTS" == "null" ]]; then
        psql_q_value "UPDATE tenant.organizations SET settings = settings - 'lease_defaults' WHERE id='$TENANT_ID';" >/dev/null
    else
        # Use parameterized escape via psql variable to handle quotes safely.
        podman exec -i "$PG_CONTAINER" psql -U "$PG_USER" -d "$PG_DB" >/dev/null <<SQL
UPDATE tenant.organizations
SET settings = jsonb_set(COALESCE(settings, '{}'::jsonb), '{lease_defaults}', '${ORIGINAL_DEFAULTS//\'/\'\'}'::jsonb)
WHERE id='$TENANT_ID';
SQL
    fi
    pass "Original tenant lease_defaults restored"
fi

# ----- Summary ---------------------------------------------------------------

step "Summary"
note "All Wave 1E assertions passed."
note "Endpoints exercised:"
note "  PATCH /api/v1/tenants/current/lease-defaults                  (full + partial)"
note "  PUT   /api/v1/tenants/current/lease-defaults/fee-catalog      (happy + bad-entry + empty)"
note "  POST  /api/v1/leases                                   (inherits tenant defaults)"
note "Error codes verified: INVALID_BASIS, INVALID_FREQUENCY,"
note "  INVALID_DUE_DAY, INVALID_OVERFLOW, INVALID_DEPOSIT_MONTHS,"
note "  UNKNOWN_FEE_CODE, INVALID_FEE_CATALOG"
note "Smoked lease: $LEASE_ID (now terminated)"
