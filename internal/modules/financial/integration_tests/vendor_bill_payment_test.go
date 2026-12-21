//go:build integration

package integration_tests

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
)

// A vendor is paid through a disbursement naming the approved bills it pays. While it is under way
// the bills can't be paid or voided by hand, nor put in another payment; cancelling it releases
// them. Sending it marks each bill paid and posts the bill's payment (no disbursement posting).
func TestVendorBillPayment_Lifecycle(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	vendorID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	createTestVendorAccount(t, tenantID, vendorID)
	ensureAgencyAccount(t, tenantID)
	db := openTransactionTestDB(t)
	defer func() {
		dbExec(db, `DELETE FROM financial.disbursement WHERE tenant_id = ?`, tenantID)
		dbExec(db, `DELETE FROM financial.expenses WHERE tenant_id = ?`, tenantID)
		cleanupExpenseTestData(t, tenantID)
	}()

	billStore := financialRepos.NewDisbursementBillRepository(sharedPilotPool)
	expenses := buildExpenseService(t).WithOpenBillPayments(billStore)
	disbursements := buildDisbursementService(t).WithBills(billStore, expenses)

	approvedBill := func(amount int64) *financialDomain.Expense {
		t.Helper()
		e, err := expenses.Create(ctx, financialSvc.CreateExpenseRequest{
			Category:     financialDomain.CategoryOfficeSupplies,
			Description:  "Plumbing repair",
			Amount:       sharedDomain.Money{Amount: amount, Currency: "XOF"},
			BearerType:   financialDomain.ExpenseBearerAgency,
			VendorID:     &vendorID,
			IncurredDate: time.Now().UTC().Add(-time.Hour),
		}, tenantID, actorID)
		require.NoError(t, err)
		_, err = expenses.Submit(ctx, e.ID, tenantID, actorID)
		require.NoError(t, err)
		e, err = expenses.Approve(ctx, e.ID, tenantID, actorID)
		require.NoError(t, err)
		return e
	}
	pay := func(amount int64, bills ...sharedDomain.ID) (*financialDomain.Disbursement, error) {
		return disbursements.Create(ctx, financialSvc.CreateDisbursementRequest{
			PayeeType: "vendor", PayeeID: vendorID, Method: "cash",
			Amount: sharedDomain.Money{Amount: amount, Currency: "XOF"}, BillIDs: bills,
		}, tenantID, actorID)
	}
	domainType := func(err error) string {
		de, ok := err.(*sharedDomain.DomainError)
		require.True(t, ok, "expected a DomainError, got %v", err)
		return string(de.Type)
	}

	leak := approvedBill(85000)
	heater := approvedBill(240000)

	// The amount must be the bills' total.
	_, err := pay(300000, leak.ID, heater.ID)
	assert.Equal(t, "bill_amount_mismatch", domainType(err))

	first, err := pay(325000, leak.ID, heater.ID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.DisbursementStatusDraft, first.Status)

	// Under way: shown on the bill, and the bill can't be paid, voided or paid twice.
	open, err := billStore.OpenPayments(ctx, tenantID, []sharedDomain.ID{leak.ID, heater.ID})
	require.NoError(t, err)
	assert.Equal(t, first.ID.String(), open[leak.ID.String()].DisbursementID)
	assert.Equal(t, "draft", open[heater.ID.String()].DisbursementStatus)
	_, err = expenses.MarkPaid(ctx, leak.ID, financialSvc.MarkExpensePaidRequest{PaidAt: time.Now().UTC()}, tenantID, actorID)
	assert.Equal(t, "expense_payment_in_progress", domainType(err))
	_, err = expenses.Void(ctx, leak.ID, financialSvc.VoidExpenseRequest{Reason: "changed my mind"}, tenantID, actorID)
	assert.Equal(t, "expense_payment_in_progress", domainType(err))
	_, err = pay(85000, leak.ID)
	assert.Equal(t, "bill_payment_in_progress", domainType(err))

	// Cancelling releases the bills.
	_, err = disbursements.Transition(ctx, first.ID, financialSvc.ActionCancel, financialSvc.TransitionPayload{Reason: "wrong account"}, tenantID, actorID)
	require.NoError(t, err)
	open, err = billStore.OpenPayments(ctx, tenantID, []sharedDomain.ID{leak.ID, heater.ID})
	require.NoError(t, err)
	assert.Empty(t, open)

	second, err := pay(325000, leak.ID, heater.ID)
	require.NoError(t, err)
	bills, err := disbursements.BillsFor(ctx, tenantID, []sharedDomain.ID{first.ID, second.ID})
	require.NoError(t, err)
	require.Len(t, bills[first.ID.String()], 2)
	assert.True(t, bills[first.ID.String()][0].Released)
	require.Len(t, bills[second.ID.String()], 2)
	assert.False(t, bills[second.ID.String()][0].Released)

	// Paid in one go only.
	_, _, err = disbursements.RecordPayment(ctx, second.ID, financialDomain.PaymentInput{
		Amount: sharedDomain.Money{Amount: 1000, Currency: "XOF"}, Channel: "cash", PaidAt: time.Now().UTC(),
	}, tenantID, actorID)
	assert.Equal(t, "disbursement_pays_bills_in_full", domainType(err))

	// Sending it pays the bills.
	_, err = disbursements.Transition(ctx, second.ID, financialSvc.ActionRequestSignature, financialSvc.TransitionPayload{}, tenantID, actorID)
	require.NoError(t, err)
	sent, err := disbursements.Transition(ctx, second.ID, financialSvc.ActionMarkDeposited, financialSvc.TransitionPayload{DepositReference: "RCPT-0091"}, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.DisbursementStatusDeposited, sent.Status)
	require.NotNil(t, sent.LedgerTransactionID)

	for _, id := range []sharedDomain.ID{leak.ID, heater.ID} {
		bill, err := expenses.GetByID(ctx, id, tenantID)
		require.NoError(t, err)
		assert.Equal(t, financialDomain.ExpenseStatusPaid, bill.Status)
		require.NotNil(t, bill.PaymentTransactionID)
		assert.Equal(t, "RCPT-0091", bill.PaymentReference)
		assert.GreaterOrEqual(t, countLedgerEntriesForTxn(t, *bill.PaymentTransactionID), int64(2), "each bill's payment is posted")
	}
	assert.Equal(t, int64(0), countTransactionsByDisbursementSource(t, tenantID, second.ID),
		"a payment of bills posts the bills' payments, not a disbursement")
	open, err = billStore.OpenPayments(ctx, tenantID, []sharedDomain.ID{leak.ID})
	require.NoError(t, err)
	assert.Equal(t, "deposited", open[leak.ID.String()].DisbursementStatus)
}
