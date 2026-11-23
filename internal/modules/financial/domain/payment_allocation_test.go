package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// AllocatePayment waterfalls a payment across invoices in caller order (the
// order IS the policy — e.g. oldest-first). It builds on ApplySettlement, so
// partial, multi-installment, and multi-invoice settlement all fall out of it,
// and any leftover is returned as credit (overpayment).

func TestAllocatePayment_SettlesOneInvoiceFully(t *testing.T) {
	inv := newIssuedInvoice(t, 200_000)
	pid, tid, by := sharedDomain.NewID(), inv.TenantID, sharedDomain.NewID()

	allocs, credit, err := AllocatePayment(pid, tid, by, money(200_000), []*Invoice{inv}, time.Now().UTC())
	if err != nil {
		t.Fatalf("AllocatePayment: %v", err)
	}
	if len(allocs) != 1 {
		t.Fatalf("allocations = %d, want 1", len(allocs))
	}
	if allocs[0].Amount.Amount != 200_000 || allocs[0].InvoiceID != inv.ID || allocs[0].PaymentID != pid {
		t.Fatalf("alloc = %+v", allocs[0])
	}
	if credit.Amount != 0 {
		t.Fatalf("credit = %d, want 0", credit.Amount)
	}
	if inv.Status != InvoiceStatusPaid {
		t.Fatalf("invoice status = %s, want paid", inv.Status)
	}
}

func TestAllocatePayment_PartialLeavesInvoiceOpen(t *testing.T) {
	inv := newIssuedInvoice(t, 200_000)
	allocs, credit, err := AllocatePayment(sharedDomain.NewID(), inv.TenantID, sharedDomain.NewID(),
		money(120_000), []*Invoice{inv}, time.Now().UTC())
	if err != nil {
		t.Fatalf("AllocatePayment: %v", err)
	}
	if len(allocs) != 1 || allocs[0].Amount.Amount != 120_000 {
		t.Fatalf("allocs = %+v", allocs)
	}
	if credit.Amount != 0 || inv.Status != InvoiceStatusPartial || inv.OutstandingAmount.Amount != 80_000 {
		t.Fatalf("credit=%d status=%s outstanding=%d", credit.Amount, inv.Status, inv.OutstandingAmount.Amount)
	}
}

// One payment settling arrears + current: spans two invoices.
func TestAllocatePayment_SpansMultipleInvoices(t *testing.T) {
	arrears := newIssuedInvoice(t, 100_000)
	current := newIssuedInvoice(t, 200_000)
	// share a tenant for realism
	current.TenantID = arrears.TenantID

	allocs, credit, err := AllocatePayment(sharedDomain.NewID(), arrears.TenantID, sharedDomain.NewID(),
		money(250_000), []*Invoice{arrears, current}, time.Now().UTC())
	if err != nil {
		t.Fatalf("AllocatePayment: %v", err)
	}
	if len(allocs) != 2 {
		t.Fatalf("allocations = %d, want 2", len(allocs))
	}
	if allocs[0].Amount.Amount != 100_000 || allocs[1].Amount.Amount != 150_000 {
		t.Fatalf("allocs = %d/%d, want 100000/150000", allocs[0].Amount.Amount, allocs[1].Amount.Amount)
	}
	if arrears.Status != InvoiceStatusPaid {
		t.Fatalf("arrears status = %s, want paid", arrears.Status)
	}
	if current.Status != InvoiceStatusPartial || current.OutstandingAmount.Amount != 50_000 {
		t.Fatalf("current status=%s outstanding=%d, want partial/50000", current.Status, current.OutstandingAmount.Amount)
	}
	if credit.Amount != 0 {
		t.Fatalf("credit = %d, want 0", credit.Amount)
	}
}

// Overpayment beyond all targets -> leftover is credit.
func TestAllocatePayment_OverpaymentReturnsCredit(t *testing.T) {
	inv := newIssuedInvoice(t, 100_000)
	allocs, credit, err := AllocatePayment(sharedDomain.NewID(), inv.TenantID, sharedDomain.NewID(),
		money(150_000), []*Invoice{inv}, time.Now().UTC())
	if err != nil {
		t.Fatalf("AllocatePayment: %v", err)
	}
	if len(allocs) != 1 || allocs[0].Amount.Amount != 100_000 {
		t.Fatalf("allocs = %+v", allocs)
	}
	if credit.Amount != 50_000 {
		t.Fatalf("credit = %d, want 50000", credit.Amount)
	}
	if inv.Status != InvoiceStatusPaid {
		t.Fatalf("status = %s, want paid", inv.Status)
	}
}

// Multi-installment across two separate payments to the same invoice.
func TestAllocatePayment_MultiInstallmentAcrossPayments(t *testing.T) {
	inv := newIssuedInvoice(t, 200_000)
	tid := inv.TenantID
	now := time.Now().UTC()

	a1, c1, err := AllocatePayment(sharedDomain.NewID(), tid, sharedDomain.NewID(), money(120_000), []*Invoice{inv}, now)
	if err != nil {
		t.Fatalf("payment 1: %v", err)
	}
	if len(a1) != 1 || c1.Amount != 0 || inv.Status != InvoiceStatusPartial {
		t.Fatalf("after payment 1: allocs=%d credit=%d status=%s", len(a1), c1.Amount, inv.Status)
	}

	a2, c2, err := AllocatePayment(sharedDomain.NewID(), tid, sharedDomain.NewID(), money(80_000), []*Invoice{inv}, now)
	if err != nil {
		t.Fatalf("payment 2: %v", err)
	}
	if len(a2) != 1 || c2.Amount != 0 || inv.Status != InvoiceStatusPaid {
		t.Fatalf("after payment 2: allocs=%d credit=%d status=%s", len(a2), c2.Amount, inv.Status)
	}
	if inv.PaidAmount.Amount != 200_000 {
		t.Fatalf("paid = %d, want 200000", inv.PaidAmount.Amount)
	}
}

// An already-paid invoice in the target list is skipped (no zero-amount
// allocation); the payment flows to the next open invoice.
func TestAllocatePayment_SkipsAlreadyPaid(t *testing.T) {
	paid := newIssuedInvoice(t, 100_000)
	if _, err := paid.ApplySettlement(money(100_000), time.Now().UTC(), sharedDomain.NewID()); err != nil {
		t.Fatalf("pre-settle: %v", err)
	}
	open := newIssuedInvoice(t, 200_000)
	open.TenantID = paid.TenantID

	allocs, credit, err := AllocatePayment(sharedDomain.NewID(), paid.TenantID, sharedDomain.NewID(),
		money(200_000), []*Invoice{paid, open}, time.Now().UTC())
	if err != nil {
		t.Fatalf("AllocatePayment: %v", err)
	}
	if len(allocs) != 1 || allocs[0].InvoiceID != open.ID || allocs[0].Amount.Amount != 200_000 {
		t.Fatalf("allocs = %+v (want 1 alloc to the open invoice)", allocs)
	}
	if credit.Amount != 0 || open.Status != InvoiceStatusPaid {
		t.Fatalf("credit=%d openStatus=%s", credit.Amount, open.Status)
	}
}

func TestAllocatePayment_RejectsNonPositive(t *testing.T) {
	inv := newIssuedInvoice(t, 100_000)
	if _, _, err := AllocatePayment(sharedDomain.NewID(), inv.TenantID, sharedDomain.NewID(),
		money(0), []*Invoice{inv}, time.Now().UTC()); err == nil {
		t.Fatal("expected error for non-positive payment, got nil")
	}
}
