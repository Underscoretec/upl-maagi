package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func withholdingTestInput(lines []RentWithholdingLine) GenerateRecurringInvoiceInput {
	return GenerateRecurringInvoiceInput{
		TenantID: sharedDomain.NewID(), By: sharedDomain.NewID(), LeaseID: sharedDomain.NewID(), ClientID: sharedDomain.NewID(),
		ClientName: "Acme SARL", Currency: "XOF", Country: "CI", LeaseType: "commercial",
		MonthlyRent: sharedDomain.NewMoneyFromMinorUnits(500_000, "XOF"), MonthsInPeriod: 3,
		PeriodStart: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), PeriodEnd: time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC),
		DueDate: time.Now().AddDate(0, 0, 10), Withholding: lines,
	}
}

func TestBuildRecurringInvoice_RentWithholdingLine(t *testing.T) {
	inv, err := buildRecurringInvoice(withholdingTestInput([]RentWithholdingLine{{RateBps: 1500, ShareBps: 10000, Description: "Acompte IRL retenu à la source (15 %)"}}))
	require.NoError(t, err)
	require.Len(t, inv.Items, 2)
	w := inv.Items[1]
	assert.Equal(t, domain.LineKindRentWithholding, w.Kind)
	assert.Equal(t, int64(-225_000), w.TotalPrice.Amount, "15% of the quarter's rent (3 × 500,000)")
	assert.Equal(t, "Acompte IRL retenu à la source (15 %)", w.Description)
	assert.Equal(t, int64(1_275_000), inv.TotalAmount.Amount, "the renter owes the net")

	// Commission is on the full rent: paying the whole net, 10% gives 150,000, and the owner gets the rest.
	portion, ok := inv.CommissionablePortion(inv.TotalAmount, sharedDomain.NewMoneyFromMinorUnits(0, "XOF"))
	require.True(t, ok)
	assert.Equal(t, int64(1_275_000), portion.Amount)
	comm := resolveRentCommission(context.Background(), inv.TenantID, inv, portion, 10, time.Now(), nil, nil, nil)
	assert.Equal(t, int64(150_000), comm.Amount.Amount)
	assert.InDelta(t, 10.0, comm.EffectiveRate, 0.001)
}

func TestBuildRecurringInvoice_NoWithholding(t *testing.T) {
	inv, err := buildRecurringInvoice(withholdingTestInput(nil))
	require.NoError(t, err)
	require.Len(t, inv.Items, 1)
	assert.Equal(t, int64(1_500_000), inv.TotalAmount.Amount)
}

func TestWithholdingAmount_RoundsHalfUp(t *testing.T) {
	assert.Equal(t, int64(60_000), withholdingAmount(500_000, 10000, 1200))
	assert.Equal(t, int64(18), withholdingAmount(125, 10000, 1460), "18.25 rounds to 18")
	assert.Equal(t, int64(19), withholdingAmount(130, 10000, 1450), "18.85 rounds to 19")
	assert.Equal(t, int64(30_000), withholdingAmount(500_000, 5000, 1200), "a half share")
}

type failingWithholding struct{}

func (failingWithholding) RentWithholdingLines(context.Context, sharedDomain.ID, sharedDomain.ID, time.Time) ([]RentWithholdingLine, error) {
	return nil, errors.New("rate unknown")
}

func TestGenerate_WithholdingErrorStopsTheInvoice(t *testing.T) {
	g := (&RecurringInvoiceGenerator{}).WithRentWithholding(failingWithholding{})
	_, err := g.generateOnTx(context.Background(), withholdingTestInput(nil))
	assert.ErrorContains(t, err, "rate unknown")
}

func TestLeaseAvisData_WithholdingIsADeductionNotACharge(t *testing.T) {
	inv, err := buildRecurringInvoice(withholdingTestInput([]RentWithholdingLine{{RateBps: 1500, ShareBps: 10000, Description: "Acompte IRL retenu à la source (15 %)"}}))
	require.NoError(t, err)
	_, data, ok := (&InvoiceService{}).leaseAvisData(inv)
	require.True(t, ok)
	assert.Equal(t, int64(1_500_000), data["currentRent"])
	assert.Equal(t, int64(0), data["currentCharges"], "the withholding is not mixed into the charges")
	assert.Equal(t, int64(225_000), data["currentWithholding"])
	assert.Equal(t, "Acompte IRL retenu à la source (15 %)", data["withholdingLabel"])
}
