package aggregator

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

// fakePropertyTaxReader returns a fixed section (or error) and counts its calls.
type fakePropertyTaxReader struct {
	section *PropertyTaxSection
	err     error
	calls   int
}

func (r *fakePropertyTaxReader) PropertyTaxForPeriod(_ context.Context, _, _ sharedDomain.ID, _ Period) (*PropertyTaxSection, error) {
	r.calls++
	return r.section, r.err
}

func aggregateWithTax(t *testing.T, reader PropertyTaxReader, opts AggregateOptions) *OwnerStatementSnapshot {
	t.Helper()
	f := newAggFixture()
	agg := f.buildAggregatorWithExpenseReader(&fakeExpenseReader{tenantID: f.tenantID, ownerID: f.ownerID})
	if reader != nil {
		setter, ok := agg.(PropertyTaxReaderSetter)
		require.True(t, ok, "the aggregator takes a property tax reader")
		setter.WithPropertyTaxReader(reader)
	}
	period, err := ParsePeriod("2026-04")
	require.NoError(t, err)
	snap, err := agg.Aggregate(context.Background(), f.tenantID, f.ownerID, period, opts)
	require.NoError(t, err)
	return snap
}

func sectionFixture() *PropertyTaxSection {
	return &PropertyTaxSection{
		Currency: "XOF",
		Reserve:  PropertyTaxReserve{Opening: 100_000, SetAside: 50_000, Paid: 90_000, Released: 10_000, Closing: 50_000},
		Payments: []PropertyTaxPayment{
			{Date: "10/04/2026", PaidBy: PropertyTaxPaidByAgency, FiscalYear: 2026, InstalmentNumber: 2, InstalmentCount: 4, Amount: 90_000},
			{Date: "12/04/2026", PaidBy: PropertyTaxPaidByOwner, FiscalYear: 2026, InstalmentNumber: 3, InstalmentCount: 4, Amount: 30_000},
		},
	}
}

// The section reaches the snapshot, and the statement's own figures do not move: the section only reports.
func TestAggregate_PropertyTaxSection_DoesNotMoveTheTotals(t *testing.T) {
	without := aggregateWithTax(t, nil, AggregateOptions{})
	assert.Nil(t, without.PropertyTax)

	reader := &fakePropertyTaxReader{section: sectionFixture()}
	with := aggregateWithTax(t, reader, AggregateOptions{})
	require.NotNil(t, with.PropertyTax)
	assert.Equal(t, 1, reader.calls)
	assert.Equal(t, sectionFixture().Reserve, with.PropertyTax.Reserve)
	assert.Len(t, with.PropertyTax.Payments, 2)

	assert.Equal(t, without.Totals, with.Totals, "totals (and so the balance to remit) are the same with and without the section")
	assert.Equal(t, without.Expenses, with.Expenses, "the payments are not expenses")
}

// The reserve's own arithmetic holds.
func TestPropertyTaxReserve_OpeningPlusMovementsIsClosing(t *testing.T) {
	r := sectionFixture().Reserve
	assert.Equal(t, r.Closing, r.Opening+r.SetAside-r.Paid-r.Released)
}

// An owner with no reserve activity and no payment gets no section; a reserve alone, or a payment alone, is a section.
func TestPropertyTaxSection_EmptyWhenNothingToShow(t *testing.T) {
	assert.True(t, (*PropertyTaxSection)(nil).Empty())
	assert.True(t, (&PropertyTaxSection{Currency: "XOF"}).Empty())
	assert.False(t, (&PropertyTaxSection{Reserve: PropertyTaxReserve{Closing: 1}}).Empty())
	assert.False(t, (&PropertyTaxSection{Payments: []PropertyTaxPayment{{Amount: 1}}}).Empty())

	snap := aggregateWithTax(t, &fakePropertyTaxReader{section: &PropertyTaxSection{Currency: "XOF"}}, AggregateOptions{})
	assert.Nil(t, snap.PropertyTax, "an empty section is dropped")
}

// A failed read leaves the section out and never fails the statement.
func TestAggregate_PropertyTaxSection_ReadErrorIsNotFatal(t *testing.T) {
	snap := aggregateWithTax(t, &fakePropertyTaxReader{err: errors.New("ledger unavailable")}, AggregateOptions{})
	assert.Nil(t, snap.PropertyTax)
}

// A caller that adds up many periods can skip the reads.
func TestAggregate_PropertyTaxSection_SkipOption(t *testing.T) {
	reader := &fakePropertyTaxReader{section: sectionFixture()}
	snap := aggregateWithTax(t, reader, AggregateOptions{SkipPropertyTax: true})
	assert.Nil(t, snap.PropertyTax)
	assert.Equal(t, 0, reader.calls)
}
