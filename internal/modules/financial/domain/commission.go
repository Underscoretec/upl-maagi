package domain

import (
	"strings"

	sharedDomain "maagi/internal/shared/domain"
)

// Commission scoping — the single source of truth for WHAT agency commission
// applies to (Model B §Commission scoping / Phase 2c). Historically three paths
// computed this differently: the invoice ledger split scoped to the rent
// portion, the owner statement commissioned the FULL recovered amount, and the
// commission_eligible flag was declared but never consulted. These helpers
// unify them so the invoice ledger, the schedule path, and the owner statement
// agree leg-for-leg.

// IsCommissionEligibleLineKind reports whether a line of this kind is subject to
// agency commission. Rent, prepaid rent, and key money (pas-de-porte) are
// commissionable; deposits, penalties, fees, taxes, discounts, credits, and
// commission lines are not. (Key money carries its own commission — commission
// pas-de-porte — at a rate that may differ from the rent rate; the commissionable
// base here applies the management rate, and any per-kind rate override is a
// separate refinement — see the KCRA premier-paiement commission-validation note.)
func IsCommissionEligibleLineKind(k LineKind) bool {
	switch k {
	case LineKindRent, LineKindPrepaidRent, LineKindKeyMoney:
		return true
	default:
		return false
	}
}

// IsCommissionEligibleItem reports whether an invoice line item is subject to
// agency commission. It consults the line Kind when set; for a line with no
// Kind (the go-forward CreateInvoiceRequest path does not populate it) it falls
// back to the conservative category heuristic — a "deposit"/"fee" category is
// excluded, everything else is treated as commissionable rent. This preserves
// the behaviour of the former invoice-ledger isRentLine exactly.
func IsCommissionEligibleItem(item InvoiceItem) bool {
	switch item.Kind {
	case LineKindRent, LineKindPrepaidRent, LineKindKeyMoney:
		return true
	case LineKindDeposit, LineKindFee, LineKindDiscount,
		LineKindPenalty, LineKindCredit, LineKindTax, LineKindCommission:
		return false
	}
	cat := strings.ToLower(item.Category)
	if strings.Contains(cat, "deposit") || strings.Contains(cat, "fee") {
		return false
	}
	return true
}

// CommissionableBase returns the total of an invoice's commission-eligible line
// items and the all-line total (both minor units). Line totals are summed from
// the items directly (not invoice.TotalAmount) so the split is correct even if
// the caller did not keep TotalAmount in step with the lines.
func (i *Invoice) CommissionableBase() (commissionable int64, allTotal int64) {
	for _, item := range i.Items {
		allTotal += item.TotalPrice.Amount
		if IsCommissionEligibleItem(item) {
			commissionable += item.TotalPrice.Amount
		}
	}
	return commissionable, allTotal
}

// CommissionablePortion returns the commission-eligible share of an amount
// (a settlement allocation, or a recovered sum): amount scaled by
// (commissionable line total ÷ all-line total). ok=false when the invoice is
// non-rental or carries no commissionable lines, so the caller skips the
// owner/agency split (a pure deposit/fee invoice posts none). Generalises the
// former rentCommissionablePortion so every commission consumer shares one
// definition. Uses the same truncating float→int64 cast as the commission math.
func (i *Invoice) CommissionablePortion(amount sharedDomain.Money) (sharedDomain.Money, bool) {
	if i == nil || i.Type != InvoiceTypeRental {
		return sharedDomain.Money{}, false
	}
	commissionable, allTotal := i.CommissionableBase()
	if commissionable <= 0 || allTotal <= 0 {
		return sharedDomain.Money{}, false
	}
	if commissionable >= allTotal {
		return amount, true // rent-only (or rounding) — the whole amount is commissionable
	}
	portion := int64(float64(amount.Amount) * float64(commissionable) / float64(allTotal))
	if portion <= 0 {
		return sharedDomain.Money{}, false
	}
	return sharedDomain.NewMoneyFromMinorUnits(portion, amount.Currency), true
}

// DepositPortion returns the agency-held-deposit share of an amount: amount
// scaled by the explicit deposit-kind line total ÷ all-line total. ok=false
// when the invoice has no deposit line. The deposit portion of a settlement is
// credited to the deposit_liability trust account (B-collect-2 / Model B 2b).
func (i *Invoice) DepositPortion(amount sharedDomain.Money) (sharedDomain.Money, bool) {
	if i == nil {
		return sharedDomain.Money{}, false
	}
	var depositTotal, allTotal int64
	for _, item := range i.Items {
		allTotal += item.TotalPrice.Amount
		if item.Kind == LineKindDeposit {
			depositTotal += item.TotalPrice.Amount
		}
	}
	if depositTotal <= 0 || allTotal <= 0 {
		return sharedDomain.Money{}, false
	}
	if depositTotal >= allTotal {
		return amount, true
	}
	portion := int64(float64(amount.Amount) * float64(depositTotal) / float64(allTotal))
	if portion <= 0 {
		return sharedDomain.Money{}, false
	}
	return sharedDomain.NewMoneyFromMinorUnits(portion, amount.Currency), true
}
