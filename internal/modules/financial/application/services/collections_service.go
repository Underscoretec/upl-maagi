package services

// CollectionsService implements the F2a Collections workspace read: a
// read-only view of incoming payments (financial.payments) with a derived
// clearance-state label.
//
//	GET /api/v1/collections — ListCollections (list + header KPIs)
//
// No writes, no new state machine, no clearance gate — that is a later
// increment (the task note on CollectionsHandler). This service is a thin
// pass-through over the collectionsReader port, implemented by
// *repositories.CollectionsReader (financial/infrastructure/repositories) —
// the port + its DTOs live here (not in repositories) so this package never
// imports financial/infrastructure/repositories, matching the
// PaymentBatchRepository/paymentBatchRepository precedent
// (payment_batch_service.go / payment_batch_repository.go).

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// CollectionsFilter carries the Collections workspace's list query
// parameters, as read by collectionsReader.ListCollections. All
// pointer/zero-value fields are optional; nil/zero disables that filter.
type CollectionsFilter struct {
	DateFrom *time.Time
	DateTo   *time.Time
	Channel  *string // exact match on payment_method
	Search   *string // matches payer name OR reference
	// Tab selects one of: "reconciliation", "partial", "exceptions",
	// "follow_up", "import_history". nil (or "all") means no filter.
	Tab    *string
	Limit  int32
	Offset int32
}

// CollectionsRow is one Collections list row, as read by
// collectionsReader.ListCollections.
type CollectionsRow struct {
	ID                sharedDomain.ID
	Date              time.Time
	PayerName         string
	PayerSalutation   string
	PropertyUnit      string
	Channel           string
	Reference         string
	Amount            int64 // minor units
	Currency          string
	AllocatedAmount   int64
	UnallocatedAmount int64
	ClearanceState    string
}

// CollectionsKPITotals is the Collections workspace header KPI set, as read
// by collectionsReader.GetKPIs. Amounts are minor units. See
// collections.sql's GetCollectionsKPIs header comment for the exact meaning
// (and approximation caveats) of each bucket.
type CollectionsKPITotals struct {
	ReceivedThisMonthAmount int64
	ReceivedThisMonthCount  int64
	InTransitAmount         int64
	InTransitCount          int64
	ToBeMatchedAmount       int64
	ToBeMatchedCount        int64
	ReconciledAmount        int64
	ReconciledCount         int64
	ReadyToPayAmount        int64
	ReadyToPayCount         int64
	Currency                string
}

// collectionsReader is the narrow read port CollectionsService needs,
// implemented by *repositories.CollectionsReader (financial sqlc pilot pool).
type collectionsReader interface {
	ListCollections(ctx context.Context, tenantID sharedDomain.ID, filter CollectionsFilter) ([]CollectionsRow, int64, error)
	GetKPIs(ctx context.Context, tenantID sharedDomain.ID, periodFrom, periodTo time.Time) (CollectionsKPITotals, error)
}

// ListCollectionsRequest carries the Collections workspace's HTTP query
// parameters. DateFrom/DateTo bound BOTH the list rows and (when non-nil) the
// KPIs' received_this_month/reconciled window; when both are nil the KPI
// window defaults to the current calendar month-to-date (see resolveKPIPeriod).
type ListCollectionsRequest struct {
	DateFrom *time.Time
	DateTo   *time.Time
	Channel  *string
	Search   *string
	// Tab selects one of: "", "all", "reconciliation", "partial",
	// "exceptions", "follow_up", "import_history". "all" is normalized to ""
	// (no filter) before reaching the reader.
	Tab      string
	Page     int
	PageSize int
}

// CollectionsMoneyKPI is one KPI bucket's amount+count, minor units.
type CollectionsMoneyKPI struct {
	Amount   int64  `json:"amount"`
	Count    int64  `json:"count"`
	Currency string `json:"currency"`
}

// CollectionsKPIs is the Collections workspace header KPI set (API shape).
type CollectionsKPIs struct {
	ReceivedThisMonth CollectionsMoneyKPI `json:"received_this_month"`
	InTransit         CollectionsMoneyKPI `json:"in_transit"`
	ToBeMatched       CollectionsMoneyKPI `json:"to_be_matched"`
	Reconciled        CollectionsMoneyKPI `json:"reconciled"`
	ReadyToPay        CollectionsMoneyKPI `json:"ready_to_pay"`
}

// CollectionsItem is one Collections list row (API/JSON shape — snake_case
// via the struct tags, per the API conventions).
type CollectionsItem struct {
	ID                sharedDomain.ID `json:"id"`
	Date              time.Time       `json:"date"`
	PayerName         string          `json:"payer_name"`
	PayerSalutation   string          `json:"payer_salutation,omitempty"`
	PropertyUnit      string          `json:"property_unit"`
	Channel           string          `json:"channel"`
	Reference         string          `json:"reference"`
	Amount            int64           `json:"amount"`
	Currency          string          `json:"currency"`
	AllocatedAmount   int64           `json:"allocated_amount"`
	UnallocatedAmount int64           `json:"unallocated_amount"`
	ClearanceState    string          `json:"clearance_state"`
}

// ListCollectionsResponse bundles the header KPIs with the paged list — one
// round trip for the whole Collections workspace page.
type ListCollectionsResponse struct {
	KPIs       CollectionsKPIs   `json:"kpis"`
	Items      []CollectionsItem `json:"items"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalPages int               `json:"total_pages"`
}

// CollectionsService composes the Collections workspace's list + KPI reads.
type CollectionsService struct {
	reader collectionsReader
}

// NewCollectionsService builds a CollectionsService over reader (typically
// *repositories.CollectionsReader).
func NewCollectionsService(reader collectionsReader) *CollectionsService {
	return &CollectionsService{reader: reader}
}

// ListCollections returns the Collections workspace page (KPIs + list) for
// tenantID. Pagination mirrors presentation.PaginationParams' page/page_size
// convention (the HTTP handler supplies the already-defaulted values).
func (s *CollectionsService) ListCollections(ctx context.Context, tenantID sharedDomain.ID, req ListCollectionsRequest) (*ListCollectionsResponse, error) {
	tab := req.Tab
	if tab == "all" {
		tab = "" // "all" is the explicit no-filter tab.
	}
	var tabPtr *string
	if tab != "" {
		tabPtr = &tab
	}

	limit := int32(req.PageSize)
	offset := int32((req.Page - 1) * req.PageSize)

	rows, total, err := s.reader.ListCollections(ctx, tenantID, CollectionsFilter{
		DateFrom: req.DateFrom, DateTo: req.DateTo,
		Channel: req.Channel, Search: req.Search, Tab: tabPtr,
		Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	periodFrom, periodTo := resolveKPIPeriod(req.DateFrom, req.DateTo)
	kpiTotals, err := s.reader.GetKPIs(ctx, tenantID, periodFrom, periodTo)
	if err != nil {
		return nil, err
	}

	items := make([]CollectionsItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, CollectionsItem{
			ID: row.ID, Date: row.Date, PayerName: row.PayerName, PayerSalutation: row.PayerSalutation,
			PropertyUnit: row.PropertyUnit, Channel: row.Channel, Reference: row.Reference,
			Amount: row.Amount, Currency: row.Currency,
			AllocatedAmount: row.AllocatedAmount, UnallocatedAmount: row.UnallocatedAmount,
			ClearanceState: row.ClearanceState,
		})
	}

	totalPages := 0
	if req.PageSize > 0 {
		totalPages = int((total + int64(req.PageSize) - 1) / int64(req.PageSize))
	}

	return &ListCollectionsResponse{
		KPIs: CollectionsKPIs{
			ReceivedThisMonth: CollectionsMoneyKPI{Amount: kpiTotals.ReceivedThisMonthAmount, Count: kpiTotals.ReceivedThisMonthCount, Currency: kpiTotals.Currency},
			InTransit:         CollectionsMoneyKPI{Amount: kpiTotals.InTransitAmount, Count: kpiTotals.InTransitCount, Currency: kpiTotals.Currency},
			ToBeMatched:       CollectionsMoneyKPI{Amount: kpiTotals.ToBeMatchedAmount, Count: kpiTotals.ToBeMatchedCount, Currency: kpiTotals.Currency},
			Reconciled:        CollectionsMoneyKPI{Amount: kpiTotals.ReconciledAmount, Count: kpiTotals.ReconciledCount, Currency: kpiTotals.Currency},
			ReadyToPay:        CollectionsMoneyKPI{Amount: kpiTotals.ReadyToPayAmount, Count: kpiTotals.ReadyToPayCount, Currency: kpiTotals.Currency},
		},
		Items:      items,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// GetKPIs returns the Collections workspace header KPIs alone, without the
// paged list query ListCollections also runs. Used by the Financial Control
// Center aggregation (reporting's CollectionsKPIReader port adapter,
// cmd/api/main.go), which only needs the totals.
func (s *CollectionsService) GetKPIs(ctx context.Context, tenantID sharedDomain.ID, periodFrom, periodTo time.Time) (CollectionsKPITotals, error) {
	return s.reader.GetKPIs(ctx, tenantID, periodFrom, periodTo)
}

// resolveKPIPeriod mirrors PaymentCenterKPIRequest's period-resolution
// pattern: an explicit date_from/date_to narrows received_this_month/
// reconciled to that window; otherwise the window defaults to the current
// calendar month-to-date (received_this_month's literal name).
func resolveKPIPeriod(dateFrom, dateTo *time.Time) (time.Time, time.Time) {
	now := time.Now().UTC()
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	to := now
	if dateFrom != nil {
		from = *dateFrom
	}
	if dateTo != nil {
		to = *dateTo
	}
	return from, to
}
