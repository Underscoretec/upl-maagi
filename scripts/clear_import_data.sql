-- Script to clear all imported data for a specific tenant
-- This removes owners, properties, units, renters, leases, and related data
-- Run with: podman exec -i maagi-postgres-dev psql -U maagi_user -d maagi_db < scripts/clear_import_data.sql

-- Set the tenant ID to clear (UAT LLC tenant)
\set tenant_id 'f71a4ee7-5a37-4dfa-9320-d487bd5d895a'

-- Start transaction
BEGIN;

-- Show what will be deleted
SELECT 'Owners to delete: ' || COUNT(*) FROM owner.owners WHERE tenant_id = :'tenant_id';
SELECT 'Properties to delete: ' || COUNT(*) FROM property.properties WHERE tenant_id = :'tenant_id';
SELECT 'Units to delete: ' || COUNT(*) FROM property.units WHERE tenant_id = :'tenant_id';
SELECT 'Renters to delete: ' || COUNT(*) FROM rental.renters WHERE tenant_id = :'tenant_id';
SELECT 'Leases to delete: ' || COUNT(*) FROM rental.leases WHERE tenant_id = :'tenant_id';

-- =====================================================
-- RENTAL MODULE - Clear lease-related data first
-- =====================================================

-- Delete rent payments for leases in this tenant
DELETE FROM rental.rent_payments
WHERE lease_id IN (SELECT id FROM rental.leases WHERE tenant_id = :'tenant_id');

-- Delete lease renewals
DELETE FROM rental.lease_renewals
WHERE original_lease_id IN (SELECT id FROM rental.leases WHERE tenant_id = :'tenant_id');

-- Delete lease parties
DELETE FROM rental.lease_parties
WHERE lease_id IN (SELECT id FROM rental.leases WHERE tenant_id = :'tenant_id');

-- Delete leases
DELETE FROM rental.leases WHERE tenant_id = :'tenant_id';

-- Delete renter activation data
DELETE FROM rental.renter_activation_notifications
WHERE activation_id IN (
    SELECT id FROM rental.renter_activations
    WHERE renter_profile_id IN (SELECT id FROM rental.renters WHERE tenant_id = :'tenant_id')
);

DELETE FROM rental.renter_activation_attempts
WHERE activation_id IN (
    SELECT id FROM rental.renter_activations
    WHERE renter_profile_id IN (SELECT id FROM rental.renters WHERE tenant_id = :'tenant_id')
);

DELETE FROM rental.renter_activations
WHERE renter_profile_id IN (SELECT id FROM rental.renters WHERE tenant_id = :'tenant_id');

-- Delete vetting workflows
DELETE FROM rental.vetting_workflows
WHERE prospect_id IN (SELECT id FROM rental.prospects WHERE tenant_id = :'tenant_id');

-- Delete renters
DELETE FROM rental.renters WHERE tenant_id = :'tenant_id';

-- Delete prospects
DELETE FROM rental.prospect_lifecycle_events
WHERE prospect_id IN (SELECT id FROM rental.prospects WHERE tenant_id = :'tenant_id');
DELETE FROM rental.prospects WHERE tenant_id = :'tenant_id';

-- =====================================================
-- TAX MODULE - Clear tax-related data
-- =====================================================

-- Delete tax declarations for this tenant
DELETE FROM tax.tax_declarations
WHERE tenant_id = :'tenant_id';

-- Delete property assessments for this tenant
DELETE FROM tax.property_assessments
WHERE tenant_id = :'tenant_id';

-- Delete tax account management periods
DELETE FROM tax.tax_account_management_periods
WHERE tax_account_id IN (
    SELECT id FROM tax.property_tax_accounts
    WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id')
);

-- Delete property tax accounts
DELETE FROM tax.property_tax_accounts
WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id');

-- =====================================================
-- PROPERTY MODULE - Clear units and properties
-- =====================================================

-- Delete property viewings
DELETE FROM property.property_viewings
WHERE tenant_id = :'tenant_id';

-- Delete property documents
DELETE FROM property.property_documents
WHERE property_id IN (SELECT id FROM property.properties WHERE tenant_id = :'tenant_id');

-- Delete property images
DELETE FROM property.property_images
WHERE property_id IN (SELECT id FROM property.properties WHERE tenant_id = :'tenant_id');

-- Delete rental applications
DELETE FROM property.rental_applications
WHERE tenant_id = :'tenant_id';

-- Delete rental listings
DELETE FROM property.rental_listings
WHERE tenant_id = :'tenant_id';

-- Delete sales offers
DELETE FROM property.sales_offers
WHERE tenant_id = :'tenant_id';

-- Delete sales listings
DELETE FROM property.sales_listings
WHERE tenant_id = :'tenant_id';

-- Delete units
DELETE FROM property.units WHERE tenant_id = :'tenant_id';

-- Delete properties
DELETE FROM property.properties WHERE tenant_id = :'tenant_id';

-- =====================================================
-- OWNER MODULE - Clear owner-related data
-- =====================================================

-- Delete owner documents
DELETE FROM owner.owner_documents
WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id');

-- Delete owner activities
DELETE FROM owner.owner_activities
WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id');

-- Delete owner communications
DELETE FROM owner.owner_communications
WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id');

-- Delete owner messages
DELETE FROM owner.owner_messages
WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id');

-- Delete owner payments
DELETE FROM owner.owner_payments
WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id');

-- Delete owner rental incomes (via statement_id)
DELETE FROM owner.owner_rental_incomes
WHERE statement_id IN (SELECT id FROM owner.owner_statements WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id'));

-- Delete owner adjustments (via statement_id)
DELETE FROM owner.owner_adjustments
WHERE statement_id IN (SELECT id FROM owner.owner_statements WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id'));

-- Delete owner expenses
DELETE FROM owner.owner_expenses
WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id');

-- Delete owner statements
DELETE FROM owner.owner_statements
WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id');

-- Delete owner financial accounts
DELETE FROM owner.owner_financial_accounts
WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id');

-- Delete legal documents
DELETE FROM owner.legal_documents
WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id');

-- Delete management agreements
DELETE FROM owner.agreement_amendments
WHERE agreement_id IN (
    SELECT id FROM owner.management_agreements
    WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id')
);
DELETE FROM owner.agreement_metrics
WHERE agreement_id IN (
    SELECT id FROM owner.management_agreements
    WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id')
);
DELETE FROM owner.agreement_notifications
WHERE agreement_id IN (
    SELECT id FROM owner.management_agreements
    WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id')
);
DELETE FROM owner.management_agreements
WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id');

-- Delete property-owner relationships
DELETE FROM owner.property_owners
WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id');

-- Delete payment schedules
DELETE FROM owner.payment_schedules
WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id');

-- Delete revenue sharing rules
DELETE FROM owner.revenue_sharing_rules
WHERE owner_id IN (SELECT id FROM owner.owners WHERE tenant_id = :'tenant_id');

-- Finally, delete owners
DELETE FROM owner.owners WHERE tenant_id = :'tenant_id';

-- =====================================================
-- IMPORT MODULE - Clear import jobs for this tenant
-- =====================================================
DELETE FROM import.import_jobs WHERE tenant_id = :'tenant_id';

-- Show remaining counts
SELECT 'Remaining owners: ' || COUNT(*) FROM owner.owners WHERE tenant_id = :'tenant_id';
SELECT 'Remaining properties: ' || COUNT(*) FROM property.properties WHERE tenant_id = :'tenant_id';
SELECT 'Remaining units: ' || COUNT(*) FROM property.units WHERE tenant_id = :'tenant_id';
SELECT 'Remaining renters: ' || COUNT(*) FROM rental.renters WHERE tenant_id = :'tenant_id';
SELECT 'Remaining leases: ' || COUNT(*) FROM rental.leases WHERE tenant_id = :'tenant_id';

-- Commit the transaction
COMMIT;

SELECT 'Data cleared successfully for tenant: ' || :'tenant_id';
