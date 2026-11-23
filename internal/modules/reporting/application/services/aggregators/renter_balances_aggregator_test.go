package aggregators

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	rollupCmds "maagi/internal/modules/reporting/application/commands"
	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// newSQLMock creates a *sql.DB backed by go-sqlmock. The aggregators run raw
// database/sql queries (via resolveRunner's fallback when ctx carries no RLS
// tx), so no GORM wrapper is needed.
func newSQLMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp),
		sqlmock.MonitorPingsOption(false),
	)
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	return sqlDB, mock
}

// ---------------------------------------------------------------------------
// Rollup totals correctness
// ---------------------------------------------------------------------------

func TestRenterBalancesAggregator_Rollup_Totals(t *testing.T) {
	db, mock := newSQLMock(t)
	aggr := NewRenterBalancesAggregator(db)

	tenantID := domain.NewID()
	renterID := domain.NewID()
	leaseID1 := domain.NewID()
	leaseID2 := domain.NewID()

	// Main aggregation query returns 4 (lease, year) tuples — two leases,
	// each with two years. The aggregator folds these into per-lease rows
	// AND a top-level renter by_year (sums across leases).
	mock.ExpectQuery(`FROM rental\.rent_payments`).
		WillReturnRows(sqlmock.NewRows([]string{"renter_id", "lease_id", "lease_number", "year", "due", "paid", "outstanding"}).
			AddRow(renterID.String(), leaseID1.String(), "L-001", 2024, int64(60000), int64(50000), int64(10000)).
			AddRow(renterID.String(), leaseID1.String(), "L-001", 2025, int64(30000), int64(20000), int64(10000)).
			AddRow(renterID.String(), leaseID2.String(), "L-002", 2024, int64(40000), int64(30000), int64(10000)).
			AddRow(renterID.String(), leaseID2.String(), "L-002", 2025, int64(20000), int64(10000), int64(10000)),
		)

	// Hydration: renter info (id, code, display_name). Leases no longer
	// require a separate query — they come from the main aggregation.
	mock.ExpectQuery(`FROM financial\.invoices`).
		WillReturnRows(sqlmock.NewRows([]string{"renter_id", "lease_id", "lease_number", "year", "due", "paid", "outstanding"}))

	mock.ExpectQuery(`FROM rental\.renters`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "renter_code", "display_name"}).
			AddRow(renterID.String(), "R001", "Alice Dupont"),
		)

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:    tenantID,
		ReportType:  reportingDomain.RollupTypeRenterBalances,
		Granularity: reportingDomain.GranularityRollup,
		Format:      "json",
		Params: &rollupCmds.RenterBalancesParams{
			Page: 1, PageSize: 50,
		},
	}

	result, err := aggr.Aggregate(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Aggregate returned error: %v", err)
	}

	rollup, ok := result.(*reportingDomain.AgencyRenterBalanceRollup)
	if !ok {
		t.Fatalf("result type: got %T, want *AgencyRenterBalanceRollup", result)
	}

	// One renter with two year rows.
	if len(rollup.Renters) != 1 {
		t.Fatalf("renter count: got %d, want 1", len(rollup.Renters))
	}
	r := rollup.Renters[0]
	if r.RenterCode != "R001" {
		t.Errorf("renter_code: got %q, want R001", r.RenterCode)
	}
	if r.RenterName != "Alice Dupont" {
		t.Errorf("renter_name: got %q, want Alice Dupont", r.RenterName)
	}
	if len(r.ByYear) != 2 {
		t.Fatalf("by_year count: got %d, want 2", len(r.ByYear))
	}

	// Total due summed across both leases × both years
	// = (60000 + 30000) + (40000 + 20000) = 150000 XOF minor units.
	if r.TotalDue != 150000 {
		t.Errorf("total_due: got %d, want 150000", r.TotalDue)
	}
	if r.TotalPaid != 110000 {
		t.Errorf("total_paid: got %d, want 110000", r.TotalPaid)
	}
	if r.Outstanding != 40000 {
		t.Errorf("outstanding: got %d, want 40000", r.Outstanding)
	}

	// Tenant-wide totals match.
	if rollup.Totals.TotalDue != 150000 {
		t.Errorf("totals.total_due: got %d, want 150000", rollup.Totals.TotalDue)
	}
	if rollup.Totals.RenterCount != 1 {
		t.Errorf("totals.renter_count: got %d, want 1", rollup.Totals.RenterCount)
	}
	if rollup.Currency != "XOF" {
		t.Errorf("currency: got %q, want XOF", rollup.Currency)
	}

	// _links are populated.
	if r.Links.Renter == "" || r.Links.Leases == "" || r.Links.Payments == "" {
		t.Errorf("_links not populated: %+v", r.Links)
	}

	// Per-lease breakdown derived from the main aggregation.
	if len(r.Leases) != 2 {
		t.Fatalf("leases count: got %d, want 2", len(r.Leases))
	}
	if r.Leases[0].LeaseNumber != "L-001" || r.Leases[1].LeaseNumber != "L-002" {
		t.Errorf("lease numbers: got %v", r.Leases)
	}
	if r.LeaseCount != 2 {
		t.Errorf("lease_count: got %d, want 2", r.LeaseCount)
	}

	// Per-lease totals: L-001 = 60000+30000 due / 50000+20000 paid.
	l1 := r.Leases[0]
	if l1.TotalDue != 90000 || l1.TotalPaid != 70000 || l1.Outstanding != 20000 {
		t.Errorf("L-001 totals: got %+v", l1)
	}
	if len(l1.ByYear) != 2 || l1.ByYear[0].Year != 2024 || l1.ByYear[1].Year != 2025 {
		t.Errorf("L-001 by_year: got %+v", l1.ByYear)
	}

	// Renter by_year aggregates across both leases per year.
	yearTotals := make(map[int]int64)
	for _, y := range r.ByYear {
		yearTotals[y.Year] = y.Due
	}
	if yearTotals[2024] != 100000 {
		t.Errorf("renter 2024 due: got %d, want 100000", yearTotals[2024])
	}
	if yearTotals[2025] != 50000 {
		t.Errorf("renter 2025 due: got %d, want 50000", yearTotals[2025])
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet mock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Multi-tenant isolation: query must include tenant_id predicate
// ---------------------------------------------------------------------------

func TestRenterBalancesAggregator_Rollup_TenantIsolation(t *testing.T) {
	db, mock := newSQLMock(t)
	aggr := NewRenterBalancesAggregator(db)

	tenantID := domain.NewID()

	// Expect the query to be called with tenantID as first arg.
	// The exact SQL is matched by regex; the important invariant is that
	// the first positional arg is the tenantID string.
	mock.ExpectQuery(`FROM rental\.rent_payments`).
		WithArgs(tenantID.String(), nil, nil, nil).
		WillReturnRows(sqlmock.NewRows([]string{"renter_id", "lease_id", "lease_number", "year", "due", "paid", "outstanding"}))

	// IF-7 — the invoice-mode source runs after the schedule query (empty here).
	mock.ExpectQuery(`FROM financial\.invoices`).
		WithArgs(tenantID.String(), nil, nil).
		WillReturnRows(sqlmock.NewRows([]string{"renter_id", "lease_id", "lease_number", "year", "due", "paid", "outstanding"}))

	// Hydration queries don't fire when no renters were aggregated, but the
	// short-circuit check inside hydrateRenters returns early before the SQL
	// is issued — no expectation needed here.

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:    tenantID,
		ReportType:  reportingDomain.RollupTypeRenterBalances,
		Granularity: reportingDomain.GranularityRollup,
		Format:      "json",
		Params:      &rollupCmds.RenterBalancesParams{Page: 1, PageSize: 50},
	}

	result, err := aggr.Aggregate(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Aggregate returned error: %v", err)
	}

	rollup, ok := result.(*reportingDomain.AgencyRenterBalanceRollup)
	if !ok {
		t.Fatalf("result type: got %T", result)
	}
	if len(rollup.Renters) != 0 {
		t.Errorf("expected 0 renters for empty result, got %d", len(rollup.Renters))
	}
}

// ---------------------------------------------------------------------------
// Detail pagination: LIMIT/OFFSET bound to page/page_size
// ---------------------------------------------------------------------------

func TestRenterBalancesAggregator_Detail_Pagination(t *testing.T) {
	db, mock := newSQLMock(t)
	aggr := NewRenterBalancesAggregator(db)

	tenantID := domain.NewID()
	renterID := domain.NewID()
	leaseID := domain.NewID()
	paymentID := domain.NewID()

	// IF-7 — two count queries (schedule rent_payments + invoice ledger), summed.
	mock.ExpectQuery(`COUNT\(\*\)[\s\S]*rental\.rent_payments`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(2)))
	mock.ExpectQuery(`COUNT\(\*\)[\s\S]*financial\.invoices`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(1)))

	// Data query — UNION ALL of both sources; return one row.
	mock.ExpectQuery(`UNION ALL`).
		WillReturnRows(sqlmock.NewRows([]string{
			"payment_id", "lease_id", "lease_number", "renter_id",
			"renter_code", "renter_name", "property_id", "unit_id",
			"period_start", "period_end", "due_date",
			"total_amount", "paid_amount", "balance", "late_fee",
			"status", "source", "import_job_id", "currency",
		}).AddRow(
			paymentID.String(), leaseID.String(), "L-001", renterID.String(),
			"R001", "Alice Dupont", nil, nil,
			"2025-01-01", "2025-01-31", "2025-02-05",
			int64(50000), int64(50000), int64(0), int64(0),
			"paid", "manual", nil, "XOF",
		))

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:    tenantID,
		ReportType:  reportingDomain.RollupTypeRenterBalances,
		Granularity: reportingDomain.GranularityDetail,
		Format:      "json",
		Params: &rollupCmds.RenterBalancesParams{
			Page: 2, PageSize: 1,
		},
	}

	result, err := aggr.Aggregate(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Aggregate returned error: %v", err)
	}

	detail, ok := result.(*RenterBalanceDetailResult)
	if !ok {
		t.Fatalf("result type: got %T, want *RenterBalanceDetailResult", result)
	}

	if detail.Page != 2 {
		t.Errorf("page: got %d, want 2", detail.Page)
	}
	if detail.PageSize != 1 {
		t.Errorf("page_size: got %d, want 1", detail.PageSize)
	}
	if detail.TotalRows != 3 {
		t.Errorf("total_rows: got %d, want 3", detail.TotalRows)
	}
	if detail.TotalPages != 3 {
		t.Errorf("total_pages: got %d, want 3", detail.TotalPages)
	}
	if len(detail.Rows) != 1 {
		t.Fatalf("row count: got %d, want 1", len(detail.Rows))
	}

	row := detail.Rows[0]
	if row.Status != "paid" {
		t.Errorf("status: got %q, want paid", row.Status)
	}
	if row.TotalAmount != 50000 {
		t.Errorf("total_amount: got %d, want 50000", row.TotalAmount)
	}
	if row.Currency != "XOF" {
		t.Errorf("currency: got %q, want XOF", row.Currency)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet mock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// min_outstanding filter applied post-aggregation
// ---------------------------------------------------------------------------

func TestRenterBalancesAggregator_Rollup_MinOutstandingFilter(t *testing.T) {
	db, mock := newSQLMock(t)
	aggr := NewRenterBalancesAggregator(db)

	tenantID := domain.NewID()
	renterID1 := domain.NewID()
	renterID2 := domain.NewID()
	leaseID1 := domain.NewID()
	leaseID2 := domain.NewID()

	// Two renters, one lease each: renter1 outstanding=5000, renter2=50000.
	mock.ExpectQuery(`FROM rental\.rent_payments`).
		WillReturnRows(sqlmock.NewRows([]string{"renter_id", "lease_id", "lease_number", "year", "due", "paid", "outstanding"}).
			AddRow(renterID1.String(), leaseID1.String(), "L-100", 2025, int64(10000), int64(5000), int64(5000)).
			AddRow(renterID2.String(), leaseID2.String(), "L-200", 2025, int64(60000), int64(10000), int64(50000)),
		)

	// Hydration: only renter2 survives the min_outstanding filter.
	mock.ExpectQuery(`FROM financial\.invoices`).
		WillReturnRows(sqlmock.NewRows([]string{"renter_id", "lease_id", "lease_number", "year", "due", "paid", "outstanding"}))

	mock.ExpectQuery(`FROM rental\.renters`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "renter_code", "display_name"}).
			AddRow(renterID2.String(), "R002", "Bob Martin"),
		)

	minOutstanding := int64(20000)
	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:    tenantID,
		ReportType:  reportingDomain.RollupTypeRenterBalances,
		Granularity: reportingDomain.GranularityRollup,
		Format:      "json",
		Params: &rollupCmds.RenterBalancesParams{
			Page: 1, PageSize: 50,
			MinOutstanding: &minOutstanding,
		},
	}

	result, err := aggr.Aggregate(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Aggregate returned error: %v", err)
	}

	rollup := result.(*reportingDomain.AgencyRenterBalanceRollup)

	// Only renter2 (outstanding=50000 >= 20000) should survive.
	if len(rollup.Renters) != 1 {
		t.Fatalf("renter count after filter: got %d, want 1", len(rollup.Renters))
	}
	if rollup.Renters[0].RenterCode != "R002" {
		t.Errorf("expected R002 to survive filter, got %q", rollup.Renters[0].RenterCode)
	}
}

// ---------------------------------------------------------------------------
// Wrong params type returns error (no SQL query fired)
// ---------------------------------------------------------------------------

func TestRenterBalancesAggregator_WrongParamsType(t *testing.T) {
	db, mock := newSQLMock(t)
	_ = mock
	aggr := NewRenterBalancesAggregator(db)

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:    domain.NewID(),
		ReportType:  reportingDomain.RollupTypeRenterBalances,
		Granularity: reportingDomain.GranularityRollup,
		Format:      "json",
		Params:      &rollupCmds.OwnerDisbursementsParams{}, // wrong type
	}

	_, err := aggr.Aggregate(context.Background(), cmd)
	if err == nil {
		t.Fatal("expected error for wrong params type, got nil")
	}
}

// IF-7 — detail mode merges invoice-mode rows (from the invoice ledger) with
// schedule-mode rows (from rent_payments) in one paginated result.
func TestRenterBalancesAggregator_Detail_MergesInvoiceRows(t *testing.T) {
	db, mock := newSQLMock(t)
	aggr := NewRenterBalancesAggregator(db)

	tenantID := domain.NewID()
	renterID := domain.NewID()
	schedLease := domain.NewID()
	invLease := domain.NewID()

	// counts: 1 schedule + 1 invoice = 2.
	mock.ExpectQuery(`COUNT\(\*\)[\s\S]*rental\.rent_payments`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(1)))
	mock.ExpectQuery(`COUNT\(\*\)[\s\S]*financial\.invoices`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(1)))

	cols := []string{
		"payment_id", "lease_id", "lease_number", "renter_id",
		"renter_code", "renter_name", "property_id", "unit_id",
		"period_start", "period_end", "due_date",
		"total_amount", "paid_amount", "balance", "late_fee",
		"status", "source", "import_job_id", "currency",
	}
	mock.ExpectQuery(`UNION ALL`).
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow(domain.NewID().String(), schedLease.String(), "L-SCHED", renterID.String(),
				"R001", "Alice Dupont", nil, nil,
				"2025-01-01", "2025-01-31", "2025-02-05",
				int64(50000), int64(20000), int64(30000), int64(0),
				"overdue", "manual", nil, "XOF").
			AddRow(domain.NewID().String(), invLease.String(), "L-INV", renterID.String(),
				"R001", "Alice Dupont", nil, nil,
				"2026-08-01", "2026-08-31", "2026-08-05",
				int64(200000), int64(0), int64(200000), int64(0),
				"sent", "invoice", nil, "XOF"))

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:    tenantID,
		ReportType:  reportingDomain.RollupTypeRenterBalances,
		Granularity: reportingDomain.GranularityDetail,
		Format:      "json",
		Params:      &rollupCmds.RenterBalancesParams{Page: 1, PageSize: 50},
	}

	result, err := aggr.Aggregate(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Aggregate returned error: %v", err)
	}
	detail := result.(*RenterBalanceDetailResult)
	if detail.TotalRows != 2 {
		t.Errorf("total_rows: got %d, want 2 (1 schedule + 1 invoice)", detail.TotalRows)
	}
	if len(detail.Rows) != 2 {
		t.Fatalf("row count: got %d, want 2", len(detail.Rows))
	}
	var sawSchedule, sawInvoice bool
	for _, r := range detail.Rows {
		switch r.Source {
		case "manual":
			sawSchedule = true
		case "invoice":
			sawInvoice = true
			if r.Balance != 200000 {
				t.Errorf("invoice row balance: got %d, want 200000", r.Balance)
			}
		}
	}
	if !sawSchedule || !sawInvoice {
		t.Errorf("expected both a schedule and an invoice row; sawSchedule=%v sawInvoice=%v", sawSchedule, sawInvoice)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet mock expectations: %v", err)
	}
}
