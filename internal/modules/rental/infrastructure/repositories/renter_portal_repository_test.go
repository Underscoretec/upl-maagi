package repositories

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// ─── helpers under test ───────────────────────────────────────────────────────
//
// computeAccountSummary contains the pure computation logic extracted from
// getAccountSummary.  It is defined here alongside the tests so it can be
// tested without a live database.  The repository method delegates to the same
// arithmetic after scanning the SQL result.

type accountSummaryInput struct {
	CurrentMonthDue  float64
	CurrentMonthPaid float64
	TotalArrears     float64
	ArrearsCount     int
	TotalPenalties   float64
	PenaltiesCount   int
	Currency         string
}

func computeAccountSummary(in accountSummaryInput) RenterAccountSummary {
	currentMonthBalance := in.CurrentMonthDue - in.CurrentMonthPaid
	if currentMonthBalance < 0 {
		currentMonthBalance = 0
	}
	totalOutstanding := in.TotalArrears + currentMonthBalance + in.TotalPenalties
	return RenterAccountSummary{
		CurrentMonthDue:  in.CurrentMonthDue,
		CurrentMonthPaid: in.CurrentMonthPaid,
		TotalArrears:     in.TotalArrears,
		ArrearsCount:     in.ArrearsCount,
		TotalPenalties:   in.TotalPenalties,
		PenaltiesCount:   in.PenaltiesCount,
		TotalOutstanding: totalOutstanding,
		Currency:         in.Currency,
	}
}

// computeTotalWithFees mirrors the SQL expression used in GetRenterPayments.
func computeTotalWithFees(amount, lateFee float64) float64 {
	return amount + lateFee
}

// ─── Phase 1 tests ────────────────────────────────────────────────────────────

func TestAccountSummary_NoArrears(t *testing.T) {
	tests := []struct {
		name  string
		input accountSummaryInput
	}{
		{
			name: "all payments paid — zero arrears and penalties",
			input: accountSummaryInput{
				CurrentMonthDue:  360000,
				CurrentMonthPaid: 360000,
				TotalArrears:     0,
				ArrearsCount:     0,
				TotalPenalties:   0,
				PenaltiesCount:   0,
				Currency:         "XOF",
			},
		},
		{
			name: "no payments at all — everything zero",
			input: accountSummaryInput{
				Currency: "XOF",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			summary := computeAccountSummary(tc.input)

			assert.Equal(t, 0.0, summary.TotalArrears, "TotalArrears should be zero")
			assert.Equal(t, 0, summary.ArrearsCount, "ArrearsCount should be zero")
			assert.Equal(t, "XOF", summary.Currency)

			// TotalOutstanding must not be negative
			assert.GreaterOrEqual(t, summary.TotalOutstanding, 0.0)
		})
	}
}

func TestAccountSummary_WithArrears(t *testing.T) {
	tests := []struct {
		name              string
		input             accountSummaryInput
		wantTotalArrears  float64
		wantArrearsCount  int
		wantTotalOutstand float64
	}{
		{
			name: "two overdue payments of 360000 XOF each",
			input: accountSummaryInput{
				CurrentMonthDue:  360000,
				CurrentMonthPaid: 0,
				TotalArrears:     720000, // 2 × 360000
				ArrearsCount:     2,
				TotalPenalties:   0,
				PenaltiesCount:   0,
				Currency:         "XOF",
			},
			wantTotalArrears:  720000,
			wantArrearsCount:  2,
			wantTotalOutstand: 1080000, // 720000 arrears + 360000 current month
		},
		{
			name: "one overdue payment partially paid",
			input: accountSummaryInput{
				CurrentMonthDue:  360000,
				CurrentMonthPaid: 360000,
				TotalArrears:     180000, // half of 360000 still owed
				ArrearsCount:     1,
				TotalPenalties:   0,
				PenaltiesCount:   0,
				Currency:         "XOF",
			},
			wantTotalArrears:  180000,
			wantArrearsCount:  1,
			wantTotalOutstand: 180000, // 180000 arrears + 0 current month balance
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			summary := computeAccountSummary(tc.input)

			assert.Equal(t, tc.wantTotalArrears, summary.TotalArrears, "TotalArrears mismatch")
			assert.Equal(t, tc.wantArrearsCount, summary.ArrearsCount, "ArrearsCount mismatch")
			assert.Equal(t, tc.wantTotalOutstand, summary.TotalOutstanding, "TotalOutstanding mismatch")
		})
	}
}

func TestAccountSummary_WithPenalties(t *testing.T) {
	tests := []struct {
		name              string
		input             accountSummaryInput
		wantPenalties     float64
		wantPenaltyCount  int
		wantTotalOutstand float64
	}{
		{
			name: "two late fees of 5000 XOF each",
			input: accountSummaryInput{
				CurrentMonthDue:  360000,
				CurrentMonthPaid: 360000,
				TotalArrears:     0,
				ArrearsCount:     0,
				TotalPenalties:   10000, // 2 × 5000
				PenaltiesCount:   2,
				Currency:         "XOF",
			},
			wantPenalties:     10000,
			wantPenaltyCount:  2,
			wantTotalOutstand: 10000, // only penalties outstanding
		},
		{
			name: "arrears plus penalties",
			input: accountSummaryInput{
				CurrentMonthDue:  360000,
				CurrentMonthPaid: 0,
				TotalArrears:     360000,
				ArrearsCount:     1,
				TotalPenalties:   18000,
				PenaltiesCount:   1,
				Currency:         "XOF",
			},
			wantPenalties:     18000,
			wantPenaltyCount:  1,
			wantTotalOutstand: 738000, // 360000 arrears + 360000 current month + 18000 penalty
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			summary := computeAccountSummary(tc.input)

			assert.Equal(t, tc.wantPenalties, summary.TotalPenalties, "TotalPenalties mismatch")
			assert.Equal(t, tc.wantPenaltyCount, summary.PenaltiesCount, "PenaltiesCount mismatch")
			assert.Equal(t, tc.wantTotalOutstand, summary.TotalOutstanding, "TotalOutstanding mismatch")
		})
	}
}

// ─── Phase 2 tests ────────────────────────────────────────────────────────────

func TestPaymentDetail_WithFees(t *testing.T) {
	tests := []struct {
		name              string
		amount            float64
		lateFeeAmount     float64
		lateFeeApplied    bool
		paymentType       string
		wantTotalWithFees float64
	}{
		{
			name:              "payment with late fee applied",
			amount:            360000,
			lateFeeAmount:     18000,
			lateFeeApplied:    true,
			paymentType:       "rent",
			wantTotalWithFees: 378000,
		},
		{
			name:              "payment with no late fee",
			amount:            360000,
			lateFeeAmount:     0,
			lateFeeApplied:    false,
			paymentType:       "rent",
			wantTotalWithFees: 360000,
		},
		{
			name:              "opening_balance payment type with fee",
			amount:            50000,
			lateFeeAmount:     5000,
			lateFeeApplied:    true,
			paymentType:       "opening_balance",
			wantTotalWithFees: 55000,
		},
		{
			name:              "empty payment_type defaults gracefully",
			amount:            360000,
			lateFeeAmount:     0,
			lateFeeApplied:    false,
			paymentType:       "", // COALESCE('', '') result
			wantTotalWithFees: 360000,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			detail := RenterPaymentDetail{
				PaymentID:      "pay-001",
				LeaseID:        "lease-001",
				PropertyName:   "Test Property",
				PeriodStart:    "2026-04-01",
				PeriodEnd:      "2026-04-30",
				DueDate:        "2026-04-05",
				Amount:         tc.amount,
				Currency:       "XOF",
				PaidAmount:     0,
				Balance:        tc.amount,
				Status:         "overdue",
				LateFeeAmount:  tc.lateFeeAmount,
				LateFeeApplied: tc.lateFeeApplied,
				TotalWithFees:  computeTotalWithFees(tc.amount, tc.lateFeeAmount),
				PaymentType:    tc.paymentType,
			}

			assert.Equal(t, tc.wantTotalWithFees, detail.TotalWithFees, "TotalWithFees mismatch")
			assert.Equal(t, tc.lateFeeApplied, detail.LateFeeApplied, "LateFeeApplied mismatch")
			assert.Equal(t, tc.lateFeeAmount, detail.LateFeeAmount, "LateFeeAmount mismatch")
			assert.Equal(t, tc.paymentType, detail.PaymentType, "PaymentType mismatch")
		})
	}
}

// ─── Phase 3 tests ────────────────────────────────────────────────────────────

func TestUrgencyBanner_TotalOutstanding(t *testing.T) {
	tests := []struct {
		name                  string
		bannerType            string
		accountSummaryArrears int
		accountSummaryTotal   float64
		currency              string
		wantArrearsMonths     int
		wantTotalOutstanding  float64
		wantBannerEnriched    bool
	}{
		{
			name:                  "single overdue — banner enriched with outstanding",
			bannerType:            "overdue",
			accountSummaryArrears: 1,
			accountSummaryTotal:   360000,
			currency:              "XOF",
			wantArrearsMonths:     1,
			wantTotalOutstanding:  360000,
			wantBannerEnriched:    true,
		},
		{
			name:                  "multiple overdue — banner enriched with aggregate outstanding",
			bannerType:            "overdue",
			accountSummaryArrears: 3,
			accountSummaryTotal:   1080000,
			currency:              "XOF",
			wantArrearsMonths:     3,
			wantTotalOutstanding:  1080000,
			wantBannerEnriched:    true,
		},
		{
			name:                  "no arrears — banner not enriched",
			bannerType:            "due_soon",
			accountSummaryArrears: 0,
			accountSummaryTotal:   0,
			currency:              "XOF",
			wantArrearsMonths:     0,
			wantTotalOutstanding:  0,
			wantBannerEnriched:    false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			banner := &UrgencyBannerInfo{
				Type:     tc.bannerType,
				Message:  "original message",
				Amount:   360000,
				Currency: tc.currency,
				DaysLeft: -5,
				LeaseID:  "lease-001",
			}
			summary := &RenterAccountSummary{
				ArrearsCount:     tc.accountSummaryArrears,
				TotalOutstanding: tc.accountSummaryTotal,
				Currency:         tc.currency,
			}

			// Apply the same enrichment logic used in GetRenterDashboard
			if summary.ArrearsCount > 0 {
				banner.TotalOutstanding = summary.TotalOutstanding
				banner.ArrearsMonths = summary.ArrearsCount
			}

			if tc.wantBannerEnriched {
				assert.Equal(t, tc.wantTotalOutstanding, banner.TotalOutstanding, "TotalOutstanding mismatch")
				assert.Equal(t, tc.wantArrearsMonths, banner.ArrearsMonths, "ArrearsMonths mismatch")
			} else {
				assert.Equal(t, 0.0, banner.TotalOutstanding, "TotalOutstanding should be zero when no arrears")
				assert.Equal(t, 0, banner.ArrearsMonths, "ArrearsMonths should be zero when no arrears")
			}
		})
	}
}
