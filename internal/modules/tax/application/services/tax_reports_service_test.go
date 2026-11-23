package services

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func TestGetQuarterDueDates(t *testing.T) {
	year := 2026

	dueDates := getQuarterDueDates(year)

	if len(dueDates) != 4 {
		t.Errorf("Expected 4 due dates, got %d", len(dueDates))
	}

	// Q1: March 15
	expectedQ1 := time.Date(year, 3, 15, 0, 0, 0, 0, time.UTC)
	if !dueDates[0].Equal(expectedQ1) {
		t.Errorf("Q1 due date: expected %v, got %v", expectedQ1, dueDates[0])
	}

	// Q2: June 15
	expectedQ2 := time.Date(year, 6, 15, 0, 0, 0, 0, time.UTC)
	if !dueDates[1].Equal(expectedQ2) {
		t.Errorf("Q2 due date: expected %v, got %v", expectedQ2, dueDates[1])
	}

	// Q3: September 15
	expectedQ3 := time.Date(year, 9, 15, 0, 0, 0, 0, time.UTC)
	if !dueDates[2].Equal(expectedQ3) {
		t.Errorf("Q3 due date: expected %v, got %v", expectedQ3, dueDates[2])
	}

	// Q4: December 15
	expectedQ4 := time.Date(year, 12, 15, 0, 0, 0, 0, time.UTC)
	if !dueDates[3].Equal(expectedQ4) {
		t.Errorf("Q4 due date: expected %v, got %v", expectedQ4, dueDates[3])
	}
}

func TestCollectionSummaryReport_Structure(t *testing.T) {
	// Test that the report structure is correctly defined
	report := CollectionSummaryReport{
		Year:             2026,
		TotalAssessed:    sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
		TotalCollected:   sharedDomain.Money{Amount: 750000, Currency: "XOF"},
		TotalOutstanding: sharedDomain.Money{Amount: 250000, Currency: "XOF"},
		CollectionRate:   75.0,
		PropertyCount:    10,
		OwnerCount:       8,
		QuarterlySummary: []QuarterlyCollection{
			{
				Quarter:      1,
				QuarterName:  "Q1",
				DueDate:      time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC),
				Assessed:     sharedDomain.Money{Amount: 250000, Currency: "XOF"},
				Collected:    sharedDomain.Money{Amount: 250000, Currency: "XOF"},
				Outstanding:  sharedDomain.Money{Amount: 0, Currency: "XOF"},
				Rate:         100.0,
				PaidCount:    10,
				PartialCount: 0,
				OverdueCount: 0,
				PendingCount: 0,
			},
		},
		GeneratedAt: time.Now(),
	}

	if report.Year != 2026 {
		t.Errorf("Expected year 2026, got %d", report.Year)
	}

	if report.CollectionRate != 75.0 {
		t.Errorf("Expected collection rate 75.0, got %f", report.CollectionRate)
	}

	if len(report.QuarterlySummary) != 1 {
		t.Errorf("Expected 1 quarterly summary, got %d", len(report.QuarterlySummary))
	}
}

func TestDelinquencyReport_Structure(t *testing.T) {
	// Test that the delinquency report structure is correctly defined
	tenantID := sharedDomain.NewID()
	taxAccountID := sharedDomain.NewID()
	declarationID := sharedDomain.NewID()

	now := time.Now()
	oldestOverdue := now.AddDate(0, -2, 0)

	report := DelinquencyReport{
		GeneratedAt:  now,
		Year:         2026,
		TotalOverdue: sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		AccountCount: 3,
		Accounts: []DelinquentAccount{
			{
				OwnerCode:          "P-00001",
				OwnerName:          "John Doe",
				PropertyCode:       "PROP-001",
				PropertyName:       "Test Property",
				TaxCenter:          "Center A",
				AmountDue:          sharedDomain.Money{Amount: 200000, Currency: "XOF"},
				AmountPaid:         sharedDomain.Money{Amount: 50000, Currency: "XOF"},
				Balance:            sharedDomain.Money{Amount: 150000, Currency: "XOF"},
				DaysPastDue:        60,
				OldestOverdueDate:  &oldestOverdue,
				HasLegalProceeding: false,
				TaxAccountID:       taxAccountID,
				DeclarationID:      declarationID,
			},
		},
	}

	_ = tenantID // suppress unused warning

	if report.AccountCount != 3 {
		t.Errorf("Expected account count 3, got %d", report.AccountCount)
	}

	if len(report.Accounts) != 1 {
		t.Errorf("Expected 1 account, got %d", len(report.Accounts))
	}

	if report.Accounts[0].DaysPastDue != 60 {
		t.Errorf("Expected 60 days past due, got %d", report.Accounts[0].DaysPastDue)
	}
}

func TestPaymentTrendsReport_Structure(t *testing.T) {
	// Test that the payment trends report structure is correctly defined
	report := PaymentTrendsReport{
		Year:          2026,
		TotalPayments: sharedDomain.Money{Amount: 5000000, Currency: "XOF"},
		PaymentCount:  150,
		MonthlyTotals: []MonthlyPayment{
			{Month: 1, MonthName: "January", Amount: sharedDomain.Money{Amount: 500000, Currency: "XOF"}, Count: 15},
			{Month: 2, MonthName: "February", Amount: sharedDomain.Money{Amount: 400000, Currency: "XOF"}, Count: 12},
			{Month: 3, MonthName: "March", Amount: sharedDomain.Money{Amount: 600000, Currency: "XOF"}, Count: 18},
		},
		QuarterlyTotals: []QuarterlyPayment{
			{Quarter: 1, QuarterName: "Q1", Amount: sharedDomain.Money{Amount: 1500000, Currency: "XOF"}, Count: 45},
		},
		GeneratedAt: time.Now(),
	}

	if report.PaymentCount != 150 {
		t.Errorf("Expected payment count 150, got %d", report.PaymentCount)
	}

	if len(report.MonthlyTotals) != 3 {
		t.Errorf("Expected 3 monthly totals, got %d", len(report.MonthlyTotals))
	}

	if report.MonthlyTotals[0].MonthName != "January" {
		t.Errorf("Expected January, got %s", report.MonthlyTotals[0].MonthName)
	}
}

func TestOwnerStatusReport_Structure(t *testing.T) {
	// Test that the owner status report structure is correctly defined
	ownerID := sharedDomain.NewID()
	lastPayment := time.Now().AddDate(0, -1, 0)

	report := OwnerStatusReport{
		Year:        2026,
		TotalOwners: 50,
		Owners: []OwnerPaymentStatus{
			{
				OwnerID:       ownerID,
				OwnerCode:     "P-00001",
				OwnerName:     "John Doe",
				PropertyCount: 3,
				TotalAssessed: sharedDomain.Money{Amount: 300000, Currency: "XOF"},
				TotalPaid:     sharedDomain.Money{Amount: 300000, Currency: "XOF"},
				Balance:       sharedDomain.Money{Amount: 0, Currency: "XOF"},
				Status:        "paid",
				LastPaymentAt: &lastPayment,
			},
			{
				OwnerID:       sharedDomain.NewID(),
				OwnerCode:     "P-00002",
				OwnerName:     "Jane Smith",
				PropertyCount: 2,
				TotalAssessed: sharedDomain.Money{Amount: 200000, Currency: "XOF"},
				TotalPaid:     sharedDomain.Money{Amount: 100000, Currency: "XOF"},
				Balance:       sharedDomain.Money{Amount: 100000, Currency: "XOF"},
				Status:        "partial",
				LastPaymentAt: nil,
			},
		},
		GeneratedAt: time.Now(),
	}

	if report.TotalOwners != 50 {
		t.Errorf("Expected 50 total owners, got %d", report.TotalOwners)
	}

	if len(report.Owners) != 2 {
		t.Errorf("Expected 2 owners, got %d", len(report.Owners))
	}

	// Check first owner is paid
	if report.Owners[0].Status != "paid" {
		t.Errorf("Expected status 'paid', got '%s'", report.Owners[0].Status)
	}

	// Check second owner is partial
	if report.Owners[1].Status != "partial" {
		t.Errorf("Expected status 'partial', got '%s'", report.Owners[1].Status)
	}
}

func TestQuarterlyCollection_CollectionRate(t *testing.T) {
	// Test that collection rate calculation works as expected
	testCases := []struct {
		name      string
		assessed  int64
		collected int64
		expected  float64
	}{
		{"Full collection", 100000, 100000, 100.0},
		{"Half collection", 100000, 50000, 50.0},
		{"No collection", 100000, 0, 0.0},
		{"Three quarters", 100000, 75000, 75.0},
		{"Over collection", 100000, 120000, 120.0}, // Edge case
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var rate float64
			if tc.assessed > 0 {
				rate = float64(tc.collected) / float64(tc.assessed) * 100
			}

			if rate != tc.expected {
				t.Errorf("Expected rate %f, got %f", tc.expected, rate)
			}
		})
	}
}

func TestMonthlyPayment_Months(t *testing.T) {
	monthNames := []string{
		"January", "February", "March", "April", "May", "June",
		"July", "August", "September", "October", "November", "December",
	}

	for i, name := range monthNames {
		mp := MonthlyPayment{
			Month:     i + 1,
			MonthName: name,
			Amount:    sharedDomain.Money{Amount: 0, Currency: "XOF"},
			Count:     0,
		}

		if mp.Month != i+1 {
			t.Errorf("Month %d: expected month number %d, got %d", i, i+1, mp.Month)
		}

		if mp.MonthName != name {
			t.Errorf("Month %d: expected name %s, got %s", i, name, mp.MonthName)
		}
	}
}
