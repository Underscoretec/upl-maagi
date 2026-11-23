#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — Prospect create_lease WITH operator inputs (Deliverable A)
# =============================================================================
#
# The prospect pipeline's create_lease step used to fire with no payload and
# build the draft lease from blind budget-derived defaults. It now accepts an
# optional `lease` payload (the create-lease wizard inputs) on the transition,
# honouring the operator's rent / composition / agency-commission override while
# still forcing the unit (from the prospect), the renter (linked later) and draft
# status. This smoke drives that new path over the API and asserts every branch:
#
#   [fixture] owner -> property -> rental engagement (percent 10%) -> unit
#
#   A. percent override + composition  — create_lease { lease: { rent 250000,
#        lease_type residential, composition enregistrement, commission percent 7.5 } }
#        asserts: the draft lease takes the PAYLOAD rent (250000), not the budget
#        max (150000) → proves the payload is honoured over blind defaults;
#        lease_type + composition persisted; and a lease-scope commission_rules
#        row (scope=lease, calc_type=percentage, rate_bp=750) was written.
#   B. fixed override — create_lease { lease: { commission fixed 50000 } }
#        asserts: a lease-scope commission_rules row (calc_type=fixed,
#        amount_json.amount=50000).
#   C. no override (nil branch) — create_lease { lease: { ...no commission... } }
#        asserts: NO lease-scope commission_rules row (the lease inherits the
#        engagement/owner rate) — the resolver fallback stays intact.
#   D. proforma lifecycle + agency-owner approval (create-lease UX consolidation)
#        approve → no proforma PDF; PUT /prospects/:id/lease-terms with terms that
#        differ from the defaults (3-month deposit + a custom fee) → draft lease +
#        per-lease inputs stored, live approval evaluation lists exactly those two;
#        issue → terms locked (409 PROFORMA_TERMS_LOCKED), create_lease refused
#        (409 PROFORMA_NOT_AGREED); accept without justification → 400; with →
#        pending_approval; a non-approver cannot decide (403); reject without note
#        → 400, with note → v2 draft; v2 default terms → no approval; issue +
#        accept → agreed + proforma PDF; create_lease (no payload) finalizes the
#        SAME draft lease and the first invoice total equals the agreed proforma.
#
# The commission-override write is a best-effort, lease-scope financial rule, so
# the assertions are DB-side; the flow is driven over the API. Auto-detects
# podman/docker; override with DB_CONTAINER / DB_USER_PG / DB_NAME / CONTAINER_CLI.
#
# Prereqs: API at API_BASE (default http://localhost:8080); jq; an agency-tier
# user (dev seed: admin@maagi-demo.com) — system-tier users 403 on tenant writes.
#
# Usage:
#   bash scripts/ops/smoke-e2e-prospect-create-lease-inputs.sh         # run + clean up
#   bash scripts/ops/smoke-e2e-prospect-create-lease-inputs.sh --keep  # run + retain
#
# The approval decision needs leases:approve_terms (USER_EMAIL, default the agency
# admin, holds it); NON_APPROVER_EMAIL (default agency@maagi-demo.com) must not.
#
# Exit: 0 = all four branches passed; 1 = a step failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@maagi-demo.com}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
NON_APPROVER_EMAIL="${NON_APPROVER_EMAIL:-agency@maagi-demo.com}"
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
extract_id() { jq -r '.data.id // .data.owner.id // .data.property.id // .data.engagement.id // .data.unit.id // .data.prospect.id // empty' <<<"$1"; }
require_jq() { command -v jq >/dev/null || fail "jq not installed"; }

CLI=""
db() {
    [[ -z "$CLI" ]] && { cli="$CONTAINER_CLI"; [[ -z "$cli" ]] && { command -v podman >/dev/null && cli=podman || cli=docker; }; CLI="$cli"; }
    "$CLI" exec -i "$DB_CONTAINER" psql -tAq -U "$DB_USER_PG" -d "$DB_NAME" -c "$1" 2>/dev/null
}
assert_db() { # query expected label
    local got; got=$(db "$1" | tr -d '[:space:]')
    [[ "$got" == "$2" ]] && pass "$3 ($got)" || fail "$3 — got '$got', expected '$2'"
}

# Shared fixture + every lease/prospect created this run (for teardown).
OWNER_ID=""; PROPERTY_ID=""; ENGAGEMENT_ID=""
UNIT_IDS=(); LIDS=(); PIDS=()

cleanup() {
    [[ "$KEEP" == "true" ]] && { note "(--keep) leaving fixtures + entities in place"; return; }
    [[ -z "$CLI" ]] && { cli="$CONTAINER_CLI"; [[ -z "$cli" ]] && { command -v podman >/dev/null && cli=podman || cli=docker; }; CLI="$cli"; }
    local lid pid
    for lid in "${LIDS[@]:-}"; do
        [[ -z "$lid" ]] && continue
        "$CLI" exec -i "$DB_CONTAINER" psql -v ON_ERROR_STOP=0 -q -U "$DB_USER_PG" -d "$DB_NAME" >/dev/null 2>&1 <<SQL
BEGIN;
  DELETE FROM financial.commission_rules WHERE scope='lease' AND scope_id='$lid';
  DELETE FROM financial.ledger_entries le USING financial.transactions t WHERE le.transaction_id=t.id AND t.source_id IN (SELECT id FROM financial.invoices WHERE lease_id='$lid');
  DELETE FROM financial.transactions WHERE source_id IN (SELECT id FROM financial.invoices WHERE lease_id='$lid');
  DELETE FROM financial.invoice_items WHERE invoice_id IN (SELECT id FROM financial.invoices WHERE lease_id='$lid');
  DELETE FROM financial.invoices WHERE lease_id='$lid';
  DELETE FROM financial.renter_accounts WHERE lease_id='$lid';
  DELETE FROM documents.documents WHERE related_entity='lease:$lid';
  DELETE FROM config.entity_config_versions WHERE entity_type='lease' AND entity_id='$lid';
  DELETE FROM config.entity_configs WHERE entity_type='lease' AND entity_id='$lid';
  UPDATE rental.leases SET renter_id=NULL WHERE id='$lid';
  DELETE FROM rental.leases WHERE id='$lid';
COMMIT;
SQL
    done
    for pid in "${PIDS[@]:-}"; do
        [[ -z "$pid" ]] && continue
        "$CLI" exec -i "$DB_CONTAINER" psql -v ON_ERROR_STOP=0 -q -U "$DB_USER_PG" -d "$DB_NAME" >/dev/null 2>&1 <<SQL
BEGIN;
  DELETE FROM rental.prospect_lifecycle_events WHERE prospect_id='$pid';
  DELETE FROM rental.prospect_proformas WHERE prospect_id='$pid';
  DELETE FROM documents.documents WHERE related_entity='prospect:$pid';
  DELETE FROM rental.renters WHERE prospect_id='$pid';
  DELETE FROM rental.prospects WHERE id='$pid';
COMMIT;
SQL
    done
    local u
    for u in "${UNIT_IDS[@]:-}"; do
        [[ -z "$u" ]] && continue
        "$CLI" exec -i "$DB_CONTAINER" psql -v ON_ERROR_STOP=0 -q -U "$DB_USER_PG" -d "$DB_NAME" >/dev/null 2>&1 \
            -c "DELETE FROM property.units WHERE id='$u';"
    done
    "$CLI" exec -i "$DB_CONTAINER" psql -v ON_ERROR_STOP=0 -q -U "$DB_USER_PG" -d "$DB_NAME" >/dev/null 2>&1 <<SQL
BEGIN;
  DELETE FROM engagement.engagements WHERE id='${ENGAGEMENT_ID:-00000000-0000-0000-0000-000000000000}';
  DELETE FROM property.properties  WHERE id='${PROPERTY_ID:-00000000-0000-0000-0000-000000000000}';
  DELETE FROM owner.owners         WHERE id='${OWNER_ID:-00000000-0000-0000-0000-000000000000}';
COMMIT;
SQL
    note "cleaned up fixtures + create-lease-inputs entities (pass --keep to retain)"
}

require_jq
step "Preflight"
curl -sf "$API_BASE/health" >/dev/null 2>&1 || fail "API not reachable at $API_BASE"
LOGIN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}")
TOKEN=$(jq -r '.data.access_token // empty' <<<"$LOGIN")
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
TENANT_ID=$(jq -r '.data.user.tenant_id // empty' <<<"$LOGIN")
pass "Authenticated as $USER_EMAIL (tenant $TENANT_ID)"

SUFFIX="$(date -u +%Y%m%d%H%M%S)-$$"
PHONE_SUFFIX="${SUFFIX:4:10}"
START_DATE="$(date -u +%Y-%m-%dT00:00:00Z)"
END_DATE="$(date -u -v+1y +%Y-%m-%dT00:00:00Z 2>/dev/null || date -u -d '+1 year' +%Y-%m-%dT00:00:00Z)"

# ----- shared fixture: owner -> property -> rental engagement -> unit ----------
step "1. Fixture: owner, property, rental engagement (percent 10%), unit"
RESP=$(curl_json POST "$API_BASE/api/v1/owners" "{\"first_name\":\"E2E\",\"last_name\":\"Owner-${SUFFIX}\",\"email\":\"e2e-owner-${SUFFIX}@smoke.maagi.test\",\"phone\":\"+225${PHONE_SUFFIX}\",\"owner_type\":\"individual\",\"status\":\"active\"}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /owners -> $(http_status "$RESP"): $(http_body "$RESP")"
OWNER_ID=$(extract_id "$(http_body "$RESP")"); pass "owner $OWNER_ID"

RESP=$(curl_json POST "$API_BASE/api/v1/properties" "{\"title\":\"E2E CreateLeaseInputs ${SUFFIX}\",\"description\":\"smoke-e2e-prospect-create-lease-inputs.sh — safe to clean up\",\"property_type\":\"residential\",\"owner_id\":\"${OWNER_ID}\",\"city\":\"Abidjan\",\"country\":\"CI\",\"address\":{\"street\":\"1 Smoke Test Lane\",\"city\":\"Abidjan\",\"country\":\"CI\"},\"characteristics\":{},\"legal_info\":{}}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /properties -> $(http_status "$RESP"): $(http_body "$RESP")"
PROPERTY_ID=$(extract_id "$(http_body "$RESP")"); pass "property $PROPERTY_ID"

RESP=$(curl_json POST "$API_BASE/api/v1/engagements" "{\"property_id\":\"${PROPERTY_ID}\",\"owner_id\":\"${OWNER_ID}\",\"engagement_type\":\"rental\",\"commission_rate\":10.0,\"notes\":\"create-lease-inputs smoke ${SUFFIX}\"}")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "POST /engagements -> $(http_status "$RESP"): $(http_body "$RESP")"
ENGAGEMENT_ID=$(extract_id "$(http_body "$RESP")")
RESP=$(curl_json POST "$API_BASE/api/v1/engagements/$ENGAGEMENT_ID/activate")
[[ "$(http_status "$RESP")" =~ ^20[01]$ ]] || fail "activate engagement -> $(http_status "$RESP"): $(http_body "$RESP")"
pass "rental engagement $ENGAGEMENT_ID (active)"

# One unit per branch — a unit can hold only one non-overlapping lease per period,
# so the three create_lease calls each need their own unit.
NEW_UNIT=""
UNIT_N=0
make_unit() {
    UNIT_N=$((UNIT_N + 1))
    local r
    r=$(curl_json POST "$API_BASE/api/v1/properties/$PROPERTY_ID/units" "{\"unit_number\":\"E2E-${SUFFIX:8:6}-${UNIT_N}\",\"unit_type\":\"apartment\",\"bedrooms\":2,\"bathrooms\":1}")
    [[ "$(http_status "$r")" =~ ^20[01]$ ]] || fail "POST /units -> $(http_status "$r"): $(http_body "$r")"
    NEW_UNIT=$(extract_id "$(http_body "$r")")
}
make_unit; UNIT_A="$NEW_UNIT"; UNIT_IDS+=("$UNIT_A")
make_unit; UNIT_B="$NEW_UNIT"; UNIT_IDS+=("$UNIT_B")
make_unit; UNIT_C="$NEW_UNIT"; UNIT_IDS+=("$UNIT_C")
make_unit; UNIT_D="$NEW_UNIT"; UNIT_IDS+=("$UNIT_D")
pass "units $UNIT_A, $UNIT_B, $UNIT_C, $UNIT_D"

# make_prospect <tag> -> sets NEW_PID to the approved prospect id (budget max
# 150000). Each prospect gets a unique phone (shared phones 409 on uniqueness).
# Sets a global rather than echoing so fail() aborts the MAIN shell, not a
# command-substitution subshell (where its exit + diagnostics would be lost).
PROSPECT_N=0
NEW_PID=""
make_prospect() {
    local tag=$1 r pid
    PROSPECT_N=$((PROSPECT_N + 1))
    local phone="+227${PHONE_SUFFIX:0:9}${PROSPECT_N}"
    r=$(curl_json POST "$API_BASE/api/v1/prospects" "{\"first_name\":\"E2E\",\"last_name\":\"CLI-${tag}-${SUFFIX}\",\"email\":\"e2e-cli-${tag}-${SUFFIX}@smoke.maagi.test\",\"phone_number\":\"${phone}\",\"source\":\"agent\",\"interested_properties\":[\"${PROPERTY_ID}\"],\"budget_range\":{\"min\":{\"amount\":100000,\"currency\":\"${CURRENCY}\"},\"max\":{\"amount\":150000,\"currency\":\"${CURRENCY}\"}}}")
    [[ "$(http_status "$r")" =~ ^20[01]$ ]] || fail "POST /prospects ($tag) -> $(http_status "$r"): $(http_body "$r")"
    pid=$(extract_id "$(http_body "$r")")
    local p
    for p in \
      '{"action":"submit_application","personal_info":{"date_of_birth":"1990-01-15T00:00:00Z","nationality":"CI","id_type":"national_id","id_number":"CI-E2E","marital_status":"single"},"employment_info":{"employment_status":"employed","employer_name":"E2E Corp","job_title":"Engineer","monthly_income":{"amount":50000000,"currency":"'"${CURRENCY}"'"}},"references":[{"name":"Ama Kone","relationship":"former_landlord","phone":"+2250700000000","years_known":3}],"consent_credit_check":true}' \
      "{\"action\":\"start_vetting\",\"prospect_id\":\"${pid}\",\"workflow_type\":\"standard\",\"auto_approve\":false}" \
      '{"action":"approve","reason":"create-lease-inputs smoke","auto_convert":false}'; do
        r=$(curl_json PATCH "$API_BASE/api/v1/prospects/$pid" "$p")
        [[ "$(http_status "$r")" == "200" ]] || fail "PATCH $(jq -c .action <<<"$p") ($tag) -> $(http_status "$r"): $(http_body "$r")"
    done
    NEW_PID="$pid"
}

# fire_create_lease <prospect-id> <lease-json> -> sets NEW_LID to the draft lease id
NEW_LID=""
fire_create_lease() {
    local pid=$1 lease=$2 r lid
    r=$(curl_json POST "$API_BASE/api/v1/prospects/$pid/transition" "{\"action\":\"create_lease\",\"lease\":$lease}")
    [[ "$(http_status "$r")" == "200" ]] || fail "create_lease transition -> $(http_status "$r"): $(http_body "$r")"
    sleep 2
    lid=$(db "SELECT lease_id FROM rental.prospects WHERE id='$pid';" | tr -d '[:space:]')
    [[ -n "$lid" ]] || fail "no lease_id on prospect $pid after create_lease"
    NEW_LID="$lid"
}

# ----- Branch A: percent override + composition + payload-honoured rent --------
step "A. create_lease with { rent 250000, residential, enregistrement, commission percent 7.5 }"
make_prospect A; PID_A="$NEW_PID"; PIDS+=("$PID_A")
LEASE_A="{\"unit_id\":\"${UNIT_A}\",\"monthly_rent\":{\"amount\":250000,\"currency\":\"${CURRENCY}\"},\"security_deposit\":{\"amount\":500000,\"currency\":\"${CURRENCY}\"},\"start_date\":\"${START_DATE}\",\"end_date\":\"${END_DATE}\",\"lease_type\":\"residential\",\"composition_choice\":\"enregistrement\",\"commission_override\":{\"type\":\"percent\",\"rate_percent\":7.5}}"
fire_create_lease "$PID_A" "$LEASE_A"; LID_A="$NEW_LID"; LIDS+=("$LID_A")
pass "draft lease $LID_A"
# payload honoured over blind budget default (budget max was 150000)
assert_db "SELECT (monthly_rent->>'amount')::bigint FROM rental.leases WHERE id='$LID_A';" "250000" "rent is the PAYLOAD rent (250000), not the budget max (150000)"
assert_db "SELECT lease_type FROM rental.leases WHERE id='$LID_A';" "residential" "lease_type persisted from payload"
assert_db "SELECT first_payment_composition_choice FROM rental.leases WHERE id='$LID_A';" "enregistrement" "composition choice persisted from payload"
# lease-scope commission override rule written (percentage, 7.5% = 750 bp)
assert_db "SELECT count(*) FROM financial.commission_rules WHERE scope='lease' AND scope_id='$LID_A' AND kind='management' AND calc_type='percentage' AND rate_bp=750;" "1" "lease-scope percentage commission rule written (rate_bp=750)"

# ----- Branch B: fixed override ------------------------------------------------
step "B. create_lease with { commission fixed 50000 }"
make_prospect B; PID_B="$NEW_PID"; PIDS+=("$PID_B")
LEASE_B="{\"unit_id\":\"${UNIT_B}\",\"monthly_rent\":{\"amount\":300000,\"currency\":\"${CURRENCY}\"},\"security_deposit\":{\"amount\":600000,\"currency\":\"${CURRENCY}\"},\"start_date\":\"${START_DATE}\",\"end_date\":\"${END_DATE}\",\"lease_type\":\"residential\",\"commission_override\":{\"type\":\"fixed\",\"amount\":{\"amount\":50000,\"currency\":\"${CURRENCY}\"}}}"
fire_create_lease "$PID_B" "$LEASE_B"; LID_B="$NEW_LID"; LIDS+=("$LID_B")
pass "draft lease $LID_B"
assert_db "SELECT count(*) FROM financial.commission_rules WHERE scope='lease' AND scope_id='$LID_B' AND calc_type='fixed';" "1" "lease-scope fixed commission rule written"
assert_db "SELECT amount_json->>'amount' FROM financial.commission_rules WHERE scope='lease' AND scope_id='$LID_B' AND calc_type='fixed' LIMIT 1;" "50000" "fixed commission amount persisted (50000)"

# ----- Branch C: no override (nil branch) -> no lease-scope rule ---------------
step "C. create_lease with NO commission override -> inherits engagement (no lease rule)"
make_prospect C; PID_C="$NEW_PID"; PIDS+=("$PID_C")
LEASE_C="{\"unit_id\":\"${UNIT_C}\",\"monthly_rent\":{\"amount\":200000,\"currency\":\"${CURRENCY}\"},\"security_deposit\":{\"amount\":400000,\"currency\":\"${CURRENCY}\"},\"start_date\":\"${START_DATE}\",\"end_date\":\"${END_DATE}\",\"lease_type\":\"residential\"}"
fire_create_lease "$PID_C" "$LEASE_C"; LID_C="$NEW_LID"; LIDS+=("$LID_C")
pass "draft lease $LID_C"
assert_db "SELECT (monthly_rent->>'amount')::bigint FROM rental.leases WHERE id='$LID_C';" "200000" "rent is the payload rent (200000)"
assert_db "SELECT count(*) FROM financial.commission_rules WHERE scope='lease' AND scope_id='$LID_C';" "0" "NO lease-scope commission rule (inherits engagement rate)"

# ----- Branch D: proforma lifecycle + agency-owner approval ---------------------
step "D. proforma: terms on a draft lease, approval when they differ from the defaults"
make_prospect D; PID_D="$NEW_PID"; PIDS+=("$PID_D")
assert_db "SELECT count(*) FROM documents.documents WHERE related_entity='prospect:$PID_D' AND document_type='proposal_invoice';" "0" "no proforma PDF generated on approve"

# terms_d <deposit-months|''> <painting:true|false> -> lease-terms JSON (rent 200000; no unit listing rent,
# so the reference rent is the lease rent; stamp pages + charges have no agency default)
terms_d() {
    local dep=$1 paint=$2 pp="" fees="[]"
    [[ -n "$dep" ]] && pp=",\"payment_profile\":{\"first_payment\":{\"deposit_months\":${dep}}}"
    [[ "$paint" == "true" ]] && fees="[{\"name\":\"Peinture\",\"amount\":{\"amount\":15000,\"currency\":\"${CURRENCY}\"},\"fee_type\":\"one_time\"}]"
    printf '{"unit_id":"%s","monthly_rent":{"amount":200000,"currency":"%s"},"security_deposit":{"amount":%s,"currency":"%s"},"start_date":"%s","end_date":"%s","lease_type":"residential","composition_choice":"enregistrement","settings":{"first_payment":{"fee_quantities":{"stamp_duty":22},"fee_amounts":{"recurring_fees":10000}}%s},"rental_conditions":{"fees":{"one_time_fees":%s}}}' \
        "$UNIT_D" "$CURRENCY" "$(( ${dep:-2} * 200000 ))" "$CURRENCY" "$START_DATE" "$END_DATE" "$pp" "$fees"
}
pf_status() { jq -r '"\(.data.current.version) \(.data.current.status)"' <<<"$(http_body "$1")"; }
expect() { # resp status code-or-empty label
    local st; st=$(http_status "$1")
    [[ "$st" == "$2" ]] || fail "$4 -> HTTP $st (want $2): $(http_body "$1")"
    [[ -z "$3" || "$(jq -r '.code // empty' <<<"$(http_body "$1")")" == "$3" ]] || fail "$4 -> code $(jq -r .code <<<"$(http_body "$1")") (want $3)"
    pass "$4"
}

R=$(curl_json PUT "$API_BASE/api/v1/prospects/$PID_D/lease-terms" "$(terms_d 3 true)")
expect "$R" 200 "" "save terms that differ from the defaults (3-month deposit + painting)"
LID_D=$(jq -r '.data.lease_id // empty' <<<"$(http_body "$R")"); LIDS+=("$LID_D")
[[ "$(pf_status "$R")" == "1 draft" ]] || fail "expected v1 draft, got $(pf_status "$R")"
DIFF=$(jq -r '[.data.approval.diff[].code] | sort | join(",")' <<<"$(http_body "$R")")
[[ "$(jq -r .data.approval.required <<<"$(http_body "$R")")" == "true" && "$DIFF" == "custom_fee_1,security_deposit" ]] \
    && pass "live evaluation: approval required, diff = $DIFF" || fail "approval evaluation: required/diff = $(jq -c .data.approval <<<"$(http_body "$R")")"
assert_db "SELECT status FROM rental.leases WHERE id='$LID_D';" "draft" "draft lease created at proforma time"
assert_db "SELECT overrides->'billing.first_payment.fee_quantities'->>'stamp_duty' FROM config.entity_configs WHERE entity_type='lease' AND entity_id='$LID_D';" "22" "per-lease stamp pages stored at L3"

R=$(curl_json PATCH "$API_BASE/api/v1/prospects/$PID_D/proforma" '{"action":"issue"}'); expect "$R" 200 "" "send proforma v1"
R=$(curl_json PUT "$API_BASE/api/v1/prospects/$PID_D/lease-terms" "$(terms_d 3 true)"); expect "$R" 409 PROFORMA_TERMS_LOCKED "terms locked once sent"
R=$(curl_json POST "$API_BASE/api/v1/prospects/$PID_D/transition" '{"action":"create_lease"}'); expect "$R" 409 PROFORMA_NOT_AGREED "create_lease refused until agreed"
R=$(curl_json PATCH "$API_BASE/api/v1/prospects/$PID_D/proforma" '{"action":"accept"}'); expect "$R" 400 APPROVAL_JUSTIFICATION_REQUIRED "accept without justification refused"
R=$(curl_json PATCH "$API_BASE/api/v1/prospects/$PID_D/proforma" '{"action":"accept","justification":"No guarantor: 3-month deposit agreed."}')
expect "$R" 200 "" "accept with justification"; [[ "$(pf_status "$R")" == "1 pending_approval" ]] || fail "expected v1 pending_approval, got $(pf_status "$R")"

NA_TOKEN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" -d "{\"email\":\"$NON_APPROVER_EMAIL\",\"password\":\"$USER_PASSWORD\"}" | jq -r '.data.access_token // empty')
if [[ -n "$NA_TOKEN" ]]; then
    st=$(curl -s -o /dev/null -w '%{http_code}' -X PATCH -H "Authorization: Bearer $NA_TOKEN" -H "Content-Type: application/json" \
        -d '{"approval":{"decision":"approved"}}' "$API_BASE/api/v1/prospects/$PID_D/proforma/versions/1")
    [[ "$st" == "403" ]] && pass "non-approver ($NON_APPROVER_EMAIL) cannot decide (403)" || fail "non-approver decide -> $st (want 403)"
else
    note "(skipped non-approver check: could not log in as $NON_APPROVER_EMAIL)"
fi
R=$(curl_json PATCH "$API_BASE/api/v1/prospects/$PID_D/proforma/versions/1" '{"approval":{"decision":"rejected"}}'); expect "$R" 400 APPROVAL_NOTE_REQUIRED "reject without a note refused"
R=$(curl_json PATCH "$API_BASE/api/v1/prospects/$PID_D/proforma/versions/1" '{"approval":{"decision":"rejected","note":"Keep the 2-month deposit; the owner pays the painting."}}')
expect "$R" 200 "" "agency owner rejects with a note"; [[ "$(pf_status "$R")" == "2 draft" ]] || fail "expected v2 draft, got $(pf_status "$R")"

R=$(curl_json PUT "$API_BASE/api/v1/prospects/$PID_D/lease-terms" "$(terms_d '' false)"); expect "$R" 200 "" "v2: back to the default terms"
[[ "$(jq -r '.data.approval.required' <<<"$(http_body "$R")")" == "false" ]] && pass "v2 needs no approval (dropped deposit override cleared)" \
    || fail "v2 still differs: $(jq -c .data.approval <<<"$(http_body "$R")")"
R=$(curl_json PATCH "$API_BASE/api/v1/prospects/$PID_D/proforma" '{"action":"issue"}'); expect "$R" 200 "" "send proforma v2"
AGREED_TOTAL=$(jq -r '.data.current.total_minor' <<<"$(http_body "$R")")
R=$(curl_json PATCH "$API_BASE/api/v1/prospects/$PID_D/proforma" '{"action":"accept"}'); expect "$R" 200 "" "prospect accepted v2"
[[ "$(pf_status "$R")" == "2 agreed" ]] || fail "expected v2 agreed, got $(pf_status "$R")"
sleep 2
# The PDF follows the tenant's configured proposal_invoice output (enabled or not) — on agreement only.
WF=$(curl_json GET "$API_BASE/api/v1/settings/workflows/prospect_to_renter/effective")
PDF_ON=$(jq -r '[.data.active_stages[]?.document_outputs[]? | select(.document_type=="proposal_invoice" and .enabled==true)] | length' <<<"$(http_body "$WF")")
if [[ "${PDF_ON:-0}" -gt 0 ]]; then
    assert_db "SELECT count(*) FROM documents.documents WHERE related_entity='prospect:$PID_D' AND document_type='proposal_invoice';" "1" "proforma PDF generated on agreement (output enabled)"
else
    assert_db "SELECT count(*) FROM documents.documents WHERE related_entity='prospect:$PID_D' AND document_type='proposal_invoice';" "0" "no proforma PDF (tenant has the proforma output disabled)"
fi

R=$(curl_json POST "$API_BASE/api/v1/prospects/$PID_D/transition" '{"action":"create_lease"}'); expect "$R" 200 "" "create_lease (no payload)"
sleep 2
assert_db "SELECT lease_id FROM rental.prospects WHERE id='$PID_D';" "$LID_D" "create_lease finalized the SAME draft lease"
INV_TOTAL=$(db "SELECT COALESCE(total_amount_json->>'amount','') FROM financial.invoices WHERE lease_id='$LID_D' AND billing_role='first' ORDER BY created_at DESC LIMIT 1;" | tr -d '[:space:]')
if [[ -n "$INV_TOTAL" ]]; then
    [[ "$INV_TOTAL" == "$AGREED_TOTAL" ]] && pass "first invoice total = agreed proforma ($INV_TOTAL)" || fail "first invoice $INV_TOTAL != agreed proforma $AGREED_TOTAL"
else
    note "(no first invoice: invoice generation disabled or schedule-mode lease)"
fi

step "Cleanup"
cleanup

printf "\n\033[1;32mCreate-lease-inputs smoke passed — payload honoured; percent/fixed/no-override branches + proforma/approval green.\033[0m\n"
