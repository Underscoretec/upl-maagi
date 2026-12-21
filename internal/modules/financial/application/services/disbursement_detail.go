package services

import (
	"context"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// DisbursementLedgerEntry is one ledger leg a disbursement posted (History detail).
type DisbursementLedgerEntry struct {
	AccountType  string    `json:"account_type"`
	EntryType    string    `json:"entry_type"`
	Category     string    `json:"category"`
	AgencyBucket string    `json:"agency_bucket,omitempty"`
	Amount       int64     `json:"amount"`
	Currency     string    `json:"currency"`
	OccurredAt   time.Time `json:"occurred_at"`
}

// DisbursementOwnerStatement is the owner statement a payout is on.
type DisbursementOwnerStatement struct {
	ID              string     `json:"id"`
	StatementNumber string     `json:"statement_number"`
	PeriodStart     *time.Time `json:"period_start"`
	PeriodEnd       *time.Time `json:"period_end"`
	Status          string     `json:"status"`
}

// DisbursementDetailReader reads what the History detail shows beyond the disbursement itself.
// Implemented by *repositories.DisbursementDetailRepository.
type DisbursementDetailReader interface {
	LedgerEntries(ctx context.Context, tenantID, disbursementID sharedDomain.ID) ([]DisbursementLedgerEntry, error)
	OwnerStatement(ctx context.Context, tenantID, disbursementID sharedDomain.ID) (*DisbursementOwnerStatement, error)
}

// DisbursementSummaryRow is the count and total of disbursements in one status for one payee type.
type DisbursementSummaryRow struct {
	Status    string
	PayeeType string
	Count     int64
	Total     int64
	Currency  string
}

// DisbursementSummarizer totals disbursements for a set of list filters, exactly (no row cap).
// Implemented by *repositories.DisbursementRepository.
type DisbursementSummarizer interface {
	Summarize(ctx context.Context, filters domain.DisbursementFilters, tenantID sharedDomain.ID) ([]DisbursementSummaryRow, error)
}
