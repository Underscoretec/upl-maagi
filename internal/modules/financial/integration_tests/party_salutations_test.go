//go:build integration

package integration_tests

// A name the financial module keeps as text (account holder, invoice client)
// comes back with the title of the person behind it, and with none for a
// company, read from the owner or renter row.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

func TestPartySalutations_OwnerAndRenterTitles(t *testing.T) {
	ctx := context.Background()
	db := openTransactionTestDB(t)
	tenantID, actorID := sharedDomain.NewID(), sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)

	person, company := sharedDomain.NewID(), sharedDomain.NewID()
	require.NoError(t, dbExec(db, `INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, salutation, email, created_by)
		VALUES (?, ?, 'individual', 'Affoué', 'Kouamé', 'mrs', 'person-owner@test.ci', ?)`,
		person.String(), tenantID.String(), actorID.String()).Error)
	require.NoError(t, dbExec(db, `INSERT INTO owner.owners (id, tenant_id, owner_type, company_name, salutation, email, created_by)
		VALUES (?, ?, 'company', 'SCI Palmier', 'mr', 'company-owner@test.ci', ?)`,
		company.String(), tenantID.String(), actorID.String()).Error)
	t.Cleanup(func() {
		dbExec(db, `DELETE FROM financial.owner_accounts WHERE tenant_id = ?`, tenantID.String())
		dbExec(db, `DELETE FROM owner.owners WHERE tenant_id = ?`, tenantID.String())
	})

	for id, name := range map[sharedDomain.ID]string{person: "Affoué Kouamé", company: "SCI Palmier"} {
		acct, err := financialDomain.NewOwnerAccount(id, tenantID, actorID, "XOF", "percentage", 10, name, "o@test.ci", "+2250700000000")
		require.NoError(t, err)
		insertOwnerAccount(t, acct)
	}

	// Owner accounts: the person's title, none for the company.
	accounts := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	got, err := accounts.GetByOwnerID(ctx, person, tenantID)
	require.NoError(t, err)
	assert.Equal(t, "mrs", got.OwnerSalutation)
	got, err = accounts.GetByOwnerID(ctx, company, tenantID)
	require.NoError(t, err)
	assert.Empty(t, got.OwnerSalutation, "a company has no title")

	// The lookup behind advance and review lists.
	sal, err := financialRepos.NewOwnerNameReader(sharedPilotPool).OwnerSalutations(ctx, tenantID, []sharedDomain.ID{person, company})
	require.NoError(t, err)
	assert.Equal(t, map[sharedDomain.ID]string{person: "mrs"}, sal)

	// Renters: the invoice's client and the renter account.
	renterPerson, renterCompany := sharedDomain.NewID(), sharedDomain.NewID()
	require.NoError(t, dbExec(db, `INSERT INTO rental.renters (id, tenant_id, email, phone, created_by, renter_type, first_name, last_name, salutation)
		VALUES (?, ?, 'r-person@test.ci', '+2250100000001', ?, 'individual', 'Koffi', 'Yao', 'mr')`,
		renterPerson.String(), tenantID.String(), actorID.String()).Error)
	require.NoError(t, dbExec(db, `INSERT INTO rental.renters (id, tenant_id, email, phone, created_by, renter_type, company_name, salutation)
		VALUES (?, ?, 'r-company@test.ci', '+2250100000002', ?, 'company', 'INFOPIP', 'mrs')`,
		renterCompany.String(), tenantID.String(), actorID.String()).Error)
	t.Cleanup(func() {
		dbExec(db, `DELETE FROM financial.invoices WHERE tenant_id = ?`, tenantID.String())
		dbExec(db, `DELETE FROM financial.renter_accounts WHERE tenant_id = ?`, tenantID.String())
		dbExec(db, `DELETE FROM rental.renters WHERE tenant_id = ?`, tenantID.String())
	})

	renterAccounts := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	for id, name := range map[sharedDomain.ID]string{renterPerson: "Koffi Yao", renterCompany: "INFOPIP"} {
		acct, err := financialDomain.NewRenterAccount(id, sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), tenantID, actorID,
			nil, sharedDomain.NewMoneyFromMinorUnits(0, "XOF"), "XOF", name, "r@test.ci", "+2250100000000")
		require.NoError(t, err)
		insertRenterAccount(t, acct)
	}
	ra, err := renterAccounts.GetByRenterID(ctx, renterPerson, tenantID)
	require.NoError(t, err)
	assert.Equal(t, "mr", ra.RenterSalutation)
	ra, err = renterAccounts.GetByRenterID(ctx, renterCompany, tenantID)
	require.NoError(t, err)
	assert.Empty(t, ra.RenterSalutation, "a company renter has no title, whatever its contact's")

	invoices := financialRepos.NewInvoiceRepository(sharedPilotPool)
	for client, name := range map[sharedDomain.ID]string{renterPerson: "Koffi Yao", renterCompany: "INFOPIP"} {
		inv := financialDomain.NewInvoice(client, tenantID, actorID, name, "Loyer",
			time.Now().UTC().Add(720*time.Hour), "XOF", financialDomain.InvoiceTypeRental)
		require.NoError(t, invoices.Create(ctx, inv))
		read, err := invoices.GetByID(database.ContextWithTenant(ctx, tenantID.String()), inv.ID)
		require.NoError(t, err)
		if client == renterPerson {
			assert.Equal(t, "mr", read.ClientSalutation)
		} else {
			assert.Empty(t, read.ClientSalutation)
		}
	}

	// Collections: the payer's title, for a person payer only. Arrears run too.
	payments := financialRepos.NewPaymentRepository(sharedPilotPool)
	tctx := database.ContextWithTenant(ctx, tenantID.String())
	for _, payer := range []sharedDomain.ID{renterPerson, renterCompany} {
		p := financialDomain.NewPayment(sharedDomain.NewMoneyFromMinorUnits(1000, "XOF"), "rent",
			payer, tenantID, tenantID, financialDomain.PaymentMethod("cash"), "manual", financialDomain.PaymentTypeRent)
		require.NoError(t, payments.Create(tctx, p))
	}
	t.Cleanup(func() { dbExec(db, `DELETE FROM financial.payments WHERE tenant_id = ?`, tenantID.String()) })
	rows, _, err := financialRepos.NewCollectionsReader(sharedPilotPool).ListCollections(tctx, tenantID, financialSvc.CollectionsFilter{Limit: 50})
	require.NoError(t, err)
	bySal := map[string]string{}
	for _, r := range rows {
		bySal[r.PayerName] = r.PayerSalutation
	}
	assert.Equal(t, map[string]string{"Koffi Yao": "mr", "INFOPIP": ""}, bySal)
	_, _, err = financialRepos.NewArrearsReader(sharedPilotPool).ListArrears(tctx, tenantID, financialSvc.ArrearsFilter{
		MonthStart: time.Now().AddDate(0, -1, 0), MonthEnd: time.Now().AddDate(0, 1, 0), Limit: 10})
	require.NoError(t, err)
}
