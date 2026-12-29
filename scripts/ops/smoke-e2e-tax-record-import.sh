#!/usr/bin/env bash
# =============================================================================
# E2E Smoke — the tax opening position import lands on the tax files
# =============================================================================
#
# Imports one opening position row (entity_type tax_records, property tax redesign P0.4e) for an owner whose
# tax file of the fiscal year exists (default: the test owner "E2E Tax"), then checks through the API that:
#   - the row is applied, and the tax file carries the estimate communicated, last year's tax and the internal note
#   - the agency's currency is used for the amounts ("250 000 FCFA" is read as 250000)
#   - importing the same file again changes nothing (no second notice, the same figures)
# The row names no notice total, so the tax file's notice is left as it is.
#
# API only. Prerequisites: API at API_BASE (default http://localhost:8080); jq; an agency user with
# tenant:bulk_import and tax:manage; the fiscal year open. WRITES to the logged-in tenant: the test owner's tax file
# keeps the imported estimate, last year's tax and note.
#
# Usage:
#   USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-tax-record-import.sh
#   OWNER_SEARCH="E2E Tax" TAX_YEAR=2026 USER_EMAIL=... USER_PASSWORD=... bash scripts/ops/smoke-e2e-tax-record-import.sh
#
# Exit: 0 = all checks passed; 1 = a check failed
# =============================================================================

set -uo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
USER_EMAIL="${USER_EMAIL:-admin@e2e-agency.test}"
USER_PASSWORD="${USER_PASSWORD:-password123}"
OWNER_SEARCH="${OWNER_SEARCH:-E2E Tax}"
TAX_YEAR="${TAX_YEAR:-$(date +%Y)}"

case "${1:-}" in -h|--help) sed -n '/^# E2E Smoke/,/^# ===/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;; esac

pass() { printf '\033[32m  PASS\033[0m  %s\n' "$1"; }
note() { printf '        %s\n' "$1"; }
step() { printf '\n\033[1;36m== %s ==\033[0m\n' "$1"; }
fail() { printf '\033[31m  FAIL\033[0m  %s\n' "$1"; exit 1; }
expect_eq() { [[ "$2" == "$3" ]] && pass "$1 = $2" || fail "$1: got '$2', want '$3'"; }

TOKEN=$(curl -s -X POST "$API_BASE/api/v1/auth/login" -H "Content-Type: application/json" \
    -d "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PASSWORD\"}" | jq -r '.data.access_token // empty')
[[ -n "$TOKEN" ]] || fail "Login failed for $USER_EMAIL"
pass "Authenticated as $USER_EMAIL"
AUTH=(-H "Authorization: Bearer $TOKEN")
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

step "1. The owner and their tax file of $TAX_YEAR"
SEARCH=$(jq -rn --arg s "$OWNER_SEARCH" '$s|@uri')
REG=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/register?fiscal_year=$TAX_YEAR&search=$SEARCH")
DOSSIER_ID=$(jq -r '.data.rows[0].dossier_id // empty' <<<"$REG")
CODE=$(jq -r '.data.rows[0].owner.code // empty' <<<"$REG")
[[ -n "$DOSSIER_ID" && -n "$CODE" ]] || fail "no tax file of $TAX_YEAR with an owner code for \"$OWNER_SEARCH\""
NOTICES_BEFORE=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/dossiers/$DOSSIER_ID" | jq '[.data.notices[] | select(.status != "cancelled")] | length')
pass "tax file $DOSSIER_ID (owner $CODE, $NOTICES_BEFORE notice(s))"

import_row() {
    RESP=$(curl -s -X POST "${AUTH[@]}" -F "entity_type=tax_records" -F "file=@$TMP/opening.csv;type=text/csv" "$API_BASE/api/v1/imports/jobs")
    JOB_ID=$(jq -r '.data.job.id // .data.id // empty' <<<"$RESP")
    [[ -n "$JOB_ID" ]] || fail "POST /imports/jobs: $RESP"
    STATUS=""
    for _ in $(seq 1 60); do
        STATUS=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/imports/jobs/$JOB_ID" | jq -r '.data.status // empty')
        [[ "$STATUS" =~ ^(completed|completed_with_errors|failed)$ ]] && break
        sleep 1
    done
    [[ "$STATUS" == "completed" ]] || fail "import job ended $STATUS: $(curl -s "${AUTH[@]}" "$API_BASE/api/v1/imports/jobs/$JOB_ID/report" | jq -c '.data' | cut -c1-400)"
    pass "import job $JOB_ID completed"
}

step "2. Import the opening position"
printf 'owner_code,property_code,fiscal_year,estimated_total,previous_year_total,internal_notes,cadastral_reference\n' > "$TMP/opening.csv"
PROPERTY=$(jq -r '.data.rows[0].properties[0].code // empty' <<<"$REG")
CADASTRAL=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/dossiers/$DOSSIER_ID" | jq -r '.data.taxable_asset.authority_reference // .data.asset_authority_reference // empty')
printf '%s,%s,%s,250 000 FCFA,240000,Smoke: notice requested from the tax office,%s\n' "$CODE" "$PROPERTY" "$TAX_YEAR" "$CADASTRAL" >> "$TMP/opening.csv"
import_row

step "3. What the tax file carries"
FILE=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/dossiers/$DOSSIER_ID")
expect_eq "estimate" "$(jq -r '.data.estimated_total' <<<"$FILE")" "250000"
expect_eq "last year" "$(jq -r '.data.previous_year_total' <<<"$FILE")" "240000"
expect_eq "internal note" "$(jq -r '.data.internal_note' <<<"$FILE")" "Smoke: notice requested from the tax office"

step "4. The same file again changes nothing"
import_row
FILE=$(curl -s "${AUTH[@]}" "$API_BASE/api/v1/tax/dossiers/$DOSSIER_ID")
expect_eq "notices" "$(jq '[.data.notices[] | select(.status != "cancelled")] | length' <<<"$FILE")" "$NOTICES_BEFORE"
expect_eq "estimate" "$(jq -r '.data.estimated_total' <<<"$FILE")" "250000"

printf '\n\033[1;32mTax opening position import smoke passed.\033[0m\n'
