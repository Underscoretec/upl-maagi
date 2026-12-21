package domain

import (
	"maagi/internal/shared/domain"
)

// AgencyRollupReportType identifies which agency-wide financial roll-up to run.
// The three values are the only valid ones for v1; the descriptive names leave
// room for per-category sibling variants (e.g. renter_payments_by_method) without
// renaming the existing ones.
type AgencyRollupReportType string

const (
	// RollupTypeRenterBalances produces per-renter due/paid/outstanding totals.
	RollupTypeRenterBalances AgencyRollupReportType = "renter_balances"
	// RollupTypeOwnerDisbursements produces per-owner disbursement totals.
	RollupTypeOwnerDisbursements AgencyRollupReportType = "owner_disbursements"
	// RollupTypeExpensesByBearer produces per-bearer expense totals by year and category.
	RollupTypeExpensesByBearer AgencyRollupReportType = "expenses_by_bearer"
)

// ValidAgencyRollupReportTypes lists every valid AgencyRollupReportType.
var ValidAgencyRollupReportTypes = []AgencyRollupReportType{
	RollupTypeRenterBalances,
	RollupTypeOwnerDisbursements,
	RollupTypeExpensesByBearer,
}

// IsValid returns true when the value is one of the defined report type constants.
func (t AgencyRollupReportType) IsValid() bool {
	switch t {
	case RollupTypeRenterBalances, RollupTypeOwnerDisbursements, RollupTypeExpensesByBearer:
		return true
	default:
		return false
	}
}

// AgencyRollupGranularity controls whether the result contains aggregated totals
// or every matching source row.
type AgencyRollupGranularity string

const (
	// GranularityRollup returns per-entity totals grouped by year.
	GranularityRollup AgencyRollupGranularity = "rollup"
	// GranularityDetail returns every matching source row with no aggregation.
	GranularityDetail AgencyRollupGranularity = "detail"
)

// ValidAgencyRollupGranularities lists every valid AgencyRollupGranularity.
var ValidAgencyRollupGranularities = []AgencyRollupGranularity{
	GranularityRollup,
	GranularityDetail,
}

// IsValid returns true when the value is one of the defined granularity constants.
func (g AgencyRollupGranularity) IsValid() bool {
	switch g {
	case GranularityRollup, GranularityDetail:
		return true
	default:
		return false
	}
}

// ---------------------------------------------------------------------------
// Shared sub-types
// ---------------------------------------------------------------------------

// RollupPeriod holds the date range that was applied to the report.
type RollupPeriod struct {
	StartDate string `json:"start_date"` // "YYYY-MM-DD" or empty string for all-time
	EndDate   string `json:"end_date"`   // "YYYY-MM-DD"
}

// RenterYearRow holds a single year's aggregated payment figures for one renter.
// Money values are flat int64 minor units; currency lives at the result root
// (single-currency-per-tenant per the proposal Decisions §6).
type RenterYearRow struct {
	Year        int   `json:"year"`
	Due         int64 `json:"due"`
	Paid        int64 `json:"paid"`
	Outstanding int64 `json:"outstanding"`
}

// RenterLinks holds the drill-down hyperlinks for a renter rollup row.
type RenterLinks struct {
	Renter   string `json:"renter"`
	Leases   string `json:"leases"`
	Payments string `json:"payments"`
}

// LeaseRollupRow is one lease's aggregated totals within a renter rollup row.
// The renter-level totals (RenterRollupRow.TotalDue / TotalPaid / Outstanding /
// ByYear) are sums across this slice — the per-lease grain is what powers the
// "expand-within-expand" UX and the (renter, lease, year) CSV grain.
type LeaseRollupRow struct {
	LeaseID     domain.ID       `json:"lease_id"`
	LeaseNumber string          `json:"lease_number"`
	TotalDue    int64           `json:"total_due"`
	TotalPaid   int64           `json:"total_paid"`
	Outstanding int64           `json:"total_outstanding"`
	ByYear      []RenterYearRow `json:"by_year"`
}

// RenterRollupRow is one renter's entry inside AgencyRenterBalanceRollup.Renters.
type RenterRollupRow struct {
	RenterID    domain.ID        `json:"renter_id"`
	RenterCode  string           `json:"renter_code"`
	RenterName  string           `json:"renter_name"`
	// RenterSalutation is the renter's title code; none for a company.
	RenterSalutation string `json:"renter_salutation,omitempty"`
	LeaseCount  int              `json:"lease_count"`
	Leases      []LeaseRollupRow `json:"leases"`
	TotalDue    int64            `json:"total_due"`
	TotalPaid   int64            `json:"total_paid"`
	Outstanding int64            `json:"total_outstanding"`
	ByYear      []RenterYearRow  `json:"by_year"`
	Links       RenterLinks      `json:"_links"`
}

// RenterBalanceTotals holds the tenant-wide aggregate for renter_balances.
type RenterBalanceTotals struct {
	TotalDue         int64 `json:"total_due"`
	TotalPaid        int64 `json:"total_paid"`
	TotalOutstanding int64 `json:"total_outstanding"`
	RenterCount      int   `json:"renter_count"`
}

// AgencyRenterBalanceRollup is the result payload for report_type=renter_balances,
// granularity=rollup.
type AgencyRenterBalanceRollup struct {
	Period   RollupPeriod        `json:"period"`
	Currency string              `json:"currency"`
	Totals   RenterBalanceTotals `json:"totals"`
	Renters  []RenterRollupRow   `json:"renters"`
}

// ---------------------------------------------------------------------------
// Owner disbursements result types
// ---------------------------------------------------------------------------

// OwnerYearRow holds a single year's aggregated disbursement figures for one owner.
// Money values are flat int64 minor units; currency lives at the result root
// (single-currency-per-tenant per the proposal Decisions §6).
type OwnerYearRow struct {
	Year             int   `json:"year"`
	Disbursed        int64 `json:"disbursed"`
	AdvanceCount     int   `json:"advance_count"`
	LedgerDebitCount int   `json:"ledger_debit_count"`
}

// OwnerLinks holds the drill-down hyperlinks for an owner rollup row.
type OwnerLinks struct {
	Owner    string `json:"owner"`
	Ledger   string `json:"ledger"`
	Advances string `json:"advances"`
}

// OwnerRollupRow is one owner's entry inside AgencyOwnerDisbursementRollup.Owners.
type OwnerRollupRow struct {
	OwnerID        domain.ID      `json:"owner_id"`
	OwnerCode      string         `json:"owner_code"`
	OwnerName      string         `json:"owner_name"`
	// OwnerSalutation is the owner's title code; none for a company.
	OwnerSalutation string `json:"owner_salutation,omitempty"`
	PropertyCount  int            `json:"property_count"`
	TotalDisbursed int64          `json:"total_disbursed"`
	ByYear         []OwnerYearRow `json:"by_year"`
	Links          OwnerLinks     `json:"_links"`
}

// OwnerDisbursementTotals holds the tenant-wide aggregate for owner_disbursements.
type OwnerDisbursementTotals struct {
	TotalDisbursed int64 `json:"total_disbursed"`
	OwnerCount     int   `json:"owner_count"`
}

// AgencyOwnerDisbursementRollup is the result payload for report_type=owner_disbursements,
// granularity=rollup.
type AgencyOwnerDisbursementRollup struct {
	Period  RollupPeriod            `json:"period"`
	Currency string                 `json:"currency"`
	Totals  OwnerDisbursementTotals `json:"totals"`
	Owners  []OwnerRollupRow        `json:"owners"`
}

// ---------------------------------------------------------------------------
// Expenses-by-bearer result types
// ---------------------------------------------------------------------------

// BearerYearCategoryRow is one (year, category) bucket in an expense bearer row.
// Money values are flat int64 minor units; currency lives at the result root
// (single-currency-per-tenant per the proposal Decisions §6).
type BearerYearCategoryRow struct {
	Year     int    `json:"year"`
	Category string `json:"category"`
	Amount   int64  `json:"amount"`
}

// BearerTypeTotal holds a per-bearer-type aggregate inside the totals block.
type BearerTypeTotal struct {
	Amount int64 `json:"amount"`
	Count  int   `json:"count"`
}

// ExpenseBearerTotals holds the tenant-wide aggregate for expenses_by_bearer.
type ExpenseBearerTotals struct {
	TotalExpenses int64                      `json:"total_expenses"`
	ByBearerType  map[string]BearerTypeTotal `json:"by_bearer_type"`
}

// BearerLinks holds the drill-down hyperlinks for an expense bearer row.
type BearerLinks struct {
	Bearer   string `json:"bearer"`
	Expenses string `json:"expenses"`
}

// BearerRollupRow is one bearer's entry inside AgencyExpenseBearerRollup.Bearers.
type BearerRollupRow struct {
	BearerType        string                  `json:"bearer_type"`
	BearerID          domain.ID               `json:"bearer_id"`
	BearerName        string                  `json:"bearer_name"`
	Total             int64                   `json:"total"`
	ByYearAndCategory []BearerYearCategoryRow `json:"by_year_and_category"`
	Links             BearerLinks             `json:"_links"`
}

// AgencyExpenseBearerRollup is the result payload for report_type=expenses_by_bearer,
// granularity=rollup.
type AgencyExpenseBearerRollup struct {
	Period   RollupPeriod        `json:"period"`
	Currency string              `json:"currency"`
	Totals   ExpenseBearerTotals `json:"totals"`
	Bearers  []BearerRollupRow   `json:"bearers"`
}

// ---------------------------------------------------------------------------
// Detail-mode row types
// ---------------------------------------------------------------------------

// RenterPaymentDetailRow is one row in a renter_balances detail-mode result.
// Source: rental.rent_payments joined to rental.leases and rental.renters.
type RenterPaymentDetailRow struct {
	PaymentID   domain.ID    `json:"payment_id"`
	LeaseID     domain.ID    `json:"lease_id"`
	LeaseNumber string       `json:"lease_number"`
	RenterID    domain.ID    `json:"renter_id"`
	RenterCode  string       `json:"renter_code"`
	RenterName  string       `json:"renter_name"`
	// RenterSalutation is the renter's title code; none for a company.
	RenterSalutation string `json:"renter_salutation,omitempty"`
	PropertyID  *domain.ID   `json:"property_id"`
	UnitID      *domain.ID   `json:"unit_id"`
	PeriodStart string       `json:"period_start"` // "YYYY-MM-DD"
	PeriodEnd   string       `json:"period_end"`   // "YYYY-MM-DD"
	DueDate     string       `json:"due_date"`     // "YYYY-MM-DD"
	TotalAmount int64        `json:"total_amount"`
	PaidAmount  int64        `json:"paid_amount"`
	Balance     int64        `json:"balance"`
	LateFee     int64        `json:"late_fee"`
	Status      string       `json:"status"`
	Source      string       `json:"source"`
	ImportJobID *domain.ID   `json:"import_job_id"`
	Currency    string       `json:"currency"`
}

// OwnerDisbursementDetailRow is one row in an owner_disbursements detail-mode result.
// Source: financial.owner_advances OR financial.ledger_entries (mode-dependent).
// The source_table field discriminates which table the row came from.
type OwnerDisbursementDetailRow struct {
	RecordID      domain.ID    `json:"record_id"`
	SourceTable   string       `json:"source_table"` // "owner_advances" | "ledger_entries"
	OwnerID       domain.ID    `json:"owner_id"`
	OwnerCode     string       `json:"owner_code"`
	OwnerName     string       `json:"owner_name"`
	// OwnerSalutation is the owner's title code; none for a company.
	OwnerSalutation string `json:"owner_salutation,omitempty"`
	PropertyID    *domain.ID   `json:"property_id"`
	OccurredAt    string       `json:"occurred_at"` // RFC3339
	Amount        int64        `json:"amount"`
	Currency      string       `json:"currency"`
	Status        string       `json:"status,omitempty"`      // owner_advances only
	EntryType     string       `json:"entry_type,omitempty"`  // ledger_entries only
	TransactionID *domain.ID   `json:"transaction_id"`
	SourceType    string       `json:"source_type"`
	SourceID      *domain.ID   `json:"source_id"`
	ImportJobID   *domain.ID   `json:"import_job_id"`
}

// ExpenseDetailRow is one row in an expenses_by_bearer detail-mode result.
// Source: financial.expenses.
type ExpenseDetailRow struct {
	ExpenseID    domain.ID    `json:"expense_id"`
	BearerType   string       `json:"bearer_type"`
	BearerID     *domain.ID   `json:"bearer_id"`
	BearerLabel  string       `json:"bearer_label"`
	BearerName   string       `json:"bearer_name"`
	PropertyID   *domain.ID   `json:"property_id"`
	VendorID     *domain.ID   `json:"vendor_id"`
	VendorName   string       `json:"vendor_name"`
	Category     string       `json:"category"`
	Description  string       `json:"description"`
	Amount       int64        `json:"amount"`
	TaxAmount    int64        `json:"tax_amount"`
	TotalAmount  int64        `json:"total_amount"`
	Currency     string       `json:"currency"`
	IncurredDate string       `json:"incurred_date"` // "YYYY-MM-DD"
	PaidDate     string       `json:"paid_date"`     // "YYYY-MM-DD" or empty
	Status       string       `json:"status"`
	SourceType   string       `json:"source_type"`
	SourceID     *domain.ID   `json:"source_id"`
	ImportJobID  *domain.ID   `json:"import_job_id"`
}
