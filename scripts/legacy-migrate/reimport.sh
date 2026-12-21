#!/usr/bin/env bash
#
# End-to-end legacy re-import for one tenant. Chains the whole manual cycle:
#
#   1. Log in (get a JWT)
#   2. Clean the tenant's data          (scripts/clear_tenant_data.sh --yes)
#   3. Import the legacy combo file      (POST /imports/jobs, entity_type=legacy_combo)
#   4/5. Export bundles — SKIPPED by default (only in the --with-bundle rollback flow)
#   6. Transform the raw payment (+ optional disbursement) files via transform.py
#   7. Import the generated payments      (POST /imports/jobs, entity_type=renter_payments)
#   8. Reconcile invoice schedule         (POST /invoices/reconciliations → poll) —
#      fills the gaps between imported invoices (RECONCILE_FROM..RECONCILE_TO) and drains
#      prepaid credit. Without BILLING_STARTS (the default) the agency is on HOLD: nothing is
#      created after RECONCILE_TO, by this run or the daily invoice run, so the import can be
#      validated against its files (reconcile-import.sh). With BILLING_STARTS (the final
#      re-import before go-live) MAAGI bills from that month: the go-live period is issued when
#      it comes due, and the months between RECONCILE_TO and BILLING_STARTS are never billed
#      (the previous system billed them).
#      Runs LAST, after every import, so it operates on the complete dataset. Skip
#      with --skip-reconcile. The reconcile endpoint requires an agency_admin, so
#      the whole re-import runs as admin@kcra.com (EMAIL default).
#
# Legacy-id resolution (DEFAULT = server-side): the transform emits the legacy ids and the importer
# resolves them to the freshly-created MAAGI entities via entity metadata (no export/bundle round-trip —
# see docs/proposals/agency/bulk-import/legacy-migration/internal-legacy-id-resolution.md). The old
# export+bundle flow is kept as a rollback under --with-bundle: steps 4/5 then export the bundles and the
# transform resolves lease_id / property_id up front. Both land the same MAAGI entities; the importer
# prefers an explicit lease_id/property_id when present, so the two flows are compatible.
#
# Usage:
#   bash scripts/legacy-migrate/reimport.sh [flags]
#
# Flags:
#   --dry-run          Print each step's command; don't clean/import (exports/transform still run read-only-ish)
#   --with-bundle      Rollback to the legacy export+bundle legacy-id resolution (default is server-side,
#                      no export). Re-enables steps 4/5 and passes --bundle/--owner-bundle to the transform.
#   --skip-clean       Don't wipe the tenant (re-run on top of existing data)
#   --skip-preflight   Don't check the input files first. By default every file this run
#                      imports is checked through its mapping (preflight_check.py: empty
#                      amounts/dates, impossible or future dates, conflicting references,
#                      ids missing from COMBO_INPUT, thin months, same-name owners, 0%
#                      commission leases); errors stop the run before anything is changed.
#                      Findings: <examples dir>/preflight-out/findings.csv.
#   --with-agency-report  After the import, run reconcile-import.sh: the import check
#                      (report.md) and the agency data report in French and English
#                      (agency-data-report.{fr,en}.html, and PDF), in <examples dir>/reconcile-out/.
#                      Reads the local database; for a remote one set DB_SSH (see reconcile-import.sh).
#                      Every run also saves the files it used to reconcile-out/last-import.env,
#                      so reconcile-import.sh run on its own finds them without any variable.
#   --skip-combo       Skip the legacy-combo import (assume entities already exist)
#   --payments-only    Only transform + import payments (implies --skip-clean --skip-combo; adds --with-bundle's bundle refresh only if that flag is also set)
#   --with-disbursements  Also TRANSFORM + import owner disbursements
#                      (transform.py --type owner_disbursements, then entity_type=owner_disbursements)
#   --with-renter-balances  Also TRANSFORM + import the pre-window renter opening
#                      balances (transform.py --type renter_opening_balances, then
#                      entity_type=renter_opening_balances). Runs AFTER invoices and
#                      BEFORE payments (a negative balance seeds an on-ledger renter
#                      credit that must exist before anything reads it; a positive one
#                      seeds an opening-balance arrears invoice before statements).
#                      Config: RENTER_OPENBAL_INPUT (default the tenant's 02-Balance_*Dec2025*.csv),
#                      RENTER_OPENBAL_CONFIG (default balance-mapping-dec2025.json).
#                      (--with-opening-balances is a deprecated alias.)
#   --with-owner-balances  Also TRANSFORM + import the pre-window owner opening
#                      balances (transform.py --type owner_opening_balances, then
#                      entity_type=owner_opening_balances). Runs AFTER disbursements.
#                      The A2 "solde proprietaires": solde→balance (scale -1); a negative
#                      balance credits the owner account (agency owes owner), positive
#                      debits it, 0 is skipped. Owner resolved server-side via legacy_owner_id.
#                      Config: OWNER_OPENBAL_INPUT (default the tenant's A2-Solde_Proprietaire_31Dec25.csv),
#                      OWNER_OPENBAL_CONFIG (default owner-balance-mapping.json).
#   --with-expenses    Also TRANSFORM + import owner-borne operating expenses
#                      (transform.py --type expenses via the property bundle, then
#                      entity_type=expenses). Config: EXPENSES_INPUT (default the tenant's
#                      03-Depenses.csv), EXPENSES_CONFIG (default expenses-mapping.json).
#   --statement-lines  With --with-expenses: split the expense file with the statement-line
#                      rules (split_statement_lines.py) instead of the fixed mapping. Each
#                      line becomes an expense (by purpose / category / funding / channel /
#                      recipient), an owner payout, a historical loan payback, or a line
#                      under review; agency charges are skipped. Rules: the platform and
#                      STATEMENT_COUNTRY (default CI) files plus STATEMENT_AGENCY_RULES (default
#                      the tenant's statement-line-rules.json when present). The statement
#                      totals check reads DISB_INPUT; lines naming a date before
#                      STATEMENT_PERIOD_START (default the RECONCILE_FROM month) go to review.
#   --with-premier     Also TRANSFORM + import the first-payment file (one-time move-in
#                      invoices: deposit / prepaid rent / key money / fees). Imported as
#                      the same payment entity, AFTER the recurring payments.
#                      Config: PREMIER_INPUT (default the tenant's 02-Premier_Paiement_*.csv),
#                      PREMIER_CONFIG (default payments-mapping-premier.json).
#   --invoice-first    Accepted for compatibility; the re-import is always invoice-native:
#                      the combo runs with skip_payment_schedule=true (leases land
#                      billing_mode='invoice'), a standalone invoices file is
#                      transformed+imported, and payments settle those invoices via
#                      entity_type=renter_payments_invoice (recorded on
#                      financial.payments).
#                      Extra config: INVOICES_INPUT (raw facture CSV; default the tenant's
#                      01-Facture_*.csv), INVOICES_CONFIG (default mapping-template.json).
#
# Config (env overrides; defaults target the KCRA dev tenant):
#   BASE_URL      API base            (default http://localhost:8080/api/v1)
#   TENANT        example dir slug    (default kcra)
#   EMAIL         login email         (default admin@kcra.com — agency_admin; required for the reconcile step)
#   PASSWORD      login password      (default password123)
#   TENANT_ID     tenant UUID         (default: decoded from the JWT)
#   DB_SSH        user@host of the server whose database the import check reads, for an import
#                 into a server other than this machine (staging: user@rpi5-01). Without it the
#                 check runs only for a local import; otherwise its command is printed.
#   COMBO_INPUT   legacy combo CSV    (REQUIRED for step 3 — the file you import as "Migrate from another system")
#   INVOICE_ID_MODE  preserve|regenerate for inline invoices (default regenerate)
#   PAYMENTS_INPUT   raw renter-payments CSV (default the tenant's 02-Paiements_Locataires_Jan01_Aout31.csv)
#   PAYMENTS_CONFIG  renter-payments mapping config (default payments-mapping-v5.json)
#   RENTER_OPENBAL_INPUT    raw opening-balance CSV     (default the tenant's 02-Balance_Locataires_Dec2025.csv)
#   RENTER_OPENBAL_CONFIG   opening-balance mapping config (default balance-mapping-dec2025.json)
#   PREMIER_INPUT    raw first-payment CSV       (default the tenant's 02-Premier_Paiement_2026-10-09.csv)
#   PREMIER_CONFIG   first-payment mapping config (default payments-mapping-premier.json)
#   DISB_INPUT       raw owner-payments CSV      (default the tenant's 04-Reversements_Proprietaires_*.csv)
#   DISB_CONFIG      owner-disbursements mapping config (default disbursements-mapping-2026.json;
#                    use disbursements-mapping.json for the historical 17-01-01_26-05-06 export)
#   RECONCILE_FROM   first month the reconciliation fills gaps in, YYYY-MM (default 2026-01, the import window start)
#   RECONCILE_TO     last month of the imported data, YYYY-MM (default 2026-08; empty = the current month)
#   BILLING_STARTS   first month MAAGI bills the renters (go-live), YYYY-MM — only for the final re-import
#                    before going live. Default empty: HOLD, nothing is created after RECONCILE_TO.
#                    Saved before the import as the agency setting billing.go_live_month (the month, or
#                    "hold"), which the daily invoice run reads: it never bills a period before the month,
#                    and nothing while on hold. Not shown in the agency's Settings.
#                    Set all three empty to reconcile the old way (fill every missing period up to now).
#   PAYMENTS_SKIP_ROWS / DISB_SKIP_ROWS / RENTER_OPENBAL_SKIP_ROWS / PREMIER_SKIP_ROWS  annotation rows to skip before the header; default 0 (source files mark annotation rows with a leading # — see read_csv)

set -euo pipefail

# ─── Config ─────────────────────────────────────────────────
BASE_URL="${BASE_URL:-http://localhost:8080/api/v1}"
TENANT="${TENANT:-kcra}"
EMAIL="${EMAIL:-admin@kcra.com}"
PASSWORD="${PASSWORD:-password123}"
INVOICE_ID_MODE="${INVOICE_ID_MODE:-regenerate}"
# Reconciliation range (step 8). ${VAR-default}: an explicitly empty value omits the field.
RECONCILE_FROM="${RECONCILE_FROM-2026-01}"
RECONCILE_TO="${RECONCILE_TO-2026-08}"
BILLING_STARTS="${BILLING_STARTS-}"
# Max poll iterations (×2s). Combo schedule generation can be slow on big files.
POLL_MAX_ITERS="${POLL_MAX_ITERS:-900}"

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
EX_DIR="$REPO_ROOT/scripts/legacy-migrate/examples/$TENANT"
PREFIX="$(echo "$TENANT" | tr '[:lower:]' '[:upper:]')"
LEASE_BUNDLE="$EX_DIR/${PREFIX}-leases_export.csv"
PROP_BUNDLE="$EX_DIR/${PREFIX}-properties_export.csv"
PAYMENTS_OUT="$EX_DIR/payments-out/renter-payments.csv"
DISB_OUT="$EX_DIR/disbursements-out/owner-disbursements.csv"
RENTER_OPENBAL_OUT="$EX_DIR/openbal-out/renter-opening-balances.csv"
OWNER_OPENBAL_OUT="$EX_DIR/ownerbal-out/owner-opening-balances.csv"
PREMIER_OUT="$EX_DIR/premier-out/renter-payments.csv"

# ─── Flags ──────────────────────────────────────────────────
DRY_RUN=false; SKIP_CLEAN=false; SKIP_COMBO=false; WITH_DISB=false; INVOICE_FIRST=true
WITH_RENTER_OPENBAL=false; WITH_PREMIER=false; WITH_EXPENSES=false; SKIP_RECONCILE=false; STATEMENT_LINES=false; SKIP_PREFLIGHT=false
WITH_OWNER_OPENBAL=false
WITH_AGENCY_REPORT=false
# Legacy-id resolution mode. Default = SERVER-SIDE: the transform emits legacy ids and the importer
# resolves them to MAAGI entities via entity metadata (no export/bundle round-trip — see
# internal-legacy-id-resolution.md). --with-bundle restores the legacy export+bundle flow as a rollback.
WITH_BUNDLE=false
for arg in "$@"; do
  case "$arg" in
    --dry-run)          DRY_RUN=true ;;
    --with-agency-report) WITH_AGENCY_REPORT=true ;;
    --skip-clean)       SKIP_CLEAN=true ;;
    --skip-combo)       SKIP_COMBO=true ;;
    --payments-only)    SKIP_CLEAN=true; SKIP_COMBO=true ;;
    --with-disbursements) WITH_DISB=true ;;
    --with-renter-balances) WITH_RENTER_OPENBAL=true ;;
    --with-opening-balances) WITH_RENTER_OPENBAL=true; echo "⚠ --with-opening-balances is deprecated; use --with-renter-balances" >&2 ;;
    --with-owner-balances) WITH_OWNER_OPENBAL=true ;;
    --with-premier)     WITH_PREMIER=true ;;
    --with-expenses)    WITH_EXPENSES=true ;;
    --statement-lines)  STATEMENT_LINES=true ;;
    --with-bundle)      WITH_BUNDLE=true ;;
    --skip-reconcile)   SKIP_RECONCILE=true ;;
    --skip-preflight)   SKIP_PREFLIGHT=true ;;
    # Invoice-first re-import: leases land billing_mode='invoice' (combo runs with
    # skip_payment_schedule=true), invoices are imported as a standalone file, and
    # payments settle those invoices (entity_type=renter_payments_invoice).
    # Requires INVOICE_GENERATION_ENABLED=true on the API.
    --invoice-first)    INVOICE_FIRST=true ;;  # always on; kept for compatibility
    *) echo "Unknown flag: $arg"; exit 1 ;;
  esac
done

# Invoice-first inputs (raw legacy invoices/facture file + its transform config).
INVOICES_INPUT="${INVOICES_INPUT:-$EX_DIR/01-Facture_Aout28_V2.csv}"
INVOICES_CONFIG="${INVOICES_CONFIG:-$REPO_ROOT/scripts/legacy-migrate/mapping-template.json}"
INVOICES_OUT="$EX_DIR/invoices-out/invoices.csv"

# Renter-payments transform inputs (the payments settle the imported invoices).
# Default = the Jan–Aug export (v5): one row PER PAYMENT (no aggregation), invoice total
# from mntloyer×periode (not the mntdu running balance), idr → transaction_reference.
# 1782 resolved / 0 rejected. See docs/.../renter-payments-import.md §1.4.
PAYMENTS_INPUT="${PAYMENTS_INPUT:-$EX_DIR/02-Paiements_Locataires_Jan01_Aout31.csv}"
PAYMENTS_CONFIG="${PAYMENTS_CONFIG:-$EX_DIR/payments-mapping-v5.json}"
PAYMENTS_SKIP_ROWS="${PAYMENTS_SKIP_ROWS:-0}"
# Renter opening-balance transform inputs (only used with --with-renter-balances).
# One row per renter-unit; signed montant_reste → arrears invoice (+) / renter credit (−).
RENTER_OPENBAL_INPUT="${RENTER_OPENBAL_INPUT:-$EX_DIR/02-Balance_Locataires_Dec2025.csv}"
RENTER_OPENBAL_CONFIG="${RENTER_OPENBAL_CONFIG:-$EX_DIR/balance-mapping-dec2025.json}"
RENTER_OPENBAL_SKIP_ROWS="${RENTER_OPENBAL_SKIP_ROWS:-0}"
# First-payment (premier) transform inputs (only used with --with-premier).
PREMIER_INPUT="${PREMIER_INPUT:-$EX_DIR/02-Premier_Paiement_2026-10-09.csv}"
PREMIER_CONFIG="${PREMIER_CONFIG:-$EX_DIR/payments-mapping-premier.json}"
PREMIER_SKIP_ROWS="${PREMIER_SKIP_ROWS:-0}"
# Owner-disbursements transform inputs (only used with --with-disbursements).
DISB_INPUT="${DISB_INPUT:-$EX_DIR/04-Reversements_Proprietaires_Jan01-Aout31.csv}"
DISB_CONFIG="${DISB_CONFIG:-$EX_DIR/disbursements-mapping-2026.json}"
DISB_SKIP_ROWS="${DISB_SKIP_ROWS:-0}"
# Owner opening-balance transform inputs (only used with --with-owner-balances). The A2 "solde
# propriétaires" file: one row per owner; solde → balance with scale -1 (A2's sign is inverted —
# positive solde = agency owes owner → emitted negative → owner-account credit). Resolved
# server-side via legacy_owner_id (no bundle).
OWNER_OPENBAL_INPUT="${OWNER_OPENBAL_INPUT:-$EX_DIR/A2-Solde_Proprietaire_31Dec25.csv}"
OWNER_OPENBAL_CONFIG="${OWNER_OPENBAL_CONFIG:-$EX_DIR/owner-balance-mapping.json}"
OWNER_OPENBAL_SKIP_ROWS="${OWNER_OPENBAL_SKIP_ROWS:-0}"
# Expenses transform inputs (only used with --with-expenses). Owner-borne expenses resolved via the
# property export bundle (idbien→legacy_property_id, idproprio→legacy_owner_id).
EXPENSES_INPUT="${EXPENSES_INPUT:-$EX_DIR/03-Depenses.csv}"
EXPENSES_CONFIG="${EXPENSES_CONFIG:-$EX_DIR/expenses-mapping.json}"
EXPENSES_OUT="$EX_DIR/expenses-out/expenses.csv"
EXPENSES_SKIP_ROWS="${EXPENSES_SKIP_ROWS:-0}"
STATEMENT_COUNTRY="${STATEMENT_COUNTRY:-CI}"
STATEMENT_AGENCY_RULES="${STATEMENT_AGENCY_RULES:-$EX_DIR/statement-line-rules.json}"
STATEMENT_PERIOD_START="${STATEMENT_PERIOD_START:-${RECONCILE_FROM:+$RECONCILE_FROM-01}}"
LINES_OUT="$EX_DIR/statement-lines-out"

log()  { printf '\n\033[1;34m▶ %s\033[0m\n' "$*"; }
die()  { printf '\033[1;31m✖ %s\033[0m\n' "$*" >&2; exit 1; }
jget() { python3 -c "import sys,json; d=json.load(sys.stdin); print(eval('d'+sys.argv[1]))" "$1"; }

command -v curl >/dev/null || die "curl is required"
command -v python3 >/dev/null || die "python3 is required"

# ─── 0. Check the input files (read-only; stops on errors) ──
if $SKIP_PREFLIGHT; then
  log "Skipping the input file check (--skip-preflight)"
else
  pf=()
  [[ -n "${COMBO_INPUT:-}" ]] && pf+=(--hierarchy "$COMBO_INPUT")
  $INVOICE_FIRST && pf+=(--file invoices "$INVOICES_INPUT" "$INVOICES_CONFIG")
  pf+=(--file renter_payments "$PAYMENTS_INPUT" "$PAYMENTS_CONFIG")
  $WITH_DISB && pf+=(--file owner_disbursements "$DISB_INPUT" "$DISB_CONFIG")
  # With --statement-lines the expense file is split by rules, not read through its mapping.
  $WITH_EXPENSES && ! $STATEMENT_LINES && pf+=(--file expenses "$EXPENSES_INPUT" "$EXPENSES_CONFIG")
  $WITH_OWNER_OPENBAL && pf+=(--file owner_opening_balances "$OWNER_OPENBAL_INPUT" "$OWNER_OPENBAL_CONFIG")
  $WITH_RENTER_OPENBAL && pf+=(--file renter_opening_balances "$RENTER_OPENBAL_INPUT" "$RENTER_OPENBAL_CONFIG")
  mkdir -p "$EX_DIR/preflight-out"
  log "Checking the input files"
  python3 "$REPO_ROOT/scripts/legacy-migrate/preflight_check.py" "${pf[@]}" --report "$EX_DIR/preflight-out/findings.csv" \
    || die "the input files have errors (see above and $EX_DIR/preflight-out/findings.csv): fix them, or re-run with --skip-preflight"
fi

# ─── 1. Login ───────────────────────────────────────────────
log "Logging in as $EMAIL"
LOGIN_RESP="$(curl -s -X POST "$BASE_URL/auth/login" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}")"
TOKEN="$(echo "$LOGIN_RESP" | jget "['data']['access_token']" 2>/dev/null || true)"
[[ -n "$TOKEN" && "$TOKEN" != "None" ]] || die "login failed: $LOGIN_RESP"
AUTH=(-H "Authorization: Bearer $TOKEN")

# tenant id from the JWT unless overridden
if [[ -z "${TENANT_ID:-}" ]]; then
  TENANT_ID="$(python3 -c "import sys,base64,json; p=sys.argv[1].split('.')[1]; p+='='*(-len(p)%4); print(json.loads(base64.urlsafe_b64decode(p)).get('tenant_id',''))" "$TOKEN")"
fi
[[ -n "$TENANT_ID" ]] || die "could not determine TENANT_ID (set it via env)"
echo "  tenant: $TENANT_ID"

# poll an import job to completion (or failure)
poll_job() {
  local id="$1" name="$2" status
  echo "  polling $name job $id ..."
  for _ in $(seq 1 "$POLL_MAX_ITERS"); do
    # GET /imports/jobs/:id returns the job fields FLAT under data (no data.job).
    local resp; resp="$(curl -s "${AUTH[@]}" "$BASE_URL/imports/jobs/$id")"
    status="$(echo "$resp" | jget "['data']['status']" 2>/dev/null || echo '?')"
    case "$status" in
      completed|failed|cancelled)
        echo "  $name → $status  ($(echo "$resp" | jget "['data']['successful_records']" 2>/dev/null || echo '?') ok / $(echo "$resp" | jget "['data']['failed_records']" 2>/dev/null || echo '?') failed of $(echo "$resp" | jget "['data']['total_records']" 2>/dev/null || echo '?'))"
        [[ "$status" == "completed" ]] || die "$name job ended: $status"
        return 0 ;;
    esac
    sleep 2
  done
  die "$name job did not finish in time"
}

# create an import job; echoes the job id. args: <file> <entity_type> [extra -F pairs...]
create_import() {
  local file="$1" etype="$2"; shift 2
  [[ -f "$file" ]] || die "input file not found: $file"
  local resp; resp="$(curl -s -X POST "$BASE_URL/imports/jobs" "${AUTH[@]}" \
    -F "file=@$file" -F "entity_type=$etype" "$@")"
  local id; id="$(echo "$resp" | jget "['data']['job']['id']" 2>/dev/null || true)"
  [[ -n "$id" && "$id" != "None" ]] || die "$etype import failed: $resp"
  echo "$id"
}

# ─── 1b. Go-live month, or hold ─────────────────────────────
# Record the agency's go-live (billing.go_live_month = BILLING_STARTS, or "hold" without it)
# BEFORE any data loads: the daily invoice sweep runs during the import too, and without it
# would bill forward from each lease's latest imported invoice. Agency settings survive the
# clean below. With all three range variables empty (the old fill-everything reconcile) the
# setting is left as it is.
GO_LIVE=""
if [[ -n "$BILLING_STARTS" ]]; then
  GO_LIVE="$BILLING_STARTS"
  log "Setting the agency go-live month: $GO_LIVE"
elif [[ -n "$RECONCILE_FROM$RECONCILE_TO" ]]; then
  GO_LIVE="hold"
  log "No BILLING_STARTS: holding the agency's billing (nothing is created after ${RECONCILE_TO:-the current month})"
fi
if [[ -n "$GO_LIVE" ]]; then
  if $DRY_RUN; then echo "  [dry-run] PATCH /settings/config billing.go_live_month=$GO_LIVE";
  else
    GL_RESP="$(curl -s -X PATCH "$BASE_URL/settings/config" "${AUTH[@]}" -H 'Content-Type: application/json' \
      -d "{\"key\":\"billing.go_live_month\",\"value\":\"$GO_LIVE\",\"reason\":\"legacy re-import: go-live month\"}")"
    echo "$GL_RESP" | python3 -c "import sys,json; d=json.load(sys.stdin); sys.exit(0 if d.get('success', True) and not d.get('error') else 1)" \
      || die "could not set billing.go_live_month: $GL_RESP"
  fi
fi

# ─── 2. Clean ───────────────────────────────────────────────
if $SKIP_CLEAN; then
  log "Skipping clean (--skip-clean)"
else
  log "Cleaning tenant $TENANT_ID"
  if $DRY_RUN; then echo "  [dry-run] clear_tenant_data.sh $TENANT_ID --yes";
  else bash "$REPO_ROOT/scripts/clear_tenant_data.sh" "$TENANT_ID" --yes; fi
fi

# ─── 3. Import legacy combo ─────────────────────────────────
if $SKIP_COMBO; then
  log "Skipping legacy-combo import (--skip-combo)"
else
  : "${COMBO_INPUT:?Set COMBO_INPUT to the legacy combo CSV path (the 'Migrate from another system' file)}"
  combo_form=()
  # Leases feed the ledger via invoices: no rent_payments schedule is generated.
  combo_form+=(-F "skip_payment_schedule=true")
  log "Importing legacy combo: $COMBO_INPUT  (invoice-first; skip_payment_schedule=true)"
  if $DRY_RUN; then echo "  [dry-run] POST /imports/jobs entity_type=legacy_combo file=$COMBO_INPUT ${combo_form[*]}";
  else poll_job "$(create_import "$COMBO_INPUT" legacy_combo ${combo_form[@]+"${combo_form[@]}"})" legacy_combo; fi
fi

# ─── 3b. Invoice-first guard: leases MUST be invoice-mode ───
# Every lease is created invoice-mode; this check fails fast if an older API
# build left any lease in another mode.
if $INVOICE_FIRST && ! $DRY_RUN; then
  log "Verifying leases are invoice-mode (flag ON during combo)"
  # The list endpoint (data.items[]) doesn't carry billing_mode; the detail
  # endpoint does. Grab one lease id, then read its billing_mode.
  lid="$(curl -s "${AUTH[@]}" "$BASE_URL/leases?page=1&page_size=1" | python3 -c "
import sys,json
try:
    d=json.load(sys.stdin).get('data',{})
    items=d.get('items') if isinstance(d,dict) else d
    print(items[0].get('id','') if items else '')
except Exception:
    print('')" 2>/dev/null)"
  if [[ -z "$lid" ]]; then
    echo "  ⚠ no leases returned by /leases — verify the combo actually created leases"
  else
    bm="$(curl -s "${AUTH[@]}" "$BASE_URL/leases/$lid" | python3 -c "
import sys,json
try:
    d=json.load(sys.stdin).get('data',{})
    l=d.get('lease',d) if isinstance(d,dict) else {}
    print(l.get('billing_mode',''))
except Exception:
    print('')" 2>/dev/null)"
    case "$bm" in
      invoice)  echo "  ✓ invoice-mode leases confirmed" ;;
      schedule) die "Leases are SCHEDULE-mode — INVOICE_GENERATION_ENABLED was OFF during combo. Set it ON (single 'make dev-hot' air), restart the API, and re-run." ;;
      *)        echo "  ⚠ could not read billing_mode (got '${bm:-empty}') — verify manually before importing invoices" ;;
    esac
  fi
fi

# ─── 4/5. Export fresh bundles (ONLY in the legacy --with-bundle rollback flow) ──
# Default (server-side resolution): SKIPPED — the transform emits legacy ids and the importer resolves
# them to MAAGI entities via entity metadata (no export round-trip). See internal-legacy-id-resolution.md.
if $WITH_BUNDLE; then
  log "Exporting lease bundle → $LEASE_BUNDLE  (--with-bundle legacy flow)"
  mkdir -p "$EX_DIR"
  curl -s "${AUTH[@]}" "$BASE_URL/leases/export?active_only=false&include_legacy_ids=true&include_renter=true&include_property=true&include_owner=true" -o "$LEASE_BUNDLE"
  head -1 "$LEASE_BUNDLE" | grep -qi "legacy" || die "lease export has no legacy id columns — does $EMAIL have tenant.bulk_import permission?"
  echo "  $(($(wc -l < "$LEASE_BUNDLE") - 1)) lease rows"

  log "Exporting property bundle → $PROP_BUNDLE  (--with-bundle legacy flow)"
  curl -s "${AUTH[@]}" "$BASE_URL/properties/export?include_all_statuses=true&include_legacy_ids=true" -o "$PROP_BUNDLE"
  echo "  $(($(wc -l < "$PROP_BUNDLE") - 1)) property rows"
else
  log "Skipping bundle export — server-side legacy-id resolution (default; use --with-bundle for the legacy flow)"
  mkdir -p "$EX_DIR"
fi

# Bundle args passed to each transform step — populated ONLY in the legacy --with-bundle flow. In the
# default (server-side) flow these stay empty, so the transform emits legacy ids and leaves lease_id
# blank for the importer to resolve.
BUNDLE_ARG=(); OWNER_BUNDLE_ARG=()
if $WITH_BUNDLE; then
  BUNDLE_ARG=(--bundle "$LEASE_BUNDLE")
  OWNER_BUNDLE_ARG=(--owner-bundle "$PROP_BUNDLE")
fi

# ─── 6a. Invoice-first: transform + import the standalone invoices ─────────
# Runs BEFORE payments so the payments can settle these invoices by reference
# (invoice_legacy_id). Includes unpaid periods → those become the arrears.
if $INVOICE_FIRST; then
  log "Transforming invoices: $INVOICES_INPUT → $INVOICES_OUT"
  if $DRY_RUN; then echo "  [dry-run] transform.py --type invoices --config $INVOICES_CONFIG --input $INVOICES_INPUT ${BUNDLE_ARG[*]+"${BUNDLE_ARG[*]}"}";
  else
    [[ -f "$INVOICES_INPUT" ]] || die "invoices input not found: $INVOICES_INPUT (set INVOICES_INPUT=<raw facture csv>)"
    python3 "$REPO_ROOT/scripts/legacy-migrate/transform.py" \
      --type invoices --config "$INVOICES_CONFIG" \
      --input "$INVOICES_INPUT" ${BUNDLE_ARG[@]+"${BUNDLE_ARG[@]}"} \
      --output-dir "$EX_DIR/invoices-out" --skip-rows 0
    [[ -f "$INVOICES_OUT" ]] || die "invoices transform did not produce $INVOICES_OUT"
  fi
  log "Importing invoices: $INVOICES_OUT  (invoice id mode: $INVOICE_ID_MODE)"
  if $DRY_RUN; then echo "  [dry-run] POST /imports/jobs entity_type=invoices legacy_invoice_id_mode=$INVOICE_ID_MODE";
  else poll_job "$(create_import "$INVOICES_OUT" invoices -F "legacy_invoice_id_mode=$INVOICE_ID_MODE")" invoices; fi
fi

# ─── 6b. Transform renter payments (direct transform.py) ─────
# Same engine as the invoices step above; --bundle is the fresh lease export so
# legacy renter/lease ids map to the just-created MAAGI entities.
log "Transforming renter payments: $PAYMENTS_INPUT → $PAYMENTS_OUT"
if $DRY_RUN; then echo "  [dry-run] transform.py --type renter_payments --config $PAYMENTS_CONFIG --input $PAYMENTS_INPUT ${BUNDLE_ARG[*]+"${BUNDLE_ARG[*]}"}";
else
  [[ -f "$PAYMENTS_INPUT" ]] || die "payments input not found: $PAYMENTS_INPUT (set PAYMENTS_INPUT=<raw renter payments csv>)"
  python3 "$REPO_ROOT/scripts/legacy-migrate/transform.py" \
    --type renter_payments --config "$PAYMENTS_CONFIG" \
    --input "$PAYMENTS_INPUT" ${BUNDLE_ARG[@]+"${BUNDLE_ARG[@]}"} \
    --output-dir "$EX_DIR/payments-out" --skip-rows "$PAYMENTS_SKIP_ROWS"
  [[ -f "$PAYMENTS_OUT" ]] || die "payments transform did not produce $PAYMENTS_OUT"
fi

# ─── 6c. Transform owner disbursements (only with --with-disbursements) ──
# Driven directly by transform.py (mirrors payments); --owner-bundle is the fresh
# properties export so legacy owner/property ids map to the MAAGI entities.
if $WITH_DISB; then
  log "Transforming owner disbursements: $DISB_INPUT → $DISB_OUT"
  if $DRY_RUN; then echo "  [dry-run] transform.py --type owner_disbursements --config $DISB_CONFIG --input $DISB_INPUT ${OWNER_BUNDLE_ARG[*]+"${OWNER_BUNDLE_ARG[*]}"}";
  else
    [[ -f "$DISB_INPUT" ]] || die "disbursements input not found: $DISB_INPUT (set DISB_INPUT=<raw owner payments csv>)"
    python3 "$REPO_ROOT/scripts/legacy-migrate/transform.py" \
      --type owner_disbursements --config "$DISB_CONFIG" \
      --input "$DISB_INPUT" ${OWNER_BUNDLE_ARG[@]+"${OWNER_BUNDLE_ARG[@]}"} \
      --output-dir "$EX_DIR/disbursements-out" --skip-rows "$DISB_SKIP_ROWS"
    [[ -f "$DISB_OUT" ]] || die "disbursements transform did not produce $DISB_OUT"
  fi
fi

# ─── 6c-ter. Transform owner opening balances (only with --with-owner-balances) ──
# A2 "solde propriétaires" → one row per owner; solde → balance with scale -1 (A2's sign is
# inverted). Resolved server-side via legacy_owner_id; --owner-bundle only in --with-bundle rollback.
if $WITH_OWNER_OPENBAL; then
  log "Transforming owner opening balances: $OWNER_OPENBAL_INPUT → $OWNER_OPENBAL_OUT"
  if $DRY_RUN; then echo "  [dry-run] transform.py --type owner_opening_balances --config $OWNER_OPENBAL_CONFIG --input $OWNER_OPENBAL_INPUT ${OWNER_BUNDLE_ARG[*]+"${OWNER_BUNDLE_ARG[*]}"}";
  else
    [[ -f "$OWNER_OPENBAL_INPUT" ]] || die "owner opening-balance input not found: $OWNER_OPENBAL_INPUT (set OWNER_OPENBAL_INPUT=<raw A2 solde csv>)"
    python3 "$REPO_ROOT/scripts/legacy-migrate/transform.py" \
      --type owner_opening_balances --config "$OWNER_OPENBAL_CONFIG" \
      --input "$OWNER_OPENBAL_INPUT" ${OWNER_BUNDLE_ARG[@]+"${OWNER_BUNDLE_ARG[@]}"} \
      --output-dir "$EX_DIR/ownerbal-out" --skip-rows "$OWNER_OPENBAL_SKIP_ROWS"
    [[ -f "$OWNER_OPENBAL_OUT" ]] || die "owner opening-balance transform did not produce $OWNER_OPENBAL_OUT"
  fi
fi

# ─── 6c-bis. Transform expenses (only with --with-expenses) ──
# Owner-borne expenses resolved via the property export bundle (idbien→property, idproprio→owner).
if $WITH_EXPENSES && $STATEMENT_LINES; then
  log "Splitting statement lines: $EXPENSES_INPUT → $LINES_OUT"
  AGENCY_ARG=(); [[ -f "$STATEMENT_AGENCY_RULES" ]] && AGENCY_ARG=(--agency-rules "$STATEMENT_AGENCY_RULES")
  TOTALS_ARG=(); [[ -f "$DISB_INPUT" ]] && TOTALS_ARG=(--statements "$DISB_INPUT")
  if $DRY_RUN; then echo "  [dry-run] split_statement_lines.py --input $EXPENSES_INPUT --country $STATEMENT_COUNTRY ${AGENCY_ARG[*]+"${AGENCY_ARG[*]}"} ${TOTALS_ARG[*]+"${TOTALS_ARG[*]}"}";
  else
    [[ -f "$EXPENSES_INPUT" ]] || die "expenses input not found: $EXPENSES_INPUT (set EXPENSES_INPUT=<raw statement-line csv>)"
    python3 "$REPO_ROOT/scripts/legacy-migrate/split_statement_lines.py" \
      --input "$EXPENSES_INPUT" --output-dir "$LINES_OUT" --skip-rows "$EXPENSES_SKIP_ROWS" \
      --country "$STATEMENT_COUNTRY" --period-start "${STATEMENT_PERIOD_START:-}" \
      ${AGENCY_ARG[@]+"${AGENCY_ARG[@]}"} ${TOTALS_ARG[@]+"${TOTALS_ARG[@]}"}
    [[ -f "$LINES_OUT/expenses.csv" ]] || die "statement-line split did not produce $LINES_OUT/expenses.csv"
  fi
  EXPENSES_OUT="$LINES_OUT/expenses.csv"
elif $WITH_EXPENSES; then
  log "Transforming expenses: $EXPENSES_INPUT → $EXPENSES_OUT"
  if $DRY_RUN; then echo "  [dry-run] transform.py --type expenses --config $EXPENSES_CONFIG --input $EXPENSES_INPUT ${OWNER_BUNDLE_ARG[*]+"${OWNER_BUNDLE_ARG[*]}"}";
  else
    [[ -f "$EXPENSES_INPUT" ]] || die "expenses input not found: $EXPENSES_INPUT (set EXPENSES_INPUT=<raw expenses csv>)"
    python3 "$REPO_ROOT/scripts/legacy-migrate/transform.py" \
      --type expenses --config "$EXPENSES_CONFIG" \
      --input "$EXPENSES_INPUT" ${OWNER_BUNDLE_ARG[@]+"${OWNER_BUNDLE_ARG[@]}"} \
      --output-dir "$EX_DIR/expenses-out" --skip-rows "$EXPENSES_SKIP_ROWS"
    [[ -f "$EXPENSES_OUT" ]] || die "expenses transform did not produce $EXPENSES_OUT"
  fi
fi

# ─── 6d. Transform renter opening balances (only with --with-renter-balances) ──
# One row per renter-unit; --bundle is the fresh lease export. Signed balance:
# positive → opening-balance arrears invoice; negative → on-ledger renter credit.
if $WITH_RENTER_OPENBAL; then
  log "Transforming renter opening balances: $RENTER_OPENBAL_INPUT → $RENTER_OPENBAL_OUT"
  if $DRY_RUN; then echo "  [dry-run] transform.py --type renter_opening_balances --config $RENTER_OPENBAL_CONFIG --input $RENTER_OPENBAL_INPUT ${BUNDLE_ARG[*]+"${BUNDLE_ARG[*]}"}";
  else
    [[ -f "$RENTER_OPENBAL_INPUT" ]] || die "opening-balance input not found: $RENTER_OPENBAL_INPUT (set RENTER_OPENBAL_INPUT=<raw balance csv>)"
    python3 "$REPO_ROOT/scripts/legacy-migrate/transform.py" \
      --type renter_opening_balances --config "$RENTER_OPENBAL_CONFIG" \
      --input "$RENTER_OPENBAL_INPUT" ${BUNDLE_ARG[@]+"${BUNDLE_ARG[@]}"} \
      --output-dir "$EX_DIR/openbal-out" --skip-rows "$RENTER_OPENBAL_SKIP_ROWS"
    [[ -f "$RENTER_OPENBAL_OUT" ]] || die "opening-balance transform did not produce $RENTER_OPENBAL_OUT"
  fi
fi

# ─── 6e. Transform first-payment (premier) file (only with --with-premier) ──
if $WITH_PREMIER; then
  log "Transforming first payments (premier): $PREMIER_INPUT → $PREMIER_OUT"
  if $DRY_RUN; then echo "  [dry-run] transform.py --type renter_payments --config $PREMIER_CONFIG --input $PREMIER_INPUT ${BUNDLE_ARG[*]+"${BUNDLE_ARG[*]}"}";
  else
    [[ -f "$PREMIER_INPUT" ]] || die "premier input not found: $PREMIER_INPUT (set PREMIER_INPUT=<raw first-payment csv>)"
    python3 "$REPO_ROOT/scripts/legacy-migrate/transform.py" \
      --type renter_payments --config "$PREMIER_CONFIG" \
      --input "$PREMIER_INPUT" ${BUNDLE_ARG[@]+"${BUNDLE_ARG[@]}"} \
      --output-dir "$EX_DIR/premier-out" --skip-rows "$PREMIER_SKIP_ROWS"
    [[ -f "$PREMIER_OUT" ]] || die "premier transform did not produce $PREMIER_OUT"
  fi
fi

# ─── 7. Import payments (+ optional opening balances / premier / disbursements) ─────────
# Order: opening balances (pre-window; before payments) → payments → premier → disbursements.
# Payments use the invoice-native importer (settles invoices via allocation).
PAY_ETYPE="renter_payments_invoice"

# 7a. Opening balances FIRST — a negative balance seeds an on-ledger renter credit
# that the renter-credit lifecycle must see before any in-window invoice issue /
# settlement; a positive balance seeds an opening-balance arrears invoice.
if $WITH_RENTER_OPENBAL; then
  log "Importing renter opening balances: $RENTER_OPENBAL_OUT  (invoice id mode: $INVOICE_ID_MODE)"
  if $DRY_RUN; then echo "  [dry-run] POST /imports/jobs entity_type=renter_opening_balances legacy_invoice_id_mode=$INVOICE_ID_MODE";
  else poll_job "$(create_import "$RENTER_OPENBAL_OUT" renter_opening_balances -F "legacy_invoice_id_mode=$INVOICE_ID_MODE")" renter_opening_balances; fi
fi

log "Importing renter payments ($PAY_ETYPE): $PAYMENTS_OUT  (invoice id mode: $INVOICE_ID_MODE)"
if $DRY_RUN; then echo "  [dry-run] POST /imports/jobs entity_type=$PAY_ETYPE legacy_invoice_id_mode=$INVOICE_ID_MODE";
else poll_job "$(create_import "$PAYMENTS_OUT" "$PAY_ETYPE" -F "legacy_invoice_id_mode=$INVOICE_ID_MODE")" "$PAY_ETYPE"; fi

# 7b. First-payment (premier) file — same payment entity, after the recurring run.
if $WITH_PREMIER; then
  log "Importing first payments ($PAY_ETYPE): $PREMIER_OUT  (invoice id mode: $INVOICE_ID_MODE)"
  if $DRY_RUN; then echo "  [dry-run] POST /imports/jobs entity_type=$PAY_ETYPE file=$PREMIER_OUT legacy_invoice_id_mode=$INVOICE_ID_MODE";
  else poll_job "$(create_import "$PREMIER_OUT" "$PAY_ETYPE" -F "legacy_invoice_id_mode=$INVOICE_ID_MODE")" "$PAY_ETYPE-premier"; fi
fi

if $WITH_DISB; then
  log "Importing owner disbursements: $DISB_OUT"
  if $DRY_RUN; then echo "  [dry-run] POST /imports/jobs entity_type=owner_disbursements";
  else poll_job "$(create_import "$DISB_OUT" owner_disbursements)" owner_disbursements; fi
fi

# 7c-bis. Owner opening balances (A2) — seeds each owner's pre-window balance via
# OwnerAccountService. Runs AFTER disbursements (the design's ordering) so the period's
# disbursements + owner accounts exist first.
if $WITH_OWNER_OPENBAL; then
  log "Importing owner opening balances: $OWNER_OPENBAL_OUT"
  if $DRY_RUN; then echo "  [dry-run] POST /imports/jobs entity_type=owner_opening_balances";
  else poll_job "$(create_import "$OWNER_OPENBAL_OUT" owner_opening_balances)" owner_opening_balances; fi
fi

# 7d. Expenses — owner-borne operating expenses (after disbursements).
if $WITH_EXPENSES; then
  log "Importing expenses: $EXPENSES_OUT"
  if $DRY_RUN; then echo "  [dry-run] POST /imports/jobs entity_type=expenses";
  else poll_job "$(create_import "$EXPENSES_OUT" expenses)" expenses; fi
fi

# 7e. Statement lines (with --statement-lines): payouts made from the statement
# (mobile money, transfers, to a designated person), historical loan paybacks,
# and lines held for review. Only files with data rows are imported.
if $WITH_EXPENSES && $STATEMENT_LINES; then
  for pair in "owner_payouts.csv:owner_disbursements" "advances.csv:owner_advances" "review_items.csv:review_items"; do
    f="$LINES_OUT/${pair%%:*}"; et="${pair##*:}"
    if $DRY_RUN; then echo "  [dry-run] POST /imports/jobs entity_type=$et ($f)"; continue; fi
    if [[ -f "$f" && $(wc -l < "$f") -gt 1 ]]; then
      log "Importing $et: $f"
      poll_job "$(create_import "$f" "$et")" "$et"
    fi
  done
fi

# ─── 8. Reconcile invoice schedule (backfill missing periods + drain credit) ──
# LAST step: now that every invoice/payment exists, backfill the recurring periods
# that had no appel and drain each active renter's standing (overpayment) credit
# against their open invoices. Agency-admin only — reuses the main token (EMAIL is
# admin@kcra.com). The reconciliation RUN is a resource: POST /invoices/reconciliations.
if $SKIP_RECONCILE; then
  log "Skipping invoice-schedule reconciliation (--skip-reconcile)"
elif $DRY_RUN; then
  log "[dry-run] POST /invoices/reconciliations {from:${RECONCILE_FROM:-}, to:${RECONCILE_TO:-}, billing_starts:${BILLING_STARTS:-}} → poll /invoices/reconciliations/:id"
else
  recon_body="$(RECONCILE_FROM="$RECONCILE_FROM" RECONCILE_TO="$RECONCILE_TO" BILLING_STARTS="$BILLING_STARTS" python3 -c '
import json, os
body = {k: os.environ[v] for k, v in (("from", "RECONCILE_FROM"), ("to", "RECONCILE_TO"), ("billing_starts", "BILLING_STARTS")) if os.environ[v]}
print(json.dumps(body))')"
  if [[ -n "$BILLING_STARTS" ]]; then recon_what="go-live $BILLING_STARTS"; else recon_what="hold after ${RECONCILE_TO:-the current month}"; fi
  log "Reconciling invoice schedule (gap fill + credit drain, $recon_what): $recon_body"
  recon_resp="$(curl -s -X POST "$BASE_URL/invoices/reconciliations" "${AUTH[@]}" -H 'Content-Type: application/json' -d "$recon_body")"
  recon_id="$(echo "$recon_resp" | jget "['data']['id']" 2>/dev/null || true)"
  [[ -n "$recon_id" && "$recon_id" != "None" ]] || die "reconcile start failed (is $EMAIL an agency_admin?): $recon_resp"
  echo "  reconcile run $recon_id — polling ..."
  for _ in $(seq 1 "$POLL_MAX_ITERS"); do
    rr="$(curl -s "${AUTH[@]}" "$BASE_URL/invoices/reconciliations/$recon_id")"
    rstatus="$(echo "$rr" | jget "['data']['status']" 2>/dev/null || echo '?')"
    case "$rstatus" in
      completed) echo "  reconcile → completed  report: $(echo "$rr" | jget "['data']['report']" 2>/dev/null || echo '?')"; break ;;
      failed)    die "reconcile job failed: $(echo "$rr" | jget "['data']['error']" 2>/dev/null || echo "$rr")" ;;
    esac
    sleep 2
  done
fi

# Remember the files of this import: reconcile-import.sh reads them when run on its own.
if ! $DRY_RUN; then
  mkdir -p "$EX_DIR/reconcile-out"
  {
    echo "# Files of the last reimport.sh run ($(date '+%Y-%m-%d %H:%M')), read by reconcile-import.sh"
    for v in COMBO_INPUT INVOICES_INPUT INVOICES_CONFIG PAYMENTS_INPUT PAYMENTS_CONFIG PREMIER_INPUT PREMIER_CONFIG \
             RENTER_OPENBAL_INPUT RENTER_OPENBAL_CONFIG OWNER_OPENBAL_INPUT OWNER_OPENBAL_CONFIG \
             EXPENSES_INPUT EXPENSES_CONFIG DISB_INPUT DISB_CONFIG STATEMENT_AGENCY_RULES; do
      val="${!v:-}"
      [[ -n "$val" && -e "$val" ]] && printf '%s=%q\n' "$v" "$val"
    done
    [[ -n "$RECONCILE_TO" ]] && printf 'RECONCILE_TO=%q\n' "$RECONCILE_TO"
  } > "$EX_DIR/reconcile-out/last-import.env"
fi

log "Done. Verify: GET $BASE_URL/invoices  (expect > 0) and check the Import history tab."
# The check reads the database the import went to: this machine's, or with DB_SSH a
# server's. It checks the agency imported into (TENANT_ID), never one found by name.
CHECK_CMD="TENANT=$TENANT TENANT_ID=$TENANT_ID${DB_SSH:+ DB_SSH=$DB_SSH} bash scripts/legacy-migrate/reconcile-import.sh"
IMPORT_IS_LOCAL=false
case "$BASE_URL" in http://localhost[:/]*|http://127.0.0.1[:/]*) IMPORT_IS_LOCAL=true ;; esac
if $WITH_AGENCY_REPORT && ! $DRY_RUN && { $IMPORT_IS_LOCAL || [[ -n "${DB_SSH:-}" ]]; }; then
  log "Checking the import against its files and writing the agency data report"
  TENANT="$TENANT" TENANT_ID="$TENANT_ID" DB_SSH="${DB_SSH:-}" \
    bash "$REPO_ROOT/scripts/legacy-migrate/reconcile-import.sh" \
    || echo "⚠ the import check or the agency data report failed: run reconcile-import.sh to see why" >&2
elif $WITH_AGENCY_REPORT && ! $DRY_RUN; then
  log "Not checking the import: it went to $BASE_URL and the check reads this machine's database unless DB_SSH names the server"
  echo "  Run it against that server: DB_SSH=<user>@<host> $CHECK_CMD"
else
  log "Compare with the input files (and write the agency data report): $CHECK_CMD"
fi
