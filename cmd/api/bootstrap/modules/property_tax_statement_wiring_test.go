package modules

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	ownerAggregator "maagi/internal/modules/owner/application/services/aggregator"
	taxInterfaces "maagi/internal/modules/tax/application/interfaces"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeReserveReader struct {
	summary financialRepos.OwnerTaxReserveSummary
	legs    []financialRepos.OwnerTaxReservePayment
}

func (f fakeReserveReader) Summary(context.Context, sharedDomain.ID, sharedDomain.ID, time.Time, time.Time) (financialRepos.OwnerTaxReserveSummary, error) {
	return f.summary, nil
}
func (f fakeReserveReader) Payments(context.Context, sharedDomain.ID, sharedDomain.ID, time.Time, time.Time) ([]financialRepos.OwnerTaxReservePayment, error) {
	return f.legs, nil
}

type fakeTaxStatementReader struct {
	allocations []taxInterfaces.OwnerTaxStatementLine
	direct      []taxInterfaces.OwnerTaxStatementLine
	asked       []sharedDomain.ID
}

func (f *fakeTaxStatementReader) AllocationLines(_ context.Context, _, _ sharedDomain.ID, ids []sharedDomain.ID) ([]taxInterfaces.OwnerTaxStatementLine, error) {
	f.asked = ids
	return f.allocations, nil
}
func (f *fakeTaxStatementReader) OwnerDirectLines(context.Context, sharedDomain.ID, sharedDomain.ID, time.Time, time.Time) ([]taxInterfaces.OwnerTaxStatementLine, error) {
	return f.direct, nil
}

// Agency payments come from the reserve legs (amount of the leg, details of the allocation the leg paid), the owner's
// own payments are marked as theirs, and everything is listed oldest first.
func TestPropertyTaxStatementReader_MergesReserveLegsAndOwnerPayments(t *testing.T) {
	alloc := sharedDomain.NewID()
	period := ownerAggregator.Period{
		Start: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, 4, 30, 23, 59, 59, 0, time.UTC),
	}
	tax := &fakeTaxStatementReader{
		allocations: []taxInterfaces.OwnerTaxStatementLine{{
			ID: alloc, InstalmentNumber: 2, InstalmentCount: 4, FiscalYear: 2026, PropertyLabel: "Villa Cocody",
			ReceiptStatus: "verified", ReceiptNumber: "Q-778",
		}},
		direct: []taxInterfaces.OwnerTaxStatementLine{{
			ID: sharedDomain.NewID(), Date: time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC), Amount: 30_000, Currency: "XOF",
			InstalmentNumber: 1, InstalmentCount: 4, FiscalYear: 2026, PropertyLabel: "Villa Cocody", ReceiptStatus: "missing",
		}},
	}
	reader := propertyTaxStatementReader{
		reserve: fakeReserveReader{
			summary: financialRepos.OwnerTaxReserveSummary{Opening: 120_000, SetAside: 50_000, Paid: 90_000, Closing: 80_000, Currency: "XOF"},
			legs: []financialRepos.OwnerTaxReservePayment{{
				LegID: sharedDomain.NewID(), AllocationID: alloc, OccurredAt: time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC), Amount: 90_000, Currency: "XOF",
			}},
		},
		tax: tax,
	}

	section, err := reader.PropertyTaxForPeriod(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), period)
	require.NoError(t, err)
	require.NotNil(t, section)
	assert.Equal(t, []sharedDomain.ID{alloc}, tax.asked, "the legs' sources are the allocations looked up")
	assert.Equal(t, ownerAggregator.PropertyTaxReserve{Opening: 120_000, SetAside: 50_000, Paid: 90_000, Closing: 80_000}, section.Reserve)

	require.Len(t, section.Payments, 2)
	owner, agency := section.Payments[0], section.Payments[1]
	assert.Equal(t, ownerAggregator.PropertyTaxPaidByOwner, owner.PaidBy, "oldest first: the owner's payment of 5 April")
	assert.Equal(t, "05/04/2026", owner.Date)
	assert.Equal(t, int64(30_000), owner.Amount)
	assert.Equal(t, "missing", owner.ReceiptStatus)

	assert.Equal(t, ownerAggregator.PropertyTaxPaidByAgency, agency.PaidBy)
	assert.Equal(t, "10/04/2026", agency.Date)
	assert.Equal(t, int64(90_000), agency.Amount, "what left the reserve")
	assert.Equal(t, 2, agency.InstalmentNumber)
	assert.Equal(t, 4, agency.InstalmentCount)
	assert.Equal(t, "Villa Cocody", agency.PropertyLabel)
	assert.Equal(t, "verified", agency.ReceiptStatus)
	assert.Equal(t, "Q-778", agency.ReceiptNumber)
}

// An owner with nothing in the ledger and no payment gets an empty section, which the aggregator drops.
func TestPropertyTaxStatementReader_NothingToShow(t *testing.T) {
	reader := propertyTaxStatementReader{reserve: fakeReserveReader{}, tax: &fakeTaxStatementReader{}}
	section, err := reader.PropertyTaxForPeriod(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), ownerAggregator.Period{
		Start: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), End: time.Date(2026, 4, 30, 23, 59, 59, 0, time.UTC),
	})
	require.NoError(t, err)
	assert.True(t, section.Empty())
}
