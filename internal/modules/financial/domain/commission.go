package domain

import (
	"time"
	"math/big"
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
		LineKindPenalty, LineKindCredit, LineKindTax, LineKindCommission, LineKindRentWithholding:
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

// PaymentSplit is how one amount applied to an invoice divides across its lines.
type PaymentSplit struct {
	Commissionable int64 // rent, prepaid rent, key money: shared with the owner, carries commission
	Deposit        int64 // security deposit
	Other          int64 // fees, charges, taxes and, last, penalties: agency revenue
}

// SplitPayment divides `amount`, applied after `applied` has already been
// applied to the invoice, across its lines in payment order: rent lines first
// (commissionable), then the deposit, then fees and charges, then penalties
// last. A payment that covers the whole invoice gets every line in full, so a
// fully paid invoice splits the same whatever the order; a partial payment
// covers the rent before the agency's charges. Line totals come from the items
// (see CommissionableBase). Negative lines (discounts, credits) reduce the
// fees bucket, and the rent bucket when they exceed it. Anything beyond the
// line total (lines out of step with the total) is shared in proportion to the
// lines, as before rent first.
func (i *Invoice) SplitPayment(amount, applied sharedDomain.Money) PaymentSplit {
	var rent, deposit, penalty, all int64
	for _, item := range i.Items {
		v := item.TotalPrice.Amount
		all += v
		switch {
		case IsCommissionEligibleItem(item), item.Kind == LineKindRentWithholding:
			// The renter's withholding is rent paid without cash: it shrinks the rent the cash covers.
			rent += v
		case item.Kind == LineKindDeposit:
			deposit += v
		case item.Kind == LineKindPenalty:
			penalty += v
		}
	}
	other := all - rent - deposit - penalty
	if other < 0 {
		rent += other
		other = 0
	}
	buckets := []*int64{&rent, &deposit, &other, &penalty}
	for _, b := range buckets {
		if *b < 0 {
			*b = 0
		}
	}

	var split PaymentSplit
	shares := []*int64{&split.Commissionable, &split.Deposit, &split.Other, &split.Other}
	sizes := []int64{rent, deposit, other, penalty}
	skip, left := applied.Amount, amount.Amount
	if skip < 0 {
		skip = 0
	}
	for n, b := range buckets {
		open := *b
		if skip > 0 {
			used := min(skip, open)
			skip -= used
			open -= used
		}
		take := min(left, open)
		*shares[n] += take
		left -= take
	}
	if total := rent + deposit + other + penalty; left > 0 && total > 0 {
		given := int64(0)
		for n, size := range sizes[:3] {
			part := int64(float64(left) * float64(size) / float64(total))
			*shares[n] += part
			given += part
		}
		split.Other += left - given
	} else if left > 0 {
		split.Other += left
	}
	return split
}

// RentCommissionBase returns the rent a commission applies to for `portion`, the rent part of a cash
// amount (see CommissionablePortion). Commission is on the full rent: when the renter withholds part of
// it for the owner's tax (rent_withholding lines), the cash covers the rent net of the withholding, so
// the portion is grossed up by gross rent / net rent. Without withholding it is the portion itself.
func (i *Invoice) RentCommissionBase(portion sharedDomain.Money) sharedDomain.Money {
	if i == nil {
		return portion
	}
	var gross, withheld int64
	for _, item := range i.Items {
		switch {
		case item.Kind == LineKindRentWithholding:
			withheld -= item.TotalPrice.Amount
		case IsCommissionEligibleItem(item):
			gross += item.TotalPrice.Amount
		}
	}
	net := gross - withheld
	if withheld <= 0 || net <= 0 || portion.Amount <= 0 {
		return portion
	}
	if portion.Amount >= net {
		// The whole net rent (or more): the whole gross rent, plus any excess as is.
		return sharedDomain.NewMoneyFromMinorUnits(gross+(portion.Amount-net), portion.Currency)
	}
	// portion × gross / net, rounded half up, in integers (big, so large amounts cannot overflow).
	num := new(big.Int).Mul(big.NewInt(portion.Amount), big.NewInt(gross))
	num.Mul(num, big.NewInt(2)).Add(num, big.NewInt(net))
	base := num.Quo(num, big.NewInt(2*net)).Int64()
	return sharedDomain.NewMoneyFromMinorUnits(base, portion.Currency)
}

// RentWithheld returns the total the renter withholds on the invoice (a positive amount).
func (i *Invoice) RentWithheld() int64 {
	if i == nil {
		return 0
	}
	var w int64
	for _, item := range i.Items {
		if item.Kind == LineKindRentWithholding {
			w -= item.TotalPrice.Amount
		}
	}
	return w
}

// CommissionablePortion returns the commission-eligible share of `amount` (a
// settlement allocation, or a recovered sum) applied after `applied`, rent
// first (see SplitPayment). ok=false when the invoice is non-rental or the
// amount covers no rent line, so the caller skips the owner/agency split (a
// pure deposit/fee invoice posts none). Every commission consumer shares this
// one definition.
func (i *Invoice) CommissionablePortion(amount, applied sharedDomain.Money) (sharedDomain.Money, bool) {
	if i == nil || i.Type != InvoiceTypeRental {
		return sharedDomain.Money{}, false
	}
	portion := i.SplitPayment(amount, applied).Commissionable
	if portion <= 0 {
		return sharedDomain.Money{}, false
	}
	return sharedDomain.NewMoneyFromMinorUnits(portion, amount.Currency), true
}

// DepositPortion returns the deposit share of `amount` applied after `applied`
// (see SplitPayment). ok=false when the amount covers no deposit line. The
// deposit portion of a settlement is credited to the deposit_liability trust
// account (B-collect-2 / Model B 2b).
func (i *Invoice) DepositPortion(amount, applied sharedDomain.Money) (sharedDomain.Money, bool) {
	if i == nil {
		return sharedDomain.Money{}, false
	}
	portion := i.SplitPayment(amount, applied).Deposit
	if portion <= 0 {
		return sharedDomain.Money{}, false
	}
	return sharedDomain.NewMoneyFromMinorUnits(portion, amount.Currency), true
}

// MonthlyRentBilled is the rent this invoice bills per month: its rent lines (commission-eligible lines other
// than key money) divided by the months it covers. The months come from the billing period when the invoice
// has one, else from the rent lines' quantity (a recurring line reads "3 × 150,000"), else one. Fixed and tiered
// commission is prorated against it, so an invoice earns at most the fee times the months it bills, whatever
// the lease's rent is today. ok=false when the invoice bills no rent.
func (i *Invoice) MonthlyRentBilled() (int64, bool) {
	if i == nil {
		return 0, false
	}
	var rent int64
	var quantity float64
	for _, item := range i.Items {
		if item.Kind == LineKindKeyMoney || !IsCommissionEligibleItem(item) || item.TotalPrice.Amount <= 0 {
			continue
		}
		rent += item.TotalPrice.Amount
		quantity += item.Quantity
	}
	if rent <= 0 {
		return 0, false
	}
	months := 0
	if i.PeriodStart != nil && i.PeriodEnd != nil && !i.PeriodEnd.Before(*i.PeriodStart) {
		months = billedMonths(*i.PeriodStart, *i.PeriodEnd)
	} else if quantity >= 1 {
		months = int(quantity + 0.5)
	}
	if months < 1 {
		months = 1
	}
	return rent / int64(months), true
}

// billedMonths counts the months a period from start to end (inclusive) covers, rounded to the nearest whole
// month: 1 Jan–31 Mar is 3, 15 Jan–14 Feb is 1.
func billedMonths(start, end time.Time) int {
	end = end.AddDate(0, 0, 1) // inclusive end
	months := (end.Year()-start.Year())*12 + int(end.Month()) - int(start.Month())
	anchor := start.AddDate(0, months, 0)
	if anchor.After(end) {
		months--
		anchor = start.AddDate(0, months, 0)
	}
	if rest := end.Sub(anchor); rest > 0 && rest >= anchor.AddDate(0, 1, 0).Sub(anchor)/2 {
		months++
	}
	return months
}
