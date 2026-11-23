package csv

import (
	"bytes"
	"strings"
	"testing"
	"time"

	reportingDomain "maagi/internal/modules/reporting/domain"
)

// fixedPreamble returns a Preamble with deterministic timestamp + tenant so
// snapshot-style comparisons are stable across runs.
func fixedPreamble(rt, g string, rowCount int) Preamble {
	return Preamble{
		ReportType:  rt,
		Granularity: g,
		Currency:    "XOF",
		StartDate:   "2026-01-01",
		EndDate:     "2026-05-09",
		GeneratedAt: time.Date(2026, 5, 9, 11, 14, 5, 0, time.UTC),
		TenantName:  "Butler Homes",
		SubmittedBy: "ceo@butlerhomes.com",
		RowCount:    rowCount,
		Filters:     map[string]string{"status": "all"},
	}
}

func TestWrite_PrependsBOM(t *testing.T) {
	spec, ok := SpecFor(reportingDomain.RollupTypeRenterBalances, reportingDomain.GranularityRollup)
	if !ok {
		t.Fatal("missing renter_balances rollup spec")
	}
	var buf bytes.Buffer
	if err := Write(&buf, spec, "en", fixedPreamble("renter_balances", "rollup", 0), nil); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !bytes.HasPrefix(buf.Bytes(), utf8BOM) {
		t.Errorf("output does not start with UTF-8 BOM; first 4 bytes = %x", buf.Bytes()[:4])
	}
}

func TestWrite_PreambleShape(t *testing.T) {
	spec, _ := SpecFor(reportingDomain.RollupTypeRenterBalances, reportingDomain.GranularityRollup)
	var buf bytes.Buffer
	if err := Write(&buf, spec, "en", fixedPreamble("renter_balances", "rollup", 271), nil); err != nil {
		t.Fatalf("Write: %v", err)
	}
	body := strings.TrimPrefix(buf.String(), string(utf8BOM))
	lines := strings.Split(body, "\n")
	if len(lines) < 5 {
		t.Fatalf("expected at least 5 lines (3 preamble + 2 header); got %d", len(lines))
	}

	// Line 1: report metadata
	if !strings.HasPrefix(lines[0], "# report_type=renter_balances; granularity=rollup; currency=XOF; period=2026-01-01..2026-05-09") {
		t.Errorf("preamble line 1 unexpected: %q", lines[0])
	}
	// Line 2: tenant + submitter + RFC3339 timestamp
	if !strings.HasPrefix(lines[1], "# generated_at=2026-05-09T11:14:05Z; tenant=Butler Homes; submitted_by=ceo@butlerhomes.com") {
		t.Errorf("preamble line 2 unexpected: %q", lines[1])
	}
	// Line 3: rows + filters (sorted)
	if !strings.HasPrefix(lines[2], "# rows=271; status=all") {
		t.Errorf("preamble line 3 unexpected: %q", lines[2])
	}
}

func TestWrite_TwoRowHeader(t *testing.T) {
	spec, _ := SpecFor(reportingDomain.RollupTypeRenterBalances, reportingDomain.GranularityRollup)
	var buf bytes.Buffer
	_ = Write(&buf, spec, "fr", fixedPreamble("renter_balances", "rollup", 0), nil)

	body := strings.TrimPrefix(buf.String(), string(utf8BOM))
	lines := strings.Split(body, "\n")
	keys := lines[3] // 0-2 preamble, 3 keys, 4 labels
	labels := lines[4]

	wantKeys := "renter_name,renter_code,lease_number,scope,year,due,paid,outstanding"
	if keys != wantKeys {
		t.Errorf("header row 1 (keys):\n got: %q\nwant: %q", keys, wantKeys)
	}
	wantLabels := "Locataire,Code,N° bail,Portée,Année,Dû,Payé,Impayé"
	if labels != wantLabels {
		t.Errorf("header row 2 (labels):\n got: %q\nwant: %q", labels, wantLabels)
	}
}

func TestWrite_SubtotalDiscriminator(t *testing.T) {
	spec, _ := SpecFor(reportingDomain.RollupTypeRenterBalances, reportingDomain.GranularityRollup)
	rows := []map[string]string{
		// year row
		{"renter_name": "Alice", "renter_code": "R-1", "lease_number": "L-1", "scope": ScopeYear, "year": "2025", "due": "1000", "paid": "800", "outstanding": "200"},
		// lease total
		{"renter_name": "Alice", "renter_code": "R-1", "lease_number": "L-1", "scope": ScopeLeaseTotal, "due": "1000", "paid": "800", "outstanding": "200"},
		// renter total
		{"renter_name": "Alice", "renter_code": "R-1", "scope": ScopeRenterTotal, "due": "1000", "paid": "800", "outstanding": "200"},
	}

	var buf bytes.Buffer
	_ = Write(&buf, spec, "en", fixedPreamble("renter_balances", "rollup", 3), rows)

	body := strings.TrimPrefix(buf.String(), string(utf8BOM))
	lines := strings.Split(strings.TrimRight(body, "\n"), "\n")
	dataLines := lines[5:]
	if len(dataLines) != 3 {
		t.Fatalf("data row count: got %d, want 3", len(dataLines))
	}
	if !strings.Contains(dataLines[0], ","+ScopeYear+",") {
		t.Errorf("row 0 should be scope=year, got %q", dataLines[0])
	}
	if !strings.Contains(dataLines[1], ","+ScopeLeaseTotal+",") {
		t.Errorf("row 1 should be scope=lease_total, got %q", dataLines[1])
	}
	if !strings.Contains(dataLines[2], ","+ScopeRenterTotal+",") {
		t.Errorf("row 2 should be scope=renter_total, got %q", dataLines[2])
	}
	// renter_total has no lease_number AND no year — both cells must render empty.
	totalParts := strings.Split(dataLines[2], ",")
	if totalParts[2] != "" {
		t.Errorf("renter_total lease_number should be empty, got %q", totalParts[2])
	}
	if totalParts[4] != "" {
		t.Errorf("renter_total year should be empty, got %q", totalParts[4])
	}
}

func TestWrite_LocaleFallback(t *testing.T) {
	// Unknown locale falls back to English silently.
	if got := Lookup("zz", "reports.renter_balances.col_renter"); got != "Renter" {
		t.Errorf("unknown-locale fallback: got %q, want \"Renter\"", got)
	}
	// Known locale falls back to English when the key is missing in that catalog.
	if got := Lookup("fr", "reports.does.not.exist"); got != "reports.does.not.exist" {
		t.Errorf("missing-key fallback: got %q, want the key itself", got)
	}
	// BCP-47 region tag is collapsed to the base locale.
	if got := Lookup("fr-FR", "reports.renter_balances.col_renter"); got != "Locataire" {
		t.Errorf("BCP-47 normalize: got %q, want \"Locataire\"", got)
	}
}

func TestWrite_CSVQuoting(t *testing.T) {
	// Data containing commas / quotes / newlines must be quoted by encoding/csv.
	spec, _ := SpecFor(reportingDomain.RollupTypeRenterBalances, reportingDomain.GranularityRollup)
	rows := []map[string]string{
		{"renter_name": `Smith, John "Big J"`, "renter_code": "R-1", "scope": ScopeRenterTotal},
	}
	var buf bytes.Buffer
	_ = Write(&buf, spec, "en", fixedPreamble("renter_balances", "rollup", 1), rows)

	body := strings.TrimPrefix(buf.String(), string(utf8BOM))
	if !strings.Contains(body, `"Smith, John ""Big J"""`) {
		t.Errorf("commas / embedded quotes not properly escaped:\n%s", body)
	}
}

func TestWrite_EmptyRowsProducesHeaderOnly(t *testing.T) {
	spec, _ := SpecFor(reportingDomain.RollupTypeRenterBalances, reportingDomain.GranularityRollup)
	var buf bytes.Buffer
	if err := Write(&buf, spec, "en", fixedPreamble("renter_balances", "rollup", 0), nil); err != nil {
		t.Fatalf("Write empty: %v", err)
	}
	body := strings.TrimPrefix(buf.String(), string(utf8BOM))
	lines := strings.Split(strings.TrimRight(body, "\n"), "\n")
	// 3 preamble + 2 header = 5 lines, no data rows.
	if len(lines) != 5 {
		t.Errorf("empty-rows output: got %d lines, want 5\n%s", len(lines), body)
	}
}

func TestSpecFor_AllExpected(t *testing.T) {
	want := []struct {
		rt reportingDomain.AgencyRollupReportType
		g  reportingDomain.AgencyRollupGranularity
	}{
		{reportingDomain.RollupTypeRenterBalances, reportingDomain.GranularityRollup},
		{reportingDomain.RollupTypeRenterBalances, reportingDomain.GranularityDetail},
		{reportingDomain.RollupTypeOwnerDisbursements, reportingDomain.GranularityRollup},
		{reportingDomain.RollupTypeOwnerDisbursements, reportingDomain.GranularityDetail},
		{reportingDomain.RollupTypeExpensesByBearer, reportingDomain.GranularityRollup},
		{reportingDomain.RollupTypeExpensesByBearer, reportingDomain.GranularityDetail},
	}
	for _, tc := range want {
		spec, ok := SpecFor(tc.rt, tc.g)
		if !ok {
			t.Errorf("missing spec for (%s, %s)", tc.rt, tc.g)
			continue
		}
		if len(spec.Columns) == 0 {
			t.Errorf("spec for (%s, %s) has no columns", tc.rt, tc.g)
		}
		// Every column must have a non-empty key, and the LabelKey (when set)
		// must resolve in BOTH locales — guards against translation drift.
		for _, c := range spec.Columns {
			if c.Key == "" {
				t.Errorf("(%s, %s): column with empty Key", tc.rt, tc.g)
			}
			if c.LabelKey == "" {
				continue
			}
			for _, loc := range SupportedLocales {
				if Lookup(loc, c.LabelKey) == c.LabelKey {
					t.Errorf("(%s, %s): column %s has no %s translation for %s", tc.rt, tc.g, c.Key, loc, c.LabelKey)
				}
			}
		}
	}
}
