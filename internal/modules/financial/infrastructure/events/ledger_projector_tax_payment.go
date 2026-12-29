package events

import (
	"fmt"

	financialDomain "maagi/internal/modules/financial/domain"
	"maagi/internal/shared/domain"
)

// ledger_projector_tax_payment.go — property tax redesign P0.4a (docs/proposals/owner/tax/
// property-tax-management-redesign.md, "P0.4 design: paying the tax from the reserve", ledger postings).
//
// A Payment Center payment to the tax authority, once sent (mark_deposited), writes one transaction of category
// tax_payment. Before P0.4a the projector skipped the category, so the money left the bank with no ledger leg.

// Metadata key the disbursement writes on a tax_payment transaction: the part of the amount drawn from owners'
// tax reserves (minor units). The owner legs of that part are posted per allocation by
// OwnerTaxReserveService.PayFromReserve (P0.4b); the projector only posts the agency side.
const metaTaxPaymentFromReserve = "from_reserve_amount"

// Metadata key of the part the agency advanced for owners' shortfalls (P0.4c). It is the part not drawn from a
// reserve, posted on the same agency leg: the agency's money until rent recovers each owner's advance.
const metaTaxPaymentAdvance = "advance_amount"

// Source types of the agency legs of a tax payment, keyed on the disbursement.
const (
	sourceTypeAgencyTaxPayment     = "agency_tax_payment"
	sourceTypeAgencyTaxPaymentCost = "agency_tax_payment_cost"
	// The advanced part (P0.4c).
	sourceTypeAgencyTaxPaymentAdvance = "agency_tax_payment_advance"
)

// deriveTaxPayment handles CategoryTaxPayment.
//
//	Leg 0 (debit) — agency cash        : the transfer leaves the client account (−X)
//	Leg 1 (debit) — agency commission  : the part not drawn from owners' reserves (−(X − R)), the agency's cost
//
// R is from_reserve_amount (0 until P0.4b sends allocations). The reserve part is the owners' money: each owner
// leg (owner_tax_reserve_payment, posted per allocation) lowers that owner's reserve and balance, and the cash
// leg here matches their sum. A payment without allocations, or the part of one not covered by a reserve, is
// charged to no owner: nothing is charged to an owner before a payment is allocated to their instalment
// (decision of 2026-12-19). It is posted as the agency's own expense, exactly as a vendor payment the agency
// bears nets out (agency commission −X at accrual, agency cash −X at payment). Posting the cash leg alone
// would leave client cash short with nothing owed against it; charging an owner would guess whose tax it is.
// An agency advance for owners' shortfalls (P0.4c, advance_amount) is that same leg: the agency paid it from its own
// money, and each owner's advance is recovered from later rent (owner −, agency commission +), as for any advance
// paid from the agency's funds. Only its description and source change.
func (p *LedgerProjector) deriveTaxPayment(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	zero := domain.NewMoneyFromMinorUnits(0, t.Amount.Currency)
	total := t.Amount.Amount
	if total <= 0 {
		return nil
	}
	fromReserve := metaMinorUnits(t.Metadata, metaTaxPaymentFromReserve)
	if fromReserve < 0 {
		fromReserve = 0
	}
	if fromReserve > total {
		fromReserve = total
	}

	source := t.TransactionID
	if t.SourceID != nil && !t.SourceID.IsEmpty() {
		source = *t.SourceID // the disbursement
	}
	descCash := metaStringOrFallback(t.Metadata, "desc_agency_payment", t.Description)

	cash := p.newEntry(t, 0, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeDebit,
		string(financialDomain.CategoryTaxPayment), descCash, t.Amount, zero, now)
	stampAgencyBucket(cash, financialDomain.AgencyBucketCash)
	cash.WithSource(sourceTypeAgencyTaxPayment, source)
	legs := []*financialDomain.LedgerEntry{cash}

	if cost := total - fromReserve; cost > 0 {
		desc, src := fmt.Sprintf("Tax paid, not drawn from an owner's tax reserve — %s", t.Description), sourceTypeAgencyTaxPaymentCost
		if metaMinorUnits(t.Metadata, metaTaxPaymentAdvance) > 0 {
			desc, src = fmt.Sprintf("Tax advanced for owners beyond their tax reserve — %s", t.Description), sourceTypeAgencyTaxPaymentAdvance
		}
		leg := p.newEntry(t, 1, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeDebit,
			string(financialDomain.CategoryTaxPayment), desc,
			domain.NewMoneyFromMinorUnits(cost, t.Amount.Currency), zero, now)
		stampAgencyBucket(leg, financialDomain.AgencyBucketCommission)
		leg.WithSource(src, source)
		legs = append(legs, leg)
	}
	return legs
}
