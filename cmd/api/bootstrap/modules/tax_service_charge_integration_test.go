//go:build integration

package modules

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	"maagi/internal/modules/owner/application/services/aggregator"
	taxServices "maagi/internal/modules/tax/application/services"
	"maagi/internal/shared/domain"
)

// The expanded tax service's charge (property tax redesign P0.5e) is an agency fee on the owner's account, once per
// piece of work, listed with the expenses on the owner statement of the month the work was done.
func TestTaxServiceCharge_Integration(t *testing.T) {
	ctx := context.Background()
	db, pool := setupModulesDB(t)
	tenantID, ownerID, propertyID, actor := domain.NewID(), domain.NewID(), domain.NewID(), domain.NewID()
	seedOrgStatus(t, db, tenantID, "active")
	seedHandoverProperty(t, db, tenantID, ownerID, propertyID, actor)
	txs := transactionServiceOver(t, pool)
	poster := taxServiceChargeAdapter{tx: func() *financialServices.TransactionService { return txs }}

	item := domain.NewID()
	done := time.Date(2026, 3, 12, 0, 0, 0, 0, time.UTC)
	charge := taxServices.TaxServiceCharge{ItemID: item, OwnerID: ownerID, PropertyID: propertyID, Service: "certificate", Amount: 15_000,
		Currency: "XOF", Description: "Attestation de régularité 2025", PerformedOn: done}
	txID, err := poster.PostTaxServiceCharge(ctx, tenantID, charge)
	require.NoError(t, err)
	assert.False(t, txID.IsEmpty())
	again, err := poster.PostTaxServiceCharge(ctx, tenantID, charge)
	if err == nil {
		assert.Equal(t, txID, again, "the same piece of work is charged once")
	}
	var n int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM financial.transactions WHERE metadata->>'tax_service_item' = $1`, item.String()).Scan(&n))
	assert.Equal(t, 1, n)

	reader := financialRepos.NewOwnerExpenseReader(pool)
	rows, err := reader.ListByOwnerInPeriod(ctx, tenantID, ownerID, aggregator.Period{
		Start: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), End: time.Date(2026, 3, 31, 23, 59, 59, 0, time.UTC),
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "agency_fee", rows[0].Category)
	assert.Equal(t, int64(15_000), rows[0].TotalAmount)
	assert.Contains(t, rows[0].Description, "Service fiscal : Attestation de régularité 2025")
}
