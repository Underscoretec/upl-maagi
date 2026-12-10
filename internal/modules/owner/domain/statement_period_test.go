package domain

import (
	"testing"
	"time"
)

func TestStatementPeriodMonthKey(t *testing.T) {
	// The first of June at midnight UTC, read back in a time zone west of UTC,
	// is still on the last day of May there.
	pacific := time.FixedZone("PDT", -7*3600)
	june := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC).In(pacific)

	if got := (StatementPeriod{StartDate: june, Year: 2026, Month: 6}).MonthKey(); got != "2026-06" {
		t.Fatalf("with year and month: got %s, want 2026-06", got)
	}
	if got := (StatementPeriod{StartDate: june}).MonthKey(); got != "2026-06" {
		t.Fatalf("from the start date: got %s, want 2026-06", got)
	}
}
