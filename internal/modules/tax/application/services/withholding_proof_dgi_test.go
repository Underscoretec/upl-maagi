package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

func TestFlagDgiStatements_MatchesOwnerRenterAndYear(t *testing.T) {
	owner, other := sharedDomain.NewID(), sharedDomain.NewID()
	newer, older := sharedDomain.NewID(), sharedDomain.NewID()
	lines := []AppliedWithholding{
		// Newest statement first: its lines win over an older statement's for the same renter and year.
		{OwnerID: owner, StatementID: newer, StatementAt: time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC), PayerAccountNumber: "8888888 y", ReceiptNumber: "Q1", AppliedAmount: 120_000, FiscalYear: 2026},
		{OwnerID: owner, StatementID: newer, PayerAccountNumber: "8888888Y", ReceiptNumber: "Q2", AppliedAmount: 30_000, FiscalYear: 2026},
		{OwnerID: owner, StatementID: older, PayerAccountNumber: "8888888Y", ReceiptNumber: "Q0", AppliedAmount: 99_000, FiscalYear: 2026},
		{OwnerID: owner, StatementID: older, PayerAccountNumber: "", AppliedAmount: 5_000, FiscalYear: 2026},
	}
	items := []WithholdingProofResponse{
		{OwnerID: owner, RenterTaxNumber: "8888888-Y", PeriodFrom: "2026-01-01", PeriodTo: "2026-03-31"},
		{OwnerID: owner, RenterTaxNumber: "8888888Y", PeriodFrom: "2025-10-01", PeriodTo: "2025-12-31"},
		{OwnerID: other, RenterTaxNumber: "8888888Y", PeriodFrom: "2026-01-01", PeriodTo: "2026-03-31"},
		{OwnerID: owner, RenterTaxNumber: "", PeriodFrom: "2026-01-01", PeriodTo: "2026-03-31"},
	}
	FlagDgiStatements(items, lines)

	require.NotNil(t, items[0].DgiStatement, "same owner, renter (taxpayer number however written) and year")
	assert.Equal(t, newer, items[0].DgiStatement.StatementID)
	assert.Equal(t, int64(150_000), items[0].DgiStatement.AppliedAmount)
	assert.Equal(t, []string{"Q1", "Q2"}, items[0].DgiStatement.ReceiptNumbers)
	assert.Equal(t, 2026, items[0].DgiStatement.FiscalYear)
	assert.Nil(t, items[1].DgiStatement, "another fiscal year")
	assert.Nil(t, items[2].DgiStatement, "another owner")
	assert.Nil(t, items[3].DgiStatement, "a renter without taxpayer number cannot be matched")
}
