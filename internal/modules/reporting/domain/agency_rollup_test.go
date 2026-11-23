package domain

import (
	"encoding/json"
	"strings"
	"testing"

	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// AgencyRollupReportType tests
// ---------------------------------------------------------------------------

func TestAgencyRollupReportType_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		value    AgencyRollupReportType
		expected bool
	}{
		{"renter_balances is valid", RollupTypeRenterBalances, true},
		{"owner_disbursements is valid", RollupTypeOwnerDisbursements, true},
		{"expenses_by_bearer is valid", RollupTypeExpensesByBearer, true},
		{"empty string is invalid", "", false},
		{"unknown value is invalid", "vendor_spend", false},
		{"typo is invalid", "renter_balance", false},
		{"uppercase is invalid", "Renter_Balances", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.value.IsValid(); got != tc.expected {
				t.Errorf("AgencyRollupReportType(%q).IsValid() = %v, want %v", tc.value, got, tc.expected)
			}
		})
	}
}

func TestValidAgencyRollupReportTypes_ContainsAll(t *testing.T) {
	expected := map[AgencyRollupReportType]bool{
		RollupTypeRenterBalances:     true,
		RollupTypeOwnerDisbursements: true,
		RollupTypeExpensesByBearer:   true,
	}
	for _, rt := range ValidAgencyRollupReportTypes {
		if !expected[rt] {
			t.Errorf("ValidAgencyRollupReportTypes contains unexpected value %q", rt)
		}
		delete(expected, rt)
	}
	for missing := range expected {
		t.Errorf("ValidAgencyRollupReportTypes is missing %q", missing)
	}
}

// ---------------------------------------------------------------------------
// AgencyRollupGranularity tests
// ---------------------------------------------------------------------------

func TestAgencyRollupGranularity_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		value    AgencyRollupGranularity
		expected bool
	}{
		{"rollup is valid", GranularityRollup, true},
		{"detail is valid", GranularityDetail, true},
		{"empty string is invalid", "", false},
		{"unknown value is invalid", "summary", false},
		{"uppercase is invalid", "Rollup", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.value.IsValid(); got != tc.expected {
				t.Errorf("AgencyRollupGranularity(%q).IsValid() = %v, want %v", tc.value, got, tc.expected)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// JSON round-trip tests — all keys must be snake_case
// ---------------------------------------------------------------------------

func TestAgencyRenterBalanceRollup_MarshalRoundTrip(t *testing.T) {
	renterID := domain.NewID()
	rollup := AgencyRenterBalanceRollup{
		Period:   RollupPeriod{StartDate: "2024-01-01", EndDate: "2026-05-08"},
		Currency: "XOF",
		Totals: RenterBalanceTotals{
			TotalDue:         14820000,
			TotalPaid:        12340000,
			TotalOutstanding: 2480000,
			RenterCount:      87,
		},
		Renters: []RenterRollupRow{
			{
				RenterID:    renterID,
				RenterCode:  "R-A1B2C",
				RenterName:  "Aïssatou Diallo",
				LeaseCount:  2,
				TotalDue:    4320000,
				TotalPaid:   3960000,
				Outstanding: 360000,
				ByYear: []RenterYearRow{
					{Year: 2024, Due: 1440000, Paid: 1440000, Outstanding: 0},
				},
				Links: RenterLinks{
					Renter:   "/api/v1/rental/renters/" + renterID.String(),
					Leases:   "/api/v1/rental/leases?renter_id=" + renterID.String(),
					Payments: "/api/v1/accounts/renters/" + renterID.String() + "/ledger",
				},
			},
		},
	}

	data, err := json.Marshal(rollup)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	// Verify top-level snake_case keys are present.
	requiredKeys := []string{
		`"period"`, `"currency"`, `"totals"`, `"renters"`,
	}
	assertJSONKeys(t, "AgencyRenterBalanceRollup", string(data), requiredKeys)

	// Verify totals sub-keys.
	assertJSONKeys(t, "RenterBalanceTotals", string(data), []string{
		`"total_due"`, `"total_paid"`, `"total_outstanding"`, `"renter_count"`,
	})

	// Verify renter row sub-keys.
	assertJSONKeys(t, "RenterRollupRow", string(data), []string{
		`"renter_id"`, `"renter_code"`, `"renter_name"`, `"lease_count"`,
		`"total_due"`, `"total_paid"`, `"total_outstanding"`, `"by_year"`, `"_links"`,
	})

	// Verify by_year sub-keys.
	assertJSONKeys(t, "RenterYearRow", string(data), []string{
		`"year"`, `"due"`, `"paid"`, `"outstanding"`,
	})

	// Unmarshal back and assert key values.
	var decoded AgencyRenterBalanceRollup
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Currency != "XOF" {
		t.Errorf("currency: got %q, want %q", decoded.Currency, "XOF")
	}
	if decoded.Totals.RenterCount != 87 {
		t.Errorf("renter_count: got %d, want 87", decoded.Totals.RenterCount)
	}
	if len(decoded.Renters) != 1 {
		t.Errorf("renters length: got %d, want 1", len(decoded.Renters))
	}
	if decoded.Renters[0].RenterCode != "R-A1B2C" {
		t.Errorf("renter_code: got %q, want %q", decoded.Renters[0].RenterCode, "R-A1B2C")
	}
}

func TestAgencyOwnerDisbursementRollup_MarshalRoundTrip(t *testing.T) {
	ownerID := domain.NewID()
	rollup := AgencyOwnerDisbursementRollup{
		Period:   RollupPeriod{StartDate: "2024-01-01", EndDate: "2026-05-08"},
		Currency: "XOF",
		Totals: OwnerDisbursementTotals{
			TotalDisbursed: 28400000,
			OwnerCount:     34,
		},
		Owners: []OwnerRollupRow{
			{
				OwnerID:        ownerID,
				OwnerCode:      "O-VLN-001",
				OwnerName:      "SCI Konan Yapi",
				PropertyCount:  3,
				TotalDisbursed: 4200000,
				ByYear: []OwnerYearRow{
					{Year: 2024, Disbursed: 1800000, AdvanceCount: 12, LedgerDebitCount: 0},
				},
				Links: OwnerLinks{
					Owner:    "/api/v1/owners/" + ownerID.String(),
					Ledger:   "/api/v1/accounts/owners/" + ownerID.String() + "/ledger",
					Advances: "/api/v1/owners/" + ownerID.String() + "/advances",
				},
			},
		},
	}

	data, err := json.Marshal(rollup)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	assertJSONKeys(t, "AgencyOwnerDisbursementRollup", string(data), []string{
		`"period"`, `"currency"`, `"totals"`, `"owners"`,
	})
	assertJSONKeys(t, "OwnerDisbursementTotals", string(data), []string{
		`"total_disbursed"`, `"owner_count"`,
	})
	assertJSONKeys(t, "OwnerRollupRow", string(data), []string{
		`"owner_id"`, `"owner_code"`, `"owner_name"`, `"property_count"`,
		`"total_disbursed"`, `"by_year"`, `"_links"`,
	})
	assertJSONKeys(t, "OwnerYearRow", string(data), []string{
		`"year"`, `"disbursed"`, `"advance_count"`, `"ledger_debit_count"`,
	})

	var decoded AgencyOwnerDisbursementRollup
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.Totals.OwnerCount != 34 {
		t.Errorf("owner_count: got %d, want 34", decoded.Totals.OwnerCount)
	}
	if decoded.Owners[0].OwnerCode != "O-VLN-001" {
		t.Errorf("owner_code: got %q, want O-VLN-001", decoded.Owners[0].OwnerCode)
	}
}

func TestAgencyExpenseBearerRollup_MarshalRoundTrip(t *testing.T) {
	bearerID := domain.NewID()
	rollup := AgencyExpenseBearerRollup{
		Period:   RollupPeriod{StartDate: "2024-01-01", EndDate: "2026-05-08"},
		Currency: "XOF",
		Totals: ExpenseBearerTotals{
			TotalExpenses: 8420000,
			ByBearerType: map[string]BearerTypeTotal{
				"owner":  {Amount: 5200000, Count: 142},
				"renter": {Amount: 720000, Count: 18},
				"agency": {Amount: 2500000, Count: 64},
			},
		},
		Bearers: []BearerRollupRow{
			{
				BearerType: "owner",
				BearerID:   bearerID,
				BearerName: "SCI Konan Yapi",
				Total:      1850000,
				ByYearAndCategory: []BearerYearCategoryRow{
					{Year: 2024, Category: "maintenance", Amount: 600000},
					{Year: 2025, Category: "utilities", Amount: 700000},
				},
				Links: BearerLinks{
					Bearer:   "/api/v1/owners/" + bearerID.String(),
					Expenses: "/api/v1/expenses?bearer_type=owner&bearer_id=" + bearerID.String(),
				},
			},
		},
	}

	data, err := json.Marshal(rollup)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	assertJSONKeys(t, "AgencyExpenseBearerRollup", string(data), []string{
		`"period"`, `"currency"`, `"totals"`, `"bearers"`,
	})
	assertJSONKeys(t, "ExpenseBearerTotals", string(data), []string{
		`"total_expenses"`, `"by_bearer_type"`,
	})
	assertJSONKeys(t, "BearerRollupRow", string(data), []string{
		`"bearer_type"`, `"bearer_id"`, `"bearer_name"`, `"total"`,
		`"by_year_and_category"`, `"_links"`,
	})
	assertJSONKeys(t, "BearerYearCategoryRow", string(data), []string{
		`"year"`, `"category"`, `"amount"`,
	})

	var decoded AgencyExpenseBearerRollup
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if len(decoded.Bearers) != 1 {
		t.Errorf("bearers length: got %d, want 1", len(decoded.Bearers))
	}
	if decoded.Bearers[0].BearerType != "owner" {
		t.Errorf("bearer_type: got %q, want owner", decoded.Bearers[0].BearerType)
	}
}

func TestDetailRows_MarshalRoundTrip(t *testing.T) {
	// Verify all three detail row types serialize with snake_case keys.
	t.Run("RenterPaymentDetailRow", func(t *testing.T) {
		row := RenterPaymentDetailRow{
			PaymentID:   domain.NewID(),
			LeaseID:     domain.NewID(),
			LeaseNumber: "L-2024-001",
			RenterID:    domain.NewID(),
			RenterCode:  "R-A1B2C",
			RenterName:  "Test Renter",
			PeriodStart: "2024-01-01",
			PeriodEnd:   "2024-01-31",
			DueDate:     "2024-01-05",
			TotalAmount: 1440000,
			PaidAmount:  1440000,
			Balance:     0,
			LateFee:     0,
			Status:      "paid",
			Source:      "manual",
			Currency:    "XOF",
		}
		data, err := json.Marshal(row)
		if err != nil {
			t.Fatalf("marshal failed: %v", err)
		}
		assertJSONKeys(t, "RenterPaymentDetailRow", string(data), []string{
			`"payment_id"`, `"lease_id"`, `"lease_number"`, `"renter_id"`,
			`"renter_code"`, `"renter_name"`, `"period_start"`, `"period_end"`,
			`"due_date"`, `"total_amount"`, `"paid_amount"`, `"balance"`,
			`"late_fee"`, `"status"`, `"source"`, `"currency"`,
		})
	})

	t.Run("OwnerDisbursementDetailRow", func(t *testing.T) {
		row := OwnerDisbursementDetailRow{
			RecordID:    domain.NewID(),
			SourceTable: "owner_advances",
			OwnerID:     domain.NewID(),
			OwnerCode:   "O-VLN-001",
			OwnerName:   "SCI Konan Yapi",
			OccurredAt:  "2024-03-15T10:00:00Z",
			Amount:      150000,
			Currency:    "XOF",
			Status:      "disbursed",
			SourceType:  "owner_advance",
		}
		data, err := json.Marshal(row)
		if err != nil {
			t.Fatalf("marshal failed: %v", err)
		}
		assertJSONKeys(t, "OwnerDisbursementDetailRow", string(data), []string{
			`"record_id"`, `"source_table"`, `"owner_id"`, `"owner_code"`,
			`"owner_name"`, `"occurred_at"`, `"amount"`, `"currency"`,
			`"status"`, `"source_type"`,
		})
	})

	t.Run("ExpenseDetailRow", func(t *testing.T) {
		row := ExpenseDetailRow{
			ExpenseID:    domain.NewID(),
			BearerType:   "owner",
			BearerLabel:  "O-VLN-001",
			BearerName:   "SCI Konan Yapi",
			Category:     "maintenance",
			Description:  "Roof repair",
			Amount:       100000,
			TaxAmount:    10000,
			TotalAmount:  110000,
			Currency:     "XOF",
			IncurredDate: "2024-06-15",
			Status:       "paid",
			SourceType:   "manual",
		}
		data, err := json.Marshal(row)
		if err != nil {
			t.Fatalf("marshal failed: %v", err)
		}
		assertJSONKeys(t, "ExpenseDetailRow", string(data), []string{
			`"expense_id"`, `"bearer_type"`, `"bearer_label"`, `"bearer_name"`,
			`"category"`, `"description"`, `"amount"`, `"tax_amount"`,
			`"total_amount"`, `"currency"`, `"incurred_date"`, `"status"`, `"source_type"`,
		})
	})
}

// ---------------------------------------------------------------------------
// Helper
// ---------------------------------------------------------------------------

// assertJSONKeys checks that each expected JSON key substring appears in the
// marshalled output, making it easy to catch missing snake_case tags.
func assertJSONKeys(t *testing.T, typeName, jsonStr string, keys []string) {
	t.Helper()
	for _, key := range keys {
		if !strings.Contains(jsonStr, key) {
			t.Errorf("%s: JSON output missing key %s\nGot: %s", typeName, key, jsonStr)
		}
	}
}
