package domain

import (
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

func xofMoney(amount int64) sharedDomain.Money { return sharedDomain.NewMoneyFromMinorUnits(amount, "XOF") }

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
		wantOK   bool
		wantPart int64
	}{
		{"rent only — full amount", rentalInvoiceWith(item(LineKindRent, "", 100_000)), 100_000, true, 100_000},
		{"rent + deposit — scaled to rent share", rentalInvoiceWith(item(LineKindRent, "", 100_000), item(LineKindDeposit, "", 100_000)), 60_000, true, 30_000},
		{"deposit only — no commissionable portion", rentalInvoiceWith(item(LineKindDeposit, "", 200_000)), 200_000, false, 0},
		{"rent + penalty — penalty excluded", rentalInvoiceWith(item(LineKindRent, "", 300_000), item(LineKindPenalty, "", 100_000)), 400_000, true, 300_000},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := c.inv.CommissionablePortion(xofMoney(c.amount))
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
	if _, ok := nonRental.CommissionablePortion(xofMoney(100_000)); ok {
		t.Error("non-rental invoice must not be commissionable")
	}
}
