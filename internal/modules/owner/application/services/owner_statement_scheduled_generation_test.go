package services

import (
	"testing"
	"time"
)

func TestMonthlyStatementPeriod(t *testing.T) {
	p := MonthlyStatementPeriod(2026, time.February)
	if !p.StartDate.Equal(time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("start: want 2026-02-01, got %s", p.StartDate)
	}
	// End is the last instant of Feb (non-leap 2026 → 28th).
	if p.EndDate.Year() != 2026 || p.EndDate.Month() != time.February || p.EndDate.Day() != 28 {
		t.Fatalf("end: want within 2026-02-28, got %s", p.EndDate)
	}
	if p.EndDate.After(time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("end must be before March 1, got %s", p.EndDate)
	}
	if p.Month != 2 || p.Year != 2026 || p.Quarter != 1 {
		t.Fatalf("month/year/quarter: want 2/2026/1, got %d/%d/%d", p.Month, p.Year, p.Quarter)
	}
}

func TestMonthlyStatementPeriodQuarter(t *testing.T) {
	cases := map[time.Month]int{
		time.January: 1, time.March: 1,
		time.April: 2, time.June: 2,
		time.July: 3, time.September: 3,
		time.October: 4, time.December: 4,
	}
	for m, wantQ := range cases {
		if got := MonthlyStatementPeriod(2026, m).Quarter; got != wantQ {
			t.Errorf("%s: quarter want %d, got %d", m, wantQ, got)
		}
	}
}

func TestMonthlyStatementPeriodLeapFebruary(t *testing.T) {
	p := MonthlyStatementPeriod(2028, time.February) // 2028 is a leap year
	if p.EndDate.Day() != 29 {
		t.Fatalf("leap Feb end day: want 29, got %d (%s)", p.EndDate.Day(), p.EndDate)
	}
}
