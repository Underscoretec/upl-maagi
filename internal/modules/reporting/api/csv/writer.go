package csv

import (
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
)

// utf8BOM is prepended to every CSV file. Microsoft Excel will misdecode
// accented characters without it (decision 3 in the proposal).
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// Preamble holds the file-scope metadata written as `#`-prefixed comment
// lines at the top of the CSV. Excel and most CSV consumers ignore these.
//
// Fields kept flat (not nested) so the writer can format them deterministically
// without reflection. Filters is an open map so callers can add per-report
// fields (status, mode, etc.) without changing the Preamble shape.
type Preamble struct {
	ReportType  string
	Granularity string
	Currency    string
	StartDate   string
	EndDate     string
	GeneratedAt time.Time
	TenantName  string
	SubmittedBy string
	RowCount    int
	// Filters is rendered into a single comment line as
	// `# <key1>=<value1>; <key2>=<value2>; ...` sorted alphabetically.
	Filters map[string]string
}

// Write emits the canonical CSV: BOM + preamble + two-row header + rows.
//
// rows is a slice of `map[string]string` keyed by spec column key. Cells with
// no key in the map render as empty. This shape lets renderers emit different
// row-types (year-row, lease_total, renter_total, ...) without implementing a
// type-checked struct per scope.
func Write(w io.Writer, spec Spec, locale string, preamble Preamble, rows []map[string]string) error {
	if _, err := w.Write(utf8BOM); err != nil {
		return fmt.Errorf("csv writer: BOM: %w", err)
	}

	if err := writePreamble(w, preamble); err != nil {
		return err
	}

	cw := csv.NewWriter(w)

	// Row 1: stable column keys.
	keys := make([]string, len(spec.Columns))
	for i, c := range spec.Columns {
		keys[i] = c.Key
	}
	if err := cw.Write(keys); err != nil {
		return fmt.Errorf("csv writer: header keys: %w", err)
	}

	// Row 2: translated labels in the requested locale, falling back via
	// Lookup() to en, then to the key itself if the catalog is missing the
	// entry. Missing labels are non-fatal — better to ship a CSV with a
	// stand-in column header than to error out an export.
	labels := make([]string, len(spec.Columns))
	for i, c := range spec.Columns {
		if c.LabelKey == "" {
			labels[i] = c.Key
			continue
		}
		labels[i] = Lookup(locale, c.LabelKey)
	}
	if err := cw.Write(labels); err != nil {
		return fmt.Errorf("csv writer: header labels: %w", err)
	}

	// Data rows. Empty input is valid — produces a header-only CSV which is
	// what callers want for "no matching rows" results.
	for i, row := range rows {
		cells := make([]string, len(spec.Columns))
		for j, c := range spec.Columns {
			cells[j] = row[c.Key]
		}
		if err := cw.Write(cells); err != nil {
			return fmt.Errorf("csv writer: row %d: %w", i, err)
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return fmt.Errorf("csv writer: flush: %w", err)
	}
	return nil
}

// writePreamble emits the comment-line preamble. Output is deterministic
// (sorted filter keys) so test assertions are stable.
func writePreamble(w io.Writer, p Preamble) error {
	if p.GeneratedAt.IsZero() {
		p.GeneratedAt = time.Now().UTC()
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "# report_type=%s; granularity=%s; currency=%s; period=%s..%s\n",
		p.ReportType, p.Granularity, p.Currency, p.StartDate, p.EndDate)

	fmt.Fprintf(&sb, "# generated_at=%s; tenant=%s; submitted_by=%s\n",
		p.GeneratedAt.Format(time.RFC3339), escapePreambleValue(p.TenantName), escapePreambleValue(p.SubmittedBy))

	// Filters line — always emitted (even when empty) so consumers can rely
	// on a fixed three-line preamble.
	sb.WriteString("# rows=")
	fmt.Fprintf(&sb, "%d", p.RowCount)
	if len(p.Filters) > 0 {
		keys := make([]string, 0, len(p.Filters))
		for k := range p.Filters {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(&sb, "; %s=%s", k, escapePreambleValue(p.Filters[k]))
		}
	}
	sb.WriteString("\n")

	if _, err := io.WriteString(w, sb.String()); err != nil {
		return fmt.Errorf("csv writer: preamble: %w", err)
	}
	return nil
}

// escapePreambleValue keeps the comment line single-line and unambiguous: any
// newline / semicolon in a tenant name or filter value is replaced with a
// space so it can't break the `key=value; key=value` shape.
func escapePreambleValue(v string) string {
	if v == "" {
		return ""
	}
	r := strings.NewReplacer("\n", " ", "\r", " ", ";", ",")
	return r.Replace(v)
}
