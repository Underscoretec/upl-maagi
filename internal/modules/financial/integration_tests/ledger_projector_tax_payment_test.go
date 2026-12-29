//go:build integration

package integration_tests

// A sent payment to the tax authority (property tax redesign P0.4a) writes a tax_payment transaction; the
// projector now posts its agency legs (before, it skipped the category and the cash never went down): cash out
// of the client account and, for the part not drawn from owners' tax reserves, the agency's own cost. No owner
// is charged.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func TestProjectorHandlePgx_TaxPayment_AgencyCashAndCost(t *testing.T) {
	db := openTransactionTestDB(t)
	projector := buildLedgerProjector(t, db)

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	agencyPre := seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	defer cleanupPayoutTenant(t, tenantID, sharedDomain.NewID())

	disbursementID := sharedDomain.NewID()
	svc := buildTransactionServiceForProjection(t, db)
	req := makeProjTxRequest(tenantID, actorID, financialDomain.CategoryTaxPayment)
	req.TransactionType = "disbursement_deposit"
	req.Amount = sharedDomain.Money{Amount: 297_000, Currency: "XOF"}
	req.SourceType = "disbursement"
	req.SourceID = &disbursementID
	tx, err := svc.CreateTransaction(context.Background(), req, tenantID, actorID)
	require.NoError(t, err)

	ev := buildDeliverableTxEvent(t, tx, actorID)
	require.NoError(t, projector.Handle(context.Background(), ev))

	legs := readLegsForTx(t, db, tx.ID)
	require.Len(t, legs, 2, "cash out and the agency's cost")
	for _, leg := range legs {
		assert.Equal(t, string(financialDomain.AccountTypeAgency), leg.AccountType, "no owner leg without an allocation")
		assert.NotEqual(t, tx.ID.String(), leg.AccountID, "routed to the agency account")
	}

	var cash, commission int64
	require.NoError(t, dbQueryRow(db, `SELECT
		COALESCE(SUM((amount->>'amount')::bigint) FILTER (WHERE agency_bucket = 'cash'), 0),
		COALESCE(SUM((amount->>'amount')::bigint) FILTER (WHERE agency_bucket = 'commission'), 0)
		FROM financial.ledger_entries WHERE transaction_id = ?`, tx.ID).Scan(&cash, &commission))
	assert.Equal(t, int64(297_000), cash, "debit legs store the magnitude")
	assert.Equal(t, int64(297_000), commission)

	var sources int
	require.NoError(t, dbQueryRow(db, `SELECT COUNT(*) FROM financial.ledger_entries
		WHERE transaction_id = ? AND source_id = ? AND source_type IN ('agency_tax_payment', 'agency_tax_payment_cost')`,
		tx.ID, disbursementID).Scan(&sources))
	assert.Equal(t, 2, sources, "both legs keyed on the disbursement")

	assert.Equal(t, agencyPre-2*297_000, readAgencyBalance(t, tenantID), "both agency debits move the agency balance")
}
