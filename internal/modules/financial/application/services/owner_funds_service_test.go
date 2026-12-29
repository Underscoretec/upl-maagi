package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

type fakeOwnerFundsReader struct {
	summaries []OwnerFundsRawSummary
	lines     []OwnerFundsLine
	gotAsOf   time.Time
	gotOwner  *sharedDomain.ID
}

func (f *fakeOwnerFundsReader) ListOwnerFundsSummaries(_ context.Context, _ sharedDomain.ID, ownerID *sharedDomain.ID, asOf time.Time) ([]OwnerFundsRawSummary, error) {
	f.gotAsOf, f.gotOwner = asOf, ownerID
	return f.summaries, nil
}

func (f *fakeOwnerFundsReader) ListOwnerFundsLines(context.Context, sharedDomain.ID, sharedDomain.ID, time.Time, time.Time) ([]OwnerFundsLine, error) {
	return f.lines, nil
}

func (f *fakeOwnerFundsReader) ListOwnerOpenDisbursements(context.Context, sharedDomain.ID, sharedDomain.ID, time.Time) ([]OwnerFundsOpenDisbursement, error) {
	return []OwnerFundsOpenDisbursement{}, nil
}

func (f *fakeOwnerFundsReader) ListOwnerUnclearedPayments(context.Context, sharedDomain.ID, sharedDomain.ID, time.Time) ([]OwnerFundsUnclearedPayment, error) {
	return []OwnerFundsUnclearedPayment{}, nil
}

// The proposal's worked example (Mrs Aya Koné): brought forward 225,000; collections of 880,000
// gross with 88,000 commission; an expense, an advance recovery and a confirmed disbursement.
func konéSummary() OwnerFundsRawSummary {
	return OwnerFundsRawSummary{
		OwnerID: sharedDomain.NewID().String(), AccountID: sharedDomain.NewID().String(),
		OwnerName: "Aya Koné", Currency: "XOF",
		BroughtForward: 225000, CollectedNet: 792000, Commission: 88000,
		Debits:  185000, // 35,000 expense + 50,000 advance recovered + 100,000 disbursed
		Balance: 832000, InProgress: 150000, NotCleared: 162000,
	}
}

func TestBuildOwnerFundsSummary_FiguresAddUp(t *testing.T) {
	row := BuildOwnerFundsSummary(konéSummary())

	assert.Equal(t, int64(880000), row.Collected)
	assert.Equal(t, int64(273000), row.Deductions)
	assert.Equal(t, row.Balance, row.BroughtForward+row.Collected-row.Deductions+row.Adjustments)
	// Not-cleared money is not in the ledger, so it does not reduce Available.
	assert.Equal(t, int64(682000), row.Available)
	assert.Equal(t, OwnerFundsStatusReady, row.Status)
}

func TestBuildOwnerFundsSummary_AdjustmentsKeepDeductionsPositive(t *testing.T) {
	raw := OwnerFundsRawSummary{BroughtForward: -8481000, Adjustments: 5241000, Balance: -3240000}
	row := BuildOwnerFundsSummary(raw)

	assert.Equal(t, int64(0), row.Deductions)
	assert.Equal(t, int64(5241000), row.Adjustments)
	assert.Equal(t, row.Balance, row.BroughtForward+row.Collected-row.Deductions+row.Adjustments)
	assert.Equal(t, OwnerFundsStatusOwesAgency, row.Status)
}

func TestOwnerFundsStatus(t *testing.T) {
	cases := []struct {
		name                            string
		balance, inProgress, notCleared int64
		want                            string
	}{
		{"money to disburse", 100, 0, 0, OwnerFundsStatusReady},
		{"all of it already in a disbursement", 665, 665, 0, OwnerFundsStatusInProgress},
		{"only a cheque waiting", 0, 0, 378, OwnerFundsStatusWaitingClearance},
		{"expenses exceed collections", -40, 0, 0, OwnerFundsStatusOwesAgency},
		{"nothing", 0, 0, 0, OwnerFundsStatusNothingToPay},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildOwnerFundsSummary(OwnerFundsRawSummary{Balance: tc.balance, InProgress: tc.inProgress, NotCleared: tc.notCleared})
			assert.Equal(t, tc.want, got.Status)
		})
	}
}

func TestOwnerFundsService_ListTotals(t *testing.T) {
	ready := konéSummary()
	owing := OwnerFundsRawSummary{Currency: "XOF", Balance: -40000}
	inFlight := OwnerFundsRawSummary{Currency: "XOF", Balance: 665000, InProgress: 665000}
	svc := NewOwnerFundsService(&fakeOwnerFundsReader{summaries: []OwnerFundsRawSummary{ready, owing, inFlight}})

	list, err := svc.List(context.Background(), sharedDomain.NewID(), nil)
	require.NoError(t, err)

	assert.Len(t, list.Owners, 3)
	assert.Equal(t, int64(682000), list.Totals.Available)
	assert.Equal(t, 1, list.Totals.OwnersReady)
	assert.Equal(t, int64(815000), list.Totals.InProgress)
	assert.Equal(t, 2, list.Totals.OwnersInFlight)
	assert.Equal(t, int64(162000), list.Totals.NotCleared)
	assert.Equal(t, int64(40000), list.Totals.OwedByOwners)
	assert.Equal(t, 1, list.Totals.OwnersOwing)
}

func TestOwnerFundsService_SheetAddsUp(t *testing.T) {
	reader := &fakeOwnerFundsReader{
		summaries: []OwnerFundsRawSummary{konéSummary()},
		lines: []OwnerFundsLine{
			{Category: "rent_income", Amount: 405000, Commission: 45000},
			{Category: "rent_income", Amount: 225000, Commission: 25000},
			{Category: "rent_income", Amount: 162000, Commission: 18000},
			{Category: "owner_advance_recoupment", Amount: -50000},
			{Category: "vendor_payment", Amount: -35000},
			{Category: "owner_period_payout", Amount: -100000},
		},
	}
	svc := NewOwnerFundsService(reader)
	ownerID := sharedDomain.NewID()
	asOf := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)

	sheet, err := svc.Sheet(context.Background(), sharedDomain.NewID(), ownerID, &asOf)
	require.NoError(t, err)

	assert.Equal(t, int64(0), sheet.Unexplained)
	assert.Equal(t, OwnerFundsLineCollection, sheet.Lines[0].Kind)
	assert.Equal(t, int64(450000), sheet.Lines[0].Gross)
	assert.Equal(t, OwnerFundsLineAdvanceRecovery, sheet.Lines[3].Kind)
	assert.Equal(t, OwnerFundsLineExpense, sheet.Lines[4].Kind)
	assert.Equal(t, OwnerFundsLineDisbursement, sheet.Lines[5].Kind)
	require.NotNil(t, reader.gotOwner)
	assert.Equal(t, ownerID, *reader.gotOwner)
	assert.Equal(t, time.Date(2026, 12, 7, 23, 59, 59, 0, time.UTC), reader.gotAsOf, "as-of covers the whole day")
}

func TestOwnerFundsService_SheetUnknownOwner(t *testing.T) {
	svc := NewOwnerFundsService(&fakeOwnerFundsReader{})
	_, err := svc.Sheet(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), nil)
	assert.ErrorIs(t, err, ErrOwnerFundsNotFound)
}

func TestOwnerFundsLineKind_RentPaidFromRenterCreditIsACollection(t *testing.T) {
	assert.Equal(t, OwnerFundsLineCollection, OwnerFundsLineKind("credit_application"))
	assert.Equal(t, OwnerFundsLineAdjustment, OwnerFundsLineKind("manual_adjustment"))
}

// Money set aside for the owner's property tax is part of the balance but cannot be paid out:
// available = balance + deferred − in progress − tax reserved.
func TestBuildOwnerFundsSummary_TaxReservedIsNotAvailable(t *testing.T) {
	raw := konéSummary()
	raw.TaxReserved = 300000
	row := BuildOwnerFundsSummary(raw)

	assert.Equal(t, int64(300000), row.TaxReserved)
	assert.Equal(t, int64(832000), row.Balance, "the balance still includes the reserve")
	assert.Equal(t, int64(682000-300000), row.Available)
	assert.Equal(t, OwnerFundsStatusReady, row.Status)

	// Everything reserved: nothing to pay, and the owner does not owe anything.
	raw.TaxReserved = 832000
	raw.InProgress = 0
	row = BuildOwnerFundsSummary(raw)
	assert.Equal(t, int64(0), row.Available)
	assert.Equal(t, OwnerFundsStatusWaitingClearance, row.Status)
}

func TestBuildOwnerFundsSummary_ReserveAboveBalanceMeansOwesAgency(t *testing.T) {
	row := BuildOwnerFundsSummary(OwnerFundsRawSummary{Currency: "XOF", Balance: 100000, TaxReserved: 150000})
	assert.Equal(t, int64(-50000), row.Available)
	assert.Equal(t, OwnerFundsStatusOwesAgency, row.Status)
}

func TestOwnerFundsTotals_CountsTaxReserveAndOwingOutsideIt(t *testing.T) {
	var tot OwnerFundsTotals
	addOwnerFundsTotals(&tot, BuildOwnerFundsSummary(OwnerFundsRawSummary{Currency: "XOF", Balance: 100000, TaxReserved: 40000}))
	addOwnerFundsTotals(&tot, BuildOwnerFundsSummary(OwnerFundsRawSummary{Currency: "XOF", Balance: 10000, TaxReserved: 30000}))
	assert.Equal(t, int64(70000), tot.TaxReserved)
	assert.Equal(t, 1, tot.OwnersOwing)
	assert.Equal(t, int64(20000), tot.OwedByOwners)
	assert.Equal(t, int64(60000), tot.Available)
}

func TestOwnerFundsLineKind_TaxReserve(t *testing.T) {
	assert.Equal(t, OwnerFundsLineTaxReserve, OwnerFundsLineKind("owner_tax_reserve"))
	assert.Equal(t, OwnerFundsLineTaxReserve, OwnerFundsLineKind("owner_tax_reserve_release"))
	assert.Equal(t, OwnerFundsLineExpense, OwnerFundsLineKind("owner_tax_reserve_payment"), "tax paid from the reserve is paid on the owner's behalf")
}

// The disbursement locked-funds check reads Available, so a reserve reduces what can be paid out.
func TestAvailableForOwner_SubtractsTaxReserve(t *testing.T) {
	raw := konéSummary()
	raw.TaxReserved = 400000
	svc := NewOwnerFundsService(&fakeOwnerFundsReader{summaries: []OwnerFundsRawSummary{raw}})
	got, err := svc.AvailableForOwner(context.Background(), sharedDomain.NewID(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, int64(832000-150000-400000), got.Amount)
}
