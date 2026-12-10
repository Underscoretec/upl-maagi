package services

// AgencyPeriodSummaryService computes the three-card summary for the agency tab
// of the Account Ledger page (P2).
//
//   GET /api/v1/accounts/agency/period-summary?date_from=YYYY-MM-DD&date_to=YYYY-MM-DD
//
// Sourcing (from the ledger — the agency commission_revenue account's entries
// over the period; see AgencyPeriodSummaryReader and #1172):
//   - Commission earned  = SUM of commission credit entries (commission_income)
//   - Fees earned        = SUM of fee-revenue credit entries (fee_revenue)
//   - Operating outflow  = SUM of |debit entries| (opex)
//   - Net position       = commission_earned + fees_earned - operating_outflow
//
// A single aggregation query is used — no N+1.
//
// Cash flow (from the agency cash bucket's entries; see AgencyCashFlow): the
// trust cash held before the period, the money in and out per category, and the
// cash held at its end. Opening + in - out = closing.

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// agencyPeriodReader is the driver-free read port AgencyPeriodSummaryService
// depends on. Implemented by *repositories.AgencyPeriodSummaryReader (pgx). The
// SQL aggregation + currency probe live in infrastructure; the service keeps only
// the business mapping (net position, response shaping).
type agencyPeriodReader interface {
	AgencyPeriodTotals(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (commissionEarned, feesEarned, operatingOutflow int64, currency string, err error)
	AgencyCashFlow(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (domain.AgencyCashFlow, error)
}

// AgencyPeriodSummaryRequest describes the period for which the agency summary
// is computed. Both DateFrom and DateTo are inclusive.
type AgencyPeriodSummaryRequest struct {
	DateFrom time.Time
	DateTo   time.Time
}

// AgencyPeriodSummaryResponse is the serialisable response for
// GET .../accounts/agency/period-summary.
type AgencyPeriodSummaryResponse struct {
	CommissionEarned moneyKPI `json:"commission_earned"`
	FeesEarned       moneyKPI `json:"fees_earned"`
	OperatingOutflow moneyKPI `json:"operating_outflow"`
	NetPosition      moneyKPI `json:"net_position"`
	PeriodStart      string   `json:"period_start"`
	PeriodEnd        string   `json:"period_end"`
	// CashFlow is the trust cash movement over the period.
	CashFlow agencyCashFlowKPI `json:"cash_flow"`
}

// agencyCashFlowKPI is the trust cash movement over a period. MoneyIn and
// MoneyOut are positive totals of their lines.
type agencyCashFlowKPI struct {
	OpeningCash moneyKPI          `json:"opening_cash"`
	MoneyIn     moneyKPI          `json:"money_in"`
	MoneyOut    moneyKPI          `json:"money_out"`
	ClosingCash moneyKPI          `json:"closing_cash"`
	InLines     []cashFlowLineKPI `json:"in_lines"`
	OutLines    []cashFlowLineKPI `json:"out_lines"`
}

// cashFlowLineKPI is one ledger category of money in or out.
type cashFlowLineKPI struct {
	Category string   `json:"category"`
	Amount   moneyKPI `json:"amount"`
}

// AgencyPeriodSummaryService computes period-scoped aggregates for the agency tab.
type AgencyPeriodSummaryService struct {
	reader agencyPeriodReader
}

// NewAgencyPeriodSummaryService creates a new AgencyPeriodSummaryService.
func NewAgencyPeriodSummaryService(reader agencyPeriodReader) *AgencyPeriodSummaryService {
	return &AgencyPeriodSummaryService{reader: reader}
}

// GetAgencyPeriodSummary aggregates commission_earned, operating_outflow, and
// net_position for the given period, scoped strictly to the caller's tenant.
//
// Query strategy: single aggregation pass over the agency commission_revenue
// account's ledger entries in [from, to], splitting credit (commission) from
// debit (outflow) by sign — see AgencyPeriodSummaryReader.
func (s *AgencyPeriodSummaryService) GetAgencyPeriodSummary(
	ctx context.Context,
	tenantID sharedDomain.ID,
	req AgencyPeriodSummaryRequest,
) (*AgencyPeriodSummaryResponse, error) {
	// The aggregation + currency probe run in the driver-free reader (pgx over
	// the RLS-fenced pool), reading the commission_revenue account's ledger
	// entries so invoice-first commission is counted (#1172).
	commissionEarned, feesEarned, operatingOutflow, currency, err := s.reader.AgencyPeriodTotals(ctx, tenantID, req.DateFrom, req.DateTo)
	if err != nil {
		return nil, fmt.Errorf("GetAgencyPeriodSummary: query failed: %w", err)
	}

	flow, err := s.reader.AgencyCashFlow(ctx, tenantID, req.DateFrom, req.DateTo)
	if err != nil {
		return nil, fmt.Errorf("GetAgencyPeriodSummary: cash flow query failed: %w", err)
	}

	// Net position is the agency's P&L for the period: both revenue streams
	// (commission + fees) net of operating outflow.
	netPosition := commissionEarned + feesEarned - operatingOutflow

	return &AgencyPeriodSummaryResponse{
		CommissionEarned: moneyKPI{Amount: commissionEarned, Currency: currency},
		FeesEarned:       moneyKPI{Amount: feesEarned, Currency: currency},
		OperatingOutflow: moneyKPI{Amount: operatingOutflow, Currency: currency},
		NetPosition:      moneyKPI{Amount: netPosition, Currency: currency},
		PeriodStart:      req.DateFrom.Format("2006-01-02"),
		PeriodEnd:        req.DateTo.Format("2006-01-02"),
		CashFlow:         cashFlowKPI(flow, currency),
	}, nil
}

func cashFlowKPI(flow domain.AgencyCashFlow, currency string) agencyCashFlowKPI {
	lines := func(in []domain.AgencyCashFlowLine) ([]cashFlowLineKPI, int64) {
		out := make([]cashFlowLineKPI, 0, len(in))
		var total int64
		for _, l := range in {
			out = append(out, cashFlowLineKPI{Category: l.Category, Amount: moneyKPI{Amount: l.Amount, Currency: currency}})
			total += l.Amount
		}
		return out, total
	}
	inLines, moneyIn := lines(flow.MoneyIn)
	outLines, moneyOut := lines(flow.MoneyOut)
	return agencyCashFlowKPI{
		OpeningCash: moneyKPI{Amount: flow.OpeningCash, Currency: currency},
		MoneyIn:     moneyKPI{Amount: moneyIn, Currency: currency},
		MoneyOut:    moneyKPI{Amount: moneyOut, Currency: currency},
		ClosingCash: moneyKPI{Amount: flow.ClosingCash, Currency: currency},
		InLines:     inLines,
		OutLines:    outLines,
	}
}
