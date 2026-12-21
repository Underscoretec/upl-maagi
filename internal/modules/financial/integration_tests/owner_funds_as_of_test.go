//go:build integration

package integration_tests

// Owner funds on a past day: the Payment Center Funds tab can look back to any day, and every
// figure must be as it stood then. Ledger movements are dated, so the balance follows the as-of
// date naturally; disbursements in progress and renter payments not yet cleared are read from
// their current status, so these tests pin the date rules for both:
//   - a disbursement is in progress on a day when it was created by then and only left draft /
//     awaiting signature after it (net of partial payments made by then);
//   - a renter payment is not cleared on a day when it was received by then and cleared after it,
//     or not at all yet.
//
// Run with: make test-integration

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

type fundsFixture struct {
	db       *sql.DB
	tenantID sharedDomain.ID
	ownerID  sharedDomain.ID
	actorID  sharedDomain.ID
	repo     *financialRepos.OwnerFundsRepository
}

func newFundsFixture(t *testing.T) *fundsFixture {
	t.Helper()
	db := openTransactionTestDB(t)
	f := &fundsFixture{
		db: db, tenantID: sharedDomain.NewID(), ownerID: sharedDomain.NewID(), actorID: sharedDomain.NewID(),
		repo: financialRepos.NewOwnerFundsRepository(sharedPilotPool),
	}
	ensureAgencyAccount(t, f.tenantID)
	acct := seedOwnerAccountWithBalance(t, f.tenantID, f.ownerID, f.actorID, 0, "XOF")
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.disbursement_payments WHERE tenant_id = ?", f.tenantID.String())
		dbExec(db, "DELETE FROM financial.disbursement WHERE tenant_id = ?", f.tenantID.String())
		dbExec(db, "DELETE FROM financial.payments WHERE tenant_id = ?", f.tenantID.String())
		dbExec(db, "DELETE FROM financial.invoices WHERE tenant_id = ?", f.tenantID.String())
		dbExec(db, "DELETE FROM rental.leases WHERE tenant_id = ?", f.tenantID.String())
		dbExec(db, "DELETE FROM property.properties WHERE tenant_id = ?", f.tenantID.String())
		dbExec(db, "DELETE FROM financial.owner_accounts WHERE id = ?", acct.GetID().String())
	})
	return f
}

func fundsDay(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return d.Add(12 * time.Hour)
}

func fundsEndOfDay(s string) time.Time {
	d, _ := time.Parse("2006-01-02", s)
	return d.Add(24*time.Hour - time.Second)
}

func fundsNullableDay(s string) any {
	if s == "" {
		return nil
	}
	return fundsDay(s)
}

// disbursement seeds an owner disbursement created on `created`, now in `status`, that left
// draft / awaiting signature on `left` (empty when it has not).
func (f *fundsFixture) disbursement(t *testing.T, amount int64, created, status, leftColumn, left string) sharedDomain.ID {
	t.Helper()
	id := sharedDomain.NewID()
	columns := map[string]any{"deposited_at": nil, "confirmed_at": nil, "cancelled_at": nil}
	if leftColumn != "" {
		columns[leftColumn] = fundsNullableDay(left)
	}
	_, err := f.db.Exec(`INSERT INTO financial.disbursement
		(id, tenant_id, created_at, updated_at, created_by, updated_by, payee_type, payee_id, payee_snapshot,
		 amount, method, status, deposited_at, confirmed_at, cancelled_at)
		VALUES ($1, $2, $3, $3, $4, $4, 'owner', $5, '{}'::jsonb,
		 jsonb_build_object('amount', $6::bigint, 'currency', 'XOF'), 'bank_transfer', $7, $8, $9, $10)`,
		id.String(), f.tenantID.String(), fundsDay(created), f.actorID.String(), f.ownerID.String(),
		amount, status, columns["deposited_at"], columns["confirmed_at"], columns["cancelled_at"])
	require.NoError(t, err)
	return id
}

func (f *fundsFixture) disbursementPayment(t *testing.T, disbursementID sharedDomain.ID, amount int64, paid string) {
	t.Helper()
	_, err := f.db.Exec(`INSERT INTO financial.disbursement_payments
		(tenant_id, disbursement_id, amount, channel, paid_at, created_by)
		VALUES ($1, $2, jsonb_build_object('amount', $3::bigint, 'currency', 'XOF'), 'bank_transfer', $4, $5)`,
		f.tenantID.String(), disbursementID.String(), amount, fundsDay(paid), f.actorID.String())
	require.NoError(t, err)
}

// rentInvoice seeds a property of the owner, a lease on it and an invoice, and returns the invoice.
func (f *fundsFixture) rentInvoice(t *testing.T) sharedDomain.ID {
	t.Helper()
	propertyID, leaseID, invoiceID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	_, err := f.db.Exec(`INSERT INTO property.properties (id, tenant_id, title, property_type, city, country, owner_id, created_by)
		VALUES ($1, $2, 'Villa Riviera', 'apartment', 'Abidjan', 'CI', $3, $4)`,
		propertyID.String(), f.tenantID.String(), f.ownerID.String(), f.actorID.String())
	require.NoError(t, err)
	_, err = f.db.Exec(`INSERT INTO rental.leases
		(id, tenant_id, lease_number, property_id, lease_type, start_date, end_date, created_by, monthly_rent, security_deposit, billing_mode)
		VALUES ($1, $2, $3, $4, 'residential', '2026-01-01', '2026-12-31', $5,
		 '{"amount": 300000, "currency": "XOF"}', '{"amount": 0, "currency": "XOF"}', 'invoice')`,
		leaseID.String(), f.tenantID.String(), "L-"+leaseID.String()[:8], propertyID.String(), f.actorID.String())
	require.NoError(t, err)
	_, err = f.db.Exec(`INSERT INTO financial.invoices
		(id, tenant_id, invoice_number, invoice_type, status, issue_date, due_date, period_start, lease_id, created_by, updated_by)
		VALUES ($1, $2, $3, 'rental', 'sent', '2026-09-01', '2026-09-05', '2026-09-01', $4, $5, $5)`,
		invoiceID.String(), f.tenantID.String(), "FUNDS-"+invoiceID.String()[:8], leaseID.String(), f.actorID.String())
	require.NoError(t, err)
	return invoiceID
}

// renterPayment seeds a cheque received on `received`, now in `status`, cleared on `cleared`
// (empty when it has not cleared).
func (f *fundsFixture) renterPayment(t *testing.T, invoiceID sharedDomain.ID, amount int64, received, status, cleared string) {
	t.Helper()
	id := sharedDomain.NewID()
	_, err := f.db.Exec(`INSERT INTO financial.payments
		(id, tenant_id, payment_number, payment_type, payment_method, amount_json, status, payment_date,
		 completed_at, invoice_id, created_by)
		VALUES ($1, $2, $3, 'rent', 'check', jsonb_build_object('amount', $4::bigint, 'currency', 'XOF'),
		 $5, $6, $7, $8, $9)`,
		id.String(), f.tenantID.String(), "PAY-"+id.String()[:8], amount, status, received,
		fundsNullableDay(cleared), invoiceID.String(), f.actorID.String())
	require.NoError(t, err)
}

func (f *fundsFixture) summaryOn(t *testing.T, at time.Time) (inProgress, notCleared int64) {
	t.Helper()
	rows, err := f.repo.ListOwnerFundsSummaries(context.Background(), f.tenantID, &f.ownerID, at)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	return rows[0].InProgress, rows[0].NotCleared
}

func TestOwnerFunds_DisbursementsInProgressAsTheyStoodThen(t *testing.T) {
	f := newFundsFixture(t)
	ctx := context.Background()

	// Created in September, confirmed on 5 October: in progress on 30 September only.
	sent := f.disbursement(t, 100_000, "2026-09-10", "confirmed", "confirmed_at", "2026-10-05")
	// Created on 2 October and still a draft: not yet on 30 September, in progress today.
	draft := f.disbursement(t, 50_000, "2026-10-02", "draft", "", "")
	// Created and cancelled in September: never in progress on either day.
	f.disbursement(t, 999_000, "2026-09-05", "cancelled", "cancelled_at", "2026-09-20")
	// Awaiting signature since September, 20,000 paid on 1 October: 70,000 then, 50,000 today.
	signing := f.disbursement(t, 70_000, "2026-09-12", "pending_signature", "", "")
	f.disbursementPayment(t, signing, 20_000, "2026-10-01")

	inProgress, _ := f.summaryOn(t, fundsEndOfDay("2026-09-30"))
	assert.Equal(t, int64(170_000), inProgress, "on 30 September: the confirmed-later one and the full signing one")

	inProgress, _ = f.summaryOn(t, time.Now().UTC())
	assert.Equal(t, int64(100_000), inProgress, "today: the new draft and what is left to pay on the signing one")

	open, err := f.repo.ListOwnerOpenDisbursements(ctx, f.tenantID, f.ownerID, fundsEndOfDay("2026-09-30"))
	require.NoError(t, err)
	ids := map[string]int64{}
	for _, d := range open {
		ids[d.ID] = d.Remaining
	}
	assert.Equal(t, map[string]int64{sent.String(): 100_000, signing.String(): 70_000}, ids)

	open, err = f.repo.ListOwnerOpenDisbursements(ctx, f.tenantID, f.ownerID, time.Now().UTC())
	require.NoError(t, err)
	ids = map[string]int64{}
	for _, d := range open {
		ids[d.ID] = d.Remaining
	}
	assert.Equal(t, map[string]int64{draft.String(): 50_000, signing.String(): 50_000}, ids)
}

func TestOwnerFunds_PaymentsNotClearedAsTheyStoodThen(t *testing.T) {
	f := newFundsFixture(t)
	ctx := context.Background()
	invoiceID := f.rentInvoice(t)

	// Received 25 September, cleared 3 October: not cleared on 30 September, cleared today.
	f.renterPayment(t, invoiceID, 200_000, "2026-09-25", "completed", "2026-10-03")
	// Received 2 October, still waiting: not received yet on 30 September, waiting today.
	f.renterPayment(t, invoiceID, 300_000, "2026-10-02", "pending", "")
	// Received and cleared in September: cleared on both days.
	f.renterPayment(t, invoiceID, 888_000, "2026-09-20", "completed", "2026-09-22")
	// Received 28 September and still waiting: not cleared on either day.
	f.renterPayment(t, invoiceID, 40_000, "2026-09-28", "pending", "")

	_, notCleared := f.summaryOn(t, fundsEndOfDay("2026-09-30"))
	assert.Equal(t, int64(240_000), notCleared)

	_, notCleared = f.summaryOn(t, time.Now().UTC())
	assert.Equal(t, int64(340_000), notCleared)

	listed, err := f.repo.ListOwnerUnclearedPayments(ctx, f.tenantID, f.ownerID, fundsEndOfDay("2026-09-30"))
	require.NoError(t, err)
	amounts := []int64{}
	for _, p := range listed {
		amounts = append(amounts, p.Amount)
	}
	assert.ElementsMatch(t, []int64{200_000, 40_000}, amounts)
}
