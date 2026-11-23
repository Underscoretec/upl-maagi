package services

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

// --- mock repository ---

type mockHistoricalCommissionRateRepo struct {
	row    *financialDomain.HistoricalCommissionRate
	err    error
	stored []*financialDomain.HistoricalCommissionRate
}

func (m *mockHistoricalCommissionRateRepo) FindRateAt(
	ctx context.Context,
	ownerID sharedDomain.ID,
	asOf time.Time,
	tenantID sharedDomain.ID,
) (*financialDomain.HistoricalCommissionRate, error) {
	return m.row, m.err
}

func (m *mockHistoricalCommissionRateRepo) Create(
	ctx context.Context,
	row *financialDomain.HistoricalCommissionRate,
) error {
	if m.err != nil {
		return m.err
	}
	m.stored = append(m.stored, row)
	return nil
}

// --- mock logger (named clsTestLogger to avoid collision with mockLogger in
// renter_account_settlement_test.go which lives in the same package) ---

type clsTestLogger struct{ warns []string }

func (l *clsTestLogger) Debug(msg string, _ ...sharedDomain.Field) {}
func (l *clsTestLogger) Info(msg string, _ ...sharedDomain.Field)  {}
func (l *clsTestLogger) Warn(msg string, _ ...sharedDomain.Field)  { l.warns = append(l.warns, msg) }
func (l *clsTestLogger) Error(msg string, _ ...sharedDomain.Field) {}
func (l *clsTestLogger) Fatal(msg string, _ ...sharedDomain.Field) {}
func (l *clsTestLogger) With(_ ...sharedDomain.Field) sharedDomain.Logger { return l }

// --- tests ---

func TestCommissionLookupService_GetRateAt_RowFound(t *testing.T) {
	rate := 8.5
	repo := &mockHistoricalCommissionRateRepo{
		row: &financialDomain.HistoricalCommissionRate{Rate: rate},
	}
	svc := NewCommissionLookupService(repo, &clsTestLogger{})

	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	asOf := time.Now()

	got, err := svc.GetRateAt(context.Background(), ownerID, asOf, tenantID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, rate, *got)
}

func TestCommissionLookupService_GetRateAt_NoMatch(t *testing.T) {
	repo := &mockHistoricalCommissionRateRepo{row: nil, err: nil}
	svc := NewCommissionLookupService(repo, &clsTestLogger{})

	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	asOf := time.Now()

	got, err := svc.GetRateAt(context.Background(), ownerID, asOf, tenantID)
	require.NoError(t, err)
	assert.Nil(t, got, "expected nil rate when no row matches")
}

func TestCommissionLookupService_GetRateAt_DBError(t *testing.T) {
	dbErr := errors.New("connection refused")
	repo := &mockHistoricalCommissionRateRepo{row: nil, err: dbErr}
	log := &clsTestLogger{}
	svc := NewCommissionLookupService(repo, log)

	ownerID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	asOf := time.Now()

	got, err := svc.GetRateAt(context.Background(), ownerID, asOf, tenantID)
	assert.Nil(t, got)
	assert.ErrorIs(t, err, dbErr)
	// Logger must have emitted a warning so operations teams can see the fall-through.
	assert.NotEmpty(t, log.warns, "expected a warn log on DB error")
}

func TestCommissionLookupService_GetRateAt_ZeroRate(t *testing.T) {
	// Rate of exactly 0 is valid (e.g. gratuitous management period).
	repo := &mockHistoricalCommissionRateRepo{
		row: &financialDomain.HistoricalCommissionRate{Rate: 0.0},
	}
	svc := NewCommissionLookupService(repo, &clsTestLogger{})

	got, err := svc.GetRateAt(context.Background(), sharedDomain.NewID(), time.Now(), sharedDomain.NewID())
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, 0.0, *got)
}
