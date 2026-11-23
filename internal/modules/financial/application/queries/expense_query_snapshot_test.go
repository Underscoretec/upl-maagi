package queries_test

// Snapshot tests for BuildExpenseSelectSQL and BuildExpenseCountSQL.
// See owner_disbursement_query_snapshot_test.go for the general strategy.

import (
	"testing"

	"maagi/internal/modules/financial/application/queries"
	"maagi/internal/shared/domain"
)

func TestBuildExpenseSelectSQL_Snapshots(t *testing.T) {
	tenantID, err := domain.ParseID("11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("parse tenant id: %v", err)
	}
	bearerID, err := domain.ParseID("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	if err != nil {
		t.Fatalf("parse bearer id: %v", err)
	}
	vendorID, err := domain.ParseID("cccccccc-cccc-cccc-cccc-cccccccccccc")
	if err != nil {
		t.Fatalf("parse vendor id: %v", err)
	}
	importJobID, err := domain.ParseID("dddddddd-dddd-dddd-dddd-dddddddddddd")
	if err != nil {
		t.Fatalf("parse import job id: %v", err)
	}

	start := "2025-01-01"
	end := "2025-12-31"
	bearerType := "owner"
	sourceType := "import"

	tests := []struct {
		name    string
		filters queries.ExpenseFilters
	}{
		{
			name: "minimal",
			filters: queries.ExpenseFilters{
				TenantID: tenantID,
				Page:     1,
				PageSize: 50,
			},
		},
		{
			name: "bearer_type_only",
			filters: queries.ExpenseFilters{
				TenantID:   tenantID,
				BearerType: &bearerType,
			},
		},
		{
			name: "full_filters_with_pagination",
			filters: queries.ExpenseFilters{
				TenantID:    tenantID,
				BearerType:  &bearerType,
				BearerID:    &bearerID,
				VendorID:    &vendorID,
				Category:    []string{"maintenance", "insurance"},
				Statuses:    []string{"approved", "paid"},
				SourceType:  &sourceType,
				ImportJobID: &importJobID,
				StartDate:   &start,
				EndDate:     &end,
				Page:        3,
				PageSize:    20,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, args, err := queries.BuildExpenseSelectSQL(tc.filters)
			if err != nil {
				t.Fatalf("BuildExpenseSelectSQL: %v", err)
			}
			checkSnapshot(t, "expense_select_"+tc.name, sql, args)
		})
	}
}

func TestBuildExpenseCountSQL_Snapshots(t *testing.T) {
	tenantID, err := domain.ParseID("11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("parse tenant id: %v", err)
	}

	start := "2025-01-01"
	end := "2025-12-31"
	bearerType := "renter"

	tests := []struct {
		name    string
		filters queries.ExpenseFilters
	}{
		{
			name: "minimal",
			filters: queries.ExpenseFilters{
				TenantID: tenantID,
			},
		},
		{
			name: "bearer_type_with_dates",
			filters: queries.ExpenseFilters{
				TenantID:   tenantID,
				BearerType: &bearerType,
				StartDate:  &start,
				EndDate:    &end,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, args, err := queries.BuildExpenseCountSQL(tc.filters)
			if err != nil {
				t.Fatalf("BuildExpenseCountSQL: %v", err)
			}
			checkSnapshot(t, "expense_count_"+tc.name, sql, args)
		})
	}
}

func TestBuildExpenseSelectSQL_EmptyTenantIDError(t *testing.T) {
	_, _, err := queries.BuildExpenseSelectSQL(queries.ExpenseFilters{})
	if err == nil {
		t.Fatal("expected error for empty TenantID, got nil")
	}
}

func TestBuildExpenseCountSQL_EmptyTenantIDError(t *testing.T) {
	_, _, err := queries.BuildExpenseCountSQL(queries.ExpenseFilters{})
	if err == nil {
		t.Fatal("expected error for empty TenantID, got nil")
	}
}
