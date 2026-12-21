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

// PaymentCenter RecordRenterRefund runs on the ctx
// unit-of-work (WithinTenantTx + CreateTransactionCtx + ProjectInlineCtx). Both
// categories (vendor_payment / renter_refund) hit resolveAccountIDs default →
// projector inserts placeholder-id legs, writes no balances → no double-write;
// ledger projection is non-fatal (transaction still records if projection fails).
func TestPaymentCenter_Pgx_RecordRenterRefund(t *testing.T) {
	db := openTransactionTestDB(t)
	txSvc := buildTransactionServiceForProjection(t, db)
	projector := buildLedgerProjector(t, db)
	svc := financialSvc.NewPaymentCenterService(txSvc, projector, financialRepos.NewPaymentCenterKPIReader(sharedPilotPool), &noopLogger{}).
		WithTxManager(database.NewPgxTxManager(sharedPilotPool))

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	recordedBy := sharedDomain.NewID()
	money := func(v int64) sharedDomain.Money { return sharedDomain.NewMoneyFromMinorUnits(v, "XOF") }

	t.Run("RecordRenterRefund_pgx", func(t *testing.T) {
		resp, err := svc.RecordRenterRefund(ctx, financialSvc.RecordRenterRefundRequest{
			RenterID: sharedDomain.NewID(), RenterName: "Bob Renter", Amount: money(30000), Reason: "security_deposit",
		}, tenantID, recordedBy)
		require.NoError(t, err)
		require.Equal(t, "recorded", resp.Status)
		require.Equal(t, int64(1), countTransactionsByTenantAndSourceType(t, tenantID, "manual_renter_refund"))
	})
}
