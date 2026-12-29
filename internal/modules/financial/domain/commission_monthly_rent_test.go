package domain

import (
	"testing"
	"time"
)

func TestMonthlyRentBilled(t *testing.T) {
	d := func(y int, m time.Month, day int) *time.Time { v := time.Date(y, m, day, 0, 0, 0, 0, time.UTC); return &v }

	quarter := rentalInvoiceWith(item(LineKindRent, "", 1_500_000), item(LineKindFee, "fee", 25_000))
	quarter.PeriodStart, quarter.PeriodEnd = d(2026, 1, 1), d(2026, 3, 31)
	if got, ok := quarter.MonthlyRentBilled(); !ok || got != 500_000 {
		t.Fatalf("quarterly invoice: got %d %v, want 500000 (fees left out)", got, ok)
	}

	shifted := rentalInvoiceWith(item(LineKindRent, "", 300_000))
	shifted.PeriodStart, shifted.PeriodEnd = d(2026, 1, 15), d(2026, 2, 14)
	if got, _ := shifted.MonthlyRentBilled(); got != 300_000 {
		t.Fatalf("15 Jan to 14 Feb is one month: got %d", got)
	}

	byQuantity := rentalInvoiceWith(InvoiceItem{Kind: LineKindRent, Quantity: 3, TotalPrice: xofMoney(450_000)})
	if got, _ := byQuantity.MonthlyRentBilled(); got != 150_000 {
		t.Fatalf("no period, 3 months on the line: got %d, want 150000", got)
	}

	first := rentalInvoiceWith(item(LineKindKeyMoney, "", 1_000_000), item(LineKindPrepaidRent, "", 200_000), item(LineKindDeposit, "", 400_000))
	if got, _ := first.MonthlyRentBilled(); got != 200_000 {
		t.Fatalf("key money and deposit left out: got %d, want 200000", got)
	}

	if _, ok := rentalInvoiceWith(item(LineKindDeposit, "", 400_000)).MonthlyRentBilled(); ok {
		t.Fatal("an invoice without rent bills no monthly rent")
	}
}
