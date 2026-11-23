package queries_test

// Snapshot tests for BuildOwnerAdvanceSelectSQL, BuildOwnerAdvanceCountSQL,
// BuildOwnerLedgerSelectSQL, BuildOwnerLedgerCountSQL.
//
// See rent_payment_query_snapshot_test.go (in the rental module) for the
// general snapshot strategy.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"maagi/internal/modules/financial/application/queries"
	"maagi/internal/shared/domain"
)

func TestBuildOwnerAdvanceSelectSQL_Snapshots(t *testing.T) {
	tenantID, err := domain.ParseID("11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("parse tenant id: %v", err)
	}
	ownerID, err := domain.ParseID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	if err != nil {
		t.Fatalf("parse owner id: %v", err)
	}

	start := "2025-01-01"
	end := "2025-12-31"
	statuses := []string{"disbursed", "fully_recouped"}

	tests := []struct {
		name    string
		filters queries.OwnerAdvanceFilters
	}{
		{
			name: "minimal",
			filters: queries.OwnerAdvanceFilters{
				TenantID: tenantID,
				Statuses: statuses,
			},
		},
		{
			name: "owner_with_date_range",
			filters: queries.OwnerAdvanceFilters{
				TenantID:  tenantID,
				OwnerID:   &ownerID,
				StartDate: &start,
				EndDate:   &end,
				Statuses:  statuses,
				Page:      1,
				PageSize:  50,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, args, err := queries.BuildOwnerAdvanceSelectSQL(tc.filters)
			if err != nil {
				t.Fatalf("BuildOwnerAdvanceSelectSQL: %v", err)
			}
			checkSnapshot(t, "advance_select_"+tc.name, sql, args)
		})
	}
}

func TestBuildOwnerAdvanceCountSQL_Snapshots(t *testing.T) {
	tenantID, err := domain.ParseID("11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("parse tenant id: %v", err)
	}

	start := "2025-01-01"
	end := "2025-12-31"

	tests := []struct {
		name    string
		filters queries.OwnerAdvanceFilters
	}{
		{
			name: "minimal",
			filters: queries.OwnerAdvanceFilters{
				TenantID: tenantID,
				Statuses: []string{"disbursed", "fully_recouped"},
			},
		},
		{
			name: "with_date_range",
			filters: queries.OwnerAdvanceFilters{
				TenantID:  tenantID,
				StartDate: &start,
				EndDate:   &end,
				Statuses:  []string{"disbursed"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, args, err := queries.BuildOwnerAdvanceCountSQL(tc.filters)
			if err != nil {
				t.Fatalf("BuildOwnerAdvanceCountSQL: %v", err)
			}
			checkSnapshot(t, "advance_count_"+tc.name, sql, args)
		})
	}
}

func TestBuildOwnerLedgerSelectSQL_Snapshots(t *testing.T) {
	tenantID, err := domain.ParseID("11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("parse tenant id: %v", err)
	}
	ownerID, err := domain.ParseID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	if err != nil {
		t.Fatalf("parse owner id: %v", err)
	}

	start := "2025-01-01"
	end := "2025-12-31"

	tests := []struct {
		name    string
		filters queries.OwnerLedgerFilters
	}{
		{
			name: "minimal_with_rollup_worker_filters",
			filters: queries.OwnerLedgerFilters{
				TenantID:           tenantID,
				EntryTypes:         []string{"debit", "payment"},
				ExcludeSourceTypes: []string{"owner_advance_disbursement"},
			},
		},
		{
			name: "owner_with_date_range_and_pagination",
			filters: queries.OwnerLedgerFilters{
				TenantID:           tenantID,
				OwnerID:            &ownerID,
				StartDate:          &start,
				EndDate:            &end,
				EntryTypes:         []string{"debit", "payment"},
				ExcludeSourceTypes: []string{"owner_advance_disbursement"},
				Page:               1,
				PageSize:           50,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, args, err := queries.BuildOwnerLedgerSelectSQL(tc.filters)
			if err != nil {
				t.Fatalf("BuildOwnerLedgerSelectSQL: %v", err)
			}
			checkSnapshot(t, "ledger_select_"+tc.name, sql, args)
		})
	}
}

func TestBuildOwnerLedgerCountSQL_Snapshots(t *testing.T) {
	tenantID, err := domain.ParseID("11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("parse tenant id: %v", err)
	}

	start := "2025-01-01"
	end := "2025-12-31"

	tests := []struct {
		name    string
		filters queries.OwnerLedgerFilters
	}{
		{
			name: "minimal",
			filters: queries.OwnerLedgerFilters{
				TenantID:           tenantID,
				EntryTypes:         []string{"debit", "payment"},
				ExcludeSourceTypes: []string{"owner_advance_disbursement"},
			},
		},
		{
			name: "with_date_range",
			filters: queries.OwnerLedgerFilters{
				TenantID:           tenantID,
				StartDate:          &start,
				EndDate:            &end,
				EntryTypes:         []string{"debit", "payment"},
				ExcludeSourceTypes: []string{"owner_advance_disbursement"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, args, err := queries.BuildOwnerLedgerCountSQL(tc.filters)
			if err != nil {
				t.Fatalf("BuildOwnerLedgerCountSQL: %v", err)
			}
			checkSnapshot(t, "ledger_count_"+tc.name, sql, args)
		})
	}
}

func TestBuildOwnerAdvanceSelectSQL_EmptyTenantIDError(t *testing.T) {
	_, _, err := queries.BuildOwnerAdvanceSelectSQL(queries.OwnerAdvanceFilters{})
	if err == nil {
		t.Fatal("expected error for empty TenantID, got nil")
	}
}

func TestBuildOwnerLedgerSelectSQL_EmptyTenantIDError(t *testing.T) {
	_, _, err := queries.BuildOwnerLedgerSelectSQL(queries.OwnerLedgerFilters{})
	if err == nil {
		t.Fatal("expected error for empty TenantID, got nil")
	}
}

// ---------------------------------------------------------------------------
// Snapshot helper (duplicated per-package; kept minimal intentionally)
// ---------------------------------------------------------------------------

func checkSnapshot(t *testing.T, name, sqlStr string, args []any) {
	t.Helper()

	goldenPath := filepath.Join("testdata", name+".golden")

	actual := buildSnapshotContent(sqlStr, args)

	existing, readErr := os.ReadFile(goldenPath)
	if readErr != nil {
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
