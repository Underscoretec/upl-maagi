package services

import (
	"testing"
)

func TestScorePerformance(t *testing.T) {
	cases := []struct {
		name              string
		total, successful int64
		avgMs             float64
		want              int
	}{
		{"no data", 0, 0, 0, 75},
		{"perfect fast", 100, 100, 50, 100},            // 50 success + 50 response
		{"all success mid latency", 100, 100, 250, 90}, // 50 + 40
		{"half success slow", 100, 50, 600, 25},        // 25 + (50-5)=45 -> 70? recompute below
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := scorePerformance(c.total, c.successful, c.avgMs)
			if c.name == "half success slow" {
				// success=25, response: 600 -> 50-(100/20)=45 => 70
				if got != 70 {
					t.Fatalf("half success slow: got %d want 70", got)
				}
				return
			}
			if got != c.want {
				t.Fatalf("got %d want %d", got, c.want)
			}
		})
	}
}

func TestScoreActivity(t *testing.T) {
	if got := scoreActivity(0, 0, 0); got != 40 {
		t.Fatalf("no users: got %d want 40", got)
	}
	// 10 users, all active 7d (60) + all active 24h (40) → 100.
	if got := scoreActivity(10, 10, 10); got != 100 {
		t.Fatalf("fully active: got %d want 100", got)
	}
	// 10 users, 5 active 7d (30) + 0 active 24h (0) → 30.
	if got := scoreActivity(10, 0, 5); got != 30 {
		t.Fatalf("half 7d: got %d want 30", got)
	}
}

func TestScoreSecurity(t *testing.T) {
	if got := scoreSecurity(0, 0, 0); got != 100 {
		t.Fatalf("clean: got %d want 100", got)
	}
	// failed 51 (-30), suspicious 11 (-40), violations 21 (-30) → floor 0.
	if got := scoreSecurity(51, 11, 21); got != 0 {
		t.Fatalf("severe: got %d want 0", got)
	}
	// failed 6 (-5), suspicious 1 (-5), violations 6 (-10) → 80.
	if got := scoreSecurity(6, 1, 6); got != 80 {
		t.Fatalf("minor: got %d want 80", got)
	}
}

func TestScoreBusiness(t *testing.T) {
	// 0 properties → 5 (default bucket), 0 leases, 0 payments → 5.
	if got := scoreBusiness(0, 0, 0); got != 5 {
		t.Fatalf("empty: got %d want 5", got)
	}
	// 100 properties (40) + 100 leases/100 props occupancy=1.0 (30) + 100 payments (30) → 100.
	if got := scoreBusiness(100, 100, 100); got != 100 {
		t.Fatalf("thriving: got %d want 100", got)
	}
	// 10 properties (25) + 5 leases/10=0.5 (15) + 10 payments (15) → 55.
	if got := scoreBusiness(10, 5, 10); got != 55 {
		t.Fatalf("small: got %d want 55", got)
	}
}
