//go:build integration

package integration_tests

// Paying an owner's property tax from the tax reserve (property tax redesign P0.4a): one owner leg out of the
// reserve bucket lowers the reserve and the balance together, the available funds do not move, the stored owner
// balance follows, and paying the same source again posts nothing.

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

func TestOwnerTaxReserve_PayFromReserve(t *testing.T) {
	r := newReserveIT(t)
	now := time.Now().UTC()
	r.rentIncome(t, 1_000_000, now.AddDate(0, 0, -1).Format("2006-01-02"))
	_, err := r.svc.SetAside(r.ctx, r.movement(300_000, sharedDomain.NewID(), now))
	require.NoError(t, err)
	var storedBefore int64
	require.NoError(t, r.db.QueryRow(`SELECT (balance->>'amount')::bigint FROM financial.owner_accounts WHERE id = $1`,
		r.accountID.String()).Scan(&storedBefore))

	pay := services.TaxReservePayment{
		TenantID: r.tenantID, OwnerID: r.ownerID, PostedBy: r.actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"), SourceID: sharedDomain.NewID(),
		OccurredAt: now, Metadata: map[string]any{"disbursement_id": sharedDomain.NewID().String()},
	}
	res, err := r.svc.PayFromReserve(r.ctx, pay)
	require.NoError(t, err)
	assert.False(t, res.Replayed)
	assert.Equal(t, int64(100_000), res.Reserved.Amount)

	after := r.summary(t, now.Add(time.Minute))
	assert.Equal(t, int64(800_000), after.Balance, "the payment lowers the balance")
	assert.Equal(t, int64(100_000), after.TaxReserved, "and the reserve")
	assert.Equal(t, int64(700_000), after.Available, "available funds do not move: the money left them when set aside")
	assert.Equal(t, after.Balance, after.BroughtForward+after.Collected-after.Deductions+after.Adjustments, "the sheet still adds up")

	var storedAfter int64
	require.NoError(t, r.db.QueryRow(`SELECT (balance->>'amount')::bigint FROM financial.owner_accounts WHERE id = $1`,
		r.accountID.String()).Scan(&storedAfter))
	assert.Equal(t, storedBefore-200_000, storedAfter, "the stored owner balance follows the leg")

	var category, bucket, sourceType string
	require.NoError(t, r.db.QueryRow(`SELECT category, owner_bucket, source_type FROM financial.ledger_entries
		WHERE tenant_id = $1 AND transaction_id = $2`, r.tenantID.String(), res.TransactionID.String()).Scan(&category, &bucket, &sourceType))
	assert.Equal(t, "owner_tax_reserve_payment", category)
	assert.Equal(t, "tax_reserve", bucket)
	assert.Equal(t, "owner_tax_reserve_payment", sourceType)

	again, err := r.svc.PayFromReserve(r.ctx, pay)
	require.NoError(t, err)
	assert.True(t, again.Replayed)
	assert.Equal(t, int64(100_000), r.summary(t, now.Add(time.Minute)).TaxReserved, "the replay posts nothing")

	over := pay
	over.SourceID = sharedDomain.NewID()
	over.Amount = sharedDomain.NewMoneyFromMinorUnits(100_001, "XOF")
	_, err = r.svc.PayFromReserve(r.ctx, over)
	assert.ErrorIs(t, err, services.ErrTaxReserveInsufficient)
}
