//go:build integration

package integration_tests

// Shared seed helpers for the migrated testcontainer (see main_test.go).
//
// The container starts EMPTY, unlike the retired shared dev database which
// already contained tenants, vendors, etc. Any test that triggers creation of
// rows with FKs into those parent tables must seed the parents first, or it
// hits e.g. `agency_accounts_tenant_id_fkey` / `vendor_accounts_vendor_id_fkey`.
// These helpers are idempotent and self-clean via t.Cleanup.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// ensureTenantOrg inserts a minimal tenant.organizations row so FKs such as
// financial.agency_accounts.tenant_id -> tenant.organizations(id) resolve.
// tenant_id is self-referential (equals id for an org's own row).
func ensureTenantOrg(t *testing.T, tenantID sharedDomain.ID) {
	t.Helper()
	db := openTransactionTestDB(t)
	id := tenantID.String()
	require.NoError(t, dbExec(db, `
		INSERT INTO tenant.organizations
			(id, tenant_id, name, slug, agency_type, status,
			 subscription, onboarding_state, company_info,
			 billing_info, payment_methods, localization, integrations,
			 created_by, updated_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'independent_agency', 'active',
			 '{}'::jsonb,'{}'::jsonb,'{}'::jsonb,
			 '{}'::jsonb,'[]'::jsonb,'{}'::jsonb,'[]'::jsonb,
			 ?, ?, NOW(), NOW())
		ON CONFLICT (id) DO NOTHING`,
		id, id, "Test Org "+id, "org-"+id, id, id,
	).Error, "seed tenant.organizations")
	t.Cleanup(func() { dbExec(db, "DELETE FROM tenant.organizations WHERE id = ?", id) })
}

// ensureUser inserts a minimal identity.users row so FKs such as
// financial.invoice_items.created_by -> identity.users(id) resolve
// (invoice line items require an existing actor row; the invoice row itself
// does not FK created_by).
func ensureUser(t *testing.T, tenantID, userID sharedDomain.ID) {
	t.Helper()
	db := openTransactionTestDB(t)
	id := userID.String()
	require.NoError(t, dbExec(db, `
		INSERT INTO identity.users
			(id, tenant_id, email, password_hash, first_name, last_name, status)
		VALUES (?, ?, ?, 'test-hash', 'Test', 'Actor', 'active')
		ON CONFLICT (id) DO NOTHING`,
		id, tenantID.String(), "actor-"+id+"@test.local",
	).Error, "seed identity.users")
	t.Cleanup(func() { dbExec(db, "DELETE FROM identity.users WHERE id = ?", id) })
}

// ensureAgencyAccount creates the tenant's one-per-tenant financial.agency_accounts
// row so the projector's resolveVendorPaymentAccounts can resolve the agency leg
// (GetByTenantID, read-only) on an expense-payment projection. In production any
// active tenant already has an agency account (created lazily on first posting);
// the migrated testcontainer starts empty.
func ensureAgencyAccount(t *testing.T, tenantID sharedDomain.ID) {
	t.Helper()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations
	repo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	_, err := repo.GetOrCreate(context.Background(), tenantID, tenantID, "XOF")
	require.NoError(t, err, "seed financial.agency_accounts")
	db := openTransactionTestDB(t)
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.agency_accounts WHERE tenant_id = ?", tenantID.String()) })
}

// ensureExpense inserts a minimal financial.expenses row so the ledger
// projector's resolveVendorPaymentAccounts can read the linked expense's
// bearer_id / vendor_id (keyed by the accrual transaction's SourceID = expense
// ID) and route the owner/vendor legs to real accounts. In production the
// expense row always exists before the accrual is posted; the migrated
// testcontainer starts empty, so expense-lifecycle tests must seed it.
func ensureExpense(t *testing.T, tenantID, expenseID, ownerID, vendorID sharedDomain.ID) {
	t.Helper()
	ensureExpenseWithBearer(t, tenantID, expenseID, "owner", ownerID, vendorID)
}

// ensureExpenseWithBearer is the generalized expense seed — bearerType is one of
// owner/renter/agency/passthrough and bearerID is the owner/renter id (ignored by
// the resolver for agency). Used for the renter-bearer move-out recoup case
// (utilities/repairs the agency fronts) as well as the owner-bearer case.
func ensureExpenseWithBearer(t *testing.T, tenantID, expenseID sharedDomain.ID, bearerType string, bearerID, vendorID sharedDomain.ID) {
	t.Helper()
	db := openTransactionTestDB(t)
	require.NoError(t, dbExec(db, `
		INSERT INTO financial.expenses
			(id, tenant_id, category, description, amount, total_amount,
			 bearer_type, bearer_id, vendor_id, source_type, status,
			 incurred_date, created_by)
		VALUES (?, ?, 'maintenance', 'Test expense',
			 '{"amount":100000,"currency":"XOF"}'::jsonb,
			 '{"amount":100000,"currency":"XOF"}'::jsonb,
			 ?, ?, ?, 'manual', 'approved',
			 NOW()::date, ?)
		ON CONFLICT (id) DO NOTHING`,
		expenseID.String(), tenantID.String(), bearerType, bearerID.String(),
		vendorID.String(), tenantID.String(),
	).Error, "seed financial.expenses")
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.expenses WHERE id = ?", expenseID.String()) })
}

// ensureVendor inserts a minimal financial.vendors row so
// financial.vendor_accounts.vendor_id -> financial.vendors(id) resolves.
func ensureVendor(t *testing.T, tenantID, vendorID sharedDomain.ID) {
	t.Helper()
	db := openTransactionTestDB(t)
	require.NoError(t, dbExec(db, `
		INSERT INTO financial.vendors
			(id, tenant_id, vendor_kind, display_name, status, created_by)
		VALUES (?, ?, 'contractor', 'Test Vendor', 'active', ?)
		ON CONFLICT (id) DO NOTHING`,
		vendorID.String(), tenantID.String(), tenantID.String(),
	).Error, "seed financial.vendors")
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.vendors WHERE id = ?", vendorID.String()) })
}
