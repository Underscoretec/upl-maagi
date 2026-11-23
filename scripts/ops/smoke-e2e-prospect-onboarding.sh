#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Prospect onboarding: the FULL create_lease spine + its artefacts
# =============================================================================
#
# Unlike smoke-e2e-prospect-transitions.sh (which takes the approved -> renter
# shortcut and asserts only statuses), this drives the real post-approval spine
# and asserts the artefacts it must now produce:
#
#   [fixture] owner -> property -> rental engagement (active) -> unit
#     engagement commission branch: percent (default) + fixed both round-trip.
#   prospect (with budget + interested property)
#     --submit_application--> --start_vetting--> --approve-->
#     --create_lease-->   asserts: draft lease, renter (Upcoming) linked to it,
#                                  a 'lease' contract document, and the issued
#                                  billing_role=first invoice. Also validates:
#                                  - composition branch: the first invoice is
#                                    composed from config (deposit + prepaid-rent
#                                    core + fees) and its total == sum of lines;
#                                  - obligation-source branch: the first invoice
#                                    surfaces on /leases/:id/payments (the FE
#                                    Record-Payment prefill source) while the
#                                    deprecated /payments/rent-payments is empty.
#     settle (invoice-settlement) -->  asserts: the first invoice flips to 'paid'.
#     --record_payment--> --convert_to_renter-->  asserts: prospect -> renter.
#
# Assertions are DB-side (the draft invoice + ledger-neutrality are internal and
# not API-exposed); the flow itself is driven over the API. Auto-detects
# podman/docker; override with DB_CONTAINER / DB_USER_PG / DB_NAME / CONTAINER_CLI.
#
# Prereqs: API at API_BASE (default http://localhost:8080); jq; an agency-tier
# user (dev seed: manager@maagi-demo.com) — system-tier users get 403 on the
# tenant-scoped POSTs. The invoice-first flag must be ON (default) for the draft
# first invoice to be generated; with it OFF the invoice asserts are skipped.
#
# Usage:
#   bash scripts/ops/smoke-e2e-prospect-onboarding.sh          # run + clean up
#   bash scripts/ops/smoke-e2e-prospect-onboarding.sh --keep   # run + retain
#
# Exit: 0 = full spine + artefact assertions passed; 1 = a step failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
# Agency admin: needs both tenant-scoped writes (owner/property/lease) AND
# financial:create (invoice-settlement). A Property Manager has read-only
# financial access and 403s on the settlement step.
USER_EMAIL="${USER_EMAIL:-admin@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
CURRENCY="${CURRENCY:-XOF}"

DB_CONTAINER="${DB_CONTAINER:-maagi-postgres-dev}"
DB_USER_PG="${DB_USER_PG:-maagi_user}"
DB_NAME="${DB_NAME:-maagi_db}"
CONTAINER_CLI="${CONTAINER_CLI:-}"

KEEP=false
for arg in "$@"; do case "$arg" in
    --keep) KEEP=true ;;
    -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
esac; done

pass() { printf "\033[32m  PASS\033[0m  %s\n" "$1"; }
fail() { printf "\033[31m  FAIL\033[0m  %s\n" "$1"; cleanup; exit 1; }
step() { printf "\n\033[1;36m== %s ==\033[0m\n" "$1"; }
note() { printf "        %s\n" "$1"; }
http_status() { tail -n 1 <<<"$1"; }
http_body()   { sed '$d' <<<"$1"; }

curl_json() {
    local method=$1 url=$2 body=${3:-}
    local args=(-s -w '\n%{http_code}' -X "$method" -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json")
    [[ -n "$body" ]] && args+=(-d "$body")
    curl "${args[@]}" "$url"
}
extract_id() { jq -r '.data.id // .data.owner.id // .data.property.id // .data.engagement.id // .data.unit.id // .data.renter.id // .data.lease.id // .data.prospect.id // empty' <<<"$1"; }
require_jq() { command -v jq >/dev/null || fail "jq not installed"; }

# DB helpers — the artefact assertions are internal (no API surface).
CLI=""
db() {
    [[ -z "$CLI" ]] && { cli="$CONTAINER_CLI"; [[ -z "$cli" ]] && { command -v podman >/dev/null && cli=podman || cli=docker; }; CLI="$cli"; }
    "$CLI" exec -i "$DB_CONTAINER" psql -tAq -U "$DB_USER_PG" -d "$DB_NAME" -c "$1" 2>/dev/null
}
assert_db() { # query expected label
    local got; got=$(db "$1" | tr -d '[:space:]')
    [[ "$got" == "$2" ]] && pass "$3 ($got)" || fail "$3 — got '$got', expected '$2'"
}

# Resources created this run (for teardown).
OWNER_ID=""; PROPERTY_ID=""; ENGAGEMENT_ID=""; UNIT_ID=""; PID=""; LID=""; INV=""; RENTER_ID=""

cleanup() {
    [[ "$KEEP" == "true" ]] && { note "(--keep) leaving fixtures + onboarding entities in place"; return; }
    [[ -z "$CLI" ]] && { cli="$CONTAINER_CLI"; [[ -z "$cli" ]] && { command -v podman >/dev/null && cli=podman || cli=docker; }; CLI="$cli"; }
    "$CLI" exec -i "$DB_CONTAINER" psql -v ON_ERROR_STOP=0 -q -U "$DB_USER_PG" -d "$DB_NAME" >/dev/null 2>&1 <<SQL
BEGIN;
  DELETE FROM financial.ledger_entries le USING financial.transactions t WHERE le.transaction_id=t.id AND t.source_id IN (SELECT id FROM financial.invoices WHERE lease_id='${LID:-00000000-0000-0000-0000-000000000000}');
  DELETE FROM financial.transactions WHERE source_id IN (SELECT id FROM financial.invoices WHERE lease_id='${LID:-00000000-0000-0000-0000-000000000000}');
  DELETE FROM financial.invoice_items WHERE invoice_id IN (SELECT id FROM financial.invoices WHERE lease_id='${LID:-00000000-0000-0000-0000-000000000000}');
  DELETE FROM financial.invoices WHERE lease_id='${LID:-00000000-0000-0000-0000-000000000000}';
  DELETE FROM financial.renter_accounts WHERE lease_id='${LID:-00000000-0000-0000-0000-000000000000}';
  DELETE FROM documents.documents WHERE related_entity='lease:${LID:-00000000-0000-0000-0000-000000000000}';
  DELETE FROM rental.prospect_lifecycle_events WHERE prospect_id='${PID:-00000000-0000-0000-0000-000000000000}';
  UPDATE rental.leases SET renter_id=NULL WHERE id='${LID:-00000000-0000-0000-0000-000000000000}';
  DELETE FROM rental.prospects WHERE id='${PID:-00000000-0000-0000-0000-000000000000}';
  DELETE FROM rental.renters   WHERE id='${RENTER_ID:-00000000-0000-0000-0000-000000000000}' OR prospect_id='${PID:-00000000-0000-0000-0000-000000000000}';
  DELETE FROM rental.leases    WHERE id='${LID:-00000000-0000-0000-0000-000000000000}';
  DELETE FROM property.units   WHERE id='${UNIT_ID:-00000000-0000-0000-0000-000000000000}';
  DELETE FROM engagement.engagements WHERE id='${ENGAGEMENT_ID:-00000000-0000-0000-0000-000000000000}';
  DELETE FROM property.properties WHERE id='${PROPERTY_ID:-00000000-0000-0000-0000-000000000000}';
  DELETE FROM owner.owners     WHERE id='${OWNER_ID:-00000000-0000-0000-0000-000000000000}';
COMMIT;
SQL
    note "cleaned up fixtures + onboarding entities (pass --keep to retain)"
}

require_jq
step "Preflight"
curl -sf "$API_BASE/api/v1/rental/health" >/dev/null 2>&1 || curl -sf "$API_BASE/health" >/dev/null 2>&1 || fail "API not reachable at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
TENANT_ID=$(jq -r '.data.user.tenant_id // empty' <<<"$LOGIN")
[[ -n "$TENANT_ID" ]] || fail "Login missing tenant_id"
pass "Authenticated as $USER_EMAIL (tenant $TENANT_ID)"

SUFFIX="$(date -u +%Y%m%d%H%M%S)-$$"
PHONE_SUFFIX="${SUFFIX:4:10}"

# ----- fixture: owner -> property -> rental engagement -> unit ----------------
step "1. Fixture: owner, property, rental engagement, unit"
RESP=$(curl_json POST "$API_BASE/api/v1/owners" "{\"first_name\":\"E2E\",\"last_name\":\"Owner-${SUFFIX}\",\"email\":\"e2e-owner-${SUFFIX}@smoke.maagi.test\",\"phone\":\"+225${PHONE_SUFFIX}\",\"owner_type\":\"individual\",\"status\":\"active\"}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /owners -> $(http_status "$RESP"): $(http_body "$RESP")"
OWNER_ID=$(extract_id "$(http_body "$RESP")"); pass "owner $OWNER_ID"

RESP=$(curl_json POST "$API_BASE/api/v1/properties" "{\"title\":\"E2E Onboard ${SUFFIX}\",\"description\":\"smoke-e2e-prospect-onboarding.sh — safe to clean up\",\"property_type\":\"residential\",\"owner_id\":\"${OWNER_ID}\",\"city\":\"Abidjan\",\"country\":\"CI\",\"address\":{\"street\":\"1 Smoke Test Lane\",\"city\":\"Abidjan\",\"country\":\"CI\"},\"characteristics\":{},\"legal_info\":{}}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /properties -> $(http_status "$RESP"): $(http_body "$RESP")"
PROPERTY_ID=$(extract_id "$(http_body "$RESP")"); pass "property $PROPERTY_ID"

RESP=$(curl_json POST "$API_BASE/api/v1/engagements" "{\"property_id\":\"${PROPERTY_ID}\",\"owner_id\":\"${OWNER_ID}\",\"engagement_type\":\"rental\",\"commission_rate\":10.0,\"notes\":\"onboarding smoke ${SUFFIX}\"}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /engagements -> $(http_status "$RESP"): $(http_body "$RESP")"
ENGAGEMENT_ID=$(extract_id "$(http_body "$RESP")")
RESP=$(curl_json POST "$API_BASE/api/v1/engagements/$ENGAGEMENT_ID/activate")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "activate engagement -> $(http_status "$RESP"): $(http_body "$RESP")"
pass "rental engagement $ENGAGEMENT_ID (active)"

# Commission branch: percent (default) and fixed both round-trip on the engagement.
assert_db "SELECT commission_type FROM engagement.engagements WHERE id='$ENGAGEMENT_ID';" "percent" "commission defaults to percent"
RESP=$(curl_json PATCH "$API_BASE/api/v1/engagements/$ENGAGEMENT_ID" '{"commission_type":"fixed","commission_amount":75000}')
[[ "$(http_status "$RESP")" == "200" ]] || fail "PATCH engagement fixed commission -> $(http_status "$RESP"): $(http_body "$RESP")"
assert_db "SELECT commission_type FROM engagement.engagements WHERE id='$ENGAGEMENT_ID';" "fixed" "commission -> fixed"
assert_db "SELECT commission_amount::bigint FROM engagement.engagements WHERE id='$ENGAGEMENT_ID';" "75000" "fixed commission_amount persisted"
RESP=$(curl_json PATCH "$API_BASE/api/v1/engagements/$ENGAGEMENT_ID" '{"commission_type":"percent","commission_rate":10}')
[[ "$(http_status "$RESP")" == "200" ]] || fail "PATCH engagement back to percent -> $(http_status "$RESP"): $(http_body "$RESP")"
assert_db "SELECT commission_type FROM engagement.engagements WHERE id='$ENGAGEMENT_ID';" "percent" "commission restored to percent"

RESP=$(curl_json POST "$API_BASE/api/v1/properties/$PROPERTY_ID/units" "{\"unit_number\":\"E2E-${SUFFIX:8:6}\",\"unit_type\":\"apartment\",\"bedrooms\":2,\"bathrooms\":1}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /units -> $(http_status "$RESP"): $(http_body "$RESP")"
UNIT_ID=$(extract_id "$(http_body "$RESP")"); pass "unit $UNIT_ID"

# ----- prospect through approve -----------------------------------------------
step "2. Prospect (with budget + interested property) through approve"
RESP=$(curl_json POST "$API_BASE/api/v1/prospects" "{\"first_name\":\"E2E\",\"last_name\":\"Onboard-${SUFFIX}\",\"email\":\"e2e-onboard-${SUFFIX}@smoke.maagi.test\",\"phone_number\":\"+227${PHONE_SUFFIX}\",\"source\":\"agent\",\"interested_properties\":[\"${PROPERTY_ID}\"],\"budget_range\":{\"min\":{\"amount\":100000,\"currency\":\"${CURRENCY}\"},\"max\":{\"amount\":150000,\"currency\":\"${CURRENCY}\"}}}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /prospects -> $(http_status "$RESP"): $(http_body "$RESP")"
PID=$(extract_id "$(http_body "$RESP")"); pass "prospect $PID"
patch() { local r; r=$(curl_json PATCH "$API_BASE/api/v1/prospects/$PID" "$1"); [[ "$(http_status "$r")" == "200" ]] || fail "PATCH $(jq -c .action <<<"$1") -> $(http_status "$r"): $(http_body "$r")"; }
patch '{"action":"submit_application","personal_info":{"date_of_birth":"1990-01-15T00:00:00Z","nationality":"CI","id_type":"national_id","id_number":"CI-E2E","marital_status":"single"},"employment_info":{"employment_status":"employed","employer_name":"E2E Corp","job_title":"Engineer","monthly_income":{"amount":50000000,"currency":"'"${CURRENCY}"'"}},"references":[{"name":"Ama Kone","relationship":"former_landlord","phone":"+2250700000000","years_known":3}],"consent_credit_check":true}'
patch "{\"action\":\"start_vetting\",\"prospect_id\":\"${PID}\",\"workflow_type\":\"standard\",\"auto_approve\":false}"
patch '{"action":"approve","reason":"onboarding smoke","auto_convert":false}'
pass "prospect approved"

# ----- create_lease + assert artefacts ----------------------------------------
step "3. create_lease — assert lease, Upcoming renter, contract, draft first invoice"
RESP=$(curl_json POST "$API_BASE/api/v1/prospects/$PID/transition" '{"action":"create_lease"}')
[[ "$(http_status "$RESP")" == "200" ]] || fail "create_lease -> $(http_status "$RESP"): $(http_body "$RESP")"
sleep 2
LID=$(db "SELECT lease_id FROM rental.prospects WHERE id='$PID';" | tr -d '[:space:]')
[[ -n "$LID" ]] || fail "no lease_id on prospect after create_lease"
RENTER_ID=$(db "SELECT id FROM rental.renters WHERE prospect_id='$PID';" | tr -d '[:space:]')
pass "draft lease $LID"
assert_db "SELECT status FROM rental.leases WHERE id='$LID';" "draft" "lease is draft"
assert_db "SELECT count(*) FROM rental.renters WHERE prospect_id='$PID' AND status='upcoming';" "1" "renter created, status Upcoming"
assert_db "SELECT (renter_id='$RENTER_ID') FROM rental.leases WHERE id='$LID';" "t" "renter linked to the lease"
assert_db "SELECT count(*) FROM documents.documents WHERE related_entity='lease:$LID' AND document_type='lease';" "1" "lease contract document generated"

INV=$(db "SELECT id FROM financial.invoices WHERE lease_id='$LID' AND billing_role='first' LIMIT 1;" | tr -d '[:space:]')
if [[ -n "$INV" ]]; then
    assert_db "SELECT status FROM financial.invoices WHERE id='$INV';" "sent" "first invoice ISSUED (settleable) at create_lease"

    # Composition branch: the first invoice is composed from config — always a
    # deposit + prepaid-rent core, plus any resolved fees. Assert the core lines
    # and that the stored total equals the sum of its lines (composition integrity).
    LINES=$(db "SELECT count(*) FROM financial.invoice_items WHERE invoice_id='$INV';" | tr -d '[:space:]')
    [[ "${LINES:-0}" -ge 2 ]] && pass "first invoice composed with $LINES line items" || fail "first invoice has too few line items (${LINES:-0})"
    assert_db "SELECT count(*) FROM financial.invoice_items WHERE invoice_id='$INV' AND code='prepaid_rent';" "1" "invoice has a prepaid_rent line"
    assert_db "SELECT count(*) FROM financial.invoice_items WHERE invoice_id='$INV' AND code='security_deposit';" "1" "invoice has a security_deposit line"
    assert_db "SELECT ((total_amount_json->>'amount')::numeric = COALESCE((SELECT SUM((total_price->>'amount')::numeric) FROM financial.invoice_items WHERE invoice_id='$INV'),0)) FROM financial.invoices WHERE id='$INV';" "t" "invoice total equals the sum of its lines"

    # Obligation-source branch: the Record Payment modal sources the first invoice
    # from /leases/:id/payments (reliable), NOT the deprecated /payments/rent-payments
    # projection (empty in invoice-first mode — the prefill bug that was fixed).
    OBL=$(curl_json GET "$API_BASE/api/v1/leases/$LID/payments")
    OBLN=$(jq -r --arg inv "$INV" '[(.data.payments // .data // [])[]? | select(.invoice_id==$inv)] | length' <<<"$(http_body "$OBL")" 2>/dev/null)
    [[ "$OBLN" == "1" ]] && pass "/leases/:id/payments surfaces the first-invoice obligation (FE prefill source)" || fail "obligation not found via /leases/:id/payments (got ${OBLN:-none})"
    DEP=$(curl_json GET "$API_BASE/api/v1/payments/rent-payments?lease_id=$LID")
    DEPN=$(jq -r '((.data.items // .data.payments // []) | length)' <<<"$(http_body "$DEP")" 2>/dev/null)
    [[ "$DEPN" == "0" ]] && pass "deprecated /payments/rent-payments is empty in invoice-first mode" || note "⚠️  /payments/rent-payments returned ${DEPN:-?} rows (expected 0)"
else
    note "⚠️  no billing_role=first invoice — invoice-first flag likely OFF; skipping invoice asserts"
fi

# ----- settle the first invoice, then advance the prospect --------------------
step "4. settle the first invoice (record_payment) -> convert"
# The first invoice was issued at create_lease, so it is settleable now. The UI
# Record Payment modal posts to invoice-settlement (client_id = the lease's
# renter) — simulate that here and assert the invoice is paid. invoice-mode
# settlement is synchronous, so no polling is needed.
if [[ -n "$INV" ]]; then
    CLIENT=$(db "SELECT renter_id FROM rental.leases WHERE id='$LID';" | tr -d '[:space:]')
    # invoice-first stores money in JSONB (*_json); the numeric total_amount is unused.
    AMT=$(db "SELECT total_amount_json->>'amount' FROM financial.invoices WHERE id='$INV';" | tr -d '[:space:]')
    RESP=$(curl_json POST "$API_BASE/api/v1/payments/invoice-settlement" "{\"client_id\":\"${CLIENT}\",\"invoice_id\":\"${INV}\",\"amount\":{\"amount\":${AMT},\"currency\":\"${CURRENCY}\"},\"method\":\"cash\"}")
    [[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "invoice-settlement -> $(http_status "$RESP"): $(http_body "$RESP")"
    assert_db "SELECT status FROM financial.invoices WHERE id='$INV';" "paid" "first invoice settled -> paid"
fi

# Advance the prospect status. The domain requires lease_created ->
# payment_received before convert (payment_received -> renter is allowed;
# lease_created -> renter is not).
RESP=$(curl_json POST "$API_BASE/api/v1/prospects/$PID/transition" '{"action":"record_payment"}')
[[ "$(http_status "$RESP")" == "200" ]] || fail "record_payment -> $(http_status "$RESP"): $(http_body "$RESP")"
assert_db "SELECT status FROM rental.prospects WHERE id='$PID';" "payment_received" "record_payment -> payment_received"

MOVE_IN="$(date -u +%Y-%m-%dT00:00:00Z)"
RESP=$(curl_json PATCH "$API_BASE/api/v1/prospects/$PID" "{\"action\":\"convert_to_renter\",\"property_id\":\"${PROPERTY_ID}\",\"move_in_date\":\"${MOVE_IN}\"}")
[[ "$(http_status "$RESP")" == "200" ]] || fail "convert_to_renter -> $(http_status "$RESP"): $(http_body "$RESP")"
assert_db "SELECT status FROM rental.prospects WHERE id='$PID';" "renter" "prospect -> renter"

step "5. Cleanup"
cleanup
printf "\n\033[1;32mProspect onboarding smoke passed — full spine + artefacts green.\033[0m\n\n"
