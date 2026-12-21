package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Rent 500,000 for a company owner: the renter withholds 75,000 (15%) and pays 425,000 plus the fees.
func withholdingInvoice() *Invoice {
	return rentalInvoiceWith(
		item(LineKindRent, "", 500_000),
		item(LineKindRentWithholding, "", -75_000),
		item(LineKindFee, "", 10_000),
	)
}

func TestRentWithholding_IsNotCommissionEligible(t *testing.T) {
	assert.False(t, IsCommissionEligibleItem(item(LineKindRentWithholding, "", -75_000)))
	assert.Equal(t, int64(75_000), withholdingInvoice().RentWithheld())
}

func TestSplitPayment_WithholdingShrinksTheRentNotTheFees(t *testing.T) {
	inv := withholdingInvoice()
	full := inv.SplitPayment(xofMoney(435_000), xofMoney(0))
	assert.Equal(t, int64(425_000), full.Commissionable, "the cash covers the rent net of the withholding")
	assert.Equal(t, int64(10_000), full.Other, "the fees are untouched")

	part := inv.SplitPayment(xofMoney(200_000), xofMoney(0))
	assert.Equal(t, int64(200_000), part.Commissionable, "a partial payment covers the rent first")
}

func TestRentCommissionBase_GrossesUpToTheFullRent(t *testing.T) {
	inv := withholdingInvoice()
	assert.Equal(t, int64(500_000), inv.RentCommissionBase(xofMoney(425_000)).Amount, "the whole net rent is the whole rent")
	assert.Equal(t, int64(250_000), inv.RentCommissionBase(xofMoney(212_500)).Amount, "half the net rent is half the rent")
	assert.Equal(t, int64(117_647), inv.RentCommissionBase(xofMoney(100_000)).Amount, "rounded half up")

	plain := rentalInvoiceWith(item(LineKindRent, "", 500_000))
	assert.Equal(t, int64(300_000), plain.RentCommissionBase(xofMoney(300_000)).Amount, "no withholding, no gross-up")
}
