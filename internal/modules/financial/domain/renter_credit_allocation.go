package domain

import (
	"sort"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// CreditApplication is one invoice's share of an applied renter credit — how
// much of a renter's standing credit settles a given open invoice. It is the
// output of AllocateFromCredit; the caller posts a CategoryCreditApplication
// ledger entry + a negative renter_credit_entries movement for each.
type CreditApplication struct {
	InvoiceID sharedDomain.ID
	Amount    sharedDomain.Money
}

// AllocateFromCredit distributes a renter's `available` standing credit across
// their OPEN invoices (renter-credit lifecycle, decision #3):
//
//   - FIFO oldest-first (by period start, falling back to issue date), with
//   - penalties LAST (a penalty invoice is only paid from credit once every
//     non-penalty invoice is settled) — matching the flexible-payment policy.
//
// Only invoices with OutstandingAmount > 0 are considered. Each invoice consumes
// min(remaining credit, its outstanding). Returns the per-invoice applications
// (in application order) and the remaining, unconsumed credit (carried forward).
// Pure function — no I/O; the caller owns persistence + ledger posting.
func AllocateFromCredit(open []*Invoice, available sharedDomain.Money) (apps []CreditApplication, remaining sharedDomain.Money) {
	remaining = available
	if remaining.Amount <= 0 {
		return nil, remaining
	}

	payable := make([]*Invoice, 0, len(open))
	for _, inv := range open {
		if inv == nil {
			continue
		}
		if inv.OutstandingAmount.Amount <= 0 {
			continue
		}
		// Defensive: only settle same-currency invoices from this credit.
		if inv.OutstandingAmount.Currency != "" && remaining.Currency != "" &&
			inv.OutstandingAmount.Currency != remaining.Currency {
			continue
		}
		payable = append(payable, inv)
	}

	sort.SliceStable(payable, func(a, b int) bool {
		ia, ib := payable[a], payable[b]
		pa, pb := isPenaltyInvoice(ia), isPenaltyInvoice(ib)
		if pa != pb {
			return !pa // non-penalty before penalty
		}
		return creditOrderDate(ia).Before(creditOrderDate(ib)) // oldest first
	})

	for _, inv := range payable {
		if remaining.Amount <= 0 {
			break
		}
		applied := inv.OutstandingAmount.Amount
		if applied > remaining.Amount {
			applied = remaining.Amount
		}
		apps = append(apps, CreditApplication{
			InvoiceID: inv.GetID(),
			Amount:    sharedDomain.Money{Amount: applied, Currency: remaining.Currency},
		})
		remaining.Amount -= applied
	}
	return apps, remaining
}

// isPenaltyInvoice reports whether an invoice is a penalty (paid from credit
// LAST). Checks the billing role and the invoice type so either classification
// is honoured.
func isPenaltyInvoice(i *Invoice) bool {
	return i.BillingRole == BillingRolePenalty || i.Type == InvoiceTypePenalty
}

// creditOrderDate is the FIFO sort key — the invoice's covered period start when
// known, else its issue date.
func creditOrderDate(i *Invoice) time.Time {
	if i.PeriodStart != nil {
		return *i.PeriodStart
	}
	return i.IssueDate
}
