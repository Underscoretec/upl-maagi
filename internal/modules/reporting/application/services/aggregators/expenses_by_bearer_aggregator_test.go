package aggregators

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	rollupCmds "maagi/internal/modules/reporting/application/commands"
	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Rollup totals correctness
// ---------------------------------------------------------------------------

func TestExpensesByBearerAggregator_Rollup_Totals(t *testing.T) {
	db, mock := newSQLMock(t)
	aggr := NewExpensesByBearerAggregator(db)

	tenantID := domain.NewID()
	ownerID := domain.NewID()

	// Main aggregation query — two rows: owner, 2024, maintenance=30000; owner, 2025, utilities=20000.
	mock.ExpectQuery(`SELECT`).
		WillReturnRows(sqlmock.NewRows([]string{"bearer_type", "bearer_id", "year", "category", "amount"}).
			AddRow("owner", ownerID.String(), 2024, "maintenance", int64(30000)).
			AddRow("owner", ownerID.String(), 2025, "utilities", int64(20000)),
		)

	// Hydration for owners.
	mock.ExpectQuery(`SELECT`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "code", "display_name", "salutation", "property_count"}).
			AddRow(ownerID.String(), "O001", "SCI Immo", "", 3),
		)
	// hydrateRentersForBearer returns early when len(renterIDs)==0, so no SQL is issued.

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:    tenantID,
		ReportType:  reportingDomain.RollupTypeExpensesByBearer,
		Granularity: reportingDomain.GranularityRollup,
		Format:      "json",
		Params: &rollupCmds.ExpensesByBearerParams{
			Page: 1, PageSize: 50,
		},
	}

	result, err := aggr.Aggregate(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Aggregate returned error: %v", err)
	}

	rollup, ok := result.(*reportingDomain.AgencyExpenseBearerRollup)
	if !ok {
		t.Fatalf("result type: got %T, want *AgencyExpenseBearerRollup", result)
	}

	if len(rollup.Bearers) != 1 {
		t.Fatalf("bearer count: got %d, want 1", len(rollup.Bearers))
	}
	b := rollup.Bearers[0]
	if b.BearerType != "owner" {
		t.Errorf("bearer_type: got %q, want owner", b.BearerType)
	}
	if b.BearerName != "SCI Immo" {
		t.Errorf("bearer_name: got %q, want SCI Immo", b.BearerName)
	}

	// Total = 30000 + 20000 = 50000 XOF.
	if b.Total != 50000 {
		t.Errorf("total: got %d, want 50000", b.Total)
	}

	// Two year-category rows.
	if len(b.ByYearAndCategory) != 2 {
		t.Fatalf("by_year_and_category count: got %d, want 2", len(b.ByYearAndCategory))
	}

	// First row should be year=2024 category=maintenance (sorted by year).
	if b.ByYearAndCategory[0].Year != 2024 || b.ByYearAndCategory[0].Category != "maintenance" {
		t.Errorf("first bucket: got year=%d cat=%q, want 2024 maintenance",
			b.ByYearAndCategory[0].Year, b.ByYearAndCategory[0].Category)
	}

	// Tenant totals.
	if rollup.Totals.TotalExpenses != 50000 {
		t.Errorf("totals.total_expenses: got %d, want 50000", rollup.Totals.TotalExpenses)
	}

	// by_bearer_type aggregation.
	ownerBT, ok := rollup.Totals.ByBearerType["owner"]
	if !ok {
		t.Fatal("by_bearer_type[owner] missing")
	}
	if ownerBT.Amount != 50000 {
		t.Errorf("by_bearer_type[owner].amount: got %d, want 50000", ownerBT.Amount)
	}

	// _links populated.
	if b.Links.Bearer == "" || b.Links.Expenses == "" {
		t.Errorf("_links not populated: %+v", b.Links)
	}
	// Owner links should include /owners/<id>.
	expectedBearerLink := "/api/v1/owners/" + ownerID.String()
	if b.Links.Bearer != expectedBearerLink {
		t.Errorf("links.bearer: got %q, want %q", b.Links.Bearer, expectedBearerLink)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet mock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Detail pagination
// ---------------------------------------------------------------------------

func TestExpensesByBearerAggregator_Detail_Pagination(t *testing.T) {
	db, mock := newSQLMock(t)
	aggr := NewExpensesByBearerAggregator(db)

	tenantID := domain.NewID()
	expenseID := domain.NewID()

	// COUNT query.
	mock.ExpectQuery(`SELECT COUNT`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(7)))

	// Data query — one row returned.
	mock.ExpectQuery(`SELECT`).
		WillReturnRows(sqlmock.NewRows([]string{
			"expense_id", "bearer_type", "bearer_id",
			"bearer_label", "bearer_name",
			"property_id", "vendor_id", "vendor_name",
			"category", "description",
			"amount", "tax_amount", "total_amount", "currency",
			"incurred_date", "paid_date",
			"status", "source_type", "source_id", "import_job_id",
		}).AddRow(
			expenseID.String(), "owner", nil,
			"O001", "SCI Immo",
			nil, nil, "",
			"maintenance", "Roof repair",
			int64(15000), int64(0), int64(15000), "XOF",
			"2025-03-15", "",
			"paid", "manual", nil, nil,
		))

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:    tenantID,
		ReportType:  reportingDomain.RollupTypeExpensesByBearer,
		Granularity: reportingDomain.GranularityDetail,
		Format:      "json",
		Params: &rollupCmds.ExpensesByBearerParams{
			Page: 3, PageSize: 2,
		},
	}

	result, err := aggr.Aggregate(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Aggregate returned error: %v", err)
	}

	detail, ok := result.(*ExpensesByBearerDetailResult)
	if !ok {
		t.Fatalf("result type: got %T, want *ExpensesByBearerDetailResult", result)
	}

	if detail.Page != 3 {
		t.Errorf("page: got %d, want 3", detail.Page)
	}
	if detail.TotalRows != 7 {
		t.Errorf("total_rows: got %d, want 7", detail.TotalRows)
	}
	// total_pages = ceil(7/2) = 4.
	if detail.TotalPages != 4 {
		t.Errorf("total_pages: got %d, want 4", detail.TotalPages)
	}
	if len(detail.Rows) != 1 {
		t.Fatalf("row count: got %d, want 1", len(detail.Rows))
	}

	row := detail.Rows[0]
	if row.Category != "maintenance" {
		t.Errorf("category: got %q, want maintenance", row.Category)
	}
	if row.TotalAmount != 15000 {
		t.Errorf("total_amount: got %d, want 15000", row.TotalAmount)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet mock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Bearer-type filter is respected (SQL injection safety check)
// ---------------------------------------------------------------------------

func TestExpensesByBearerAggregator_Rollup_BearerTypeFilter(t *testing.T) {
	db, mock := newSQLMock(t)
	aggr := NewExpensesByBearerAggregator(db)

	tenantID := domain.NewID()

	// The query must include the bearer_type arg as a positional parameter,
	// NOT interpolated into the SQL string. We use QueryMatcherRegexp so we
	// check the args passed to WithArgs rather than exact SQL.
	mock.ExpectQuery(`SELECT`).
		// tenantID, nil (start), nil (end), "owner" (bearer_type)
		WithArgs(tenantID.String(), nil, nil, "owner").
		WillReturnRows(sqlmock.NewRows([]string{"bearer_type", "bearer_id", "year", "category", "amount"}))

	// hydrateOwners and hydrateRentersForBearer both return early when their
	// respective ID slices are empty — no additional SQL is issued.

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:    tenantID,
		ReportType:  reportingDomain.RollupTypeExpensesByBearer,
		Granularity: reportingDomain.GranularityRollup,
		Format:      "json",
		Params: &rollupCmds.ExpensesByBearerParams{
			BearerType: "owner",
			Page:       1, PageSize: 50,
		},
	}

	result, err := aggr.Aggregate(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Aggregate returned error: %v", err)
	}

	rollup := result.(*reportingDomain.AgencyExpenseBearerRollup)
	if len(rollup.Bearers) != 0 {
		t.Errorf("expected 0 bearers, got %d", len(rollup.Bearers))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet mock expectations (bearer_type should be positional param): %v", err)
	}
}

// ---------------------------------------------------------------------------
// Wrong params type
// ---------------------------------------------------------------------------

func TestExpensesByBearerAggregator_WrongParamsType(t *testing.T) {
	db, mock := newSQLMock(t)
	_ = mock
	aggr := NewExpensesByBearerAggregator(db)

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:    domain.NewID(),
		ReportType:  reportingDomain.RollupTypeExpensesByBearer,
		Granularity: reportingDomain.GranularityRollup,
		Format:      "json",
		Params:      &rollupCmds.RenterBalancesParams{}, // wrong type
	}

	_, err := aggr.Aggregate(context.Background(), cmd)
	if err == nil {
		t.Fatal("expected error for wrong params type, got nil")
	}
}
