//go:build integration

package integration_tests

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// inlineTransactor runs the unit of work directly — the underlying pgx repos each
// manage their own RunInTenantTx, which is all these assertions (final persisted
// state) need.
type inlineTransactor struct{}

func (inlineTransactor) RunInTransaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

// chequeAsyncGate stages cheque/bank as pending clearance and settles
// cash/mobile immediately — the universal-clearance decision under test.
type chequeAsyncGate struct{}

func (chequeAsyncGate) IsAsyncClearanceEnabled() bool { return true }
func (chequeAsyncGate) IsSynchronousMethod(code string) bool {
	return code == "cash" || code == "mobile_money" || code == "card"
}

// TestInvoiceSettlement_Cheque_StagesPendingThenClears is the universal-clearance
// regression: a cheque on the invoice path must stage as pending (invoice NOT
// settled, so the activation gate stays closed), then settle only when cleared.
func TestInvoiceSettlement_Cheque_StagesPendingThenClears(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 300_000, "XOF")
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.payment_allocations WHERE invoice_id = ?", inv.ID)
		dbExec(db, "DELETE FROM financial.payments WHERE invoice_id = ?", inv.ID)
	})

	payRepo := financialRepos.NewPaymentRepository(sharedPilotPool).(*financialRepos.PaymentRepository)
	svc := financialSvc.NewInvoicePaymentService(payRepo, buildPaymentCorrelationService(t, db), inlineTransactor{}).
		WithClearanceGate(chequeAsyncGate{}, payRepo)

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	invID := inv.ID

	// Record a cheque — it must STAGE (pending), not settle.
	staged, err := svc.RecordInvoicePayment(ctx, financialSvc.RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, InvoiceID: &invID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(300_000, "XOF"),
		Method: "check", ReceiptRef: "CLR-E2E-CHEQUE-1",
	})
	require.NoError(t, err)
	assert.True(t, staged.PendingClearance, "a cheque must stage for clearance, not settle")

	afterStage, err := financialRepos.NewInvoiceRepository(sharedPilotPool).GetByID(ctx, inv.ID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.InvoiceStatusSent, afterStage.Status,
		"invoice must stay unpaid while the cheque is pending clearance (activation gate stays closed)")
	assert.Equal(t, int64(300_000), afterStage.OutstandingAmount.Amount)

	// The staged cheque must be surfaced as a pending payment against the invoice.
	pending, err := payRepo.FindPendingByInvoice(ctx, inv.ID, tenantID)
	require.NoError(t, err)
	require.Len(t, pending, 1, "the staged cheque must surface as a pending payment on the invoice row")

	// Clear it — now the invoice settles.
	cleared, err := svc.ClearInvoiceSettlement(ctx, staged.PaymentID, tenantID, actorID, "")
	require.NoError(t, err)
	require.NotEmpty(t, cleared.Correlation.Allocations, "clearing must allocate the payment to the invoice")

	afterClear, err := financialRepos.NewInvoiceRepository(sharedPilotPool).GetByID(ctx, inv.ID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.InvoiceStatusPaid, afterClear.Status, "invoice must be paid once cleared")
	assert.Equal(t, int64(0), afterClear.OutstandingAmount.Amount)

	// Idempotent: re-clearing a completed payment is a no-op (no error).
	_, err = svc.ClearInvoiceSettlement(ctx, staged.PaymentID, tenantID, actorID, "")
	require.NoError(t, err)
}

// TestInvoiceSettlement_Cheque_ReverseWhilePending_Cancels guards the reversal
// follow-up: a staged cheque that won't clear is cancelled; the invoice is
// untouched (it was never settled), and re-reversing is idempotent.
func TestInvoiceSettlement_Cheque_ReverseWhilePending_Cancels(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 300_000, "XOF")
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.payment_allocations WHERE invoice_id = ?", inv.ID)
		dbExec(db, "DELETE FROM financial.payments WHERE invoice_id = ?", inv.ID)
	})

	payRepo := financialRepos.NewPaymentRepository(sharedPilotPool).(*financialRepos.PaymentRepository)
	svc := financialSvc.NewInvoicePaymentService(payRepo, buildPaymentCorrelationService(t, db), inlineTransactor{}).
		WithClearanceGate(chequeAsyncGate{}, payRepo)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	invID := inv.ID

	staged, err := svc.RecordInvoicePayment(ctx, financialSvc.RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, InvoiceID: &invID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(300_000, "XOF"),
		Method: "check", ReceiptRef: "CLR-E2E-REV-1",
	})
	require.NoError(t, err)
	require.True(t, staged.PendingClearance)

	// Reverse while pending → cancel. Invoice stays unpaid; no pending payment left.
	_, err = svc.ReverseInvoiceSettlement(ctx, staged.PaymentID, tenantID, actorID, "cheque returned")
	require.NoError(t, err)

	reloaded, err := financialRepos.NewInvoiceRepository(sharedPilotPool).GetByID(ctx, inv.ID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.InvoiceStatusSent, reloaded.Status)
	assert.Equal(t, int64(300_000), reloaded.OutstandingAmount.Amount)

	pending, err := payRepo.FindPendingByInvoice(ctx, inv.ID, tenantID)
	require.NoError(t, err)
	assert.Len(t, pending, 0, "cancelled cheque must no longer surface as pending")

	// Idempotent re-reverse.
	_, err = svc.ReverseInvoiceSettlement(ctx, staged.PaymentID, tenantID, actorID, "cheque returned")
	require.NoError(t, err)
}

// TestInvoiceSettlement_Cash_SettlesImmediately guards that the gate does NOT
// stage synchronous methods — cash still settles on record.
func TestInvoiceSettlement_Cash_SettlesImmediately(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 300_000, "XOF")
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.payment_allocations WHERE invoice_id = ?", inv.ID)
		dbExec(db, "DELETE FROM financial.payments WHERE invoice_id = ?", inv.ID)
	})

	payRepo := financialRepos.NewPaymentRepository(sharedPilotPool).(*financialRepos.PaymentRepository)
	svc := financialSvc.NewInvoicePaymentService(payRepo, buildPaymentCorrelationService(t, db), inlineTransactor{}).
		WithClearanceGate(chequeAsyncGate{}, payRepo)

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	invID := inv.ID

	res, err := svc.RecordInvoicePayment(ctx, financialSvc.RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, InvoiceID: &invID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(300_000, "XOF"),
		Method: "cash", ReceiptRef: "CLR-E2E-CASH-1",
	})
	require.NoError(t, err)
	assert.False(t, res.PendingClearance, "cash must settle immediately, not stage")

	reloaded, err := financialRepos.NewInvoiceRepository(sharedPilotPool).GetByID(ctx, inv.ID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.InvoiceStatusPaid, reloaded.Status)
	assert.Equal(t, int64(0), reloaded.OutstandingAmount.Amount)
}

// TestInvoiceSettlement_ChequeAdvance_ListedOnTheLease guards the lease payments
// tab: a cheque recorded on a lease with no invoice (an advance) is returned as
// one of the lease's advances while it awaits clearance, only for that lease,
// and drops out once reversed.
func TestInvoiceSettlement_ChequeAdvance_ListedOnTheLease(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.payments WHERE contract_id = ?", leaseID)
	})

	payRepo := financialRepos.NewPaymentRepository(sharedPilotPool).(*financialRepos.PaymentRepository)
	svc := financialSvc.NewInvoicePaymentService(payRepo, buildPaymentCorrelationService(t, db), inlineTransactor{}).
		WithClearanceGate(chequeAsyncGate{}, payRepo)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	staged, err := svc.RecordInvoicePayment(ctx, financialSvc.RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, LeaseID: &leaseID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		Method: "check", ReceiptRef: "CLR-E2E-ADV-1",
	})
	require.NoError(t, err)
	require.True(t, staged.PendingClearance, "a cheque advance must stage for clearance")

	advances, err := payRepo.FindLeaseAdvances(ctx, leaseID, tenantID)
	require.NoError(t, err)
	require.Len(t, advances, 1, "the staged advance must be listed on its lease")
	assert.Equal(t, staged.PaymentID, advances[0].ID)
	assert.Equal(t, financialDomain.PaymentStatusPending, advances[0].Status)
	assert.Nil(t, advances[0].InvoiceID)
	recorder, ok := advances[0].RecordedBy()
	require.True(t, ok, "the advance keeps who recorded it")
	assert.Equal(t, actorID, recorder)

	byID, err := payRepo.FindByIDs(ctx, []sharedDomain.ID{staged.PaymentID, sharedDomain.NewID()}, tenantID)
	require.NoError(t, err)
	require.Len(t, byID, 1, "unknown ids are absent")
	assert.Equal(t, actorID, byID[staged.PaymentID].CreatedBy)

	other, err := payRepo.FindLeaseAdvances(ctx, sharedDomain.NewID(), tenantID)
	require.NoError(t, err)
	assert.Empty(t, other, "another lease must not list this advance")

	_, err = svc.ReverseInvoiceSettlement(ctx, staged.PaymentID, tenantID, actorID, "cheque returned")
	require.NoError(t, err)
	afterReverse, err := payRepo.FindLeaseAdvances(ctx, leaseID, tenantID)
	require.NoError(t, err)
	assert.Empty(t, afterReverse, "a reversed advance is no longer listed")
}
