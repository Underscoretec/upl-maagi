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
	paymentEvent *RentPaymentEventRepository
}

func (s *RentalLeafPhase1TestSuite) SetupSuite() {
	s.IntegrationTestSuite.SetupSuite(s.T())
	pool, err := database.NewPilotPgxPool(context.Background(), s.TestDB.DSN)
	require.NoError(s.T(), err)
	s.pool = pool
	s.amendments = NewLeaseAmendmentRepository(pool)
	s.paymentEvent = NewRentPaymentEventRepository(pool)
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

func (s *RentalLeafPhase1TestSuite) TestRentPaymentEvent_RoundTrip() {
	t := s.T()
	ctx := database.ContextWithTenant(context.Background(), s.TenantID.String())

	paymentID := domain.NewID()
	// rent_payment_events.rent_payment_id FK → rental.rent_payments (which FK → leases).
	leaseID := domain.NewID()
	sit.SeedLease(t, s.TestDB.SQL, leaseID, s.TenantID)
	sit.SeedRentPayment(t, s.TestDB.SQL, paymentID, leaseID, s.TenantID)

	ev := &rentalDomain.RentPaymentEvent{
		ID:            domain.NewID(),
		TenantID:      s.TenantID,
		RentPaymentID: paymentID,
		EventType:     rentalDomain.RentPaymentEventType("pending_recorded"),
		Amount:        123456,
		Currency:      "XOF",
		PaymentMethod: "cheque",
		ChequeBank:    "CBAO",
		ChequeNumber:  "0001",
		Notes:         "awaiting clearance",
		ActorID:       s.UserID,
		OccurredAt:    time.Now().UTC().Truncate(time.Microsecond),
	}
	require.NoError(t, s.paymentEvent.Create(ctx, ev))

	got, err := s.paymentEvent.FindByPaymentID(ctx, paymentID, s.TenantID)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, ev.ID.String(), got[0].ID.String())
	require.Equal(t, int64(123456), got[0].Amount, "numeric amount round-trips")
	require.Equal(t, "XOF", got[0].Currency)
	require.Equal(t, ev.EventType, got[0].EventType)
	require.Equal(t, "cheque", got[0].PaymentMethod)
	require.Nil(t, got[0].ClearedAt)

	// Unsettled-pending + MarkCleared linkage.
	pending, err := s.paymentEvent.FindUnsettledPendingByPaymentID(ctx, paymentID, s.TenantID)
	require.NoError(t, err)
	require.Len(t, pending, 1)

	// cleared_by_event_id FK → rent_payment_events(id): the clearing event must
	// itself exist. Record the settlement event, then point the pending one at it.
	clearing := &rentalDomain.RentPaymentEvent{
		ID:            domain.NewID(),
		TenantID:      s.TenantID,
		RentPaymentID: paymentID,
		EventType:     rentalDomain.RentPaymentEventType("cleared"),
		Amount:        123456,
		Currency:      "XOF",
		PaymentMethod: "cheque",
		ActorID:       s.UserID,
		OccurredAt:    time.Now().UTC().Truncate(time.Microsecond),
	}
	require.NoError(t, s.paymentEvent.Create(ctx, clearing))
	clearedByID := clearing.ID
	now := time.Now().UTC().Truncate(time.Microsecond)
	require.NoError(t, s.paymentEvent.MarkCleared(ctx, ev.ID, clearedByID, s.TenantID, now))

	afterClear, err := s.paymentEvent.FindUnsettledPendingByPaymentID(ctx, paymentID, s.TenantID)
	require.NoError(t, err)
	require.Empty(t, afterClear, "cleared event no longer unsettled")

	one, err := s.paymentEvent.FindByID(ctx, ev.ID, s.TenantID)
	require.NoError(t, err)
	require.NotNil(t, one.ClearedAt)
	require.NotNil(t, one.ClearedByEventID)
	require.Equal(t, clearedByID.String(), one.ClearedByEventID.String())
}
