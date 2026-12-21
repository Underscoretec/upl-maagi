#!/usr/bin/env bash
# Compare a legacy re-import with the files it imported.
#
# Run after reimport.sh. Exports the tenant's invoices, payments, disbursements, expenses,
# ledger entries and import jobs from the database (read-only transaction, through the
# Postgres container — no local psql needed), then runs reconcile_import.py against the
# transformed files in examples/<tenant>/*-out/ and the agency's raw legacy files
# (invoices, payments, opening balances, hierarchy) in examples/<tenant>/.
#
# Usage: bash scripts/legacy-migrate/reconcile-import.sh [--strict] [--json-out FILE] [--diff-csv FILE] [--md-out FILE] [--keep]
#   --strict    exit 1 when any gap is found
#   --json-out  also write the report as JSON
#   --md-out    where to write the report as Markdown (default examples/<tenant>/reconcile-out/report.md)
#   --diff-csv  where to write the raw-file differences (default examples/<tenant>/reconcile-out/raw-differences.csv)
#   --keep      keep the database exports (printed path) instead of deleting them
#   --no-agency-report  skip the agency data report
#
# Also writes the agency data report (agency_data_report.py) next to report.md:
# agency-data-report.fr.html and .en.html, what the agency should correct in its export or
# confirm, with the files and spreadsheet rows. When the PDF renderer answers
# (PDF_RENDERER_URL, default http://localhost:8090, token PDF_RENDERER_TOKEN), also as PDF.
# File paths default to those of the last reimport.sh run (reconcile-out/last-import.env).
# The raw files are read from the folder of INVOICES_INPUT (else the examples dir);
# STATEMENT_AGENCY_RULES names the agency's statement-line rules; AGENCY_NAME its name
# (default: the organization's name).
#
# Config (env overrides; defaults target the dev database):
#   TENANT         examples dir slug                 (default kcra)
#   TENANT_ID      tenant UUID                       (default: the organization whose slug is TENANT, else the one whose name or slug contains it)
#   DB_SSH         user@host of a remote server (staging, production): the queries run there,
#                  through `ssh` + `docker exec`, and the files and report stay on this machine.
#                  Needs key-based SSH (no password prompt). Default: the local container.
#   DB_CONTAINER   Postgres container                (default maagi-postgres-dev; with DB_SSH maagi-postgres)
#   DB_USER        database user                     (default maagi_user)
#   DB_NAME        database name                     (default maagi_db)
#   CONTAINER_CLI  podman or docker                  (default: podman if installed, else docker; with
#                  DB_SSH docker — set "sudo docker" when the remote user needs sudo)
#   JOBS_SINCE     import jobs from this timestamp   (default: the tenant's latest legacy_combo job)
#   RECONCILE_TO   last month MAAGI gap-filled, YYYY-MM (default: the raw invoices file's last month)
#   Raw files (default: the one file in the examples dir matching 01-*, 02-[Pp]aiements*,
#   A1-* or 02-Balance_Locataires*, A2-*, 00-*; their mappings default to the tenant's
#   invoices-mapping.json (else mapping-template.json), payments-mapping-v5.json,
#   balance-mapping-dec2025.json and owner-balance-mapping.json):
#   INVOICES_INPUT / INVOICES_CONFIG, PAYMENTS_INPUT / PAYMENTS_CONFIG,
#   RENTER_OPENBAL_INPUT / RENTER_OPENBAL_CONFIG, OWNER_OPENBAL_INPUT / OWNER_OPENBAL_CONFIG, COMBO_INPUT

set -euo pipefail

TENANT="${TENANT:-kcra}"
DB_SSH="${DB_SSH:-}"
if [ -n "$DB_SSH" ]; then
  DB_CONTAINER="${DB_CONTAINER:-maagi-postgres}"
  CONTAINER_CLI="${CONTAINER_CLI:-docker}"
else
  DB_CONTAINER="${DB_CONTAINER:-maagi-postgres-dev}"
  CONTAINER_CLI="${CONTAINER_CLI:-$(command -v podman >/dev/null 2>&1 && echo podman || echo docker)}"
fi
DB_USER="${DB_USER:-maagi_user}"
DB_NAME="${DB_NAME:-maagi_db}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
EX_DIR="$SCRIPT_DIR/examples/$TENANT"

STRICT=(); JSON_OUT=(); KEEP=false; AGENCY_REPORT=true; DIFF_CSV="$EX_DIR/reconcile-out/raw-differences.csv"; MD_OUT="$EX_DIR/reconcile-out/report.md"
while [ $# -gt 0 ]; do
  case "$1" in
    --strict)   STRICT=(--strict) ;;
    --json-out) JSON_OUT=(--json-out "$2"); shift ;;
    --keep)     KEEP=true ;;
    --diff-csv) DIFF_CSV="$2"; shift ;;
    --md-out)   MD_OUT="$2"; shift ;;
    --no-agency-report) AGENCY_REPORT=false ;;
    -h|--help)  sed -n '2,30p' "$0"; exit 0 ;;
    *) echo "unknown option: $1" >&2; exit 2 ;;
  esac
  shift
done

[ -d "$EX_DIR" ] || { echo "no examples dir: $EX_DIR" >&2; exit 1; }

# The files of the last reimport.sh run for this tenant: each fills a variable not set here.
SAVED="$EX_DIR/reconcile-out/last-import.env"
if [ -f "$SAVED" ]; then
  while IFS='=' read -r key value; do
    case "$key" in
      COMBO_INPUT|INVOICES_INPUT|INVOICES_CONFIG|PAYMENTS_INPUT|PAYMENTS_CONFIG|PREMIER_INPUT|PREMIER_CONFIG|\
      RENTER_OPENBAL_INPUT|RENTER_OPENBAL_CONFIG|OWNER_OPENBAL_INPUT|OWNER_OPENBAL_CONFIG|EXPENSES_INPUT|\
      EXPENSES_CONFIG|DISB_INPUT|DISB_CONFIG|STATEMENT_AGENCY_RULES|RECONCILE_TO)
        # Values were written with printf %q by reimport.sh.
        [ -n "${!key:-}" ] || eval "$key=$value" ;;
    esac
  done < "$SAVED"
  echo "files of the last import: $SAVED"
fi

# These end up in the remote command line with DB_SSH: plain names only.
for v in DB_CONTAINER DB_USER DB_NAME; do
  case "${!v}" in ""|*[!A-Za-z0-9_.-]*) echo "$v must be a plain name" >&2; exit 2 ;; esac
done
case "$CONTAINER_CLI" in ""|*[!A-Za-z\ ]*) echo "CONTAINER_CLI must be a command name (e.g. docker, sudo docker)" >&2; exit 2 ;; esac

# Every query runs in a read-only transaction: this script never changes data.
# Called as: sql [psql output flags] -c QUERY. With DB_SSH the query goes to psql on
# standard input, so nothing in it passes through the remote shell.
sql() {
  if [ -z "$DB_SSH" ]; then
    "$CONTAINER_CLI" exec -e PGOPTIONS='-c default_transaction_read_only=on' "$DB_CONTAINER" \
      psql -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 "$@"
    return
  fi
  local flags="" query=""
  while [ $# -gt 0 ]; do
    case "$1" in
      -c) query="$2"; shift ;;
      --csv|-At) flags="$flags $1" ;;
      *) echo "sql: unsupported psql option $1" >&2; return 2 ;;
    esac
    shift
  done
  printf '%s\n' "$query" | ssh -o BatchMode=yes "$DB_SSH" \
    "$CONTAINER_CLI exec -i -e PGOPTIONS='-c default_transaction_read_only=on' $DB_CONTAINER psql -U $DB_USER -d $DB_NAME -v ON_ERROR_STOP=1 -q$flags -f -"
}
csv_out() { sql --csv -c "$1" > "$OUT/$2.csv"; }

if [ -z "${TENANT_ID:-}" ]; then
  # TENANT ends up inside the SQL text: plain slug characters only.
  case "$TENANT" in ""|*[!A-Za-z0-9_.-]*) echo "TENANT must be a slug (letters, digits, - _ .); or set TENANT_ID" >&2; exit 2 ;; esac
  # The agency's slug first (e2e-test-agency), then one whose name or slug contains TENANT (kcra → KCRA Homes).
  matches=$(sql -At -c "select id from tenant.organizations where deleted_at is null and slug = '$TENANT'")
  if [ -z "$matches" ]; then
    matches=$(sql -At -c "select id from tenant.organizations where deleted_at is null
      and (name ilike '%' || '$TENANT' || '%' or slug ilike '%' || '$TENANT' || '%')")
  fi
  [ "$(printf '%s\n' "$matches" | grep -c .)" = 1 ] \
    || { echo "set TENANT_ID: organizations matching '$TENANT': ${matches:-none}" >&2; exit 1; }
  TENANT_ID="$matches"
fi
case "$TENANT_ID" in *[!0-9a-f-]*) echo "TENANT_ID is not a UUID" >&2; exit 1 ;; esac
T="'$TENANT_ID'"

if [ -z "${JOBS_SINCE:-}" ]; then
  JOBS_SINCE=$(sql -At -c "select max(created_at) from import.import_jobs where tenant_id=$T and type='legacy_combo'")
fi
[ -n "$JOBS_SINCE" ] || { echo "no legacy_combo import job for this tenant; set JOBS_SINCE" >&2; exit 1; }
case "$JOBS_SINCE" in *"'"*) echo "JOBS_SINCE must be a timestamp" >&2; exit 1 ;; esac
SINCE="'$JOBS_SINCE'"

OUT=$(mktemp -d "${TMPDIR:-/tmp}/reconcile-import.XXXXXX")
$KEEP || trap 'rm -rf "$OUT"' EXIT

echo "Tenant $TENANT ($TENANT_ID), import jobs since $JOBS_SINCE${DB_SSH:+, database on $DB_SSH ($DB_CONTAINER)}"

csv_out "select coalesce(metadata->>'legacy_id','') legacy_id, id,
           (total_amount_json->>'amount')::numeric total, (paid_amount_json->>'amount')::numeric paid
         from financial.invoices where tenant_id=$T and deleted_at is null" invoices
csv_out "select id, invoice_id, (amount_json->>'amount')::numeric amount, payment_date
         from financial.payments where tenant_id=$T" payments
csv_out "select id, coalesce(reference,'') reference, coalesce(ledger_transaction_id::text,'') ledger_transaction_id,
           (amount->>'amount')::numeric amount
         from financial.disbursement where tenant_id=$T and cancelled_at is null" disbursements
csv_out "select coalesce(reference,'') reference, (total_amount->>'amount')::numeric total
         from financial.expenses where tenant_id=$T" expenses
csv_out "select coalesce(transaction_id::text,'') transaction_id, account_type, category, coalesce(source_type,'') source_type, entry_type,
           coalesce(agency_bucket,'') bucket, (amount->>'amount')::numeric amount, occurred_at::date occurred_on
         from financial.ledger_entries where tenant_id=$T" ledger
# Account balances the trust check needs (one row).
csv_out "select
           (select coalesce(sum((balance->>'amount')::numeric),0) from financial.owner_accounts where tenant_id=$T) owners_net,
           (select coalesce(sum(greatest((balance->>'amount')::numeric,0)),0) from financial.owner_accounts where tenant_id=$T) owners_in_credit,
           (select count(*) from financial.owner_accounts where tenant_id=$T and (balance->>'amount')::numeric < 0) owners_owing_count,
           (select coalesce(sum((balance->>'amount')::numeric),0) from financial.renter_accounts where tenant_id=$T) renters_owed,
           (select coalesce(sum((amount->>'amount')::numeric),0) from financial.renter_credit_entries where tenant_id=$T) renter_credit" balances
csv_out "select created_at::timestamp(0) created_at, type, file_name, successful_records ok,
           failed_records failed, skipped_records skipped
         from import.import_jobs where tenant_id=$T and created_at >= $SINCE order by created_at" jobs
# Error reasons are grouped once row numbers, quoted values, ids and invoice numbers are blanked.
csv_out "select j.type,
           regexp_replace(regexp_replace(regexp_replace(regexp_replace(e,
             '^Row [0-9]+: ', ''), '\"[^\"]*\"', '…', 'g'),
             '[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}', '…', 'g'),
             'upsert invoice [^ :]+:', 'upsert invoice …:', 'g') reason,
           count(*) count
         from import.import_jobs j,
              jsonb_array_elements_text(case when jsonb_typeof(j.error_details)='array' then j.error_details else '[]' end) e
         where j.tenant_id=$T and j.created_at >= $SINCE group by 1,2 order by 1,3 desc" job_errors
# The same errors one per rejected row, untouched, for the agency data report.
csv_out "select j.type, e as error
         from import.import_jobs j,
              jsonb_array_elements_text(case when jsonb_typeof(j.error_details)='array' then j.error_details else '[]' end) e
         where j.tenant_id=$T and j.created_at >= $SINCE order by j.created_at" job_error_rows
csv_out "select name from tenant.organizations where id=$T" agency

# Raw-file checks: one row per invoice with its lines, what was applied to it, and the
# ledger legs of those allocations (rent share = owner leg + agency commission; fees =
# agency fee revenue; overpayment = cash held as renter credit, keyed by the payment).
csv_out "with alloc as (
           select pa.id, pa.invoice_id, (pa.amount->>'amount')::numeric amount, p.id is not null from_payment
           from financial.payment_allocations pa left join financial.payments p on p.id = pa.payment_id
           where pa.tenant_id=$T),
         items as (
           select invoice_id, sum(total) filter (where kind='rent') rent, sum(total) filter (where kind='fee') charges,
             count(*) filter (where kind='fee') charge_lines
           from financial.invoice_items where tenant_id=$T group by 1),
         paid as (
           select invoice_id, sum(amount) filter (where from_payment) applied,
             sum(amount) filter (where not from_payment) credit_applied, count(*) filter (where from_payment) allocations
           from alloc group by 1),
         legs as (
           select a.invoice_id,
             sum((le.amount->>'amount')::numeric) filter (where le.source_type in ('owner_rent_collection','agency_commission')) rent_collected,
             sum((le.amount->>'amount')::numeric) filter (where le.source_type='agency_commission') commission,
             sum((le.amount->>'amount')::numeric) filter (where le.source_type='agency_fee_recognition') fees_collected
           from financial.ledger_entries le join alloc a on a.id = le.source_id
           where le.tenant_id=$T and le.source_type in ('owner_rent_collection','agency_commission','agency_fee_recognition')
           group by 1),
         overpaid as (
           select p.invoice_id, sum((le.amount->>'amount')::numeric) credit_created
           from financial.ledger_entries le join financial.payments p on p.id = le.source_id
           where le.tenant_id=$T and le.source_type='overpayment_cash_held' group by 1)
         select coalesce(i.metadata->>'legacy_id','') legacy_id, i.id, coalesce(i.billing_role,'') billing_role, i.period_start,
           coalesce(r.metadata->>'legacy_renter_id','') legacy_renter_id,
           trim(concat_ws(' ', r.last_name, r.first_name, r.company_name)) renter_name,
           (i.total_amount_json->>'amount')::numeric total, coalesce(it.rent,0) rent_billed, coalesce(it.charges,0) charges_billed,
           coalesce(it.charge_lines,0) charge_lines, coalesce(pd.applied,0) applied, coalesce(pd.credit_applied,0) credit_applied,
           coalesce(pd.allocations,0) allocations, coalesce(o.credit_created,0) credit_created,
           coalesce(lg.rent_collected,0) rent_collected, coalesce(lg.commission,0) commission, coalesce(lg.fees_collected,0) fees_collected
         from financial.invoices i
         left join rental.leases l on l.id = i.lease_id
         left join rental.renters r on r.id = l.renter_id
         left join items it on it.invoice_id = i.id
         left join paid pd on pd.invoice_id = i.id
         left join legs lg on lg.invoice_id = i.id
         left join overpaid o on o.invoice_id = i.id
         where i.tenant_id=$T and i.deleted_at is null" invoice_detail
# Renter opening credits and owner opening balances, per legacy id (owner: credit +, debit -).
csv_out "select coalesce(r.metadata->>'legacy_renter_id','') legacy_renter_id,
           trim(concat_ws(' ', r.last_name, r.first_name, r.company_name)) renter_name,
           sum((c.amount->>'amount')::numeric) amount
         from financial.renter_credit_entries c left join rental.renters r on r.id = c.client_id
         where c.tenant_id=$T and c.reason ilike 'legacy opening credit%' group by 1,2" renter_opening_credits
csv_out "select coalesce(o.metadata->>'legacy_owner_id','') legacy_owner_id,
           trim(concat_ws(' ', o.last_name, o.first_name, o.company_name)) owner_name,
           sum(case when le.entry_type='debit' then -1 else 1 end * (le.amount->>'amount')::numeric) amount
         from financial.ledger_entries le
         left join financial.owner_accounts oa on oa.id = le.account_id
         left join owner.owners o on o.id = oa.owner_id
         where le.tenant_id=$T and le.account_type='owner' and le.source_type='owner_opening_balance' group by 1,2" owner_opening

$KEEP && echo "database exports kept in $OUT"
# Raw-file paths given in the environment; the others are found in the examples dir.
RAW=()
add_raw() { [ -n "$2" ] && RAW+=("$1" "$2") || true; }
add_raw --raw-invoices "${INVOICES_INPUT:-}"
add_raw --raw-invoices-config "${INVOICES_CONFIG:-}"
add_raw --raw-payments "${PAYMENTS_INPUT:-}"
add_raw --raw-payments-config "${PAYMENTS_CONFIG:-}"
add_raw --raw-renter-balances "${RENTER_OPENBAL_INPUT:-}"
add_raw --raw-renter-balances-config "${RENTER_OPENBAL_CONFIG:-}"
add_raw --raw-owner-balances "${OWNER_OPENBAL_INPUT:-}"
add_raw --raw-owner-balances-config "${OWNER_OPENBAL_CONFIG:-}"
add_raw --raw-hierarchy "${COMBO_INPUT:-}"
add_raw --reconcile-to "${RECONCILE_TO:-}"

# The agency data report: before the reconciliation, whose --strict exit would end the script.
if $AGENCY_REPORT; then
  REPORT_DIR="$(dirname "$MD_OUT")"
  RAW_DIR="$EX_DIR"; [ -n "${INVOICES_INPUT:-}" ] && RAW_DIR="$(dirname "$INVOICES_INPUT")"
  AGENCY="${AGENCY_NAME:-$(tail -n +2 "$OUT/agency.csv" | head -1)}"
  RULES="${STATEMENT_AGENCY_RULES:-$EX_DIR/statement-line-rules.json}"
  ARGS=(--raw-dir "$RAW_DIR" --examples-dir "$EX_DIR" --out-dir "$REPORT_DIR" --agency "${AGENCY:-$TENANT}"
        --job-errors "$OUT/job_error_rows.csv" --db-dir "$OUT")
  [ -f "$RULES" ] && ARGS+=(--agency-rules "$RULES")
  [ -n "${RECONCILE_TO:-}" ] && ARGS+=(--reconcile-to "$RECONCILE_TO")
  for pair in "invoices:${INVOICES_INPUT:-}" "payments:${PAYMENTS_INPUT:-}" "first-payments:${PREMIER_INPUT:-}" \
              "expenses:${EXPENSES_INPUT:-}" "statements:${DISB_INPUT:-}" "renter-balances:${RENTER_OPENBAL_INPUT:-}" \
              "owner-balances:${OWNER_OPENBAL_INPUT:-}" "hierarchy:${COMBO_INPUT:-}"; do
    [ -n "${pair#*:}" ] && ARGS+=("--${pair%%:*}" "${pair#*:}")
  done
  AGENCY_SUMMARY="$(python3 -I "$SCRIPT_DIR/agency_data_report.py" "${ARGS[@]}")"
  AGENCY_FILES=("$REPORT_DIR/agency-data-report.fr.html" "$REPORT_DIR/agency-data-report.en.html")
  RENDERER="${PDF_RENDERER_URL:-http://localhost:8090}"
  if curl -sf -o /dev/null --max-time 3 "$RENDERER/health"; then
    for lang in fr en; do
      if curl -sf -o "$REPORT_DIR/agency-data-report.$lang.pdf" --max-time 60 \
           -H "Authorization: Bearer ${PDF_RENDERER_TOKEN:-dev-renderer-token}" \
           -F "html=@$REPORT_DIR/agency-data-report.$lang.html;type=text/html" \
           -F 'options={"page_size":"A4"};type=application/json' "$RENDERER/render/html"; then
        AGENCY_FILES+=("$REPORT_DIR/agency-data-report.$lang.pdf")
      else
        echo "agency data report: the PDF renderer refused the $lang report (check PDF_RENDERER_TOKEN)" >&2
      fi
    done
  else
    AGENCY_NOTE="no PDF renderer at $RENDERER: open the HTML and print it to PDF"
  fi
fi

RC=0
python3 -I "$SCRIPT_DIR/reconcile_import.py" --examples-dir "$EX_DIR" --db-dir "$OUT" --raw-diff-csv "$DIFF_CSV" \
  --md-out "$MD_OUT" --title "Import check: $TENANT${DB_SSH:+ on $DB_SSH} ($TENANT_ID)" \
  ${STRICT[@]+"${STRICT[@]}"} ${JSON_OUT[@]+"${JSON_OUT[@]}"} ${RAW[@]+"${RAW[@]}"} || RC=$?

# The agency data report last, so its files are not lost above the import check's output.
if $AGENCY_REPORT; then
  echo "Agency data report (${AGENCY_SUMMARY#agency data report: }" | sed 's/ → .*$/):/'
  for f in "${AGENCY_FILES[@]}"; do echo "  $f"; done
  [ -n "${AGENCY_NOTE:-}" ] && echo "  $AGENCY_NOTE"
fi
exit "$RC"
