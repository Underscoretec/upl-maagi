package services

// ArrearsService backs the Arrears (Impayés) case-queue — a READ-ONLY view of
// renters who are behind on payments, aggregated per lease from overdue,
// still-outstanding invoices (due_date < now AND status IN sent/partial AND
// outstanding > 0). It is the collections/legal follow-up workqueue.
//
//	GET /api/v1/arrears — ListArrears (paged case list)
//
// No writes. Thin pass-through over the arrearsReader port, implemented by
// *repositories.ArrearsReader (financial/infrastructure/repositories) — the
// port + its DTOs live here so this package never imports repositories,
// matching the CollectionsService/collectionsReader precedent.

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ArrearsCase is one row of the arrears queue: a RENTER who is behind, with the
// aggregate outstanding across all their overdue invoices (every lease) and the
// aging (oldest overdue due-date / days overdue). Grouped per renter — the
// recovery grain — so a renter with several leases is one case.
type ArrearsCase struct {
	RenterID            string    `json:"renter_id"`
	RenterName          string    `json:"renter_name"`
	RenterSalutation    string    `json:"renter_salutation,omitempty"`
	PropertyTitle       string    `json:"property_title"`  // representative property
	PropertyCount       int       `json:"property_count"`  // distinct properties in arrears for this renter
	OutstandingAmount   int64     `json:"outstanding_amount"` // minor units
	Currency            string    `json:"currency"`
	OverdueInvoiceCount int       `json:"overdue_invoice_count"`
	OldestDueDate       time.Time `json:"oldest_due_date"`
	DaysOverdue         int       `json:"days_overdue"`
	// ActivePromise is the renter's newest open (pending/partially_kept) payment
	// promise, when one exists — so the queue can flag who has committed to pay.
	ActivePromise *ArrearsCasePromise `json:"active_promise,omitempty"`
}

// ArrearsCasePromise is the compact active-promise summary shown on an arrears row.
type ArrearsCasePromise struct {
	ID             string `json:"id"`
	PromisedAmount int64  `json:"promised_amount"` // minor units
	Currency       string `json:"currency"`
	PromisedDate   string `json:"promised_date"` // YYYY-MM-DD
	Status         string `json:"status"`
}

// ArrearsFilter carries the arrears list query parameters. MonthStart/MonthEnd
// scope to invoices whose due_date falls in [MonthStart, MonthEnd) — the
// per-month arrears cohort (the all-time cumulative view over-counts stale
// historical invoices). Always set by the service (defaults to the current month).
type ArrearsFilter struct {
	Search     *string // matches renter name or property title (ILIKE); nil disables
	MonthStart time.Time
	MonthEnd   time.Time
	Limit      int32
	Offset     int32
}

// ArrearsAgingBuckets is the case count per aging band (days overdue), for the
// aging-breakdown bar.
type ArrearsAgingBuckets struct {
	D1To7   int `json:"d1_7"`
	D8To30  int `json:"d8_30"`
	D31To60 int `json:"d31_60"`
	D60Plus int `json:"d60_plus"`
}

// ArrearsSummary is the arrears cockpit's header KPIs + aging breakdown,
// aggregated over ALL arrears cases (not the current page, and not narrowed by
// the list search) — the overall recovery picture.
type ArrearsSummary struct {
	TotalOutstanding int64               `json:"total_outstanding"` // minor units
	Currency         string              `json:"currency"`
	TenantsConcerned int                 `json:"tenants_concerned"`
	AvgOutstanding   int64               `json:"avg_outstanding"` // minor units, per concerned tenant
	AvgDaysOverdue   int                 `json:"avg_days_overdue"`
	Aging            ArrearsAgingBuckets `json:"aging"`
}

// arrearsReader is the narrow read port ArrearsService needs, implemented by
// *repositories.ArrearsReader (financial RLS-fenced pilot pool).
type arrearsReader interface {
	ListArrears(ctx context.Context, tenantID sharedDomain.ID, filter ArrearsFilter) ([]ArrearsCase, int64, error)
	GetArrearsSummary(ctx context.Context, tenantID sharedDomain.ID, monthStart, monthEnd time.Time) (ArrearsSummary, error)
}

// ListArrearsRequest carries the HTTP query parameters. Month is "YYYY-MM"
// (empty → current month); the service resolves it to a [start, end) window.
type ListArrearsRequest struct {
	Search   *string
	Month    string
	Page     int
	PageSize int
}

// ListArrearsResponse is the paged arrears-queue payload plus the cockpit
// summary (KPIs + aging breakdown over all cases).
type ListArrearsResponse struct {
	Summary  ArrearsSummary `json:"summary"`
	Cases    []ArrearsCase  `json:"cases"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
	// Month the view is scoped to ("YYYY-MM").
	Month string `json:"month"`
}

// resolveMonthWindow parses "YYYY-MM" (empty → current month, UTC) into a
// [start, nextMonthStart) window.
func resolveMonthWindow(month string) (start, end time.Time, resolved string) {
	now := time.Now().UTC()
	y, m := now.Year(), now.Month()
	if month != "" {
		if parsed, err := time.Parse("2006-01", month); err == nil {
			y, m = parsed.Year(), parsed.Month()
		}
	}
	start = time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
	end = start.AddDate(0, 1, 0)
	return start, end, start.Format("2006-01")
}

// ArrearsService is the read service for the arrears queue.
type ArrearsService struct {
	reader arrearsReader
}

// NewArrearsService builds the service over the arrears reader.
func NewArrearsService(reader arrearsReader) *ArrearsService {
	return &ArrearsService{reader: reader}
}

// ListArrears returns a page of arrears cases for the tenant, ordered oldest-
// overdue first (most urgent).
func (s *ArrearsService) ListArrears(ctx context.Context, tenantID sharedDomain.ID, req ListArrearsRequest) (ListArrearsResponse, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	monthStart, monthEnd, month := resolveMonthWindow(req.Month)

	cases, total, err := s.reader.ListArrears(ctx, tenantID, ArrearsFilter{
		Search:     req.Search,
		MonthStart: monthStart,
		MonthEnd:   monthEnd,
		Limit:      int32(pageSize),
		Offset:     int32((page - 1) * pageSize),
	})
	if err != nil {
		return ListArrearsResponse{}, err
	}
	if cases == nil {
		cases = []ArrearsCase{}
	}

	// Summary is the month's whole-picture header (all cases that month,
	// ignoring search/page).
	summary, err := s.reader.GetArrearsSummary(ctx, tenantID, monthStart, monthEnd)
	if err != nil {
		return ListArrearsResponse{}, err
	}
	if summary.Currency == "" {
		summary.Currency = "XOF"
	}

	return ListArrearsResponse{Summary: summary, Cases: cases, Total: total, Page: page, PageSize: pageSize, Month: month}, nil
}
