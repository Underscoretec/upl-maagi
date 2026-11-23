package services

import (
	"strings"
	"testing"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func TestComposeFirstInvoiceLines_CustomFeesAndDiscounts(t *testing.T) {
	inv, err := BuildFirstInvoicePreview(GenerateFirstInvoiceInput{
		Currency:      "XOF",
		LeaseType:     "residential",
		MonthlyRent:   sharedDomain.NewMoneyFromMinorUnits(130_000, "XOF"),
		DepositMonths: 2,
		PrepaidMonths: 2,
		CustomLines: []CustomFirstPaymentLine{
			{Label: "Peinture", Amount: 15_000},
			{Label: "Remise fidélité", Amount: 20_000, Discount: true},
			{Label: "ignored", Amount: 0},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	// prepaid 260k + deposit 260k + painting 15k − discount 20k
	if got, want := inv.TotalAmount.Amount, int64(260_000+260_000+15_000-20_000); got != want {
		t.Fatalf("total = %d, want %d", got, want)
	}
	byCode := map[string]domain.InvoiceItem{}
	for _, it := range inv.Items {
		byCode[it.Code] = it
	}
	fee, ok := byCode["custom_fee_1"]
	if !ok || fee.Description != "Peinture" || fee.TotalPrice.Amount != 15_000 {
		t.Fatalf("custom fee line = %+v (present=%v)", fee, ok)
	}
	disc, ok := byCode["custom_discount_1"]
	if !ok || disc.TotalPrice.Amount != -20_000 || disc.ItemType != string(domain.LineKindDiscount) {
		t.Fatalf("discount line = %+v (present=%v)", disc, ok)
	}
	if len(inv.Items) != 4 {
		t.Fatalf("items = %d, want 4 (zero-amount custom line skipped)", len(inv.Items))
	}
}

func TestOrderFirstInvoiceItems(t *testing.T) {
	codes := func(inv *domain.Invoice) []string {
		out := make([]string, 0, len(inv.Items))
		for _, it := range inv.Items {
			out = append(out, it.Code)
		}
		return out
	}
	build := func(order []string) *domain.Invoice {
		inv, err := BuildFirstInvoicePreview(GenerateFirstInvoiceInput{
			Currency: "XOF", LeaseType: "residential",
			MonthlyRent:   sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
			DepositMonths: 2, PrepaidMonths: 1,
			Fees: []domain.FeeSpec{
				{Code: "agency_fee", Kind: domain.LineKindFee, CalcKind: domain.CalcKindFixed, FixedAmount: 100_000, DisplayOrder: 210},
				{Code: "stamp_duty", Kind: domain.LineKindFee, CalcKind: domain.CalcKindFixed, FixedAmount: 7_500, DisplayOrder: 250},
			},
			CustomLines: []CustomFirstPaymentLine{{Label: "Remise", Amount: 5_000, Discount: true}},
			LineOrder:   order,
		})
		if err != nil {
			t.Fatal(err)
		}
		return inv
	}

	def := codes(build(nil))
	// no configured order: display order (prepaid 100, fees 210/250, deposit 500), custom last
	want := []string{"prepaid_rent", "agency_fee", "stamp_duty", "security_deposit", "custom_discount_1"}
	if strings.Join(def, ",") != strings.Join(want, ",") {
		t.Fatalf("default order = %v, want %v", def, want)
	}

	inv := build([]string{"security_deposit", "custom_discount_1", "agency_fee"})
	// listed first in list order (custom lines stay last even if listed), then unlisted by display order
	want = []string{"security_deposit", "agency_fee", "prepaid_rent", "stamp_duty", "custom_discount_1"}
	if got := codes(inv); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("ordered = %v, want %v", got, want)
	}
	for i, it := range inv.Items {
		if it.DisplayOrder != (i+1)*10 {
			t.Fatalf("item %d display_order = %d, want %d", i, it.DisplayOrder, (i+1)*10)
		}
	}
	if inv.TotalAmount.Amount != build(nil).TotalAmount.Amount {
		t.Fatalf("ordering must not change the total")
	}
}
