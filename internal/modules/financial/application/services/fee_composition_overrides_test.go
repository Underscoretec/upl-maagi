package services

import (
	"testing"

	"maagi/internal/modules/financial/domain"
)

func TestComposeFees_OperatorInput_ComposesOnlyWithPerLeaseAmount(t *testing.T) {
	base := FeeCompositionContext{LeaseType: "commercial", MonthlyRent: 400_000, LeaseMonths: 36, BillingRole: "first", Locale: "fr"}

	without, err := ComposeFees(civTestCatalog(), base)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range without {
		if s.Code == "key_money" {
			t.Fatalf("key_money must not compose without a per-lease amount")
		}
	}

	withAmt := base
	withAmt.AmountByCode = map[string]int64{"key_money": 1_000_000}
	specs, err := ComposeFees(civTestCatalog(), withAmt)
	if err != nil {
		t.Fatal(err)
	}
	assertAmount(t, specs, 400_000, "key_money", 1_000_000)
	for _, s := range specs {
		if s.Code == "key_money" && s.Kind != domain.LineKindKeyMoney {
			t.Fatalf("key_money line kind = %q, want %q (commission-eligible kind)", s.Kind, domain.LineKindKeyMoney)
		}
	}
}

func TestComposeFees_OperatorInput_ZeroAmountStaysOut(t *testing.T) {
	specs, err := ComposeFees(civTestCatalog(), FeeCompositionContext{
		LeaseType: "commercial", MonthlyRent: 400_000, LeaseMonths: 36, BillingRole: "first",
		AmountByCode: map[string]int64{"key_money": 0},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range specs {
		if s.Code == "key_money" {
			t.Fatalf("a zero key-money amount must not add a line")
		}
	}
}

func TestComposeFees_QuantityAndAmountOverrides(t *testing.T) {
	specs, err := ComposeFees(civTestCatalog(), FeeCompositionContext{
		LeaseType: "commercial", MonthlyRent: 400_000, LeaseMonths: 36, BillingRole: "first",
		QuantityByCode: map[string]float64{"stamp_duty": 22},
		AmountByCode:   map[string]int64{"application_fee": 15_000, "agency_fee": 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertAmount(t, specs, 400_000, "stamp_duty", 22*500)      // per-lease page count
	assertAmount(t, specs, 400_000, "application_fee", 15_000) // fixed amount replaced
	assertAmount(t, specs, 400_000, "agency_fee", 400_000)     // percent kind: amount override ignored
}

// Rental charges (fixed_per_prepaid_month, catalog amount 0) are billed only once a monthly amount is
// entered for the lease: charges × prepaid months.
func TestComposeFees_ZeroAmountChargesNotBilled_UntilAmountEntered(t *testing.T) {
	catalog := []CatalogFeeInput{{Code: "recurring_fees", DefaultKind: "fixed_per_prepaid_month", DefaultAmount: "0", Currency: "XOF"}}
	ctx := FeeCompositionContext{LeaseType: "residential", MonthlyRent: 200_000, PrepaidMonths: 2, BillingRole: "first"}

	specs, err := ComposeFees(catalog, ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 0 {
		t.Fatalf("charges with no amount must not be billed, got %+v", specs)
	}

	ctx.AmountByCode = map[string]int64{"recurring_fees": 10_000}
	specs, err = ComposeFees(catalog, ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertAmount(t, specs, 200_000, "recurring_fees", 20_000) // 10 000 × 2 prepaid months
}
