//go:build integration

package integration_tests

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PaymentCenter RecordVendorPayment / RecordRenterRefund run on the ctx
// unit-of-work (WithinTenantTx + CreateTransactionCtx + ProjectInlineCtx). Both
// categories (vendor_payment / renter_refund) hit resolveAccountIDs default →
// projector inserts placeholder-id legs, writes no balances → no double-write;
// ledger projection is non-fatal (transaction still records if projection fails).
func TestPaymentCenter_Pgx_RecordVendorPayment_And_RenterRefund(t *testing.T) {
	db := openTransactionTestDB(t)
	txSvc := buildTransactionServiceForProjection(t, db)
	projector := buildLedgerProjector(t, db)
	svc := financialSvc.NewPaymentCenterService(txSvc, projector, financialRepos.NewPaymentCenterKPIReader(sharedPilotPool), &noopLogger{}).
		WithTxManager(database.NewPgxTxManager(sharedPilotPool))

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	recordedBy := sharedDomain.NewID()
	money := func(v int64) sharedDomain.Money { return sharedDomain.NewMoneyFromMinorUnits(v, "XOF") }

	t.Run("RecordVendorPayment_pgx", func(t *testing.T) {
		resp, err := svc.RecordVendorPayment(ctx, financialSvc.RecordVendorPaymentRequest{
			VendorID: sharedDomain.NewID(), VendorName: "Acme Ltd", Amount: money(50000),
		}, tenantID, recordedBy)
		require.NoError(t, err)
		require.Equal(t, "recorded", resp.Status)
		require.Equal(t, int64(1), countTransactionsByTenantAndSourceType(t, tenantID, "manual_vendor_payment"))
		txID := sharedDomain.MustParseID(resp.TransactionID)
		require.Greater(t, countLedgerEntriesForTx(t, db, txID), int64(0), "projector inserted legs on the pgx tx")
	})

	t.Run("RecordRenterRefund_pgx", func(t *testing.T) {
		resp, err := svc.RecordRenterRefund(ctx, financialSvc.RecordRenterRefundRequest{
			RenterID: sharedDomain.NewID(), RenterName: "Bob Renter", Amount: money(30000), Reason: "security_deposit",
		}, tenantID, recordedBy)
		require.NoError(t, err)
		require.Equal(t, "recorded", resp.Status)
		require.Equal(t, int64(1), countTransactionsByTenantAndSourceType(t, tenantID, "manual_renter_refund"))
	})

	// The service no longer holds a *sql.DB at all (fully driver-free — it runs on
	// the TxManager + ctx-only ports), so the former nil-GORM-db discriminator is
	// obsolete: there is no s.db to regress to. Record a second vendor payment for
	// a fresh tenant to confirm the ctx write path is repeatable across tenants.
	t.Run("RecordVendorPayment_pgx_secondTenant", func(t *testing.T) {
		dt := sharedDomain.NewID()
		_, err := svc.RecordVendorPayment(ctx, financialSvc.RecordVendorPaymentRequest{
			VendorID: sharedDomain.NewID(), VendorName: "Second Vendor", Amount: money(111),
		}, dt, recordedBy)
		require.NoError(t, err)
		require.Equal(t, int64(1), countTransactionsByTenantAndSourceType(t, dt, "manual_vendor_payment"))
	})
}
