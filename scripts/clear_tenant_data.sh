#!/bin/bash
# Script to clear all tenant-scoped data for a specific tenant.
# Handles ALL schemas and respects FK dependency order.
# Works in both dev (Podman) and production (Docker) environments.
#
# Usage: ./scripts/clear_tenant_data.sh <tenant_id> [--dry-run]
#
# Options:
#   --dry-run   Show counts only; do not delete anything
#
# Environment variables (optional overrides):
#   DB_NAME              Database name (default: maagi_db)
#   DB_USERNAME / DB_USER  Database user (default: maagi_user for dev, maagi_user for prod)
#   POSTGRES_CONTAINER   Container name (auto-detected if not set)
#   CONTAINER_RUNTIME    "docker" or "podman" (auto-detected if not set)

set -e

# ─── Load .env if present ───────────────────────────────────
# Only extract DB-related vars — .env may contain values that aren't shell-compatible
if [[ -f .env ]]; then
    eval "$(grep -E '^(DB_|POSTGRES_|CONTAINER_)' .env | grep -v '^#' | sed 's/\r$//')"
fi

# ─── Auto-detect container runtime ──────────────────────────
if [[ -n "$CONTAINER_RUNTIME" ]]; then
    RUNTIME="$CONTAINER_RUNTIME"
elif command -v podman &>/dev/null && podman ps &>/dev/null 2>&1; then
    RUNTIME="podman"
elif command -v docker &>/dev/null && docker ps &>/dev/null 2>&1; then
    RUNTIME="docker"
else
    echo "ERROR: Neither docker nor podman is available."
    exit 1
fi

# ─── Auto-detect container name ─────────────────────────────
if [[ -n "$POSTGRES_CONTAINER" ]]; then
    CONTAINER="$POSTGRES_CONTAINER"
else
    # Try known container names in order
    for candidate in maagi-postgres-dev maagi-postgres postgres; do
        if $RUNTIME ps --format '{{.Names}}' 2>/dev/null | grep -q "^${candidate}$"; then
            CONTAINER="$candidate"
            break
        fi
    done
    if [[ -z "$CONTAINER" ]]; then
        echo "ERROR: No PostgreSQL container found. Running containers:"
        $RUNTIME ps --format '  {{.Names}} ({{.Image}})'
        echo ""
        echo "Set POSTGRES_CONTAINER=<name> to specify manually."
        exit 1
    fi
fi

# ─── Database credentials ───────────────────────────────────
DB_NAME="${DB_NAME:-maagi_db}"
# Dev uses maagi_user, prod uses maagi_user — check both env vars
DB_USER="${DB_USERNAME:-${DB_USER:-maagi_user}}"

# ─── Arguments ──────────────────────────────────────────────
TENANT_ID=""
DRY_RUN=false
ASSUME_YES=false

for arg in "$@"; do
    if [[ "$arg" == "--dry-run" ]]; then
        DRY_RUN=true
    elif [[ "$arg" == "--yes" || "$arg" == "-y" ]]; then
        ASSUME_YES=true
    elif [[ -z "$TENANT_ID" ]]; then
        TENANT_ID="$arg"
    fi
done

if [[ -z "$TENANT_ID" ]]; then
    echo "Usage: $0 <tenant_id> [--dry-run] [--yes]"
    echo ""
    echo "  tenant_id   UUID of the tenant whose data should be cleared"
    echo "  --dry-run   Show counts only; do not delete anything"
    echo "  --yes, -y   Skip the interactive confirmation (for automation)"
    exit 1
fi

# Validate UUID format
if ! [[ "$TENANT_ID" =~ ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$ ]]; then
    echo "ERROR: '$TENANT_ID' is not a valid UUID."
    exit 1
fi

# ─── Helper: run SQL ────────────────────────────────────────
run_sql() {
    $RUNTIME exec -i "$CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" "$@"
}

# ─── Verify tenant exists ──────────────────────────────────
# Note: tenant.organizations.id == tenant.organizations.tenant_id (self-ref).
# Using id for clarity since the parameter is the tenant's UUID, not a foreign key.
TENANT_NAME=$(run_sql -t -A -c "SELECT name FROM tenant.organizations WHERE id = '$TENANT_ID'" 2>/dev/null | head -1 | xargs)
if [[ -z "$TENANT_NAME" ]]; then
    echo "ERROR: No tenant found with ID '$TENANT_ID'."
    exit 1
fi

echo "========================================"
echo "Clear Tenant Data"
echo "========================================"
echo "Runtime   : $RUNTIME"
echo "Container : $CONTAINER"
echo "Database  : $DB_NAME ($DB_USER)"
echo "Tenant ID : $TENANT_ID"
echo "Tenant    : $TENANT_NAME"
echo "Dry run   : $DRY_RUN"
echo ""

if [[ "$DRY_RUN" == "false" && "$ASSUME_YES" == "false" ]]; then
    read -p "Type '$TENANT_NAME' to confirm deletion: " confirm
    if [[ "$confirm" != "$TENANT_NAME" ]]; then
        echo "Aborted."
        exit 0
    fi
    echo ""
elif [[ "$DRY_RUN" == "false" && "$ASSUME_YES" == "true" ]]; then
    echo "--yes supplied — skipping interactive confirmation."
    echo ""
fi

echo "Counting records..."
echo ""

# ─── COUNTS ──────────────────────────────────────────────────
run_sql << EOSQL
-- Tables a database may not have yet (a release not deployed there) are
-- skipped: counted as "not in this database", never deleted from.
\pset tuples_only on
CREATE FUNCTION pg_temp.tenant_count(label text, tbl text, tid uuid) RETURNS text LANGUAGE plpgsql AS \$f\$
DECLARE n bigint;
BEGIN
  IF to_regclass(tbl) IS NULL THEN RETURN label || 'not in this database'; END IF;
  EXECUTE format('SELECT count(*) FROM %s WHERE tenant_id = \$1', tbl) INTO n USING tid;
  RETURN label || n;
END \$f\$;
CREATE FUNCTION pg_temp.tenant_delete(tbl text, tid uuid) RETURNS text LANGUAGE plpgsql AS \$f\$
DECLARE n bigint;
BEGIN
  IF to_regclass(tbl) IS NULL THEN RETURN tbl || ': not in this database'; END IF;
  EXECUTE format('DELETE FROM %s WHERE tenant_id = \$1', tbl) USING tid;
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN tbl || ': ' || n;
END \$f\$;

\echo '── FINANCIAL (Account Ledger) ──'
SELECT pg_temp.tenant_count('Ledger entries      : ', 'financial.ledger_entries', '$TENANT_ID');
SELECT pg_temp.tenant_count('Renter accounts     : ', 'financial.renter_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_count('Owner accounts      : ', 'financial.owner_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_count('Agency accounts     : ', 'financial.agency_accounts', '$TENANT_ID');

\echo '── FINANCIAL (Core) ──'
SELECT pg_temp.tenant_count('Commissions         : ', 'financial.commissions', '$TENANT_ID');
SELECT pg_temp.tenant_count('Revenues            : ', 'financial.revenues', '$TENANT_ID');
SELECT pg_temp.tenant_count('Transactions        : ', 'financial.transactions', '$TENANT_ID');
SELECT pg_temp.tenant_count('Invoices            : ', 'financial.invoices', '$TENANT_ID');
SELECT pg_temp.tenant_count('Payment allocations : ', 'financial.payment_allocations', '$TENANT_ID');
SELECT pg_temp.tenant_count('Renter credit entrs : ', 'financial.renter_credit_entries', '$TENANT_ID');
SELECT pg_temp.tenant_count('Renter statements   : ', 'financial.renter_statements', '$TENANT_ID');
SELECT pg_temp.tenant_count('Payments            : ', 'financial.payments', '$TENANT_ID');
SELECT pg_temp.tenant_count('Budgets             : ', 'financial.budgets', '$TENANT_ID');
SELECT pg_temp.tenant_count('Recurring inv sched : ', 'financial.recurring_invoice_schedules', '$TENANT_ID');
SELECT pg_temp.tenant_count('Recurring exp sched : ', 'financial.recurring_expense_schedules', '$TENANT_ID');
SELECT pg_temp.tenant_count('Invoice templates   : ', 'financial.invoice_html_templates', '$TENANT_ID');
SELECT pg_temp.tenant_count('Expense categories  : ', 'financial.expense_categories', '$TENANT_ID');
SELECT pg_temp.tenant_count('Expenses            : ', 'financial.expenses', '$TENANT_ID');
SELECT pg_temp.tenant_count('Vendors             : ', 'financial.vendors', '$TENANT_ID');
SELECT pg_temp.tenant_count('Vendor accounts     : ', 'financial.vendor_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_count('Ledger adjustments  : ', 'financial.ledger_adjustments', '$TENANT_ID');
SELECT pg_temp.tenant_count('Owner advances      : ', 'financial.owner_advances', '$TENANT_ID');
SELECT pg_temp.tenant_count('Advance recoupments : ', 'financial.owner_advance_recoupments', '$TENANT_ID');
SELECT pg_temp.tenant_count('Review items        : ', 'financial.review_items', '$TENANT_ID');
SELECT pg_temp.tenant_count('Hist. commission rt : ', 'financial.historical_commission_rates', '$TENANT_ID');
SELECT pg_temp.tenant_count('Disbursements       : ', 'financial.disbursement', '$TENANT_ID');
SELECT pg_temp.tenant_count('Disbursement bills  : ', 'financial.disbursement_bills', '$TENANT_ID');
SELECT pg_temp.tenant_count('Payout notices      : ', 'financial.payout_notices', '$TENANT_ID');
SELECT pg_temp.tenant_count('Account changes     : ', 'financial.party_account_changes', '$TENANT_ID');
SELECT pg_temp.tenant_count('Party accounts      : ', 'financial.party_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_count('Payment batches     : ', 'financial.payment_batches', '$TENANT_ID');
SELECT pg_temp.tenant_count('Payment batch rows  : ', 'financial.payment_batch_rows', '$TENANT_ID');
SELECT 'Commission rules    : ' || COUNT(*) FROM financial.commission_rules WHERE tenant_id = '$TENANT_ID' AND scope <> 'tenant';
SELECT pg_temp.tenant_count('Payment links       : ', 'financial.payment_links', '$TENANT_ID');
SELECT pg_temp.tenant_count('Payment promises    : ', 'financial.payment_promises', '$TENANT_ID');
SELECT pg_temp.tenant_count('Renter pay prefs    : ', 'financial.renter_payment_preferences', '$TENANT_ID');
SELECT pg_temp.tenant_count('Reconciliation runs : ', 'financial.reconciliation_runs', '$TENANT_ID');
-- Note: financial.transaction_reconciliation is a VIEW (not a table) — no count needed.

\echo '── SALES ──'
SELECT pg_temp.tenant_count('Sales listings      : ', 'sales.listings', '$TENANT_ID');
SELECT pg_temp.tenant_count('Sales offers        : ', 'sales.offers', '$TENANT_ID');
SELECT pg_temp.tenant_count('Sales viewings      : ', 'sales.viewings', '$TENANT_ID');
SELECT pg_temp.tenant_count('Sales transactions  : ', 'sales.transactions', '$TENANT_ID');

\echo '── MAINTENANCE ──'
SELECT pg_temp.tenant_count('Work orders         : ', 'maintenance.work_orders', '$TENANT_ID');
SELECT pg_temp.tenant_count('Maint. requests     : ', 'maintenance.maintenance_requests', '$TENANT_ID');
SELECT pg_temp.tenant_count('Contractors         : ', 'maintenance.contractors', '$TENANT_ID');
SELECT pg_temp.tenant_count('Preventive sched.   : ', 'maintenance.preventive_schedules', '$TENANT_ID');

\echo '── RENTAL ──'
SELECT pg_temp.tenant_count('Leases              : ', 'rental.leases', '$TENANT_ID');
SELECT pg_temp.tenant_count('L3 entity configs   : ', 'config.entity_configs', '$TENANT_ID');
SELECT pg_temp.tenant_count('Lease amendments    : ', 'rental.lease_amendments', '$TENANT_ID');
SELECT pg_temp.tenant_count('Lease transfers     : ', 'rental.lease_transfers', '$TENANT_ID');
SELECT pg_temp.tenant_count('Lease party events  : ', 'rental.lease_party_events', '$TENANT_ID');
SELECT pg_temp.tenant_count('Move events         : ', 'rental.move_events', '$TENANT_ID');
SELECT pg_temp.tenant_count('Condition reports   : ', 'rental.condition_reports', '$TENANT_ID');
SELECT pg_temp.tenant_count('Lease settlements   : ', 'rental.lease_settlements', '$TENANT_ID');
SELECT pg_temp.tenant_count('Renters             : ', 'rental.renters', '$TENANT_ID');
SELECT pg_temp.tenant_count('Prospects           : ', 'rental.prospects', '$TENANT_ID');
SELECT pg_temp.tenant_count('Prospect proformas  : ', 'rental.prospect_proformas', '$TENANT_ID');

\echo '── TAX ──'
SELECT pg_temp.tenant_count('Tax declarations    : ', 'tax.tax_declarations', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tax notices         : ', 'tax.tax_notices', '$TENANT_ID');
SELECT 'Property tax accts  : ' || COUNT(*) FROM tax.property_tax_accounts WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID');
SELECT pg_temp.tenant_count('Tax accounts        : ', 'tax.tax_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_count('Fiscal years        : ', 'tax.fiscal_years', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tax files           : ', 'tax.annual_dossiers', '$TENANT_ID');
SELECT pg_temp.tenant_count('Taxable assets      : ', 'tax.taxable_assets', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tax instalments     : ', 'tax.tax_installments', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tax payments        : ', 'tax.tax_payments', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tax receipts        : ', 'tax.tax_receipts', '$TENANT_ID');
SELECT pg_temp.tenant_count('DGI statements      : ', 'tax.dgi_account_statements', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tax funding plans   : ', 'tax.funding_plans', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tax expense links   : ', 'tax.tax_expense_links', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tax arrears plans   : ', 'tax.tax_arrears_plans', '$TENANT_ID');

\echo '── ENGAGEMENT ──'
SELECT pg_temp.tenant_count('Engagements         : ', 'engagement.engagements', '$TENANT_ID');

\echo '── PROPERTY ──'
SELECT pg_temp.tenant_count('Properties          : ', 'property.properties', '$TENANT_ID');
SELECT pg_temp.tenant_count('Units               : ', 'property.units', '$TENANT_ID');

\echo '── OWNER ──'
SELECT pg_temp.tenant_count('Owners              : ', 'owner.owners', '$TENANT_ID');

\echo '── IMPORT ──'
SELECT pg_temp.tenant_count('Import jobs         : ', 'import.import_jobs', '$TENANT_ID');

\echo '── DOCUMENTS ──'
SELECT pg_temp.tenant_count('Documents           : ', 'documents.documents', '$TENANT_ID');
SELECT pg_temp.tenant_count('Doc templates       : ', 'documents.templates', '$TENANT_ID');
SELECT pg_temp.tenant_count('Doc sequences       : ', 'documents.document_sequences', '$TENANT_ID');
SELECT pg_temp.tenant_count('Brand settings      : ', 'documents.brand_settings', '$TENANT_ID');

\echo '── MESSAGING / EVENTS ──'
SELECT pg_temp.tenant_count('Event outbox        : ', 'messaging.event_outbox', '$TENANT_ID');
SELECT pg_temp.tenant_count('Event inbox         : ', 'messaging.event_inbox', '$TENANT_ID');
SELECT pg_temp.tenant_count('Conversations       : ', 'messaging.conversations', '$TENANT_ID');
SELECT pg_temp.tenant_count('Announcements       : ', 'messaging.announcements', '$TENANT_ID');
SELECT pg_temp.tenant_count('Message templates   : ', 'messaging.message_templates', '$TENANT_ID');

\echo '── NOTIFICATIONS ──'
SELECT pg_temp.tenant_count('Notifications       : ', 'notifications.notifications', '$TENANT_ID');
SELECT pg_temp.tenant_count('Notif. preferences  : ', 'notifications.notification_preferences', '$TENANT_ID');

\echo '── FILES / OCR / REPORTING ──'
SELECT pg_temp.tenant_count('Uploaded files      : ', 'storage.files', '$TENANT_ID');
SELECT pg_temp.tenant_count('OCR jobs            : ', 'ocr.ocr_jobs', '$TENANT_ID');
SELECT pg_temp.tenant_count('OCR cache           : ', 'ocr.ocr_cache', '$TENANT_ID');
SELECT pg_temp.tenant_count('Report executions   : ', 'reporting.report_executions', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tenant usage stats  : ', 'reporting.tenant_usage_analytics', '$TENANT_ID');
SELECT pg_temp.tenant_count('Period close states : ', 'reporting.period_close', '$TENANT_ID');

\echo '── TENANT (counters only — schemes/settings/users preserved) ──'
SELECT pg_temp.tenant_count('Lease seq counters  : ', 'tenant.lease_sequence_counters', '$TENANT_ID');
SELECT pg_temp.tenant_count('Registrations       : ', 'tenant.registrations', '$TENANT_ID');

EOSQL

if [[ "$DRY_RUN" == "true" ]]; then
    echo ""
    echo "========================================"
    echo "Dry run complete — no data was deleted."
    echo "========================================"
    exit 0
fi

echo ""
echo "Deleting data..."
echo ""

# ─── DELETE (single transaction, FK-safe order) ──────────────
run_sql << EOSQL
-- Tables a database may not have yet (a release not deployed there) are
-- skipped: counted as "not in this database", never deleted from.
\pset tuples_only on
CREATE FUNCTION pg_temp.tenant_count(label text, tbl text, tid uuid) RETURNS text LANGUAGE plpgsql AS \$f\$
DECLARE n bigint;
BEGIN
  IF to_regclass(tbl) IS NULL THEN RETURN label || 'not in this database'; END IF;
  EXECUTE format('SELECT count(*) FROM %s WHERE tenant_id = \$1', tbl) INTO n USING tid;
  RETURN label || n;
END \$f\$;
CREATE FUNCTION pg_temp.tenant_delete(tbl text, tid uuid) RETURNS text LANGUAGE plpgsql AS \$f\$
DECLARE n bigint;
BEGIN
  IF to_regclass(tbl) IS NULL THEN RETURN tbl || ': not in this database'; END IF;
  EXECUTE format('DELETE FROM %s WHERE tenant_id = \$1', tbl) USING tid;
  GET DIAGNOSTICS n = ROW_COUNT;
  RETURN tbl || ': ' || n;
END \$f\$;

-- Stop on first error so the trailing "Data cleared successfully" SELECT
-- never runs against a rolled-back transaction. Without this, psql would
-- keep streaming "current transaction is aborted" and exit 0, letting the
-- bash wrapper print a false-positive completion message.
\set ON_ERROR_STOP on

BEGIN;

-- ============================================================
-- 1. FINANCIAL MODULE — Account Ledger
-- ============================================================
SELECT pg_temp.tenant_delete('financial.ledger_entries', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.renter_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.owner_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.agency_accounts', '$TENANT_ID');

-- ============================================================
-- 2. FINANCIAL MODULE — Core tables
-- ============================================================
SELECT pg_temp.tenant_delete('financial.commissions', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.revenues', '$TENANT_ID');
DELETE FROM financial.budget_items WHERE budget_id IN (
    SELECT id FROM financial.budgets WHERE tenant_id = '$TENANT_ID'
);
SELECT pg_temp.tenant_delete('financial.budgets', '$TENANT_ID');
-- financial.transaction_reconciliation is a VIEW, not a table — skipped.
-- It rebuilds itself from financial.transactions + financial.payments below.
SELECT pg_temp.tenant_delete('financial.transactions', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.recurring_invoice_schedules', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.recurring_expense_schedules', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.ledger_adjustments', '$TENANT_ID');
-- Owner advance recoupments reference owner_advances; delete children first.
SELECT pg_temp.tenant_delete('financial.owner_advance_recoupments', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.owner_advances', '$TENANT_ID');
-- Lines held under review point at their hold/release postings (no FK); clear them with the ledger.
SELECT pg_temp.tenant_delete('financial.review_items', '$TENANT_ID');
-- A vendor payment's link to the bills it pays references expenses; delete it first.
SELECT pg_temp.tenant_delete('financial.disbursement_bills', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.expenses', '$TENANT_ID');
-- Vendor accounts reference vendors; delete children first.
SELECT pg_temp.tenant_delete('financial.vendor_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.vendors', '$TENANT_ID');
-- Invoice-first model (added 2026-08): payment<->invoice allocations and the
-- renter credit ledger. allocations.invoice_id CASCADEs from invoices and
-- renter_credit_entries has no FK, so delete both explicitly here (before the
-- invoices/payments they reference) so re-import starts with a clean ledger.
SELECT pg_temp.tenant_delete('financial.payment_allocations', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.renter_credit_entries', '$TENANT_ID');
-- Issued renter statements (avis d'échéance) — one per lease+period, no FK, so
-- delete explicitly or a re-import leaves orphaned statements + a stale AVIS-
-- sequence pointing at removed invoices.
SELECT pg_temp.tenant_delete('financial.renter_statements', '$TENANT_ID');
-- Payment/settlement receipts reference payments + invoices (no cascade) —
-- delete explicitly BEFORE them so a re-import doesn't leave receipts pointing
-- at removed payments.
SELECT pg_temp.tenant_delete('financial.receipts', '$TENANT_ID');
DELETE FROM financial.invoice_items WHERE invoice_id IN (
    SELECT id FROM financial.invoices WHERE tenant_id = '$TENANT_ID'
);
SELECT pg_temp.tenant_delete('financial.payments', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.invoices', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.expense_categories', '$TENANT_ID');
-- Historical commission rates — tenant-scoped audit table.
SELECT pg_temp.tenant_delete('financial.historical_commission_rates', '$TENANT_ID');
-- Disbursements / payment batches / party accounts (payout and collection accounts).
-- FKs: payment_batch_rows.batch_id → payment_batches.id (CASCADE),
--      disbursement.destination_id → party_accounts.id (SET NULL).
-- Delete in leaf-first order anyway, both for clarity and so the verification
-- block at the end shows explicit 0s on every table.
-- Payment Center: recovery plans (instalments first) and who handles each approvals item.
SELECT pg_temp.tenant_delete('financial.owner_recovery_plan_instalments', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.owner_recovery_plans', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.payment_exception_assignments', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.payment_batch_rows', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.payment_batches', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.payout_notices', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.disbursement', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.party_account_changes', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.party_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.invoice_html_templates', '$TENANT_ID');
-- Commission rules reference engagements, properties, units and leases by id
-- (scope_id, no FK), so deleting those entities leaves the rules behind: each
-- re-import used to pile a new set on top of the orphans. Keep the agency
-- default (scope = 'tenant'): it's tenant configuration, like numbering schemes.
DELETE FROM financial.commission_rules WHERE tenant_id = '$TENANT_ID' AND scope <> 'tenant';
-- Payment links point at invoices/renters, promises and preferences at renters;
-- none has an FK, so clear them explicitly.
SELECT pg_temp.tenant_delete('financial.payment_links', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.payment_promises', '$TENANT_ID');
SELECT pg_temp.tenant_delete('financial.renter_payment_preferences', '$TENANT_ID');
-- Reconciliation run history describes the data being removed.
SELECT pg_temp.tenant_delete('financial.reconciliation_runs', '$TENANT_ID');
-- Kept: financial.payment_provider_credentials (tenant configuration).

-- ============================================================
-- 3. SALES MODULE
-- ============================================================
SELECT pg_temp.tenant_delete('sales.transactions', '$TENANT_ID');
SELECT pg_temp.tenant_delete('sales.viewings', '$TENANT_ID');
SELECT pg_temp.tenant_delete('sales.offers', '$TENANT_ID');
SELECT pg_temp.tenant_delete('sales.listings', '$TENANT_ID');

-- ============================================================
-- 4. MAINTENANCE MODULE
-- ============================================================
SELECT pg_temp.tenant_delete('maintenance.work_orders', '$TENANT_ID');
SELECT pg_temp.tenant_delete('maintenance.maintenance_requests', '$TENANT_ID');
SELECT pg_temp.tenant_delete('maintenance.preventive_schedules', '$TENANT_ID');
SELECT pg_temp.tenant_delete('maintenance.contractors', '$TENANT_ID');

-- ============================================================
-- 5. RENTAL MODULE
-- ============================================================
DELETE FROM rental.lease_renewals WHERE original_lease_id IN (
    SELECT id FROM rental.leases WHERE tenant_id = '$TENANT_ID'
);
-- Move-in/out and settlement tables. All CASCADE from leases/move_events, but
-- delete leaf-first explicitly so the counts and verification show them.
SELECT pg_temp.tenant_delete('rental.lease_settlement_lines', '$TENANT_ID');
SELECT pg_temp.tenant_delete('rental.lease_settlements', '$TENANT_ID');
SELECT pg_temp.tenant_delete('rental.condition_report_items', '$TENANT_ID');
SELECT pg_temp.tenant_delete('rental.condition_report_signatures', '$TENANT_ID');
SELECT pg_temp.tenant_delete('rental.condition_reports', '$TENANT_ID');
SELECT pg_temp.tenant_delete('rental.meter_readings', '$TENANT_ID');
SELECT pg_temp.tenant_delete('rental.key_custody', '$TENANT_ID');
SELECT pg_temp.tenant_delete('rental.move_events', '$TENANT_ID');
-- Lease child tables added 2026-05-12 — must precede lease_parties / leases.
SELECT pg_temp.tenant_delete('rental.lease_party_events', '$TENANT_ID');
SELECT pg_temp.tenant_delete('rental.lease_amendments', '$TENANT_ID');
SELECT pg_temp.tenant_delete('rental.lease_transfers', '$TENANT_ID');
DELETE FROM rental.lease_parties WHERE lease_id IN (
    SELECT id FROM rental.leases WHERE tenant_id = '$TENANT_ID'
);
SELECT pg_temp.tenant_delete('rental.leases', '$TENANT_ID');

-- L3 entity-config overrides (config consolidation C2/C3). Live in the shared
-- config schema keyed by (tenant_id, entity_type, entity_id) — today only
-- entity_type='lease' (per-lease PaymentProfile overrides). The store is
-- entity-generic, so it has NO FK to rental.leases: deleting the leases above
-- does NOT cascade here, and without this a re-import would orphan the old rows
-- (old lease ids) and pile new rows on top. entity_config_versions has no FK to
-- entity_configs either, so wipe both, tenant-scoped.
SELECT pg_temp.tenant_delete('config.entity_config_versions', '$TENANT_ID');
SELECT pg_temp.tenant_delete('config.entity_configs', '$TENANT_ID');

DELETE FROM rental.bulk_import_validation_reports WHERE job_id IN (
    SELECT id FROM rental.bulk_import_jobs WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM rental.bulk_import_records WHERE job_id IN (
    SELECT id FROM rental.bulk_import_jobs WHERE tenant_id = '$TENANT_ID'
);
SELECT pg_temp.tenant_delete('rental.bulk_import_jobs', '$TENANT_ID');

DELETE FROM rental.renter_activation_notifications WHERE activation_id IN (
    SELECT id FROM rental.renter_activations WHERE renter_profile_id IN (
        SELECT id FROM rental.renters WHERE tenant_id = '$TENANT_ID'
    )
);
DELETE FROM rental.renter_activation_attempts WHERE activation_id IN (
    SELECT id FROM rental.renter_activations WHERE renter_profile_id IN (
        SELECT id FROM rental.renters WHERE tenant_id = '$TENANT_ID'
    )
);
DELETE FROM rental.renter_activations WHERE renter_profile_id IN (
    SELECT id FROM rental.renters WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM rental.vetting_workflows WHERE prospect_id IN (
    SELECT id FROM rental.prospects WHERE tenant_id = '$TENANT_ID'
);
SELECT pg_temp.tenant_delete('rental.renters', '$TENANT_ID');

DELETE FROM rental.prospect_lifecycle_events WHERE prospect_id IN (
    SELECT id FROM rental.prospects WHERE tenant_id = '$TENANT_ID'
);
SELECT pg_temp.tenant_delete('rental.prospect_proformas', '$TENANT_ID');
SELECT pg_temp.tenant_delete('rental.prospects', '$TENANT_ID');

-- ============================================================
-- 6. TAX MODULE
-- ============================================================
-- Every tax table, children before parents (from the schema's foreign keys; nothing outside tax refers to it).
-- Instalments and payments refer to each other: the instalments' payment link is cleared first.
UPDATE tax.tax_installments SET payment_id = NULL WHERE tenant_id = '$TENANT_ID' AND payment_id IS NOT NULL;
SELECT pg_temp.tenant_delete('tax.tax_documents', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_declarations', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_expense_links', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_receipt_lines', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_payment_allocations', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_payments', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_installments', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_notice_lines', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_notices', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.annual_dossiers', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.dgi_account_statement_payments', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.dgi_account_statement_rows', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.dgi_account_statement_withholdings', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.dgi_account_statements', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.fiscal_years', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.funding_plan_set_asides', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.funding_plan_versions', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.funding_plans', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.owner_tax_notices', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.owner_tax_reports', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_payment_schedules', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_reminders', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.property_assessments', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.property_fiscal_profiles', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_account_management_periods', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_arrears_plan_dates', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_arrears_plans', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_authorizations', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_certificates', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_document_items', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_document_requests', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_receipts', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.property_tax_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_exemptions', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_legal_proceedings', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_credits', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_owner_services', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_service_items', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.tax_service_prices', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.taxable_asset_properties', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.taxable_assets', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.withholding_proof_documents', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.withholding_proof_requests', '$TENANT_ID');
SELECT pg_temp.tenant_delete('tax.withholding_proofs', '$TENANT_ID');
-- Taxpayer profiles of old rows without a tenant id: by their owner.
DELETE FROM tax.tax_account_management_periods WHERE tax_account_id IN (
    SELECT id FROM tax.property_tax_accounts WHERE owner_id IN (
        SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
    )
);
DELETE FROM tax.property_tax_accounts WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);

-- ============================================================
-- 7. ENGAGEMENT MODULE
-- ============================================================
SELECT pg_temp.tenant_delete('engagement.engagements', '$TENANT_ID');

-- ============================================================
-- 8. PROPERTY MODULE
-- ============================================================
SELECT pg_temp.tenant_delete('property.property_viewings', '$TENANT_ID');
DELETE FROM property.property_documents WHERE property_id IN (
    SELECT id FROM property.properties WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM property.property_images WHERE property_id IN (
    SELECT id FROM property.properties WHERE tenant_id = '$TENANT_ID'
);
SELECT pg_temp.tenant_delete('property.rental_applications', '$TENANT_ID');
SELECT pg_temp.tenant_delete('property.rental_listings', '$TENANT_ID');
SELECT pg_temp.tenant_delete('property.sales_offers', '$TENANT_ID');
SELECT pg_temp.tenant_delete('property.sales_listings', '$TENANT_ID');
SELECT pg_temp.tenant_delete('property.property_code_audit', '$TENANT_ID');
SELECT pg_temp.tenant_delete('property.units', '$TENANT_ID');
SELECT pg_temp.tenant_delete('property.properties', '$TENANT_ID');

-- ============================================================
-- 9. OWNER MODULE
-- ============================================================
SELECT pg_temp.tenant_delete('owner.encryption_audit', '$TENANT_ID');
DELETE FROM owner.renter_payment_status WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM owner.owner_documents WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM owner.owner_activities WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM owner.owner_communications WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM owner.owner_messages WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM owner.owner_payments WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM owner.owner_rental_incomes WHERE statement_id IN (
    SELECT id FROM owner.owner_statements WHERE owner_id IN (
        SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
    )
);
DELETE FROM owner.owner_adjustments WHERE statement_id IN (
    SELECT id FROM owner.owner_statements WHERE owner_id IN (
        SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
    )
);
DELETE FROM owner.owner_expenses WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM owner.owner_statements WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM owner.legal_documents WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);

DELETE FROM owner.agreement_amendments WHERE agreement_id IN (
    SELECT id FROM owner.management_agreements WHERE owner_id IN (
        SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
    )
);
DELETE FROM owner.agreement_metrics WHERE agreement_id IN (
    SELECT id FROM owner.management_agreements WHERE owner_id IN (
        SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
    )
);
DELETE FROM owner.agreement_notifications WHERE agreement_id IN (
    SELECT id FROM owner.management_agreements WHERE owner_id IN (
        SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
    )
);
DELETE FROM owner.management_agreements WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
SELECT pg_temp.tenant_delete('owner.agreement_templates', '$TENANT_ID');

DELETE FROM owner.owner_group_members WHERE group_id IN (
    SELECT id FROM owner.owner_groups WHERE tenant_id = '$TENANT_ID'
);
SELECT pg_temp.tenant_delete('owner.owner_groups', '$TENANT_ID');
DELETE FROM owner.property_owners WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM owner.payment_schedules WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM owner.revenue_sharing_rules WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
SELECT pg_temp.tenant_delete('owner.owners', '$TENANT_ID');

-- ============================================================
-- 10. IMPORT MODULE
-- ============================================================
-- Skipped-row diagnostics are children of import_jobs — delete first so a
-- re-import doesn't leave orphaned skip records pointing at removed jobs.
SELECT pg_temp.tenant_delete('import.import_skipped_rows', '$TENANT_ID');
SELECT pg_temp.tenant_delete('import.import_jobs', '$TENANT_ID');

-- ============================================================
-- 11. DOCUMENTS MODULE
-- ============================================================
SELECT pg_temp.tenant_delete('documents.documents', '$TENANT_ID');
SELECT pg_temp.tenant_delete('documents.document_sequences', '$TENANT_ID');
-- Generated + uploaded files backing the Documents Hub. documents
-- .documents is the record; storage.files is the stored blob registered for it
-- (and the uploaded import CSVs). Clearing documents without storage.files left
-- orphaned generated avis PDFs surviving every re-import — clear both.
SELECT pg_temp.tenant_delete('storage.files', '$TENANT_ID');
-- Intentionally preserved (tenant document CONFIG, like tenant.numbering_schemes
-- above): document templates + their versions and brand settings. A data
-- re-import must not wipe the tenant's uploaded templates (Avis d'Échéance etc.)
-- — otherwise every re-import needs a manual upload_templates.py re-run before
-- any document can generate. Seed templates ONCE (upload_templates.py at setup);
-- they survive re-imports.
--   DELETE FROM documents.brand_settings WHERE tenant_id = '$TENANT_ID';
--   DELETE FROM documents.templates WHERE tenant_id = '$TENANT_ID';
SELECT pg_temp.tenant_delete('documents.document_automation_settings', '$TENANT_ID');

-- ============================================================
-- 12. MESSAGING / EVENTS MODULE
-- ============================================================
-- Outbox + inbox: critical to clear, otherwise pending events replay
-- after re-import (double-fires notifications + side effects) and
-- processed-event idempotency markers cause new events to be skipped.
SELECT pg_temp.tenant_delete('messaging.event_outbox', '$TENANT_ID');
SELECT pg_temp.tenant_delete('messaging.event_inbox', '$TENANT_ID');
DELETE FROM messaging.conversation_participants WHERE conversation_id IN (
    SELECT id FROM messaging.conversations WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM messaging.messages WHERE conversation_id IN (
    SELECT id FROM messaging.conversations WHERE tenant_id = '$TENANT_ID'
);
SELECT pg_temp.tenant_delete('messaging.conversations', '$TENANT_ID');
DELETE FROM messaging.announcement_acknowledgments WHERE announcement_id IN (
    SELECT id FROM messaging.announcements WHERE tenant_id = '$TENANT_ID'
);
SELECT pg_temp.tenant_delete('messaging.announcements', '$TENANT_ID');
SELECT pg_temp.tenant_delete('messaging.message_templates', '$TENANT_ID');
DELETE FROM messaging.schedule_execution_history WHERE tenant_schedule_id IN (
    SELECT id FROM messaging.tenant_schedules WHERE tenant_id = '$TENANT_ID'
);
SELECT pg_temp.tenant_delete('messaging.tenant_schedules', '$TENANT_ID');

-- ============================================================
-- 13. NOTIFICATIONS MODULE
-- ============================================================
SELECT pg_temp.tenant_delete('notifications.notifications', '$TENANT_ID');
SELECT pg_temp.tenant_delete('notifications.notification_preferences', '$TENANT_ID');

-- ============================================================
-- 14. FILES, OCR, REPORTING
-- ============================================================
SELECT pg_temp.tenant_delete('ocr.ocr_jobs', '$TENANT_ID');
SELECT pg_temp.tenant_delete('ocr.ocr_cache', '$TENANT_ID');
SELECT pg_temp.tenant_delete('reporting.report_executions', '$TENANT_ID');
SELECT pg_temp.tenant_delete('reporting.tenant_usage_analytics', '$TENANT_ID');
-- Daily KPI trend snapshots — clear so Overview trend arrows restart from a
-- clean baseline after the re-import (stale snapshots skew the 30-day diff).
SELECT pg_temp.tenant_delete('reporting.agency_kpi_snapshots', '$TENANT_ID');
-- Month-end close checklist state for the periods being re-imported.
SELECT pg_temp.tenant_delete('reporting.period_close', '$TENANT_ID');
-- Operational tasks (tasks module) — reference the now-deleted properties/leases.
SELECT pg_temp.tenant_delete('task.tasks', '$TENANT_ID');
-- Activity/audit log (identity.user_activities) backs the Overview's
-- "Recent activity" feed. Clear the tenant's activity history so a re-import
-- doesn't surface stale entries about now-deleted properties/leases. This is the
-- activity LOG only — users, roles and memberships in identity.* are
-- still preserved (see section 15). Note: audit.audit_events is
-- intentionally NOT cleared (immutable audit trail — operator decision).
SELECT pg_temp.tenant_delete('identity.user_activities', '$TENANT_ID');
-- Files last because various entities (property_documents, owner_documents,
-- etc.) reference files via metadata or FK; safe to delete after entities.
SELECT pg_temp.tenant_delete('storage.files', '$TENANT_ID');

-- ============================================================
-- 15. TENANT-SCOPED COUNTERS (NOT schemes/settings/users)
-- ============================================================
-- Reset sequence counters so re-imported leases/invoices start fresh.
-- Intentionally preserved: tenant.lease_numbering_schemes (the BAIL-… template)
-- AND tenant.numbering_schemes (the INV-… / consolidated document templates),
-- tenant.tenant_settings, tenant.organizations, identity identity data
-- (users, roles, memberships — but NOT user_activities, the activity log, which
-- is cleared in section 14) and auth.* (sessions, keys).
SELECT pg_temp.tenant_delete('tenant.lease_sequence_counters', '$TENANT_ID');
-- Consolidated numbering counters (invoice, etc.) added 2026-08 — reset the
-- per-tenant sequence so regenerated invoice numbers restart at 1.
SELECT pg_temp.tenant_delete('tenant.numbering_sequence_counters', '$TENANT_ID');
-- Registration records (signup / onboarding artefacts).
SELECT pg_temp.tenant_delete('tenant.registrations', '$TENANT_ID');

-- ============================================================
-- VERIFICATION — every cleared table must show 0
-- ============================================================
\echo ''
\echo '── Verification (all should be 0) ──'
\echo '— Financial —'
SELECT pg_temp.tenant_count('Ledger entries      : ', 'financial.ledger_entries', '$TENANT_ID');
SELECT pg_temp.tenant_count('Renter accounts     : ', 'financial.renter_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_count('Owner accounts      : ', 'financial.owner_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_count('Agency accounts     : ', 'financial.agency_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_count('Invoices            : ', 'financial.invoices', '$TENANT_ID');
SELECT pg_temp.tenant_count('Payment allocations : ', 'financial.payment_allocations', '$TENANT_ID');
SELECT pg_temp.tenant_count('Renter credit entrs : ', 'financial.renter_credit_entries', '$TENANT_ID');
SELECT pg_temp.tenant_count('Renter statements   : ', 'financial.renter_statements', '$TENANT_ID');
SELECT pg_temp.tenant_count('Payments            : ', 'financial.payments', '$TENANT_ID');
SELECT pg_temp.tenant_count('Expenses            : ', 'financial.expenses', '$TENANT_ID');
SELECT pg_temp.tenant_count('Vendors             : ', 'financial.vendors', '$TENANT_ID');
SELECT pg_temp.tenant_count('Vendor accounts     : ', 'financial.vendor_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_count('Owner advances      : ', 'financial.owner_advances', '$TENANT_ID');
SELECT pg_temp.tenant_count('Ledger adjustments  : ', 'financial.ledger_adjustments', '$TENANT_ID');
SELECT pg_temp.tenant_count('Recurring exp sched : ', 'financial.recurring_expense_schedules', '$TENANT_ID');
SELECT pg_temp.tenant_count('Hist. commission rt : ', 'financial.historical_commission_rates', '$TENANT_ID');
SELECT pg_temp.tenant_count('Disbursements       : ', 'financial.disbursement', '$TENANT_ID');
SELECT pg_temp.tenant_count('Disbursement bills  : ', 'financial.disbursement_bills', '$TENANT_ID');
SELECT pg_temp.tenant_count('Payout notices      : ', 'financial.payout_notices', '$TENANT_ID');
SELECT pg_temp.tenant_count('Account changes     : ', 'financial.party_account_changes', '$TENANT_ID');
SELECT pg_temp.tenant_count('Party accounts      : ', 'financial.party_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_count('Payment batches     : ', 'financial.payment_batches', '$TENANT_ID');
SELECT pg_temp.tenant_count('Payment batch rows  : ', 'financial.payment_batch_rows', '$TENANT_ID');
SELECT 'Commission rules    : ' || COUNT(*) FROM financial.commission_rules WHERE tenant_id = '$TENANT_ID' AND scope <> 'tenant';
SELECT pg_temp.tenant_count('Payment links       : ', 'financial.payment_links', '$TENANT_ID');
SELECT pg_temp.tenant_count('Payment promises    : ', 'financial.payment_promises', '$TENANT_ID');
SELECT pg_temp.tenant_count('Renter pay prefs    : ', 'financial.renter_payment_preferences', '$TENANT_ID');
SELECT pg_temp.tenant_count('Reconciliation runs : ', 'financial.reconciliation_runs', '$TENANT_ID');
\echo '— Rental —'
SELECT pg_temp.tenant_count('Move events         : ', 'rental.move_events', '$TENANT_ID');
SELECT pg_temp.tenant_count('Condition reports   : ', 'rental.condition_reports', '$TENANT_ID');
SELECT pg_temp.tenant_count('Lease settlements   : ', 'rental.lease_settlements', '$TENANT_ID');
SELECT pg_temp.tenant_count('Prospect proformas  : ', 'rental.prospect_proformas', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tax notices         : ', 'tax.tax_notices', '$TENANT_ID');
SELECT pg_temp.tenant_count('Period close states : ', 'reporting.period_close', '$TENANT_ID');
SELECT pg_temp.tenant_count('Leases              : ', 'rental.leases', '$TENANT_ID');
SELECT pg_temp.tenant_count('L3 entity configs   : ', 'config.entity_configs', '$TENANT_ID');
SELECT pg_temp.tenant_count('Lease amendments    : ', 'rental.lease_amendments', '$TENANT_ID');
SELECT pg_temp.tenant_count('Lease transfers     : ', 'rental.lease_transfers', '$TENANT_ID');
SELECT pg_temp.tenant_count('Lease party events  : ', 'rental.lease_party_events', '$TENANT_ID');
SELECT pg_temp.tenant_count('Renters             : ', 'rental.renters', '$TENANT_ID');
\echo '— Property / Owner / Engagement / Sales / Tax —'
SELECT pg_temp.tenant_count('Properties          : ', 'property.properties', '$TENANT_ID');
SELECT pg_temp.tenant_count('Units               : ', 'property.units', '$TENANT_ID');
SELECT pg_temp.tenant_count('Owners              : ', 'owner.owners', '$TENANT_ID');
SELECT pg_temp.tenant_count('Engagements         : ', 'engagement.engagements', '$TENANT_ID');
SELECT pg_temp.tenant_count('Sales listings      : ', 'sales.listings', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tax accounts        : ', 'tax.tax_accounts', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tax files           : ', 'tax.annual_dossiers', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tax instalments     : ', 'tax.tax_installments', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tax payments        : ', 'tax.tax_payments', '$TENANT_ID');
SELECT pg_temp.tenant_count('Taxable assets      : ', 'tax.taxable_assets', '$TENANT_ID');
SELECT pg_temp.tenant_count('Fiscal years        : ', 'tax.fiscal_years', '$TENANT_ID');
\echo '— Documents / Messaging / Notifications / Files / Counters —'
SELECT pg_temp.tenant_count('Documents           : ', 'documents.documents', '$TENANT_ID');
SELECT pg_temp.tenant_count('Doc templates       : ', 'documents.templates', '$TENANT_ID');
SELECT pg_temp.tenant_count('Event outbox        : ', 'messaging.event_outbox', '$TENANT_ID');
SELECT pg_temp.tenant_count('Event inbox         : ', 'messaging.event_inbox', '$TENANT_ID');
SELECT pg_temp.tenant_count('Conversations       : ', 'messaging.conversations', '$TENANT_ID');
SELECT pg_temp.tenant_count('Notifications       : ', 'notifications.notifications', '$TENANT_ID');
SELECT pg_temp.tenant_count('Uploaded files      : ', 'storage.files', '$TENANT_ID');
SELECT pg_temp.tenant_count('OCR jobs            : ', 'ocr.ocr_jobs', '$TENANT_ID');
SELECT pg_temp.tenant_count('Report executions   : ', 'reporting.report_executions', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tenant usage stats  : ', 'reporting.tenant_usage_analytics', '$TENANT_ID');
SELECT pg_temp.tenant_count('KPI trend snapshots : ', 'reporting.agency_kpi_snapshots', '$TENANT_ID');
SELECT pg_temp.tenant_count('Tasks               : ', 'task.tasks', '$TENANT_ID');
SELECT pg_temp.tenant_count('User activity log   : ', 'identity.user_activities', '$TENANT_ID');
SELECT pg_temp.tenant_count('Receipts            : ', 'financial.receipts', '$TENANT_ID');
SELECT pg_temp.tenant_count('Lease seq counters  : ', 'tenant.lease_sequence_counters', '$TENANT_ID');
SELECT pg_temp.tenant_count('Numbering counters  : ', 'tenant.numbering_sequence_counters', '$TENANT_ID');
SELECT pg_temp.tenant_count('Registrations       : ', 'tenant.registrations', '$TENANT_ID');
SELECT pg_temp.tenant_count('Import jobs         : ', 'import.import_jobs', '$TENANT_ID');
SELECT pg_temp.tenant_count('Import skipped rows : ', 'import.import_skipped_rows', '$TENANT_ID');

COMMIT;

SELECT '  Data cleared successfully for tenant $TENANT_ID ($TENANT_NAME)';

EOSQL

echo ""
echo "========================================"
echo "Done!"
echo "========================================"
