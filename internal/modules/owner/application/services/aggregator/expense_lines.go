package aggregator

import (
	sharedDomain "maagi/internal/shared/domain"
)

// ExpenseLine is a single expense item for the period attributed to the owner.
// Populated by the aggregator from financial.expenses (F3); consumed by every
// reader path (statement service, portal service, assembler).
type ExpenseLine struct {
	// ID is the financial.expenses primary key — needed by the portal service
	// to deduplicate across the 12-month annual loop.
	ID          sharedDomain.ID
	PropertyID  *sharedDomain.ID // nil: an owner-level expense
	Date        string           // "DD/MM/YYYY"
	Description string
	Category    string
	VendorName  string
	// Statement-line attributes (financial.expenses): what the line is for,
	// who funded it, how and to whom it was paid.
	Purpose       string
	FundedBy      string
	Channel       string
	ChannelDetail string
	RecipientName string
	// Amount is in minor currency units (XOF exponent=0, so same as major units).
	Amount int64
}

// FinancialExpenseRow is the minimal projection the aggregator reads from
// financial.expenses. Defined here so the aggregator package does not depend
// on the financial module's full Expense aggregate.
type FinancialExpenseRow struct {
	ID           sharedDomain.ID
	PropertyID   *sharedDomain.ID
	VendorName   string
	Category     string
	Description  string
	IncurredDate string // "DD/MM/YYYY" — pre-formatted for template output
	// TotalAmount is in minor currency units stored in JSONB amount->>'amount'.
	TotalAmount int64
	Status      string
	// Statement-line attributes; see ExpenseLine.
	Purpose       string
	FundedBy      string
	Channel       string
	ChannelDetail string
	RecipientName string
}
