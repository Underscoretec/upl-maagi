package aggregator

import "testing"

// TestCommissionFor locks the commission computation's type awareness: a
// percentage commission scales with the recovered amount, while a fixed
// commission is a flat per-period amount (never exceeding what was recovered).
func TestCommissionFor(t *testing.T) {
	cases := []struct {
		name        string
		commType    string
		value       float64
		recovered   int64
		want        int64
	}{
		{"percentage 10% of 300000", "percentage", 10, 300_000, 30_000},
		{"empty type defaults to percentage", "", 10, 300_000, 30_000},
		{"fixed flat amount", "fixed", 75_000, 300_000, 75_000},
		{"fixed capped at recovered", "fixed", 75_000, 50_000, 50_000},
		{"fixed with nothing recovered", "fixed", 75_000, 0, 0},
		{"fixed negative value clamps to 0", "fixed", -1, 300_000, 0},
		{"percentage with zero recovered", "percentage", 10, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := commissionFor(c.commType, c.value, c.recovered)
			if got != c.want {
				t.Fatalf("commissionFor(%q, %v, %d) = %d, want %d", c.commType, c.value, c.recovered, got, c.want)
			}
		})
	}
}
