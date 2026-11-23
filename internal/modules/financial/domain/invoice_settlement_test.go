package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// newIssuedInvoice builds a draft invoice with a single rent line of `total`
// XOF (exponent 0, so minor units == amount) and issues it (draft -> sent),
// which is the precondition for settlement.
func newIssuedInvoice(t *testing.T, total int64) *Invoice {
	t.Helper()
	inv := NewInvoice(
		sharedDomain.NewID(), // clientID
		sharedDomain.NewID(), // tenantID
		sharedDomain.NewID(), // createdBy
		"Jean Dupont",
		"Loyer",
		time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC),
		"XOF",
		InvoiceTypeRental,
	)
	if err := inv.AddItem("Loyer", 1, sharedDomain.NewMoneyFromMinorUnits(total, "XOF"), 0); err != nil {
		t.Fatalf("AddItem: %v", err)
	}
	if inv.TotalAmount.Amount != total {
		t.Fatalf("setup: total = %d, want %d", inv.TotalAmount.Amount, total)
	}
	if err := inv.Send(time.Now().UTC(), "", sharedDomain.NewID()); err != nil {
		t.Fatalf("Send: %v", err)
	}
	return inv
}

func money(amount int64) sharedDomain.Money {
	return sharedDomain.NewMoneyFromMinorUnits(amount, "XOF")
}

func TestApplySettlement_FullPaymentInOne(t *testing.T) {
	inv := newIssuedInvoice(t, 200_000)
	by := sharedDomain.NewID()

	res, err := inv.ApplySettlement(money(200_000), time.Now().UTC(), by)
	if err != nil {
		t.Fatalf("ApplySettlement: %v", err)
	}
	if res.Applied.Amount != 200_000 || res.Excess.Amount != 0 {
		t.Fatalf("applied=%d excess=%d, want 200000/0", res.Applied.Amount, res.Excess.Amount)
	}
	if inv.Status != InvoiceStatusPaid {
		t.Fatalf("status = %s, want paid", inv.Status)
	}
	if inv.OutstandingAmount.Amount != 0 {
		t.Fatalf("outstanding = %d, want 0", inv.OutstandingAmount.Amount)
	}
}

// The case the operator flagged: an invoice paid in multiple installments.
func TestApplySettlement_MultipleInstallments(t *testing.T) {
	inv := newIssuedInvoice(t, 200_000)
	by := sharedDomain.NewID()
	now := time.Now().UTC()

	// installment 1 of 2
	res1, err := inv.ApplySettlement(money(120_000), now, by)
	if err != nil {
		t.Fatalf("installment 1: %v", err)
	}
	if res1.Applied.Amount != 120_000 || res1.Excess.Amount != 0 {
		t.Fatalf("installment 1 applied=%d excess=%d, want 120000/0", res1.Applied.Amount, res1.Excess.Amount)
	}
	if inv.Status != InvoiceStatusPartial {
		t.Fatalf("after installment 1 status = %s, want partial", inv.Status)
	}
	if inv.OutstandingAmount.Amount != 80_000 {
		t.Fatalf("after installment 1 outstanding = %d, want 80000", inv.OutstandingAmount.Amount)
	}

	// installment 2 of 2 -> settles the invoice
	res2, err := inv.ApplySettlement(money(80_000), now, by)
	if err != nil {
		t.Fatalf("installment 2: %v", err)
	}
	if res2.Applied.Amount != 80_000 || res2.Excess.Amount != 0 {
		t.Fatalf("installment 2 applied=%d excess=%d, want 80000/0", res2.Applied.Amount, res2.Excess.Amount)
	}
	if inv.Status != InvoiceStatusPaid {
		t.Fatalf("after installment 2 status = %s, want paid", inv.Status)
	}
	if inv.PaidAmount.Amount != 200_000 || inv.OutstandingAmount.Amount != 0 {
		t.Fatalf("paid=%d outstanding=%d, want 200000/0", inv.PaidAmount.Amount, inv.OutstandingAmount.Amount)
	}
}

// Three partials, including a second partial that must NOT error on a repeated
// partial->partial transition.
func TestApplySettlement_ThreePartials(t *testing.T) {
	inv := newIssuedInvoice(t, 200_000)
	by := sharedDomain.NewID()
	now := time.Now().UTC()

	for i, amt := range []int64{50_000, 50_000, 100_000} {
		if _, err := inv.ApplySettlement(money(amt), now, by); err != nil {
			t.Fatalf("installment %d (%d): %v", i+1, amt, err)
		}
	}
	if inv.Status != InvoiceStatusPaid {
		t.Fatalf("status = %s, want paid", inv.Status)
	}
	if inv.OutstandingAmount.Amount != 0 {
		t.Fatalf("outstanding = %d, want 0", inv.OutstandingAmount.Amount)
	}
}

// Overpayment: applied is capped at outstanding, the surplus is returned as
// Excess for the caller to route to the renter credit balance. Outstanding
// never goes negative.
func TestApplySettlement_Overpayment(t *testing.T) {
	inv := newIssuedInvoice(t, 200_000)
	by := sharedDomain.NewID()

	res, err := inv.ApplySettlement(money(250_000), time.Now().UTC(), by)
	if err != nil {
		t.Fatalf("ApplySettlement: %v", err)
	}
	if res.Applied.Amount != 200_000 {
		t.Fatalf("applied = %d, want 200000", res.Applied.Amount)
	}
	if res.Excess.Amount != 50_000 {
		t.Fatalf("excess = %d, want 50000", res.Excess.Amount)
	}
	if inv.Status != InvoiceStatusPaid || inv.OutstandingAmount.Amount != 0 {
		t.Fatalf("status=%s outstanding=%d, want paid/0", inv.Status, inv.OutstandingAmount.Amount)
	}
}

func TestApplySettlement_RejectsCancelled(t *testing.T) {
	inv := newIssuedInvoice(t, 200_000)
	if err := inv.Cancel("test", sharedDomain.NewID()); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	if _, err := inv.ApplySettlement(money(100_000), time.Now().UTC(), sharedDomain.NewID()); err == nil {
		t.Fatal("expected error settling a cancelled invoice, got nil")
	}
}

func TestApplySettlement_RejectsDraft(t *testing.T) {
	inv := NewInvoice(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		"Jean", "Loyer", time.Now().UTC(), "XOF", InvoiceTypeRental)
	_ = inv.AddItem("Loyer", 1, money(200_000), 0)
	// not sent -> still draft
	if _, err := inv.ApplySettlement(money(100_000), time.Now().UTC(), sharedDomain.NewID()); err == nil {
		t.Fatal("expected error settling a draft (un-issued) invoice, got nil")
	}
}

func TestApplySettlement_RejectsCurrencyMismatch(t *testing.T) {
	inv := newIssuedInvoice(t, 200_000)
	usd := sharedDomain.NewMoneyFromMinorUnits(100_000, "USD")
	if _, err := inv.ApplySettlement(usd, time.Now().UTC(), sharedDomain.NewID()); err == nil {
		t.Fatal("expected currency-mismatch error, got nil")
	}
}

// Paying an already-settled invoice returns the whole amount as Excess (credit),
// never over-applies.
func TestApplySettlement_AlreadyPaidReturnsExcess(t *testing.T) {
	inv := newIssuedInvoice(t, 200_000)
	by := sharedDomain.NewID()
	if _, err := inv.ApplySettlement(money(200_000), time.Now().UTC(), by); err != nil {
		t.Fatalf("initial settle: %v", err)
	}
	res, err := inv.ApplySettlement(money(30_000), time.Now().UTC(), by)
	if err != nil {
		t.Fatalf("ApplySettlement on paid: %v", err)
	}
	if res.Applied.Amount != 0 || res.Excess.Amount != 30_000 {
		t.Fatalf("applied=%d excess=%d, want 0/30000", res.Applied.Amount, res.Excess.Amount)
	}
	if inv.PaidAmount.Amount != 200_000 {
		t.Fatalf("paid = %d, want 200000 (no over-apply)", inv.PaidAmount.Amount)
	}
}
