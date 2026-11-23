package repositories

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// TestHistoricalCommissionRateRepository_FindRateAt tests the repository logic
// via an in-memory mock that mirrors the expected GORM behaviour, consistent
// with the pattern used by owner_account_service_test.go in this codebase.
//
// Integration tests against a real PostgreSQL instance are tagged separately.
// These unit tests cover the four code paths in FindRateAt:
//   - in-range row  → returns the row
//   - no match      → returns (nil, nil)
//   - multiple rows → returns the one with the most recent period_start
//   - DB error      → returns (nil, err)

// inMemoryHCRRepo is a test double for HistoricalCommissionRateRepository
// that applies the same period-overlap + most-recent-period_start logic as
// the production GORM implementation.
type inMemoryHCRRepo struct {
	rows []*financialDomain.HistoricalCommissionRate
	err  error // When set, both FindRateAt and Create return this error.
}

func (r *inMemoryHCRRepo) FindRateAt(
	ctx context.Context,
	ownerID sharedDomain.ID,
	asOf time.Time,
	tenantID sharedDomain.ID,
) (*financialDomain.HistoricalCommissionRate, error) {
	if r.err != nil {
		return nil, r.err
	}

	// Collect matching rows (period_start <= asOf AND period_end >= asOf)
	var matches []*financialDomain.HistoricalCommissionRate
	for _, row := range r.rows {
		if row.TenantID != tenantID || row.OwnerID != ownerID {
			continue
		}
		if !row.PeriodStart.After(asOf) && !row.PeriodEnd.Before(asOf) {
			matches = append(matches, row)
		}
	}

	if len(matches) == 0 {
		return nil, nil
	}

	// Return the most recent period_start (mirrors ORDER BY period_start DESC LIMIT 1).
	best := matches[0]
	for _, m := range matches[1:] {
		if m.PeriodStart.After(best.PeriodStart) {
			best = m
		}
	}
	return best, nil
}

func (r *inMemoryHCRRepo) Create(
	ctx context.Context,
	row *financialDomain.HistoricalCommissionRate,
) error {
	if r.err != nil {
		return r.err
	}
	r.rows = append(r.rows, row)
	return nil
}

// --- test helpers ---

func makeHCR(tenantID, ownerID sharedDomain.ID, start, end time.Time, rate float64) *financialDomain.HistoricalCommissionRate {
	return &financialDomain.HistoricalCommissionRate{
		TenantID:    tenantID,
		OwnerID:     ownerID,
		PeriodStart: start,
		PeriodEnd:   end,
		Rate:        rate,
	}
}

// --- tests ---

func TestHistoricalCommissionRateRepository_FindRateAt_InRange(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()

	start := date(2025, 1, 1)
	end := date(2025, 1, 31)
	asOf := date(2025, 1, 15)

	repo := &inMemoryHCRRepo{
		rows: []*financialDomain.HistoricalCommissionRate{
			makeHCR(tenantID, ownerID, start, end, 8.5),
		},
	}

	row, err := repo.FindRateAt(context.Background(), ownerID, asOf, tenantID)
	require.NoError(t, err)
	require.NotNil(t, row)
	assert.Equal(t, 8.5, row.Rate)
}

func TestHistoricalCommissionRateRepository_FindRateAt_NoMatch(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()

	start := date(2025, 1, 1)
	end := date(2025, 1, 31)
	asOf := date(2025, 2, 1) // outside the period

	repo := &inMemoryHCRRepo{
		rows: []*financialDomain.HistoricalCommissionRate{
			makeHCR(tenantID, ownerID, start, end, 8.5),
		},
	}

	row, err := repo.FindRateAt(context.Background(), ownerID, asOf, tenantID)
	require.NoError(t, err)
	assert.Nil(t, row, "expected nil when asOf is outside the period")
}

func TestHistoricalCommissionRateRepository_FindRateAt_MultipleRows_MostRecentPeriodStart(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()

	// Two overlapping rows — the one with the most recent period_start should win.
	older := makeHCR(tenantID, ownerID, date(2025, 1, 1), date(2025, 1, 31), 7.0)
	newer := makeHCR(tenantID, ownerID, date(2025, 1, 15), date(2025, 2, 15), 9.0)

	asOf := date(2025, 1, 20) // covered by both

	repo := &inMemoryHCRRepo{rows: []*financialDomain.HistoricalCommissionRate{older, newer}}

	row, err := repo.FindRateAt(context.Background(), ownerID, asOf, tenantID)
	require.NoError(t, err)
	require.NotNil(t, row)
	assert.Equal(t, 9.0, row.Rate, "most recent period_start (Jan 15) should win over Jan 1")
}

func TestHistoricalCommissionRateRepository_FindRateAt_DBError(t *testing.T) {
	dbErr := errors.New("db connection failed")
	repo := &inMemoryHCRRepo{err: dbErr}

	row, err := repo.FindRateAt(context.Background(), sharedDomain.NewID(), time.Now(), sharedDomain.NewID())
	assert.Nil(t, row)
	assert.ErrorIs(t, err, dbErr)
}

func TestHistoricalCommissionRateRepository_Create(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()

	repo := &inMemoryHCRRepo{}
	row := makeHCR(tenantID, ownerID, date(2025, 3, 1), date(2025, 3, 31), 10.0)

	err := repo.Create(context.Background(), row)
	require.NoError(t, err)
	assert.Len(t, repo.rows, 1)
	assert.Equal(t, 10.0, repo.rows[0].Rate)
}

// date is a convenience constructor for UTC midnight timestamps used in period tests.
func date(year, month, day int) time.Time {
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}

// TestHistoricalCommissionRateRepository_ImplementsInterface is a
// compile-time-shaped guard: HistoricalCommissionRateRepository is GORM-free
// (Phase B) — the only constructor argument is the sqlc pilot pgx pool, and a
// nil pool is enough to prove interface conformance without a live database.
// Real behavioural coverage (RLS, tenant scoping, round-trip Create/FindRateAt)
// lives in
// internal/shared/integration_tests/sqlc_pilot/historical_commission_rate_read_test.go.
func TestHistoricalCommissionRateRepository_ImplementsInterface(t *testing.T) {
	var _ financialDomain.HistoricalCommissionRateRepository = NewHistoricalCommissionRateRepository(nil)
}
