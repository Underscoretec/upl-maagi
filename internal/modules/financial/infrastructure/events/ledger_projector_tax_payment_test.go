package events

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func taxPaymentEvent(amount int64) financialDomain.TransactionCreatedEvent {
	ev := makeEvent(financialDomain.CategoryTaxPayment, amount, "XOF")
	disbursement := sharedDomain.NewID()
	ev.SourceType, ev.SourceID = "disbursement", &disbursement
	ev.Metadata = map[string]interface{}{"desc_agency_payment": "Paiement à la DGI — poste Abidjan Nord"}
	return ev
}

// A tax authority payment with no allocations (P0.4a): cash leaves the client account and the agency bears the
// cost; no owner leg.
func TestLedgerProjector_TaxPayment_WithoutAllocations_CashAndAgencyCost(t *testing.T) {
	p := buildProjector()
	ev := taxPaymentEvent(250_000)

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2)

	cash, cost := entries[0], entries[1]
	assertEntryLeg(t, cash, 0, ev)
	assertEntryLeg(t, cost, 1, ev)
	for _, e := range entries {
		assert.Equal(t, financialDomain.AccountTypeAgency, e.AccountType, "no owner is charged without an allocation")
		assert.Equal(t, financialDomain.LedgerEntryTypeDebit, e.EntryType)
		assert.Equal(t, string(financialDomain.CategoryTaxPayment), e.Category)
		assert.Equal(t, int64(250_000), e.Amount.Amount)
		assert.Equal(t, -int64(250_000), balanceDelta(e), "both agency buckets go down")
		require.NotNil(t, e.SourceID)
		assert.Equal(t, *ev.SourceID, *e.SourceID, "keyed on the disbursement")
	}
	require.NotNil(t, cash.AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketCash, *cash.AgencyBucket)
	assert.Equal(t, "agency_tax_payment", cash.SourceType)
	assert.Equal(t, "Paiement à la DGI — poste Abidjan Nord", cash.Description)
	require.NotNil(t, cost.AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketCommission, *cost.AgencyBucket)
	assert.Equal(t, "agency_tax_payment_cost", cost.SourceType)
}

// The P0.4b seam: the part drawn from owners' reserves has its owner legs posted per allocation, so the
// projector posts only the cash leg for it, and the agency cost for the rest.
func TestLedgerProjector_TaxPayment_FromReserveSplitsTheAgencyCost(t *testing.T) {
	p := buildProjector()

	full := taxPaymentEvent(300_000)
	full.Metadata[metaTaxPaymentFromReserve] = float64(300_000)
	entries := p.deriveLedgerEntries(full)
	require.Len(t, entries, 1, "all from reserves: the cash leg only")
	assert.Equal(t, int64(300_000), entries[0].Amount.Amount)
	assert.Equal(t, financialDomain.AgencyBucketCash, *entries[0].AgencyBucket)

	part := taxPaymentEvent(300_000)
	part.Metadata[metaTaxPaymentFromReserve] = float64(200_000)
	entries = p.deriveLedgerEntries(part)
	require.Len(t, entries, 2)
	assert.Equal(t, int64(300_000), entries[0].Amount.Amount)
	assert.Equal(t, int64(100_000), entries[1].Amount.Amount, "the rest is the agency's cost")

	over := taxPaymentEvent(300_000)
	over.Metadata[metaTaxPaymentFromReserve] = float64(900_000)
	require.Len(t, p.deriveLedgerEntries(over), 1, "a reserve part above the amount is capped")
}

func TestLedgerProjector_TaxPayment_ZeroAmountPostsNothing(t *testing.T) {
	p := buildProjector()
	assert.Nil(t, p.deriveLedgerEntries(taxPaymentEvent(0)))
}

func TestLedgerProjector_TaxPayment_AdvancedPartIsTheAgencysLeg(t *testing.T) {
	p := buildProjector()
	ev := taxPaymentEvent(300_000)
	ev.Metadata[metaTaxPaymentFromReserve] = float64(100_000)
	ev.Metadata[metaTaxPaymentAdvance] = float64(200_000)
	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2)
	adv := entries[1]
	assert.Equal(t, int64(200_000), adv.Amount.Amount)
	assert.Equal(t, financialDomain.AgencyBucketCommission, *adv.AgencyBucket, "the agency's money until rent recovers the advance")
	assert.Equal(t, "agency_tax_payment_advance", adv.SourceType)
	assert.Contains(t, adv.Description, "advanced")
}
