package services

// FinancialDashboardService computes the KPI aggregates for the Aperçu Financier page.
//
// KPI dashboard (P0b):
//
//	GET  /api/v1/financial/dashboard-kpi   — GetFinancialDashboardKPI
//
// Query strategy: single SQL pass with conditional aggregation by category on
// financial.transactions — the same pattern as PaymentCenterService.GetPaymentCenterKPI
// (P0a precedent). This avoids N+1 queries and uses the post-Alt-B canonical tables.

import (
	"context"
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// financialDashboardReader is the driver-free read port for the Aperçu Financier
// KPI aggregation. Implemented by *repositories.FinancialDashboardReader (pgx).
// The SQL (transactions GROUP BY + invoice-native allocations/commission legs)
// lives in infrastructure; the service keeps only the mapping (net revenue,
// period echo, has-data).
type financialDashboardReader interface {
	FinancialDashboardKPITotals(ctx context.Context, tenantID sharedDomain.ID, allTime bool, from, to time.Time) (rentAmount, rentCommission, vendorAmount, feeRevenue, totalCount int64, currency string, err error)
}

// FinancialDashboardKPIRequest describes the period for which Aperçu Financier KPIs
// are computed. Mirrors PaymentCenterKPIRequest (P0a).
type FinancialDashboardKPIRequest struct {
	DateFrom time.Time
	DateTo   time.Time
	// AllTime overrides DateFrom/DateTo and returns aggregates across the full
	// history of the tenant.
	AllTime bool
}

// FinancialDashboardKPIResponse is the serialisable response for
// GET /api/v1/financial/dashboard-kpi.
// All amounts are in the tenant's ledger currency (XOF for KCRA).
type FinancialDashboardKPIResponse struct {
	// Period echo — what interval was actually queried.
	PeriodFrom string `json:"period_from"`
	PeriodTo   string `json:"period_to"`
	// AllTime is true when the query was unbounded (no date filter applied).
	AllTime bool `json:"all_time"`

	// KPI values — amounts in minor units (XOF has exponent 0 so minor == whole).
	TotalRentCollected moneyKPI `json:"total_rent_collected"`
	TotalCommissions   moneyKPI `json:"total_commissions"`
	TotalFees          moneyKPI `json:"total_fees"`
	TotalExpenses      moneyKPI `json:"total_expenses"`
	NetRevenue         moneyKPI `json:"net_revenue"`

	// HasData is false when the selected period returned no transactions.
	// The frontend uses this to trigger the "no data" banner.
	HasData bool `json:"has_data"`

	// TransactionCount is the total number of transactions found in the period.
	TransactionCount int64 `json:"transaction_count"`
}

// FinancialDashboardService handles the Aperçu Financier KPI aggregation.
type FinancialDashboardService struct {
	reader financialDashboardReader
}

// NewFinancialDashboardService creates a new FinancialDashboardService.
func NewFinancialDashboardService(reader financialDashboardReader) *FinancialDashboardService {
	return &FinancialDashboardService{reader: reader}
}

// GetFinancialDashboardKPI aggregates the three KPI values for the Aperçu Financier
// page directly from financial.transactions, scoped to the caller's tenant.
//
// Query strategy: single SQL pass with conditional aggregation by category,
// identical to GetPaymentCenterKPI (P0a).
//
//	SELECT
//	  category,
//	  COALESCE(SUM((amount->>'amount')::bigint), 0)            AS total_amount,
//	  COALESCE(SUM((commission_amount->>'amount')::bigint), 0) AS total_commission,
//	  COUNT(*)                                                  AS tx_count
//	FROM financial.transactions
//	WHERE tenant_id = $1
//	  AND transaction_date BETWEEN $2 AND $3
//	  AND category IN ('rent_collection','vendor_payment')
//	GROUP BY category
func (s *FinancialDashboardService) GetFinancialDashboardKPI(
	ctx context.Context,
	tenantID sharedDomain.ID,
	req FinancialDashboardKPIRequest,
) (*FinancialDashboardKPIResponse, error) {
	// Determine the effective query window.
	now := time.Now().UTC()
	from := req.DateFrom
	to := req.DateTo
	if to.IsZero() {
		to = now
	}
	allTime := req.AllTime || from.IsZero()

	// All aggregation runs in the driver-free reader (pgx over the RLS-fenced
	// pool): transactions GROUP BY + invoice-native payment_allocations (rent) +
	// commission_income ledger legs (commission). Same sourcing as before.
	rentAmount, rentCommission, vendorAmount, feeRevenue, totalCount, currency, err := s.reader.FinancialDashboardKPITotals(ctx, tenantID, allTime, from, to)
	if err != nil {
		return nil, fmt.Errorf("GetFinancialDashboardKPI: query failed: %w", err)
	}

	// Net revenue = commissions earned − expenses paid.
	// Net revenue = commission + fee revenue − expenses (B-collect-2 recognises
	// fees as a distinct agency revenue stream).
	netRevenue := rentCommission + feeRevenue - vendorAmount

	periodFrom := ""
	periodTo := ""
	if !allTime {
		periodFrom = from.Format("2006-01-02")
		periodTo = to.Format("2006-01-02")
	}

	resp := &FinancialDashboardKPIResponse{
		PeriodFrom:         periodFrom,
		PeriodTo:           periodTo,
		AllTime:            allTime,
		TotalRentCollected: moneyKPI{Amount: rentAmount, Currency: currency},
		TotalCommissions:   moneyKPI{Amount: rentCommission, Currency: currency},
		TotalFees:          moneyKPI{Amount: feeRevenue, Currency: currency},
		TotalExpenses:      moneyKPI{Amount: vendorAmount, Currency: currency},
		NetRevenue:         moneyKPI{Amount: netRevenue, Currency: currency},
		HasData:            totalCount > 0,
		TransactionCount:   totalCount,
	}

	return resp, nil
}
