package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLeaseDefaults_EffectiveStatementDayOfMonth(t *testing.T) {
	cases := []struct {
		name string
		in   int
		want int
	}{
		{"zero value falls through to default 5 (legacy rows pre-migration)", 0, 5},
		{"negative value treated as invalid → default 5", -1, 5},
		{"day 1 (start of month) is allowed", 1, 1},
		{"day 5 (the documented default) round-trips", 5, 5},
		{"day 15 round-trips", 15, 15},
		{"day 28 (last safe day) is allowed", 28, 28},
		{"day 29 falls through (not every month has it)", 29, 5},
		{"day 31 falls through", 31, 5},
		{"day 99 falls through", 99, 5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := LeaseDefaults{StatementDayOfMonth: tc.in}.EffectiveStatementDayOfMonth()
			assert.Equal(t, tc.want, got)
		})
	}
}
