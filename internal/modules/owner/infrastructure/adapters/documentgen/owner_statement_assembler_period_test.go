package documentgen

import (
	"testing"
	"time"
)

func TestStatementPeriodFromOptions(t *testing.T) {
	month, err := statementPeriodFromOptions(map[string]interface{}{"period": "2026-11"})
	if err != nil {
		t.Fatal(err)
	}
	if !month.Start.Equal(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)) ||
		!month.End.Equal(time.Date(2026, 11, 30, 23, 59, 59, 0, time.UTC)) {
		t.Errorf("month = %v .. %v", month.Start, month.End)
	}

	// A range wins over the month and runs to the end of its last day.
	rng, err := statementPeriodFromOptions(map[string]interface{}{
		"period": "2026-11", "period_start": "2026-01-01", "period_end": "2026-11-23",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !rng.Start.Equal(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)) ||
		!rng.End.Equal(time.Date(2026, 11, 23, 23, 59, 59, 0, time.UTC)) {
		t.Errorf("range = %v .. %v", rng.Start, rng.End)
	}
	if rng.Label != "01/01/2026 au 23/11/2026" {
		t.Errorf("label = %q", rng.Label)
	}

	for name, opts := range map[string]map[string]interface{}{
		"nothing":          {},
		"bad month":        {"period": "11-2026"},
		"end only":         {"period_end": "2026-11-23"},
		"end before start": {"period_start": "2026-11-23", "period_end": "2026-11-01"},
	} {
		if _, err := statementPeriodFromOptions(opts); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
