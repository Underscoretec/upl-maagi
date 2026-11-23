#!/bin/bash
# Script to clear all tenant-scoped data for a specific tenant.
# Handles ALL schemas and respects FK dependency order.
#
# Usage: ./scripts/clear_import_data.sh [tenant_id] [--dry-run]
#
# Options:
#   --dry-run   Show counts only; do not delete anything
#
# Default tenant: f71a4ee7-5a37-4dfa-9320-d487bd5d895a (UAT LLC)

set -e

TENANT_ID="${1:-f71a4ee7-5a37-4dfa-9320-d487bd5d895a}"
DRY_RUN=false

# Parse flags (allow tenant_id + --dry-run in any order)
for arg in "$@"; do
    if [[ "$arg" == "--dry-run" ]]; then
        DRY_RUN=true
    elif [[ "$arg" != "--dry-run" && "$arg" != "$TENANT_ID" ]]; then
        TENANT_ID="$arg"
    fi
done

echo "========================================"
echo "Clear Tenant Data Script"
echo "========================================"
echo "Tenant ID : $TENANT_ID"
echo "Dry run   : $DRY_RUN"
echo ""

if [[ "$DRY_RUN" == "false" ]]; then
    read -p "This will DELETE ALL data for this tenant across every module. Continue? (yes/no): " confirm
    if [[ "$confirm" != "yes" ]]; then
        echo "Aborted."
        exit 0
    fi
fi

echo ""
echo "Counting records..."
echo ""

# ─── COUNTS ──────────────────────────────────────────────────
podman exec -i maagi-postgres-dev psql -U maagi_user -d maagi_db << EOSQL

-- Helper: pretty-print counts per module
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
SELECT 'Payments            : ' || COUNT(*) FROM financial.payments WHERE tenant_id = '$TENANT_ID';
SELECT 'Budgets             : ' || COUNT(*) FROM financial.budgets WHERE tenant_id = '$TENANT_ID';
SELECT 'Bank accounts       : ' || COUNT(*) FROM financial.bank_accounts WHERE tenant_id = '$TENANT_ID';
SELECT 'Recurring schedules : ' || COUNT(*) FROM financial.recurring_invoice_schedules WHERE tenant_id = '$TENANT_ID';
SELECT 'Invoice templates   : ' || COUNT(*) FROM financial.invoice_html_templates WHERE tenant_id = '$TENANT_ID';
SELECT 'Expense categories  : ' || COUNT(*) FROM financial.expense_categories WHERE tenant_id = '$TENANT_ID';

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
SELECT 'Renters             : ' || COUNT(*) FROM rental.renters WHERE tenant_id = '$TENANT_ID';
SELECT 'Prospects           : ' || COUNT(*) FROM rental.prospects WHERE tenant_id = '$TENANT_ID';

\echo '── TAX ──'
SELECT 'Tax declarations    : ' || COUNT(*) FROM tax.tax_declarations WHERE tenant_id = '$TENANT_ID';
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
podman exec -i maagi-postgres-dev psql -U maagi_user -d maagi_db << EOSQL

BEGIN;

-- ============================================================
-- 1. FINANCIAL MODULE — Account Ledger
--    (must be deleted before rental/owner/engagement data)
-- ============================================================
DELETE FROM financial.ledger_entries WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.renter_accounts WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.owner_accounts WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.agency_accounts WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 2. FINANCIAL MODULE — Core tables
--    Order: commissions → revenues → budget_items → budgets
--           → transactions → recurring_schedules → invoice_items
--           → payments → invoices → expense_categories
--           → bank_accounts → invoice_html_templates
-- ============================================================
DELETE FROM financial.commissions WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.revenues WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.budget_items WHERE budget_id IN (
    SELECT id FROM financial.budgets WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM financial.budgets WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.transactions WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.recurring_invoice_schedules WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.invoice_items WHERE invoice_id IN (
    SELECT id FROM financial.invoices WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM financial.payments WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.invoices WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.expense_categories WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.bank_accounts WHERE tenant_id = '$TENANT_ID';
DELETE FROM financial.invoice_html_templates WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 3. SALES MODULE
--    Order: transactions → viewings → offers → listings
-- ============================================================
DELETE FROM sales.transactions WHERE tenant_id = '$TENANT_ID';
DELETE FROM sales.viewings WHERE tenant_id = '$TENANT_ID';
DELETE FROM sales.offers WHERE tenant_id = '$TENANT_ID';
DELETE FROM sales.listings WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 4. MAINTENANCE MODULE
--    Order: work_orders → maintenance_requests, then
--           preventive_schedules, contractors
-- ============================================================
DELETE FROM maintenance.work_orders WHERE tenant_id = '$TENANT_ID';
DELETE FROM maintenance.maintenance_requests WHERE tenant_id = '$TENANT_ID';
DELETE FROM maintenance.preventive_schedules WHERE tenant_id = '$TENANT_ID';
DELETE FROM maintenance.contractors WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 5. RENTAL MODULE
--    Order: rent_payments/renewals/parties → leases
--           bulk_import children → bulk_import_jobs
--           activation children → activations → renters
--           vetting/lifecycle → prospects
-- ============================================================
DELETE FROM rental.rent_payments WHERE lease_id IN (
    SELECT id FROM rental.leases WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM rental.lease_renewals WHERE original_lease_id IN (
    SELECT id FROM rental.leases WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM rental.lease_parties WHERE lease_id IN (
    SELECT id FROM rental.leases WHERE tenant_id = '$TENANT_ID'
);
DELETE FROM rental.leases WHERE tenant_id = '$TENANT_ID';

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
DELETE FROM rental.prospects WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- 6. TAX MODULE
--    Order: documents/reminders → installments → payment_schedules
--           → payments/legal_proceedings/exemptions → declarations
--           → property_assessments
--           → management_periods → property_tax_accounts
--           → tax_accounts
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
-- 8. PROPERTY MODULE — Core
--    Order: viewings/docs/images/applications/listings
--           → property_code_audit → units → properties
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
--     Order: child tables first, then owners last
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
DELETE FROM import.import_jobs WHERE tenant_id = '$TENANT_ID';

-- ============================================================
-- VERIFICATION — all counts should be 0
-- ============================================================
\echo ''
\echo '── Verification (all should be 0) ──'
SELECT 'Owners              : ' || COUNT(*) FROM owner.owners WHERE tenant_id = '$TENANT_ID';
SELECT 'Properties          : ' || COUNT(*) FROM property.properties WHERE tenant_id = '$TENANT_ID';
SELECT 'Units               : ' || COUNT(*) FROM property.units WHERE tenant_id = '$TENANT_ID';
SELECT 'Engagements         : ' || COUNT(*) FROM engagement.engagements WHERE tenant_id = '$TENANT_ID';
SELECT 'Renters             : ' || COUNT(*) FROM rental.renters WHERE tenant_id = '$TENANT_ID';
SELECT 'Leases              : ' || COUNT(*) FROM rental.leases WHERE tenant_id = '$TENANT_ID';
SELECT 'Ledger entries      : ' || COUNT(*) FROM financial.ledger_entries WHERE tenant_id = '$TENANT_ID';
SELECT 'Renter accounts     : ' || COUNT(*) FROM financial.renter_accounts WHERE tenant_id = '$TENANT_ID';
SELECT 'Owner accounts      : ' || COUNT(*) FROM financial.owner_accounts WHERE tenant_id = '$TENANT_ID';
SELECT 'Agency accounts     : ' || COUNT(*) FROM financial.agency_accounts WHERE tenant_id = '$TENANT_ID';
SELECT 'Invoices            : ' || COUNT(*) FROM financial.invoices WHERE tenant_id = '$TENANT_ID';
SELECT 'Payments            : ' || COUNT(*) FROM financial.payments WHERE tenant_id = '$TENANT_ID';
SELECT 'Sales listings      : ' || COUNT(*) FROM sales.listings WHERE tenant_id = '$TENANT_ID';
SELECT 'Tax accounts        : ' || COUNT(*) FROM tax.tax_accounts WHERE tenant_id = '$TENANT_ID';
SELECT 'Import jobs         : ' || COUNT(*) FROM import.import_jobs WHERE tenant_id = '$TENANT_ID';

COMMIT;

SELECT '  Data cleared successfully for tenant $TENANT_ID';

EOSQL

echo ""
echo "========================================"
echo "Done!"
echo "========================================"
