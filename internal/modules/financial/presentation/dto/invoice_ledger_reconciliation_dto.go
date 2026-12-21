package dto

// IF-1 — response shape for GET /api/v1/financial/reconciliation/invoice-ledger.
// docs/proposals/agency/financial/invoice/09-invoice-ledger-reconciliation.md
// docs/BACKLOG.md §A IF-1

import (
	"maagi/internal/modules/financial/application/services"
)

// ReconciliationRowResponse is one lease's renter-AR reconciliation row.
type ReconciliationRowResponse struct {
	LeaseID            string           `json:"lease_id"`
	RenterAccountID    string           `json:"renter_account_id"`
	RenterName         string           `json:"renter_name,omitempty"`
	RenterSalutation   string           `json:"renter_salutation,omitempty"`
	LedgerBalance      MoneyResponseDTO `json:"ledger_balance"`
	InvoiceOutstanding MoneyResponseDTO `json:"invoice_outstanding"`
	CreditBalance      MoneyResponseDTO `json:"credit_balance"`
	Delta              int64            `json:"delta"`
	Status             string           `json:"status"`
}

// ReconciliationSummaryResponse rolls up the per-lease rows.
type ReconciliationSummaryResponse struct {
	Matched       int   `json:"matched"`
	Mismatched    int   `json:"mismatched"`
	NoInvoice     int   `json:"no_invoice"`
	TotalAbsDelta int64 `json:"total_abs_delta"`
}

// ReconciliationResultResponse is the full IF-1 reconciliation report.
type ReconciliationResultResponse struct {
	Rows    []ReconciliationRowResponse   `json:"rows"`
	Summary ReconciliationSummaryResponse `json:"summary"`
}

// ReconciliationResultToResponse converts the application-layer result into
// the wire DTO.
func ReconciliationResultToResponse(result services.ReconciliationResult) ReconciliationResultResponse {
	rows := make([]ReconciliationRowResponse, 0, len(result.Rows))
	for _, row := range result.Rows {
		rows = append(rows, ReconciliationRowResponse{
			LeaseID:            row.LeaseID.String(),
			RenterAccountID:    row.RenterAccountID.String(),
			RenterName:         row.RenterName,
			RenterSalutation:   row.RenterSalutation,
			LedgerBalance:      moneyToResponseDTO(row.LedgerBalance),
			InvoiceOutstanding: moneyToResponseDTO(row.InvoiceOutstanding),
			CreditBalance:      moneyToResponseDTO(row.CreditBalance),
			Delta:              row.Delta,
			Status:             string(row.Status),
		})
	}
	return ReconciliationResultResponse{
		Rows: rows,
		Summary: ReconciliationSummaryResponse{
			Matched:       result.Summary.Matched,
			Mismatched:    result.Summary.Mismatched,
			NoInvoice:     result.Summary.NoInvoice,
			TotalAbsDelta: result.Summary.TotalAbsDelta,
		},
	}
}
