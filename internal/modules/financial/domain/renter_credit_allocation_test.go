package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func creditXOF(a int64) sharedDomain.Money { return sharedDomain.Money{Amount: a, Currency: "XOF"} }

func creditTestInvoice(outstanding int64, role BillingRole, typ InvoiceType, periodStart string) *Invoice {
	inv := &Invoice{
		AggregateRoot:     sharedDomain.NewAggregateRoot(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()),
		Type:              typ,
		BillingRole:       role,
		Currency:          "XOF",
		OutstandingAmount: sharedDomain.Money{Amount: outstanding, Currency: "XOF"},
	}
	if periodStart != "" {
		t, _ := time.Parse("2006-01-02", periodStart)
		inv.PeriodStart = &t
		inv.IssueDate = t
	}
	return inv
}

func TestAllocateFromCredit_FIFO_PenaltyLast(t *testing.T) {
	mar := creditTestInvoice(100_000, BillingRoleRecurring, InvoiceTypeRental, "2026-03-01")
	jan := creditTestInvoice(100_000, BillingRoleRecurring, InvoiceTypeRental, "2026-01-01")
	pen := creditTestInvoice(50_000, BillingRolePenalty, InvoiceTypeRental, "2026-02-01")
	feb := creditTestInvoice(100_000, BillingRoleRecurring, InvoiceTypeRental, "2026-02-01")

	// 260,000 credit over 350,000 open: Jan(100) → Feb(100) → Mar(60 partial); penalty NEVER (non-penalties first, credit exhausted).
	apps, remaining := AllocateFromCredit([]*Invoice{mar, pen, jan, feb}, creditXOF(260_000))
	if remaining.Amount != 0 {
		t.Fatalf("remaining = %d, want 0", remaining.Amount)
	}
	wantOrder := []struct {
		inv *Invoice
		amt int64
	}{{jan, 100_000}, {feb, 100_000}, {mar, 60_000}}
	if len(apps) != len(wantOrder) {
		t.Fatalf("got %d applications, want %d: %+v", len(apps), len(wantOrder), apps)
	}
	for i, w := range wantOrder {
		if apps[i].InvoiceID != w.inv.GetID() {
			t.Errorf("app[%d] invoice mismatch (FIFO/penalty-last order wrong)", i)
		}
		if apps[i].Amount.Amount != w.amt {
			t.Errorf("app[%d] amount = %d, want %d", i, apps[i].Amount.Amount, w.amt)
		}
	}
}

func TestAllocateFromCredit_PenaltyPaidOnlyAfterOthers(t *testing.T) {
	pen := creditTestInvoice(50_000, BillingRolePenalty, InvoiceTypeRental, "2026-01-01")
	jan := creditTestInvoice(100_000, BillingRoleRecurring, InvoiceTypeRental, "2026-01-15")

	// 200,000 covers both; penalty must be LAST despite its older date.
	apps, remaining := AllocateFromCredit([]*Invoice{pen, jan}, creditXOF(200_000))
	if len(apps) != 2 || apps[0].InvoiceID != jan.GetID() || apps[1].InvoiceID != pen.GetID() {
		t.Fatalf("penalty must be paid last; got order %+v", apps)
	}
	if remaining.Amount != 50_000 { // 200k - 100k - 50k
		t.Fatalf("remaining = %d, want 50000", remaining.Amount)
	}
}

func TestAllocateFromCredit_SkipsSettledAndZeroCredit(t *testing.T) {
	settled := creditTestInvoice(0, BillingRoleRecurring, InvoiceTypeRental, "2026-01-01")
	open := creditTestInvoice(100_000, BillingRoleRecurring, InvoiceTypeRental, "2026-02-01")

	apps, remaining := AllocateFromCredit([]*Invoice{settled, open}, creditXOF(70_000))
	if len(apps) != 1 || apps[0].InvoiceID != open.GetID() || apps[0].Amount.Amount != 70_000 {
		t.Fatalf("should apply only to the open invoice: %+v", apps)
	}
	if remaining.Amount != 0 {
		t.Fatalf("remaining = %d, want 0", remaining.Amount)
	}
	// Zero credit → no applications.
	if apps2, rem2 := AllocateFromCredit([]*Invoice{open}, creditXOF(0)); len(apps2) != 0 || rem2.Amount != 0 {
		t.Fatalf("zero credit must produce no applications")
	}
}
