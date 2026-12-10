package domain

import (
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

func xofMoney(amount int64) sharedDomain.Money {
	return sharedDomain.NewMoneyFromMinorUnits(amount, "XOF")
}

func rentalInvoiceWith(items ...InvoiceItem) *Invoice {
	return &Invoice{Type: InvoiceTypeRental, Currency: "XOF", Items: items}
}

func item(kind LineKind, category string, total int64) InvoiceItem {
	return InvoiceItem{Kind: kind, Category: category, TotalPrice: xofMoney(total)}
}

func TestIsCommissionEligibleLineKind(t *testing.T) {
	eligible := []LineKind{LineKindRent, LineKindPrepaidRent, LineKindKeyMoney}
	for _, k := range eligible {
		if !IsCommissionEligibleLineKind(k) {
			t.Errorf("%q should be commission-eligible", k)
		}
	}
	for _, k := range []LineKind{LineKindDeposit, LineKindFee, LineKindDiscount, LineKindPenalty, LineKindCredit, LineKindTax, LineKindCommission} {
		if IsCommissionEligibleLineKind(k) {
			t.Errorf("%q must NOT be commission-eligible", k)
		}
	}
}

func TestIsCommissionEligibleItem_CategoryFallback(t *testing.T) {
	// No Kind set → fall back to category heuristic.
	if !IsCommissionEligibleItem(item("", "Loyer mensuel", 100)) {
		t.Error("blank-kind rent-category item should be eligible")
	}
	if IsCommissionEligibleItem(item("", "Caution / deposit", 100)) {
		t.Error("blank-kind deposit-category item must be excluded")
	}
	if IsCommissionEligibleItem(item("", "Service fee", 100)) {
		t.Error("blank-kind fee-category item must be excluded")
	}
	// Explicit Kind wins over category.
	if IsCommissionEligibleItem(item(LineKindDeposit, "looks like rent", 100)) {
		t.Error("explicit deposit kind must be excluded regardless of category")
	}
}

func TestCommissionablePortion(t *testing.T) {
	cases := []struct {
		name     string
		inv      *Invoice
		amount   int64
		applied  int64
		wantOK   bool
		wantPart int64
	}{
		{"rent only — full amount", rentalInvoiceWith(item(LineKindRent, "", 100_000)), 100_000, 0, true, 100_000},
		{"rent + deposit — rent first", rentalInvoiceWith(item(LineKindRent, "", 100_000), item(LineKindDeposit, "", 100_000)), 60_000, 0, true, 60_000},
		{"rent + deposit — rent already paid", rentalInvoiceWith(item(LineKindRent, "", 100_000), item(LineKindDeposit, "", 100_000)), 60_000, 100_000, false, 0},
		{"rent + deposit — payment crosses into the deposit", rentalInvoiceWith(item(LineKindRent, "", 100_000), item(LineKindDeposit, "", 100_000)), 60_000, 70_000, true, 30_000},
		{"deposit only — no commissionable portion", rentalInvoiceWith(item(LineKindDeposit, "", 200_000)), 200_000, 0, false, 0},
		{"rent + penalty — penalty excluded", rentalInvoiceWith(item(LineKindRent, "", 300_000), item(LineKindPenalty, "", 100_000)), 400_000, 0, true, 300_000},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := c.inv.CommissionablePortion(xofMoney(c.amount), xofMoney(c.applied))
			if ok != c.wantOK {
				t.Fatalf("ok = %v, want %v", ok, c.wantOK)
			}
			if ok && got.Amount != c.wantPart {
				t.Errorf("portion = %d, want %d", got.Amount, c.wantPart)
			}
		})
	}

	// Non-rental invoice → never commissionable.
	nonRental := &Invoice{Type: InvoiceTypeMaintenance, Currency: "XOF", Items: []InvoiceItem{item(LineKindRent, "", 100_000)}}
	if _, ok := nonRental.CommissionablePortion(xofMoney(100_000), xofMoney(0)); ok {
		t.Error("non-rental invoice must not be commissionable")
	}
}

func TestSplitPayment_RentFirstThenDepositThenFeesThenPenalties(t *testing.T) {
	// Rent 450,000 + charges 45,000: a 450,000 payment covers the rent only, the
	// charges stay open (the renter pays rent, not the agency's charges).
	monthly := rentalInvoiceWith(item(LineKindRent, "", 450_000), item(LineKindFee, "", 45_000))
	if got := monthly.SplitPayment(xofMoney(450_000), xofMoney(0)); got != (PaymentSplit{Commissionable: 450_000}) {
		t.Errorf("rent-only payment = %+v, want all rent", got)
	}
	// The next 45,000 settles the charges.
	if got := monthly.SplitPayment(xofMoney(45_000), xofMoney(450_000)); got != (PaymentSplit{Other: 45_000}) {
		t.Errorf("second payment = %+v, want the charges", got)
	}
	// Paid in full at once: every line in full.
	if got := monthly.SplitPayment(xofMoney(495_000), xofMoney(0)); got != (PaymentSplit{Commissionable: 450_000, Other: 45_000}) {
		t.Errorf("full payment = %+v", got)
	}

	// First invoice: prepaid rent, deposit, fee, then a penalty last.
	first := rentalInvoiceWith(
		item(LineKindPenalty, "", 5_000),
		item(LineKindFee, "", 20_000),
		item(LineKindDeposit, "", 100_000),
		item(LineKindPrepaidRent, "", 200_000),
	)
	if got := first.SplitPayment(xofMoney(310_000), xofMoney(0)); got != (PaymentSplit{Commissionable: 200_000, Deposit: 100_000, Other: 10_000}) {
		t.Errorf("first invoice partial = %+v", got)
	}
	if got := first.SplitPayment(xofMoney(15_000), xofMoney(310_000)); got != (PaymentSplit{Other: 15_000}) {
		t.Errorf("first invoice rest = %+v (fees then penalty)", got)
	}

	// A discount reduces the fees, then the rent.
	discounted := rentalInvoiceWith(item(LineKindRent, "", 100_000), item(LineKindFee, "", 10_000), item(LineKindDiscount, "", -30_000))
	if got := discounted.SplitPayment(xofMoney(80_000), xofMoney(0)); got != (PaymentSplit{Commissionable: 80_000}) {
		t.Errorf("discounted = %+v, want rent 80,000", got)
	}

	// More than the lines (lines out of step with the total): the excess is
	// shared in proportion to the lines (5,000 × 450/495 = 4,545 rent).
	if got := monthly.SplitPayment(xofMoney(500_000), xofMoney(0)); got != (PaymentSplit{Commissionable: 454_545, Other: 45_455}) {
		t.Errorf("excess = %+v", got)
	}
}

func TestDepositPortion_AfterRent(t *testing.T) {
	inv := rentalInvoiceWith(item(LineKindRent, "", 100_000), item(LineKindDeposit, "", 100_000))
	if _, ok := inv.DepositPortion(xofMoney(80_000), xofMoney(0)); ok {
		t.Error("a payment within the rent must not reach the deposit")
	}
	if got, ok := inv.DepositPortion(xofMoney(80_000), xofMoney(50_000)); !ok || got.Amount != 30_000 {
		t.Errorf("deposit = %v %v, want 30,000", got.Amount, ok)
	}
}
