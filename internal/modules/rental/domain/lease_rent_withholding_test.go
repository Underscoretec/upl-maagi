package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func withholdingErrCode(err error) string {
	var de *domain.DomainError
	if errors.As(err, &de) {
		return de.Type
	}
	return ""
}

func TestSetRentWithholding(t *testing.T) {
	l := &Lease{StartDate: day(2026, 1, 1), EndDate: day(2026, 12, 31)}
	from := time.Date(2026, 3, 1, 18, 0, 0, 0, time.FixedZone("x", 3600))
	to := day(2026, 6, 30)
	require.NoError(t, l.SetRentWithholding(RentWithholdingInput{From: &from, To: &to}))
	assert.Equal(t, day(2026, 3, 1), l.RentWithholding.From, "kept as a calendar day")
	assert.Equal(t, day(2026, 6, 30), *l.RentWithholding.To)

	assert.False(t, l.WithholdsOn(day(2026, 2, 28)))
	assert.True(t, l.WithholdsOn(day(2026, 3, 1)))
	assert.True(t, l.WithholdsOn(day(2026, 6, 30)))
	assert.False(t, l.WithholdsOn(day(2026, 7, 1)))

	require.NoError(t, l.SetRentWithholding(RentWithholdingInput{}))
	assert.Nil(t, l.RentWithholding, "a nil start clears it")
	assert.False(t, l.WithholdsOn(day(2026, 3, 1)))
}

func TestSetRentWithholding_InvalidDates(t *testing.T) {
	l := &Lease{StartDate: day(2026, 1, 1), EndDate: day(2026, 12, 31)}
	from, before, afterEnd := day(2026, 3, 1), day(2026, 2, 1), day(2027, 1, 1)
	cases := map[string]RentWithholdingInput{
		"end before start":       {From: &from, To: &before},
		"end without start":      {To: &before},
		"starts after the lease": {From: &afterEnd},
	}
	for name, in := range cases {
		err := l.SetRentWithholding(in)
		assert.Equal(t, ErrCodeRentWithholdingInvalidDate, withholdingErrCode(err), name)
	}
}
