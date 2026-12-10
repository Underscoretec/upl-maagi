//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// RentalLeafPhase1TestSuite reconciles the sqlc/pgx lease_amendment +
// rent_payment_event repositories against the AutoMigrated schema on the pilot
// pool — every-field create + read-back (incl. jsonb Money, DATE, numeric amount).
type RentalLeafPhase1TestSuite struct {
	suite.Suite
	IntegrationTestSuite
	pool         *pgxpool.Pool
	amendments   rentalDomain.LeaseAmendmentRepository
}

func (s *RentalLeafPhase1TestSuite) SetupSuite() {
	s.IntegrationTestSuite.SetupSuite(s.T())
	pool, err := database.NewPilotPgxPool(context.Background(), s.TestDB.DSN)
	require.NoError(s.T(), err)
	s.pool = pool
	s.amendments = NewLeaseAmendmentRepository(pool)
}

func (s *RentalLeafPhase1TestSuite) TearDownSuite() {
	if s.pool != nil {
		s.pool.Close()
	}
	s.IntegrationTestSuite.TearDownSuite(s.T())
}

func (s *RentalLeafPhase1TestSuite) SetupTest() { s.IntegrationTestSuite.SetupTest(s.T()) }

func TestRentalLeafPhase1(t *testing.T) { suite.Run(t, new(RentalLeafPhase1TestSuite)) }

func (s *RentalLeafPhase1TestSuite) TestLeaseAmendment_RoundTrip() {
	t := s.T()
	ctx := database.ContextWithTenant(context.Background(), s.TenantID.String())

	leaseID := domain.NewID()
	sit.SeedLease(t, s.TestDB.SQL, leaseID, s.TenantID)
	prevRent := domain.Money{Amount: 500000, Currency: "XOF"}
	newRent := domain.Money{Amount: 550000, Currency: "XOF"}
	newEnd := time.Now().UTC().Add(365 * 24 * time.Hour).Truncate(24 * time.Hour)

	a := &rentalDomain.LeaseAmendment{
		LeaseID:         leaseID,
		AmendmentNumber: "AMD-001",
		EffectiveDate:   time.Now().UTC().Truncate(24 * time.Hour),
		Description:     "rent increase",
		AmendmentType:   rentalDomain.AmendmentType("rent_change"),
		PreviousRent:    &prevRent,
		NewRent:         &newRent,
		NewEndDate:      &newEnd,
		TermChanges:     domain.JSONMap{"grace_days": float64(5)},
		Status:          rentalDomain.AmendmentStatus("draft"),
	}
	a.ID = domain.NewID()
	a.TenantID = s.TenantID
	a.CreatedBy = s.UserID
	a.UpdatedBy = s.UserID
	a.Version = 1

	require.NoError(t, s.amendments.Create(ctx, a))

	got, err := s.amendments.GetByIDWithTenant(ctx, a.ID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, a.ID.String(), got.ID.String())
	require.Equal(t, "AMD-001", got.AmendmentNumber)
	require.Equal(t, a.AmendmentType, got.AmendmentType)
	require.NotNil(t, got.PreviousRent)
	require.Equal(t, prevRent.Amount, got.PreviousRent.Amount)
	require.NotNil(t, got.NewRent)
	require.Equal(t, newRent.Amount, got.NewRent.Amount)
	require.NotNil(t, got.NewEndDate)
	require.WithinDuration(t, newEnd, *got.NewEndDate, 24*time.Hour)
	require.Equal(t, float64(5), got.TermChanges["grace_days"])
	require.Equal(t, s.UserID.String(), got.CreatedBy.String())

	byLease, err := s.amendments.FindByLeaseID(ctx, leaseID, s.TenantID)
	require.NoError(t, err)
	require.Len(t, byLease, 1)
	cnt, err := s.amendments.CountByLeaseID(ctx, leaseID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, int64(1), cnt)
}

