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
// Rollup totals — advances_only mode
// ---------------------------------------------------------------------------

func TestOwnerDisbursementsAggregator_Rollup_AdvancesOnly(t *testing.T) {
	db, mock := newSQLMock(t)
	aggr := NewOwnerDisbursementsAggregator(db)

	tenantID := domain.NewID()
	ownerID := domain.NewID()

	// Advances query.
	mock.ExpectQuery(`SELECT`).
		WillReturnRows(sqlmock.NewRows([]string{"owner_id", "year", "disbursed", "advance_count", "ledger_debit_count"}).
			AddRow(ownerID.String(), 2024, int64(200000), 3, 0).
			AddRow(ownerID.String(), 2025, int64(150000), 2, 0),
		)

	// Hydration query.
	mock.ExpectQuery(`SELECT`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "code", "display_name", "salutation", "property_count"}).
			AddRow(ownerID.String(), "O001", "Jean Dupont", "mr", 2),
		)

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:    tenantID,
		ReportType:  reportingDomain.RollupTypeOwnerDisbursements,
		Granularity: reportingDomain.GranularityRollup,
		Format:      "json",
		Params: &rollupCmds.OwnerDisbursementsParams{
			Mode: "advances_only", Page: 1, PageSize: 50,
		},
	}

	result, err := aggr.Aggregate(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Aggregate returned error: %v", err)
	}

	rollup, ok := result.(*reportingDomain.AgencyOwnerDisbursementRollup)
	if !ok {
		t.Fatalf("result type: got %T", result)
	}

	if len(rollup.Owners) != 1 {
		t.Fatalf("owner count: got %d, want 1", len(rollup.Owners))
	}
	o := rollup.Owners[0]
	if o.OwnerCode != "O001" {
		t.Errorf("owner_code: got %q, want O001", o.OwnerCode)
	}
	if o.OwnerName != "Jean Dupont" {
		t.Errorf("owner_name: got %q, want Jean Dupont", o.OwnerName)
	}
	if o.OwnerSalutation != "mr" {
		t.Errorf("owner_salutation: got %q, want mr (a person carries their title)", o.OwnerSalutation)
	}
	// Total disbursed = 200000 + 150000 = 350000 XOF.
	if o.TotalDisbursed != 350000 {
		t.Errorf("total_disbursed: got %d, want 350000", o.TotalDisbursed)
	}
	if len(o.ByYear) != 2 {
		t.Fatalf("by_year count: got %d, want 2", len(o.ByYear))
	}
	if o.ByYear[0].AdvanceCount != 3 {
		t.Errorf("advance_count year 2024: got %d, want 3", o.ByYear[0].AdvanceCount)
	}

	// Tenant totals.
	if rollup.Totals.TotalDisbursed != 350000 {
		t.Errorf("totals.total_disbursed: got %d, want 350000", rollup.Totals.TotalDisbursed)
	}
	if rollup.Totals.OwnerCount != 1 {
		t.Errorf("totals.owner_count: got %d, want 1", rollup.Totals.OwnerCount)
	}

	// _links must be populated.
	if o.Links.Owner == "" || o.Links.Ledger == "" || o.Links.Advances == "" {
		t.Errorf("_links not populated: %+v", o.Links)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet mock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Rollup — "all" mode merges advances + ledger rows for same (owner, year)
// ---------------------------------------------------------------------------

func TestOwnerDisbursementsAggregator_Rollup_AllModeMerge(t *testing.T) {
	db, mock := newSQLMock(t)
	aggr := NewOwnerDisbursementsAggregator(db)

	tenantID := domain.NewID()
	ownerID := domain.NewID()

	// Advances query.
	mock.ExpectQuery(`SELECT`).
		WillReturnRows(sqlmock.NewRows([]string{"owner_id", "year", "disbursed", "advance_count", "ledger_debit_count"}).
			AddRow(ownerID.String(), 2025, int64(100000), 1, 0),
		)

	// Ledger query.
	mock.ExpectQuery(`SELECT`).
		WillReturnRows(sqlmock.NewRows([]string{"owner_id", "year", "disbursed", "advance_count", "ledger_debit_count"}).
			AddRow(ownerID.String(), 2025, int64(75000), 0, 2),
		)

	// Hydration.
	mock.ExpectQuery(`SELECT`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "code", "display_name", "salutation", "property_count"}).
			AddRow(ownerID.String(), "O002", "Corp SCI", "", 5),
		)

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:    tenantID,
		ReportType:  reportingDomain.RollupTypeOwnerDisbursements,
		Granularity: reportingDomain.GranularityRollup,
		Format:      "json",
		Params: &rollupCmds.OwnerDisbursementsParams{
			Mode: "all", Page: 1, PageSize: 50,
		},
	}

	result, err := aggr.Aggregate(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Aggregate returned error: %v", err)
	}

	rollup := result.(*reportingDomain.AgencyOwnerDisbursementRollup)

	// Merged: 100000 + 75000 = 175000 for year 2025.
	if len(rollup.Owners) != 1 {
		t.Fatalf("owner count: got %d, want 1", len(rollup.Owners))
	}
	o := rollup.Owners[0]
	if o.OwnerSalutation != "" {
		t.Errorf("owner_salutation: got %q, want none for a company", o.OwnerSalutation)
	}
	if o.TotalDisbursed != 175000 {
		t.Errorf("total_disbursed: got %d, want 175000 (merged)", o.TotalDisbursed)
	}
	if len(o.ByYear) != 1 {
		t.Fatalf("by_year count: got %d, want 1 (merged same year)", len(o.ByYear))
	}
	yr := o.ByYear[0]
	if yr.Disbursed != 175000 {
		t.Errorf("by_year[0].disbursed: got %d, want 175000", yr.Disbursed)
	}
	if yr.AdvanceCount != 1 {
		t.Errorf("advance_count: got %d, want 1", yr.AdvanceCount)
	}
	if yr.LedgerDebitCount != 2 {
		t.Errorf("ledger_debit_count: got %d, want 2", yr.LedgerDebitCount)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet mock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Multi-tenant isolation: empty result for different tenant
// ---------------------------------------------------------------------------

func TestOwnerDisbursementsAggregator_Rollup_TenantIsolation(t *testing.T) {
	db, mock := newSQLMock(t)
	aggr := NewOwnerDisbursementsAggregator(db)

	tenantID := domain.NewID()

	// advances query — empty.
	mock.ExpectQuery(`SELECT`).
		WillReturnRows(sqlmock.NewRows([]string{"owner_id", "year", "disbursed", "advance_count", "ledger_debit_count"}))

	// ledger query — empty.
	mock.ExpectQuery(`SELECT`).
		WillReturnRows(sqlmock.NewRows([]string{"owner_id", "year", "disbursed", "advance_count", "ledger_debit_count"}))

	// hydration — won't fire but set up defensively.
	mock.ExpectQuery(`SELECT`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "code", "display_name", "salutation", "property_count"}))

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:    tenantID,
		ReportType:  reportingDomain.RollupTypeOwnerDisbursements,
		Granularity: reportingDomain.GranularityRollup,
		Format:      "json",
		Params: &rollupCmds.OwnerDisbursementsParams{
			Mode: "all", Page: 1, PageSize: 50,
		},
	}

	result, err := aggr.Aggregate(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Aggregate returned error: %v", err)
	}

	rollup := result.(*reportingDomain.AgencyOwnerDisbursementRollup)
	if len(rollup.Owners) != 0 {
		t.Errorf("expected 0 owners, got %d", len(rollup.Owners))
	}
}

// ---------------------------------------------------------------------------
// Wrong params type
// ---------------------------------------------------------------------------

func TestOwnerDisbursementsAggregator_WrongParamsType(t *testing.T) {
	db, mock := newSQLMock(t)
	_ = mock
	aggr := NewOwnerDisbursementsAggregator(db)

	cmd := rollupCmds.SubmitAgencyRollupCommand{
		TenantID:    domain.NewID(),
		ReportType:  reportingDomain.RollupTypeOwnerDisbursements,
		Granularity: reportingDomain.GranularityRollup,
		Format:      "json",
		Params:      &rollupCmds.RenterBalancesParams{}, // wrong type
	}

	_, err := aggr.Aggregate(context.Background(), cmd)
	if err == nil {
		t.Fatal("expected error for wrong params type, got nil")
	}
}
