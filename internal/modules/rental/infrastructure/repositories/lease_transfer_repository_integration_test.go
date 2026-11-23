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

// LeaseTransferRepositoryIntegrationTestSuite reconciles the sqlc/pgx lease-transfer
// repository against the AutoMigrated schema on the pilot pool: create (auto
// transfer_number) + read-back with every field (incl. jsonb Money + date) round-
// tripping, plus the transfer_number auto-increment.
type LeaseTransferRepositoryIntegrationTestSuite struct {
	suite.Suite
	IntegrationTestSuite
	pool *pgxpool.Pool
	repo rentalDomain.LeaseTransferRepository
}

func (s *LeaseTransferRepositoryIntegrationTestSuite) SetupSuite() {
	s.IntegrationTestSuite.SetupSuite(s.T())
	pool, err := database.NewPilotPgxPool(context.Background(), s.TestDB.DSN)
	require.NoError(s.T(), err)
	s.pool = pool
	s.repo = NewLeaseTransferRepository(pool)
}

func (s *LeaseTransferRepositoryIntegrationTestSuite) TearDownSuite() {
	if s.pool != nil {
		s.pool.Close()
	}
	s.IntegrationTestSuite.TearDownSuite(s.T())
}

func (s *LeaseTransferRepositoryIntegrationTestSuite) SetupTest() {
	s.IntegrationTestSuite.SetupTest(s.T())
}

func TestLeaseTransferRepositoryIntegration(t *testing.T) {
	suite.Run(t, new(LeaseTransferRepositoryIntegrationTestSuite))
}

func (s *LeaseTransferRepositoryIntegrationTestSuite) TestCreateAndFind_EveryFieldRoundTrips() {
	t := s.T()
	ctx := database.ContextWithTenant(context.Background(), s.TenantID.String())

	leaseID := domain.NewID()
	sit.SeedLease(t, s.TestDB.SQL, leaseID, s.TenantID)
	fromRenter := domain.NewID()
	toRenter := domain.NewID()
	newRent := domain.Money{Amount: 450000, Currency: "XOF"}
	fee := domain.Money{Amount: 25000, Currency: "XOF"}

	tr := &rentalDomain.LeaseTransfer{
		ID:             domain.NewID(),
		TenantID:       s.TenantID,
		LeaseID:        leaseID,
		FromRenterID:   fromRenter,
		ToRenterID:     toRenter,
		TransferType:   rentalDomain.TransferType("full_transfer"),
		Status:         rentalDomain.TransferStatus("draft"),
		EffectiveDate:  time.Now().UTC().Truncate(24 * time.Hour),
		Description:    "tenant handover",
		DepositAction:  rentalDomain.DepositAction("transfer"),
		NewMonthlyRent: &newRent,
		TransferFee:    &fee,
		CreatedBy:      s.UserID,
		UpdatedBy:      s.UserID,
		Version:        1,
	}

	require.NoError(t, s.repo.Create(ctx, tr))
	require.Equal(t, 1, tr.TransferNumber, "first transfer gets number 1")

	got, err := s.repo.GetByIDWithTenant(ctx, tr.ID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, tr.ID.String(), got.ID.String())
	require.Equal(t, leaseID.String(), got.LeaseID.String())
	require.Equal(t, fromRenter.String(), got.FromRenterID.String())
	require.Equal(t, toRenter.String(), got.ToRenterID.String())
	require.Equal(t, 1, got.TransferNumber)
	require.Equal(t, tr.TransferType, got.TransferType)
	require.Equal(t, tr.Status, got.Status)
	require.Equal(t, tr.Description, got.Description)
	require.Equal(t, tr.DepositAction, got.DepositAction)
	require.NotNil(t, got.NewMonthlyRent)
	require.Equal(t, newRent.Amount, got.NewMonthlyRent.Amount)
	require.Equal(t, newRent.Currency, got.NewMonthlyRent.Currency)
	require.NotNil(t, got.TransferFee)
	require.Equal(t, fee.Amount, got.TransferFee.Amount)
	require.WithinDuration(t, tr.EffectiveDate, got.EffectiveDate, 24*time.Hour)

	// Second transfer on the same lease auto-increments the number.
	tr2 := *tr
	tr2.ID = domain.NewID()
	require.NoError(t, s.repo.Create(ctx, &tr2))
	require.Equal(t, 2, tr2.TransferNumber)

	// FindByLeaseID returns both, newest number first.
	byLease, err := s.repo.FindByLeaseID(ctx, leaseID, s.TenantID)
	require.NoError(t, err)
	require.Len(t, byLease, 2)
	require.Equal(t, 2, byLease[0].TransferNumber)

	// FindByRenterID matches on either side of the transfer.
	byRenter, err := s.repo.FindByRenterID(ctx, toRenter, s.TenantID)
	require.NoError(t, err)
	require.Len(t, byRenter, 2)

	cnt, err := s.repo.CountByLeaseID(ctx, leaseID, s.TenantID)
	require.NoError(t, err)
	require.Equal(t, int64(2), cnt)
}
