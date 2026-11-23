//go:build integration

package integration_tests

// Pins the fix for the renter portal's "Payments tab" showing payment_method
// as null/"–" for paid invoice-mode rows (GET /api/v1/renters/me/payments,
// routed to InvoiceRepository.RenterInvoicePayments for a renter with no
// rental.rent_payments rows — see cmd/api/bootstrap/modules/
// financial_invoice_adapters.go's renterInvoicePaymentsAdapter). The
// ListRenterInvoicePayments query now surfaces the latest settling
// financial.payment_allocations.method (set by PaymentCorrelationService from
// the settling payment's method — e.g. "wave"/"orange_money") instead of
// leaving the field unset.
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run TestRenterInvoicePayments_SurfacesSettlingPaymentMethod -v

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	propertyRepos "maagi/internal/modules/property/infrastructure/repositories"
	rentalDomain "maagi/internal/modules/rental/domain"
	rentalRepos "maagi/internal/modules/rental/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

func TestRenterInvoicePayments_SurfacesSettlingPaymentMethod(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)

	rentalRepo := rentalRepos.NewRentalRepository(sharedPilotPool)
	leases := rentalRepo.Leases()
	renters := rentalRepo.RenterProfiles()
	propertyRepo := propertyRepos.NewPropertyRepository(sharedPilotPool)

	property := seedProperty(t, db, propertyRepo, tenantID, ownerID, actorID)
	renter := seedRenterWithPortalUser(t, db, renters, tenantID, actorID)
	lease := seedLease(t, db, leases, tenantID, property.ID, renter.ID, actorID, rentalDomain.BillingModeInvoice)

	inv := seedIssuedInvoice(t, db, tenantID, renter.ID, lease.ID, property.ID, actorID, 150_000, "XOF")
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.payment_allocations WHERE invoice_id = ?", inv.ID)
	})

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	correlation := buildPaymentCorrelationService(t, db)
	_, err := correlation.CorrelatePayment(ctx, financialSvc.CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: renter.ID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(150_000, "XOF"), At: time.Now().UTC(),
		Method: "wave", ReceiptRef: "R-wave-1", InvoiceID: &inv.ID,
	})
	require.NoError(t, err, "correlating the full payment against the invoice must succeed")

	invoiceRepoIface := financialRepos.NewInvoiceRepository(sharedPilotPool)
	invoiceRepo, ok := invoiceRepoIface.(*financialRepos.InvoiceRepository)
	require.True(t, ok, "NewInvoiceRepository must return *InvoiceRepository")

	rows, total, err := invoiceRepo.RenterInvoicePayments(ctx, renter.ID, tenantID, 0, nil, "", 20, 0)
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, rows, 1)

	row := rows[0]
	assert.Equal(t, "paid", row.Status)
	if assert.NotNil(t, row.PaymentMethod, "payment_method must be surfaced for a paid invoice-mode row") {
		assert.Equal(t, "wave", *row.PaymentMethod)
	}
}

// TestRenterInvoicePayments_UnpaidInvoice_PaymentMethodNil pins the other half
// of the COALESCE(..., ”) -> nil mapping: an invoice with no settling
// allocation yet must report a nil PaymentMethod, not an empty-string pointer
// or a scan error (the raw subquery is NULL with zero allocation rows).
func TestRenterInvoicePayments_UnpaidInvoice_PaymentMethodNil(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)

	rentalRepo := rentalRepos.NewRentalRepository(sharedPilotPool)
	leases := rentalRepo.Leases()
	renters := rentalRepo.RenterProfiles()
	propertyRepo := propertyRepos.NewPropertyRepository(sharedPilotPool)

	property := seedProperty(t, db, propertyRepo, tenantID, ownerID, actorID)
	renter := seedRenterWithPortalUser(t, db, renters, tenantID, actorID)
	lease := seedLease(t, db, leases, tenantID, property.ID, renter.ID, actorID, rentalDomain.BillingModeInvoice)

	seedIssuedInvoice(t, db, tenantID, renter.ID, lease.ID, property.ID, actorID, 150_000, "XOF")

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	invoiceRepoIface := financialRepos.NewInvoiceRepository(sharedPilotPool)
	invoiceRepo, ok := invoiceRepoIface.(*financialRepos.InvoiceRepository)
	require.True(t, ok, "NewInvoiceRepository must return *InvoiceRepository")

	rows, _, err := invoiceRepo.RenterInvoicePayments(ctx, renter.ID, tenantID, 0, nil, "", 20, 0)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Nil(t, rows[0].PaymentMethod, "an unpaid invoice has no settling allocation, so payment_method must stay nil")
}

// TestRenterInvoicePayments_FallsBackToPaymentMethodWhenNoAllocation pins the
// real-world gap the allocation-only read missed: the legacy "mark invoice as
// paid" handler settles an invoice (outstanding -> 0, status -> paid) directly
// from the completed payment WITHOUT writing a payment_allocation — the
// correlator then finds nothing open to allocate, so no allocation row is ever
// created. Before the fix RenterInvoicePayments showed "–" for these paid rows;
// now it falls back to the settling financial.payments.payment_method.
func TestRenterInvoicePayments_FallsBackToPaymentMethodWhenNoAllocation(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)

	rentalRepo := rentalRepos.NewRentalRepository(sharedPilotPool)
	leases := rentalRepo.Leases()
	renters := rentalRepo.RenterProfiles()
	propertyRepo := propertyRepos.NewPropertyRepository(sharedPilotPool)

	property := seedProperty(t, db, propertyRepo, tenantID, ownerID, actorID)
	renter := seedRenterWithPortalUser(t, db, renters, tenantID, actorID)
	lease := seedLease(t, db, leases, tenantID, property.ID, renter.ID, actorID, rentalDomain.BillingModeInvoice)

	inv := seedIssuedInvoice(t, db, tenantID, renter.ID, lease.ID, property.ID, actorID, 130_000, "XOF")

	// Legacy mark-paid path: settle the invoice directly (no allocation) and
	// record the settling payment on financial.payments — exactly the state the
	// "Marking invoice as paid" handler leaves behind for a mobile-money payment.
	require.NoError(t, dbExec(db,
		`UPDATE financial.invoices SET status='paid', outstanding_amount='{"amount":0,"currency":"XOF"}'::jsonb WHERE id = ?`,
		inv.ID).Error)
	paymentID := sharedDomain.NewID()
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.payments WHERE id = ?", paymentID) })
	require.NoError(t, dbExec(db,
		`INSERT INTO financial.payments (id, tenant_id, invoice_id, status, payment_method, payment_number, payment_type, completed_at, created_by)
		 VALUES (?, ?, ?, 'completed', 'mock_momo', ?, 'rent', ?, ?)`,
		paymentID, tenantID.String(), inv.ID, "PAY-"+paymentID.String()[:8], time.Now().UTC(), actorID.String()).Error)

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	invoiceRepoIface := financialRepos.NewInvoiceRepository(sharedPilotPool)
	invoiceRepo, ok := invoiceRepoIface.(*financialRepos.InvoiceRepository)
	require.True(t, ok, "NewInvoiceRepository must return *InvoiceRepository")

	rows, _, err := invoiceRepo.RenterInvoicePayments(ctx, renter.ID, tenantID, 0, nil, "", 20, 0)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "paid", rows[0].Status)
	if assert.NotNil(t, rows[0].PaymentMethod, "a paid invoice with no allocation must fall back to the settling payment's method") {
		assert.Equal(t, "mock_momo", *rows[0].PaymentMethod)
	}
}

// TestCorrelatePayment_SettlementPath_WritesAllocationWithMethod pins the
// settle-path unification: when the payment.completed path settles an invoice
// (EmitSettlementEvents=true), the correlator writes exactly one
// payment_allocations row carrying the method AND marks the invoice paid — so
// the renter portal shows the method from the allocation itself (the native
// source), not just the #983 financial.payments fallback.
func TestCorrelatePayment_SettlementPath_WritesAllocationWithMethod(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)

	rentalRepo := rentalRepos.NewRentalRepository(sharedPilotPool)
	leases := rentalRepo.Leases()
	renters := rentalRepo.RenterProfiles()
	propertyRepo := propertyRepos.NewPropertyRepository(sharedPilotPool)

	property := seedProperty(t, db, propertyRepo, tenantID, ownerID, actorID)
	renter := seedRenterWithPortalUser(t, db, renters, tenantID, actorID)
	lease := seedLease(t, db, leases, tenantID, property.ID, renter.ID, actorID, rentalDomain.BillingModeInvoice)
	inv := seedIssuedInvoice(t, db, tenantID, renter.ID, lease.ID, property.ID, actorID, 130_000, "XOF")
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.payment_allocations WHERE invoice_id = ?", inv.ID) })

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	corr := buildPaymentCorrelationService(t, db)
	corr.SetSettlementEventOutbox(outbox.NewOutboxStorePgx(sharedPilotPool))

	res, err := corr.CorrelatePayment(ctx, financialSvc.CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: renter.ID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(130_000, "XOF"), At: time.Now().UTC(),
		Method: "wave", ReceiptRef: "R-settle-1", InvoiceID: &inv.ID,
		EmitSettlementEvents: true,
	})
	require.NoError(t, err)
	require.Len(t, res.SettledInvoiceIDs, 1)

	// Exactly one allocation, carrying the method — the native source the renter
	// portal now reads (no #983 fallback needed for this path).
	allocRepo := financialRepos.NewPaymentAllocationRepository(sharedPilotPool)
	allocs, err := allocRepo.FindByInvoice(ctx, inv.ID)
	require.NoError(t, err)
	require.Len(t, allocs, 1, "the settlement path must write exactly one allocation")
	assert.Equal(t, "wave", allocs[0].Method)

	// Invoice is paid, and the renter query surfaces the method from the allocation.
	invoiceRepo := financialRepos.NewInvoiceRepository(sharedPilotPool).(*financialRepos.InvoiceRepository)
	prows, _, err := invoiceRepo.RenterInvoicePayments(ctx, renter.ID, tenantID, 0, nil, "", 20, 0)
	require.NoError(t, err)
	require.Len(t, prows, 1)
	assert.Equal(t, "paid", prows[0].Status)
	if assert.NotNil(t, prows[0].PaymentMethod) {
		assert.Equal(t, "wave", *prows[0].PaymentMethod)
	}
}
