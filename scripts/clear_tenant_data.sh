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

\echo '── FINANCIAL (Account Ledger) ──'
SELECT 'Ledger entries      : ' || COUNT(*) FROM financial.ledger_entries WHERE tenant_id = '$TENANT_ID';
SELECT 'Renter accounts     : ' || COUNT(*) FROM financial.renter_accounts WHERE tenant_id = '$TENANT_ID';
SELECT 'Owner accounts      : ' || COUNT(*) FROM financial.owner_accounts WHERE tenant_id = '$TENANT_ID';
SELECT 'Agency accounts     : ' || COUNT(*) FROM financial.agency_accounts WHERE tenant_id = '$TENANT_ID';

\echo '── FINANCIAL (Core) ──'
SELECT 'Commissions         : ' || COUNT(*) FROM financial.commissions WHERE tenant_id = '$TENANT_ID';
SELECT 'Revenues            : ' || COUNT(*) FROM financial.revenues WHERE tenant_id = '$TENANT_ID';
SELECT 'Transactions        : ' || COUNT(*) FROM financial.transactions WHERE tenant_id = '$TENANT_ID';
SELECT 'Invoices            : ' || COUNT(*) FROM financial.invoices WHERE tenant_id = '$TENANT_ID';
SELECT 'Payment allocations : ' || COUNT(*) FROM financial.payment_allocations WHERE tenant_id = '$TENANT_ID';
SELECT 'Renter credit entrs : ' || COUNT(*) FROM financial.renter_credit_entries WHERE tenant_id = '$TENANT_ID';
SELECT 'Renter statements   : ' || COUNT(*) FROM financial.renter_statements WHERE tenant_id = '$TENANT_ID';
SELECT 'Payments            : ' || COUNT(*) FROM financial.payments WHERE tenant_id = '$TENANT_ID';
SELECT 'Budgets             : ' || COUNT(*) FROM financial.budgets WHERE tenant_id = '$TENANT_ID';
SELECT 'Bank accounts       : ' || COUNT(*) FROM financial.bank_accounts WHERE tenant_id = '$TENANT_ID';
SELECT 'Recurring inv sched : ' || COUNT(*) FROM financial.recurring_invoice_schedules WHERE tenant_id = '$TENANT_ID';
SELECT 'Recurring exp sched : ' || COUNT(*) FROM financial.recurring_expense_schedules WHERE tenant_id = '$TENANT_ID';
SELECT 'Invoice templates   : ' || COUNT(*) FROM financial.invoice_html_templates WHERE tenant_id = '$TENANT_ID';
SELECT 'Expense categories  : ' || COUNT(*) FROM financial.expense_categories WHERE tenant_id = '$TENANT_ID';
SELECT 'Expenses            : ' || COUNT(*) FROM financial.expenses WHERE tenant_id = '$TENANT_ID';
SELECT 'Vendors             : ' || COUNT(*) FROM financial.vendors WHERE tenant_id = '$TENANT_ID';
SELECT 'Vendor accounts     : ' || COUNT(*) FROM financial.vendor_accounts WHERE tenant_id = '$TENANT_ID';
SELECT 'Ledger adjustments  : ' || COUNT(*) FROM financial.ledger_adjustments WHERE tenant_id = '$TENANT_ID';
SELECT 'Owner advances      : ' || COUNT(*) FROM financial.owner_advances WHERE tenant_id = '$TENANT_ID';
SELECT 'Advance recoupments : ' || COUNT(*) FROM financial.owner_advance_recoupments WHERE tenant_id = '$TENANT_ID';
SELECT 'Hist. commission rt : ' || COUNT(*) FROM financial.historical_commission_rates WHERE tenant_id = '$TENANT_ID';
SELECT 'Disbursements       : ' || COUNT(*) FROM financial.disbursement WHERE tenant_id = '$TENANT_ID';
SELECT 'Payment destinations: ' || COUNT(*) FROM financial.payment_destination WHERE tenant_id = '$TENANT_ID';
SELECT 'Payment batches     : ' || COUNT(*) FROM financial.payment_batches WHERE tenant_id = '$TENANT_ID';
SELECT 'Payment batch rows  : ' || COUNT(*) FROM financial.payment_batch_rows WHERE tenant_id = '$TENANT_ID';
SELECT 'Commission rules    : ' || COUNT(*) FROM financial.commission_rules WHERE tenant_id = '$TENANT_ID' AND scope <> 'tenant';
SELECT 'Payment links       : ' || COUNT(*) FROM financial.payment_links WHERE tenant_id = '$TENANT_ID';
SELECT 'Payment promises    : ' || COUNT(*) FROM financial.payment_promises WHERE tenant_id = '$TENANT_ID';
SELECT 'Renter pay prefs    : ' || COUNT(*) FROM financial.renter_payment_preferences WHERE tenant_id = '$TENANT_ID';
SELECT 'Reconciliation runs : ' || COUNT(*) FROM financial.reconciliation_runs WHERE tenant_id = '$TENANT_ID';
-- Note: financial.transaction_reconciliation is a VIEW (not a table) — no count needed.

\echo '── SALES ──'
SELECT 'Sales listings      : ' || COUNT(*) FROM sales.listings WHERE tenant_id = '$TENANT_ID';
SELECT 'Sales offers        : ' || COUNT(*) FROM sales.offers WHERE tenant_id = '$TENANT_ID';
SELECT 'Sales viewings      : ' || COUNT(*) FROM sales.viewings WHERE tenant_id = '$TENANT_ID';
SELECT 'Sales transactions  : ' || COUNT(*) FROM sales.transactions WHERE tenant_id = '$TENANT_ID';

\echo '── MAINTENANCE ──'
SELECT 'Work orders         : ' || COUNT(*) FROM maintenance.work_orders WHERE tenant_id = '$TENANT_ID';
SELECT 'Maint. requests     : ' || COUNT(*) FROM maintenance.maintenance_requests WHERE tenant_id = '$TENANT_ID';
SELECT 'Contractors         : ' || COUNT(*) FROM maintenance.contractors WHERE tenant_id = '$TENANT_ID';
SELECT 'Preventive sched.   : ' || COUNT(*) FROM maintenance.preventive_schedules WHERE tenant_id = '$TENANT_ID';

\echo '── RENTAL ──'
SELECT 'Leases              : ' || COUNT(*) FROM rental.leases WHERE tenant_id = '$TENANT_ID';
SELECT 'L3 entity configs   : ' || COUNT(*) FROM config.entity_configs WHERE tenant_id = '$TENANT_ID';
SELECT 'Lease amendments    : ' || COUNT(*) FROM rental.lease_amendments WHERE tenant_id = '$TENANT_ID';
SELECT 'Lease transfers     : ' || COUNT(*) FROM rental.lease_transfers WHERE tenant_id = '$TENANT_ID';
SELECT 'Lease party events  : ' || COUNT(*) FROM rental.lease_party_events WHERE tenant_id = '$TENANT_ID';
SELECT 'Rent payment events : ' || COUNT(*) FROM rental.rent_payment_events WHERE tenant_id = '$TENANT_ID';
SELECT 'Move events         : ' || COUNT(*) FROM rental.move_events WHERE tenant_id = '$TENANT_ID';
SELECT 'Condition reports   : ' || COUNT(*) FROM rental.condition_reports WHERE tenant_id = '$TENANT_ID';
SELECT 'Lease settlements   : ' || COUNT(*) FROM rental.lease_settlements WHERE tenant_id = '$TENANT_ID';
SELECT 'Renters             : ' || COUNT(*) FROM rental.renters WHERE tenant_id = '$TENANT_ID';
SELECT 'Prospects           : ' || COUNT(*) FROM rental.prospects WHERE tenant_id = '$TENANT_ID';
SELECT 'Prospect proformas  : ' || COUNT(*) FROM rental.prospect_proformas WHERE tenant_id = '$TENANT_ID';

\echo '── TAX ──'
SELECT 'Tax declarations    : ' || COUNT(*) FROM tax.tax_declarations WHERE tenant_id = '$TENANT_ID';
SELECT 'Tax notices         : ' || COUNT(*) FROM tax.tax_notices WHERE tenant_id = '$TENANT_ID';
SELECT 'Property tax accts  : ' || COUNT(*) FROM tax.property_tax_accounts WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID');
SELECT 'Tax accounts        : ' || COUNT(*) FROM tax.tax_accounts WHERE tenant_id = '$TENANT_ID';

\echo '── ENGAGEMENT ──'
SELECT 'Engagements         : ' || COUNT(*) FROM engagement.engagements WHERE tenant_id = '$TENANT_ID';

\echo '── PROPERTY ──'
SELECT 'Properties          : ' || COUNT(*) FROM property.properties WHERE tenant_id = '$TENANT_ID';
SELECT 'Units               : ' || COUNT(*) FROM property.units WHERE tenant_id = '$TENANT_ID';

\echo '── OWNER ──'
SELECT 'Owners              : ' || COUNT(*) FROM owner.owners WHERE tenant_id = '$TENANT_ID';

\echo '── IMPORT ──'
SELECT 'Import jobs         : ' || COUNT(*) FROM import.import_jobs WHERE tenant_id = '$TENANT_ID';

\echo '── DOCUMENTS ──'
SELECT 'Documents           : ' || COUNT(*) FROM documents.documents WHERE tenant_id = '$TENANT_ID';
SELECT 'Doc templates       : ' || COUNT(*) FROM documents.templates WHERE tenant_id = '$TENANT_ID';
SELECT 'Doc sequences       : ' || COUNT(*) FROM documents.document_sequences WHERE tenant_id = '$TENANT_ID';
SELECT 'Brand settings      : ' || COUNT(*) FROM documents.brand_settings WHERE tenant_id = '$TENANT_ID';

\echo '── MESSAGING / EVENTS ──'
SELECT 'Event outbox        : ' || COUNT(*) FROM messaging.event_outbox WHERE tenant_id = '$TENANT_ID';
SELECT 'Event inbox         : ' || COUNT(*) FROM messaging.event_inbox WHERE tenant_id = '$TENANT_ID';
SELECT 'Conversations       : ' || COUNT(*) FROM messaging.conversations WHERE tenant_id = '$TENANT_ID';
SELECT 'Announcements       : ' || COUNT(*) FROM messaging.announcements WHERE tenant_id = '$TENANT_ID';
SELECT 'Message templates   : ' || COUNT(*) FROM messaging.message_templates WHERE tenant_id = '$TENANT_ID';

\echo '── NOTIFICATIONS ──'
SELECT 'Notifications       : ' || COUNT(*) FROM notifications.notifications WHERE tenant_id = '$TENANT_ID';
SELECT 'Notif. preferences  : ' || COUNT(*) FROM notifications.notification_preferences WHERE tenant_id = '$TENANT_ID';

\echo '── FILES / OCR / REPORTING ──'
SELECT 'Uploaded files      : ' || COUNT(*) FROM storage.files WHERE tenant_id = '$TENANT_ID';
SELECT 'OCR jobs            : ' || COUNT(*) FROM ocr.ocr_jobs WHERE tenant_id = '$TENANT_ID';
SELECT 'OCR cache           : ' || COUNT(*) FROM ocr.ocr_cache WHERE tenant_id = '$TENANT_ID';
SELECT 'Report executions   : ' || COUNT(*) FROM reporting.report_executions WHERE tenant_id = '$TENANT_ID';
SELECT 'Tenant usage stats  : ' || COUNT(*) FROM reporting.tenant_usage_analytics WHERE tenant_id = '$TENANT_ID';
SELECT 'Period close states : ' || COUNT(*) FROM reporting.period_close WHERE tenant_id = '$TENANT_ID';

\echo '── TENANT (counters only — schemes/settings/users preserved) ──'
SELECT 'Lease seq counters  : ' || COUNT(*) FROM tenant.lease_sequence_counters WHERE tenant_id = '$TENANT_ID';
SELECT 'Registrations       : ' || COUNT(*) FROM tenant.registrations WHERE tenant_id = '$TENANT_ID';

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

-- Stop on first error so the trailing "Data cleared successfully" SELECT
-- never runs against a rolled-back transaction. Without this, psql would
-- keep streaming "current transaction is aborted" and exit 0, letting the
-- bash wrapper print a false-positive completion message.
\set ON_ERROR_STOP on

BEGIN;

-- ============================================================
-- 1. FINANCIAL MODULE — Account Ledger
-- ============================================================
DELETE FROM financial.ledger_entries WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.renter_accounts WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.owner_accounts WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.agency_accounts WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 2. FINANCIAL MODULE — Core tables
-- ============================================================
DELETE FROM financial.commissions WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.revenues WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.budget_items WHERE budget_id IN (
    SELECT id FROM financial.budgets WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM financial.budgets WHERE tenant_id = '$TENANT_ID';
-- financial.transaction_reconciliation is a VIEW, not a table — skipped.
-- It rebuilds itself from financial.transactions + financial.payments below.
DELETE FROM financial.transactions WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.recurring_invoice_schedules WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.recurring_expense_schedules WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.ledger_adjustments WHERE tenant_id = '$TENANT_ID';
-- Owner advance recoupments reference owner_advances; delete children first.
DELETE FROM financial.owner_advance_recoupments WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.owner_advances WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.expenses WHERE tenant_id = '$TENANT_ID';
-- Vendor accounts reference vendors; delete children first.
DELETE FROM financial.vendor_accounts WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.vendors WHERE tenant_id = '$TENANT_ID';
-- Invoice-first model (added 2026-08): payment<->invoice allocations and the
-- renter credit ledger. allocations.invoice_id CASCADEs from invoices and
-- renter_credit_entries has no FK, so delete both explicitly here (before the
-- invoices/payments they reference) so re-import starts with a clean ledger.
DELETE FROM financial.payment_allocations WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.renter_credit_entries WHERE tenant_id = '$TENANT_ID';
-- Issued renter statements (avis d'échéance) — one per lease+period, no FK, so
-- delete explicitly or a re-import leaves orphaned statements + a stale AVIS-
-- sequence pointing at removed invoices.
DELETE FROM financial.renter_statements WHERE tenant_id = '$TENANT_ID';
-- Payment/settlement receipts reference payments + invoices (no cascade) —
-- delete explicitly BEFORE them so a re-import doesn't leave receipts pointing
-- at removed payments.
DELETE FROM financial.receipts WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.invoice_items WHERE invoice_id IN (
    SELECT id FROM financial.invoices WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM financial.payments WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.invoices WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.expense_categories WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.bank_accounts WHERE tenant_id = '$TENANT_ID';
-- Historical commission rates — tenant-scoped audit table.
DELETE FROM financial.historical_commission_rates WHERE tenant_id = '$TENANT_ID';
-- Disbursements / payment batches / payment destinations.
-- FKs: payment_batch_rows.batch_id → payment_batches.id (CASCADE),
--      disbursement.destination_id → payment_destination.id (SET NULL).
-- Delete in leaf-first order anyway, both for clarity and so the verification
-- block at the end shows explicit 0s on every table.
DELETE FROM financial.payment_batch_rows WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.payment_batches WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.disbursement WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.payment_destination WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.invoice_html_templates WHERE tenant_id = '$TENANT_ID';
-- Commission rules reference engagements, properties, units and leases by id
-- (scope_id, no FK), so deleting those entities leaves the rules behind: each
-- re-import used to pile a new set on top of the orphans. Keep the agency
-- default (scope = 'tenant'): it's tenant configuration, like numbering schemes.
DELETE FROM financial.commission_rules WHERE tenant_id = '$TENANT_ID' AND scope <> 'tenant';
-- Payment links point at invoices/renters, promises and preferences at renters;
-- none has an FK, so clear them explicitly.
DELETE FROM financial.payment_links WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.payment_promises WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.renter_payment_preferences WHERE tenant_id = '$TENANT_ID';
-- Reconciliation run history describes the data being removed.
DELETE FROM financial.reconciliation_runs WHERE tenant_id = '$TENANT_ID';
-- Kept: financial.payment_provider_credentials (tenant configuration).

-- ============================================================
-- 3. SALES MODULE
-- ============================================================
DELETE FROM sales.transactions WHERE tenant_id = '$TENANT_ID';
DELETE FROM sales.viewings WHERE tenant_id = '$TENANT_ID';
DELETE FROM sales.offers WHERE tenant_id = '$TENANT_ID';
DELETE FROM sales.listings WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 4. MAINTENANCE MODULE
-- ============================================================
DELETE FROM maintenance.work_orders WHERE tenant_id = '$TENANT_ID';
DELETE FROM maintenance.maintenance_requests WHERE tenant_id = '$TENANT_ID';
DELETE FROM maintenance.preventive_schedules WHERE tenant_id = '$TENANT_ID';
DELETE FROM maintenance.contractors WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 5. RENTAL MODULE
-- ============================================================
-- rent_payment_events.rent_payment_id → rent_payments.id is ON DELETE CASCADE,
-- so the cascade alone would handle this — but we delete explicitly so the
-- verification block at the end can prove the rows are gone and operators
-- can see them in the count summary above.
DELETE FROM rental.rent_payment_events WHERE tenant_id = '$TENANT_ID';
DELETE FROM rental.rent_payments WHERE lease_id IN (
    SELECT id FROM rental.leases WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM rental.lease_renewals WHERE original_lease_id IN (
    SELECT id FROM rental.leases WHERE tenant_id = '$TENANT_ID'
);
-- Move-in/out and settlement tables. All CASCADE from leases/move_events, but
-- delete leaf-first explicitly so the counts and verification show them.
DELETE FROM rental.lease_settlement_lines WHERE tenant_id = '$TENANT_ID';
DELETE FROM rental.lease_settlements WHERE tenant_id = '$TENANT_ID';
DELETE FROM rental.condition_report_items WHERE tenant_id = '$TENANT_ID';
DELETE FROM rental.condition_report_signatures WHERE tenant_id = '$TENANT_ID';
DELETE FROM rental.condition_reports WHERE tenant_id = '$TENANT_ID';
DELETE FROM rental.meter_readings WHERE tenant_id = '$TENANT_ID';
DELETE FROM rental.key_custody WHERE tenant_id = '$TENANT_ID';
DELETE FROM rental.move_events WHERE tenant_id = '$TENANT_ID';
-- Lease child tables added 2026-05-12 — must precede lease_parties / leases.
DELETE FROM rental.lease_party_events WHERE tenant_id = '$TENANT_ID';
DELETE FROM rental.lease_amendments WHERE tenant_id = '$TENANT_ID';
DELETE FROM rental.lease_transfers WHERE tenant_id = '$TENANT_ID';
DELETE FROM rental.lease_parties WHERE lease_id IN (
    SELECT id FROM rental.leases WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM rental.leases WHERE tenant_id = '$TENANT_ID';

-- L3 entity-config overrides (config consolidation C2/C3). Live in the shared
-- `config` schema keyed by (tenant_id, entity_type, entity_id) — today only
-- entity_type='lease' (per-lease PaymentProfile overrides). The store is
-- entity-generic, so it has NO FK to rental.leases: deleting the leases above
-- does NOT cascade here, and without this a re-import would orphan the old rows
-- (old lease ids) and pile new rows on top. entity_config_versions has no FK to
-- entity_configs either, so wipe both, tenant-scoped.
DELETE FROM config.entity_config_versions WHERE tenant_id = '$TENANT_ID';
DELETE FROM config.entity_configs WHERE tenant_id = '$TENANT_ID';

DELETE FROM rental.bulk_import_validation_reports WHERE job_id IN (
    SELECT id FROM rental.bulk_import_jobs WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM rental.bulk_import_records WHERE job_id IN (
    SELECT id FROM rental.bulk_import_jobs WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM rental.bulk_import_jobs WHERE tenant_id = '$TENANT_ID';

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
DELETE FROM rental.renters WHERE tenant_id = '$TENANT_ID';

DELETE FROM rental.prospect_lifecycle_events WHERE prospect_id IN (
    SELECT id FROM rental.prospects WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM rental.prospect_proformas WHERE tenant_id = '$TENANT_ID';
DELETE FROM rental.prospects WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 6. TAX MODULE
-- ============================================================
DELETE FROM tax.tax_documents WHERE tax_account_id IN (
    SELECT id FROM tax.tax_accounts WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM tax.tax_reminders WHERE tax_account_id IN (
    SELECT id FROM tax.tax_accounts WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM tax.tax_installments WHERE schedule_id IN (
    SELECT id FROM tax.tax_payment_schedules WHERE tax_account_id IN (
        SELECT id FROM tax.tax_accounts WHERE tenant_id = '$TENANT_ID'
    )
);
DELETE FROM tax.tax_payment_schedules WHERE tax_account_id IN (
    SELECT id FROM tax.tax_accounts WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM tax.tax_payments WHERE tax_account_id IN (
    SELECT id FROM tax.tax_accounts WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM tax.tax_legal_proceedings WHERE tax_account_id IN (
    SELECT id FROM tax.tax_accounts WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM tax.tax_exemptions WHERE tax_account_id IN (
    SELECT id FROM tax.tax_accounts WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM tax.tax_declarations WHERE tenant_id = '$TENANT_ID';
DELETE FROM tax.tax_notices WHERE tenant_id = '$TENANT_ID';
DELETE FROM tax.property_assessments WHERE tenant_id = '$TENANT_ID';
DELETE FROM tax.tax_account_management_periods WHERE tax_account_id IN (
    SELECT id FROM tax.property_tax_accounts WHERE owner_id IN (
        SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
    )
);
DELETE FROM tax.property_tax_accounts WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM tax.tax_accounts WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 7. ENGAGEMENT MODULE
-- ============================================================
DELETE FROM engagement.engagements WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 8. PROPERTY MODULE
-- ============================================================
DELETE FROM property.property_viewings WHERE tenant_id = '$TENANT_ID';
DELETE FROM property.property_documents WHERE property_id IN (
    SELECT id FROM property.properties WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM property.property_images WHERE property_id IN (
    SELECT id FROM property.properties WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM property.rental_applications WHERE tenant_id = '$TENANT_ID';
DELETE FROM property.rental_listings WHERE tenant_id = '$TENANT_ID';
DELETE FROM property.sales_offers WHERE tenant_id = '$TENANT_ID';
DELETE FROM property.sales_listings WHERE tenant_id = '$TENANT_ID';
DELETE FROM property.property_code_audit WHERE tenant_id = '$TENANT_ID';
DELETE FROM property.units WHERE tenant_id = '$TENANT_ID';
DELETE FROM property.properties WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 9. OWNER MODULE
-- ============================================================
DELETE FROM owner.encryption_audit WHERE tenant_id = '$TENANT_ID';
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
DELETE FROM owner.owner_financial_accounts WHERE owner_id IN (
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
DELETE FROM owner.agreement_templates WHERE tenant_id = '$TENANT_ID';

DELETE FROM owner.owner_group_members WHERE group_id IN (
    SELECT id FROM owner.owner_groups WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM owner.owner_groups WHERE tenant_id = '$TENANT_ID';
DELETE FROM owner.property_owners WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM owner.payment_schedules WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM owner.revenue_sharing_rules WHERE owner_id IN (
    SELECT id FROM owner.owners WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM owner.owners WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 10. IMPORT MODULE
-- ============================================================
-- Skipped-row diagnostics are children of import_jobs — delete first so a
-- re-import doesn't leave orphaned skip records pointing at removed jobs.
DELETE FROM import.import_skipped_rows WHERE tenant_id = '$TENANT_ID';
DELETE FROM import.import_jobs WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 11. DOCUMENTS MODULE
-- ============================================================
DELETE FROM documents.documents WHERE tenant_id = '$TENANT_ID';
DELETE FROM documents.document_sequences WHERE tenant_id = '$TENANT_ID';
-- Generated + uploaded files backing the Documents Hub. documents
-- .documents is the record; storage.files is the stored blob registered for it
-- (and the uploaded import CSVs). Clearing documents without storage.files left
-- orphaned generated avis PDFs surviving every re-import — clear both.
DELETE FROM storage.files WHERE tenant_id = '$TENANT_ID';
-- Intentionally preserved (tenant document CONFIG, like tenant.numbering_schemes
-- above): document templates + their versions and brand settings. A data
-- re-import must not wipe the tenant's uploaded templates (Avis d'Échéance etc.)
-- — otherwise every re-import needs a manual upload_templates.py re-run before
-- any document can generate. Seed templates ONCE (upload_templates.py at setup);
-- they survive re-imports.
--   DELETE FROM documents.brand_settings WHERE tenant_id = '$TENANT_ID';
--   DELETE FROM documents.templates WHERE tenant_id = '$TENANT_ID';
DELETE FROM documents.document_automation_settings WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 12. MESSAGING / EVENTS MODULE
-- ============================================================
-- Outbox + inbox: critical to clear, otherwise pending events replay
-- after re-import (double-fires notifications + side effects) and
-- processed-event idempotency markers cause new events to be skipped.
DELETE FROM messaging.event_outbox WHERE tenant_id = '$TENANT_ID';
DELETE FROM messaging.event_inbox WHERE tenant_id = '$TENANT_ID';
DELETE FROM messaging.conversation_participants WHERE conversation_id IN (
    SELECT id FROM messaging.conversations WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM messaging.messages WHERE conversation_id IN (
    SELECT id FROM messaging.conversations WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM messaging.conversations WHERE tenant_id = '$TENANT_ID';
DELETE FROM messaging.announcement_acknowledgments WHERE announcement_id IN (
    SELECT id FROM messaging.announcements WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM messaging.announcements WHERE tenant_id = '$TENANT_ID';
DELETE FROM messaging.message_templates WHERE tenant_id = '$TENANT_ID';
DELETE FROM messaging.schedule_execution_history WHERE tenant_schedule_id IN (
    SELECT id FROM messaging.tenant_schedules WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM messaging.tenant_schedules WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 13. NOTIFICATIONS MODULE
-- ============================================================
DELETE FROM notifications.notifications WHERE tenant_id = '$TENANT_ID';
DELETE FROM notifications.notification_preferences WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 14. FILES, OCR, REPORTING
-- ============================================================
DELETE FROM ocr.ocr_jobs WHERE tenant_id = '$TENANT_ID';
DELETE FROM ocr.ocr_cache WHERE tenant_id = '$TENANT_ID';
DELETE FROM reporting.report_executions WHERE tenant_id = '$TENANT_ID';
DELETE FROM reporting.tenant_usage_analytics WHERE tenant_id = '$TENANT_ID';
-- Daily KPI trend snapshots — clear so Overview trend arrows restart from a
-- clean baseline after the re-import (stale snapshots skew the 30-day diff).
DELETE FROM reporting.agency_kpi_snapshots WHERE tenant_id = '$TENANT_ID';
-- Month-end close checklist state for the periods being re-imported.
DELETE FROM reporting.period_close WHERE tenant_id = '$TENANT_ID';
-- Operational tasks (tasks module) — reference the now-deleted properties/leases.
DELETE FROM task.tasks WHERE tenant_id = '$TENANT_ID';
-- Activity/audit log (identity.user_activities) backs the Overview's
-- "Recent activity" feed. Clear the tenant's activity history so a re-import
-- doesn't surface stale entries about now-deleted properties/leases. This is the
-- activity LOG only — users, roles and memberships in identity.* are
-- still preserved (see section 15). Note: audit.audit_events is
-- intentionally NOT cleared (immutable audit trail — operator decision).
DELETE FROM identity.user_activities WHERE tenant_id = '$TENANT_ID';
-- Files last because various entities (property_documents, owner_documents,
-- etc.) reference files via metadata or FK; safe to delete after entities.
DELETE FROM storage.files WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 15. TENANT-SCOPED COUNTERS (NOT schemes/settings/users)
-- ============================================================
-- Reset sequence counters so re-imported leases/invoices start fresh.
-- Intentionally preserved: tenant.lease_numbering_schemes (the BAIL-… template)
-- AND tenant.numbering_schemes (the INV-… / consolidated document templates),
-- tenant.tenant_settings, tenant.organizations, identity identity data
-- (users, roles, memberships — but NOT user_activities, the activity log, which
-- is cleared in section 14) and auth.* (sessions, keys).
DELETE FROM tenant.lease_sequence_counters WHERE tenant_id = '$TENANT_ID';
-- Consolidated numbering counters (invoice, etc.) added 2026-08 — reset the
-- per-tenant sequence so regenerated invoice numbers restart at 1.
DELETE FROM tenant.numbering_sequence_counters WHERE tenant_id = '$TENANT_ID';
-- Registration records (signup / onboarding artefacts).
DELETE FROM tenant.registrations WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- VERIFICATION — every cleared table must show 0
-- ============================================================
\echo ''
\echo '── Verification (all should be 0) ──'
\echo '— Financial —'
SELECT 'Ledger entries      : ' || COUNT(*) FROM financial.ledger_entries WHERE tenant_id = '$TENANT_ID';
SELECT 'Renter accounts     : ' || COUNT(*) FROM financial.renter_accounts WHERE tenant_id = '$TENANT_ID';
SELECT 'Owner accounts      : ' || COUNT(*) FROM financial.owner_accounts WHERE tenant_id = '$TENANT_ID';
SELECT 'Agency accounts     : ' || COUNT(*) FROM financial.agency_accounts WHERE tenant_id = '$TENANT_ID';
SELECT 'Invoices            : ' || COUNT(*) FROM financial.invoices WHERE tenant_id = '$TENANT_ID';
SELECT 'Payment allocations : ' || COUNT(*) FROM financial.payment_allocations WHERE tenant_id = '$TENANT_ID';
SELECT 'Renter credit entrs : ' || COUNT(*) FROM financial.renter_credit_entries WHERE tenant_id = '$TENANT_ID';
SELECT 'Renter statements   : ' || COUNT(*) FROM financial.renter_statements WHERE tenant_id = '$TENANT_ID';
SELECT 'Payments            : ' || COUNT(*) FROM financial.payments WHERE tenant_id = '$TENANT_ID';
SELECT 'Expenses            : ' || COUNT(*) FROM financial.expenses WHERE tenant_id = '$TENANT_ID';
SELECT 'Vendors             : ' || COUNT(*) FROM financial.vendors WHERE tenant_id = '$TENANT_ID';
SELECT 'Vendor accounts     : ' || COUNT(*) FROM financial.vendor_accounts WHERE tenant_id = '$TENANT_ID';
SELECT 'Owner advances      : ' || COUNT(*) FROM financial.owner_advances WHERE tenant_id = '$TENANT_ID';
SELECT 'Ledger adjustments  : ' || COUNT(*) FROM financial.ledger_adjustments WHERE tenant_id = '$TENANT_ID';
SELECT 'Recurring exp sched : ' || COUNT(*) FROM financial.recurring_expense_schedules WHERE tenant_id = '$TENANT_ID';
SELECT 'Hist. commission rt : ' || COUNT(*) FROM financial.historical_commission_rates WHERE tenant_id = '$TENANT_ID';
SELECT 'Disbursements       : ' || COUNT(*) FROM financial.disbursement WHERE tenant_id = '$TENANT_ID';
SELECT 'Payment destinations: ' || COUNT(*) FROM financial.payment_destination WHERE tenant_id = '$TENANT_ID';
SELECT 'Payment batches     : ' || COUNT(*) FROM financial.payment_batches WHERE tenant_id = '$TENANT_ID';
SELECT 'Payment batch rows  : ' || COUNT(*) FROM financial.payment_batch_rows WHERE tenant_id = '$TENANT_ID';
SELECT 'Commission rules    : ' || COUNT(*) FROM financial.commission_rules WHERE tenant_id = '$TENANT_ID' AND scope <> 'tenant';
SELECT 'Payment links       : ' || COUNT(*) FROM financial.payment_links WHERE tenant_id = '$TENANT_ID';
SELECT 'Payment promises    : ' || COUNT(*) FROM financial.payment_promises WHERE tenant_id = '$TENANT_ID';
SELECT 'Renter pay prefs    : ' || COUNT(*) FROM financial.renter_payment_preferences WHERE tenant_id = '$TENANT_ID';
SELECT 'Reconciliation runs : ' || COUNT(*) FROM financial.reconciliation_runs WHERE tenant_id = '$TENANT_ID';
\echo '— Rental —'
SELECT 'Move events         : ' || COUNT(*) FROM rental.move_events WHERE tenant_id = '$TENANT_ID';
SELECT 'Condition reports   : ' || COUNT(*) FROM rental.condition_reports WHERE tenant_id = '$TENANT_ID';
SELECT 'Lease settlements   : ' || COUNT(*) FROM rental.lease_settlements WHERE tenant_id = '$TENANT_ID';
SELECT 'Prospect proformas  : ' || COUNT(*) FROM rental.prospect_proformas WHERE tenant_id = '$TENANT_ID';
SELECT 'Tax notices         : ' || COUNT(*) FROM tax.tax_notices WHERE tenant_id = '$TENANT_ID';
SELECT 'Period close states : ' || COUNT(*) FROM reporting.period_close WHERE tenant_id = '$TENANT_ID';
SELECT 'Leases              : ' || COUNT(*) FROM rental.leases WHERE tenant_id = '$TENANT_ID';
SELECT 'L3 entity configs   : ' || COUNT(*) FROM config.entity_configs WHERE tenant_id = '$TENANT_ID';
SELECT 'Lease amendments    : ' || COUNT(*) FROM rental.lease_amendments WHERE tenant_id = '$TENANT_ID';
SELECT 'Lease transfers     : ' || COUNT(*) FROM rental.lease_transfers WHERE tenant_id = '$TENANT_ID';
SELECT 'Lease party events  : ' || COUNT(*) FROM rental.lease_party_events WHERE tenant_id = '$TENANT_ID';
SELECT 'Rent payment events : ' || COUNT(*) FROM rental.rent_payment_events WHERE tenant_id = '$TENANT_ID';
SELECT 'Renters             : ' || COUNT(*) FROM rental.renters WHERE tenant_id = '$TENANT_ID';
\echo '— Property / Owner / Engagement / Sales / Tax —'
SELECT 'Properties          : ' || COUNT(*) FROM property.properties WHERE tenant_id = '$TENANT_ID';
SELECT 'Units               : ' || COUNT(*) FROM property.units WHERE tenant_id = '$TENANT_ID';
SELECT 'Owners              : ' || COUNT(*) FROM owner.owners WHERE tenant_id = '$TENANT_ID';
SELECT 'Engagements         : ' || COUNT(*) FROM engagement.engagements WHERE tenant_id = '$TENANT_ID';
SELECT 'Sales listings      : ' || COUNT(*) FROM sales.listings WHERE tenant_id = '$TENANT_ID';
SELECT 'Tax accounts        : ' || COUNT(*) FROM tax.tax_accounts WHERE tenant_id = '$TENANT_ID';
\echo '— Documents / Messaging / Notifications / Files / Counters —'
SELECT 'Documents           : ' || COUNT(*) FROM documents.documents WHERE tenant_id = '$TENANT_ID';
SELECT 'Doc templates       : ' || COUNT(*) FROM documents.templates WHERE tenant_id = '$TENANT_ID';
SELECT 'Event outbox        : ' || COUNT(*) FROM messaging.event_outbox WHERE tenant_id = '$TENANT_ID';
SELECT 'Event inbox         : ' || COUNT(*) FROM messaging.event_inbox WHERE tenant_id = '$TENANT_ID';
SELECT 'Conversations       : ' || COUNT(*) FROM messaging.conversations WHERE tenant_id = '$TENANT_ID';
SELECT 'Notifications       : ' || COUNT(*) FROM notifications.notifications WHERE tenant_id = '$TENANT_ID';
SELECT 'Uploaded files      : ' || COUNT(*) FROM storage.files WHERE tenant_id = '$TENANT_ID';
SELECT 'OCR jobs            : ' || COUNT(*) FROM ocr.ocr_jobs WHERE tenant_id = '$TENANT_ID';
SELECT 'Report executions   : ' || COUNT(*) FROM reporting.report_executions WHERE tenant_id = '$TENANT_ID';
SELECT 'Tenant usage stats  : ' || COUNT(*) FROM reporting.tenant_usage_analytics WHERE tenant_id = '$TENANT_ID';
SELECT 'KPI trend snapshots : ' || COUNT(*) FROM reporting.agency_kpi_snapshots WHERE tenant_id = '$TENANT_ID';
SELECT 'Tasks               : ' || COUNT(*) FROM task.tasks WHERE tenant_id = '$TENANT_ID';
SELECT 'User activity log   : ' || COUNT(*) FROM identity.user_activities WHERE tenant_id = '$TENANT_ID';
SELECT 'Receipts            : ' || COUNT(*) FROM financial.receipts WHERE tenant_id = '$TENANT_ID';
SELECT 'Lease seq counters  : ' || COUNT(*) FROM tenant.lease_sequence_counters WHERE tenant_id = '$TENANT_ID';
SELECT 'Numbering counters  : ' || COUNT(*) FROM tenant.numbering_sequence_counters WHERE tenant_id = '$TENANT_ID';
SELECT 'Registrations       : ' || COUNT(*) FROM tenant.registrations WHERE tenant_id = '$TENANT_ID';
SELECT 'Import jobs         : ' || COUNT(*) FROM import.import_jobs WHERE tenant_id = '$TENANT_ID';
SELECT 'Import skipped rows : ' || COUNT(*) FROM import.import_skipped_rows WHERE tenant_id = '$TENANT_ID';

COMMIT;

SELECT '  Data cleared successfully for tenant $TENANT_ID ($TENANT_NAME)';

EOSQL

echo ""
echo "========================================"
echo "Done!"
echo "========================================"
