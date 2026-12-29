package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

func TestOwnerAdvance_TaxPaymentSourceAndWithdraw(t *testing.T) {
	a, err := NewOwnerAdvance(sharedDomain.NewID(), nil, sharedDomain.NewMoneyFromMinorUnits(5_000, "XOF"), nil, RecoupmentFull,
		nil, nil, "Property tax paid beyond the reserve", "", nil, sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.False(t, a.PaidWithTaxPayment())
	a.Metadata["source"] = AdvanceSourceTaxPayment
	assert.True(t, a.PaidWithTaxPayment())

	require.NoError(t, a.Approve(sharedDomain.NewID()))
	require.NoError(t, a.Withdraw(sharedDomain.NewID(), "payment cancelled"), "an approved advance not paid yet can be withdrawn")
	assert.Equal(t, AdvanceRejected, a.Status)

	b, _ := NewOwnerAdvance(sharedDomain.NewID(), nil, sharedDomain.NewMoneyFromMinorUnits(5_000, "XOF"), nil, RecoupmentFull,
		nil, nil, "Property tax paid beyond the reserve", "", nil, sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, b.Approve(sharedDomain.NewID()))
	require.NoError(t, b.DisburseFromAgencyFunds(b.RequestedAt))
	assert.Error(t, b.Withdraw(sharedDomain.NewID(), "too late"), "a paid advance is recovered, not withdrawn")
}
