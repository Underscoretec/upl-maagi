package integration

import (
	"encoding/json"
	"testing"
	"time"
)

func utc(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 8, 0, 0, 0, time.UTC)
}

func TestPeriodForFireDate_ExplicitConfigWins(t *testing.T) {
	// Explicit period overrides the smart rule, regardless of fire date.
	p := periodForFireDate(utc(2026, time.June, 3), json.RawMessage(`{"period":"2026-03"}`))
	if p.Year != 2026 || p.Month != 3 {
		t.Fatalf("explicit period: want 2026-03, got %d-%02d", p.Year, p.Month)
	}
}

func TestPeriodForFireDate_MonthEndCoversCurrentMonth(t *testing.T) {
	// Fire on the 28th → current (closing) month.
	p := periodForFireDate(utc(2026, time.June, 28), nil)
	if p.Year != 2026 || p.Month != 6 {
		t.Fatalf("month-end fire: want 2026-06 (current), got %d-%02d", p.Year, p.Month)
	}
}

func TestPeriodForFireDate_EarlyCoversPreviousMonth(t *testing.T) {
	// Fire on the 3rd → previous (just-completed) month.
	p := periodForFireDate(utc(2026, time.June, 3), nil)
	if p.Year != 2026 || p.Month != 5 {
		t.Fatalf("early fire: want 2026-05 (previous), got %d-%02d", p.Year, p.Month)
	}
}

func TestPeriodForFireDate_CutoffIsInclusive(t *testing.T) {
	// Day 15 (the cutoff) → current month.
	if p := periodForFireDate(utc(2026, time.June, 15), nil); p.Month != 6 {
		t.Fatalf("day 15 should be current month (6), got %d", p.Month)
	}
	// Day 14 → previous month.
	if p := periodForFireDate(utc(2026, time.June, 14), nil); p.Month != 5 {
		t.Fatalf("day 14 should be previous month (5), got %d", p.Month)
	}
}

func TestPeriodForFireDate_EarlyJanuaryRollsToPreviousDecember(t *testing.T) {
	// Fire Jan 3, 2026 → previous month = Dec 2025 (year rollover).
	p := periodForFireDate(utc(2026, time.January, 3), nil)
	if p.Year != 2025 || p.Month != 12 {
		t.Fatalf("early January: want 2025-12, got %d-%02d", p.Year, p.Month)
	}
}

func TestPeriodForFireDate_MalformedConfigFallsBackToSmart(t *testing.T) {
	// Malformed period → smart rule (here day 28 → current month), no panic.
	p := periodForFireDate(utc(2026, time.June, 28), json.RawMessage(`{"period":"not-a-date"}`))
	if p.Month != 6 {
		t.Fatalf("malformed period should fall back to smart (current month 6), got %d", p.Month)
	}
}
