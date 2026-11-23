package queries_test

// Snapshot tests for BuildRentPaymentSelectSQL and BuildRentPaymentCountSQL.
//
// These tests pin the exact SQL string + arg list produced by the query
// builders.  If someone changes filter semantics in the shared function
// (e.g. adds a new WHERE predicate, changes how statuses are applied, alters
// the ORDER BY) the test fails loudly — protecting both the list endpoint and
// the detail worker simultaneously.
//
// To update a snapshot after an intentional change:
//  1. Delete the corresponding .golden file under testdata/.
//  2. Re-run the tests — the new output is written automatically.
//  3. Commit both the code change and the updated .golden file.
//
// Snapshot format: the first line is the SQL string; subsequent lines are
// JSON-encoded args, one per line.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"maagi/internal/modules/rental/application/queries"
	"maagi/internal/shared/domain"
)

func TestBuildRentPaymentSelectSQL_Snapshots(t *testing.T) {
	tenantID, err := domain.ParseID("11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("parse tenant id: %v", err)
	}
	renterID, err := domain.ParseID("22222222-2222-2222-2222-222222222222")
	if err != nil {
		t.Fatalf("parse renter id: %v", err)
	}
	importJobID, err := domain.ParseID("33333333-3333-3333-3333-333333333333")
	if err != nil {
		t.Fatalf("parse import job id: %v", err)
	}

	start := "2025-01-01"
	end := "2025-12-31"
	src := "import"

	tests := []struct {
		name    string
		filters queries.RentPaymentFilters
	}{
		{
			name: "minimal_tenant_only",
			filters: queries.RentPaymentFilters{
				TenantID: tenantID,
				Page:     1,
				PageSize: 50,
			},
		},
		{
			name: "full_filters_with_pagination",
			filters: queries.RentPaymentFilters{
				TenantID:    tenantID,
				RenterID:    &renterID,
				StartDate:   &start,
				EndDate:     &end,
				Statuses:    []string{"pending", "overdue"},
				Source:      &src,
				ImportJobID: &importJobID,
				Page:        2,
				PageSize:    25,
			},
		},
		{
			name: "no_pagination",
			filters: queries.RentPaymentFilters{
				TenantID:  tenantID,
				StartDate: &start,
				EndDate:   &end,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, args, err := queries.BuildRentPaymentSelectSQL(tc.filters)
			if err != nil {
				t.Fatalf("BuildRentPaymentSelectSQL: %v", err)
			}
			checkSnapshot(t, "select_"+tc.name, sql, args)
		})
	}
}

func TestBuildRentPaymentCountSQL_Snapshots(t *testing.T) {
	tenantID, err := domain.ParseID("11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("parse tenant id: %v", err)
	}

	start := "2025-01-01"
	end := "2025-12-31"

	tests := []struct {
		name    string
		filters queries.RentPaymentFilters
	}{
		{
			name: "minimal",
			filters: queries.RentPaymentFilters{
				TenantID: tenantID,
			},
		},
		{
			name: "with_date_range_and_statuses",
			filters: queries.RentPaymentFilters{
				TenantID:  tenantID,
				StartDate: &start,
				EndDate:   &end,
				Statuses:  []string{"paid"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, args, err := queries.BuildRentPaymentCountSQL(tc.filters)
			if err != nil {
				t.Fatalf("BuildRentPaymentCountSQL: %v", err)
			}
			checkSnapshot(t, "count_"+tc.name, sql, args)
		})
	}
}

func TestBuildRentPaymentSelectSQL_EmptyTenantIDError(t *testing.T) {
	_, _, err := queries.BuildRentPaymentSelectSQL(queries.RentPaymentFilters{})
	if err == nil {
		t.Fatal("expected error for empty TenantID, got nil")
	}
	if !strings.Contains(err.Error(), "TenantID is required") {
		t.Errorf("error message mismatch: %v", err)
	}
}

func TestBuildRentPaymentCountSQL_EmptyTenantIDError(t *testing.T) {
	_, _, err := queries.BuildRentPaymentCountSQL(queries.RentPaymentFilters{})
	if err == nil {
		t.Fatal("expected error for empty TenantID, got nil")
	}
}

// ---------------------------------------------------------------------------
// Snapshot helper
// ---------------------------------------------------------------------------

// checkSnapshot compares the generated SQL+args against a golden file stored
// in testdata/<name>.golden.  On a fresh run (file absent) the golden file is
// created and the test passes.  On subsequent runs the output must match
// exactly — any drift fails the test.
func checkSnapshot(t *testing.T, name, sqlStr string, args []any) {
	t.Helper()

	goldenPath := filepath.Join("testdata", name+".golden")

	actual := buildSnapshotContent(sqlStr, args)

	existing, readErr := os.ReadFile(goldenPath)
	if readErr != nil {
		// Golden file absent — write it and pass.
		if err := os.WriteFile(goldenPath, []byte(actual), 0o644); err != nil {
			t.Fatalf("failed to write golden file %s: %v", goldenPath, err)
		}
		t.Logf("snapshot created: %s", goldenPath)
		return
	}

	if string(existing) != actual {
		t.Errorf("SQL snapshot drift detected for %q.\n\nGOLDEN:\n%s\n\nACTUAL:\n%s",
			name, string(existing), actual)
	}
}

// buildSnapshotContent serialises SQL + args into a deterministic text format.
func buildSnapshotContent(sqlStr string, args []any) string {
	var sb strings.Builder
	sb.WriteString("-- SQL\n")
	sb.WriteString(sqlStr)
	sb.WriteString("\n-- ARGS\n")
	for _, a := range args {
		b, _ := json.Marshal(a)
		sb.Write(b)
		sb.WriteByte('\n')
	}
	return sb.String()
}
