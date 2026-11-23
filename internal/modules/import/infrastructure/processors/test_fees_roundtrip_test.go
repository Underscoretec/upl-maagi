package processors_test

import (
	"encoding/json"
	"fmt"
	"testing"

	rentalDomain "maagi/internal/modules/rental/domain"
	importProc "maagi/internal/modules/import/infrastructure/processors"
	"maagi/internal/shared/domain"
)

func TestRecurringFeesParsing(t *testing.T) {
	fees, err := importProc.ParseRecurringFees("Maintenance:15000:monthly", "XOF")
	if err != nil {
		t.Fatalf("ParseRecurringFees error: %v", err)
	}
	fmt.Printf("Parsed fees: %d items\n", len(fees))
	for _, f := range fees {
		fmt.Printf("  %s: %d %s (%s)\n", f.Name, f.Amount.Amount, f.Amount.Currency, f.Frequency)
	}

	var rc rentalDomain.RentalConditions
	rc.Fees.RecurringFees = fees

	b, _ := json.MarshalIndent(rc.Fees, "", "  ")
	fmt.Printf("\nFees JSON:\n%s\n", string(b))

	// Roundtrip
	var rc2 rentalDomain.RentalConditions
	full, _ := json.Marshal(rc)
	json.Unmarshal(full, &rc2)
	fmt.Printf("Roundtrip recurring_fees: %d\n", len(rc2.Fees.RecurringFees))

	// Monthly calculation
	total := rc.Fees.CalculateMonthlyRecurringFees("XOF")
	fmt.Printf("Monthly recurring total: %d %s\n", total.Amount, total.Currency)

	// Full lease total
	monthlyRent := domain.Money{Amount: 675000, Currency: "XOF"}
	totalMonthly := monthlyRent
	totalMonthly.Amount += total.Amount
	fmt.Printf("Base rent: %d + Recurring: %d = Total: %d %s\n",
		monthlyRent.Amount, total.Amount, totalMonthly.Amount, totalMonthly.Currency)

	if total.Amount != 15000 {
		t.Errorf("expected 15000, got %d", total.Amount)
	}
	if totalMonthly.Amount != 690000 {
		t.Errorf("expected 690000, got %d", totalMonthly.Amount)
	}
}
