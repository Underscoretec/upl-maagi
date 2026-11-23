//go:build integration

package repositories

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// Phase 4b.4 — real-PG integration tests for the applications journal:
//
//   1. FindApplicationByReceiptID — lateral query correctness on the empty,
//      single-application, and split (one receipt across two periods) cases.
//   2. paid_amount trigger — denormalised SUM(applications[].amount.amount)
//      stays in lockstep with the JSONB column on insert and update.
//
// GORM AutoMigrate creates the rent_payments table including the
// `applications` JSONB column (the struct tag has the right type), but it
// does NOT create the PL/pgSQL trigger from migration 20260605162705.
// (The trigger that previously denormalised amount_paid from applications
// was dropped in migration 20260606151009 — each writer now owns its
// amount_paid mutation. The TestPaidAmountTrigger_* cases below have
// been removed because the behaviour they validated no longer exists.)

type ApplicationsIntegrationTestSuite struct {
	suite.Suite
	IntegrationTestSuite
	repository  rentalDomain.RentPaymentRepository
	leaseRepo   rentalDomain.LeaseRepository
	testLeaseID domain.ID
}

func (suite *ApplicationsIntegrationTestSuite) SetupSuite() {
	suite.IntegrationTestSuite.SetupSuite(suite.T())
	suite.repository = NewRentPaymentRepository(suite.Pool)
	suite.leaseRepo = NewLeaseRepository(suite.Pool)

	// The base IntegrationTestSuite AutoMigrate creates lease → renter FK
	// but doesn't AutoMigrate the renters table, so any lease insert with a
	// random renter UUID would violate the FK. Drop the FK — this test
	// focuses on rent_payments behaviour, the renter linkage isn't under
	// test here.
	dbExec(suite.TestDB.SQL, `ALTER TABLE rental.leases DROP CONSTRAINT IF EXISTS fk_rental_leases_renter`)

	// `paid_amount` (NUMERIC, legacy denormalised mirror) is added by the
	// production rental_tables migration but isn't on the RentPayment struct,
	// so AutoMigrate doesn't create it. Some legacy reads (renter portal
	// repository, reporting aggregators) still query it; keep it present so
	// integration code paths don't error on missing column.
	require.NoError(suite.T(),
		dbExec(suite.TestDB.SQL,
			`ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS paid_amount NUMERIC(15,2) DEFAULT 0`,
		).Error,
	)
}

func (suite *ApplicationsIntegrationTestSuite) TearDownSuite() {
	suite.IntegrationTestSuite.TearDownSuite(suite.T())
}

func (suite *ApplicationsIntegrationTestSuite) SetupTest() {
	suite.IntegrationTestSuite.SetupTest(suite.T())

	lease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), suite.leaseRepo.Create(suite.Ctx, lease))
	suite.testLeaseID = lease.ID
}

// ── FindApplicationByReceiptID ────────────────────────────────────────────

func (suite *ApplicationsIntegrationTestSuite) TestFindApplicationByReceiptID_NoMatch_ReturnsEmpty() {
	payment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, payment))

	locs, err := suite.repository.FindApplicationByReceiptID(
		suite.Ctx, suite.testLeaseID, "00000000-0000-0000-0000-000000000abc", suite.TenantID,
	)
	require.NoError(suite.T(), err)
	assert.Empty(suite.T(), locs, "no application carries this receipt_id yet")
}

func (suite *ApplicationsIntegrationTestSuite) TestFindApplicationByReceiptID_SingleHit_ReturnsOne() {
	payment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	periodIdx := 1
	payment.PeriodIndex = &periodIdx

	receiptID := "11111111-1111-1111-1111-111111111111"
	receivedAt := time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)
	app := rentalDomain.Application{
		ReceiptID:                  receiptID,
		ReceivedAt:                 receivedAt,
		Amount:                     domain.Money{Amount: 500000, Currency: "XOF"},
		Method:                     "cash",
		RecordedBy:                 suite.UserID,
		RecordedAt:                 receivedAt,
		AppliedPeriodIndexChosenBy: "import",
	}
	require.NoError(suite.T(), payment.AppendApplication(app))
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, payment))

	locs, err := suite.repository.FindApplicationByReceiptID(
		suite.Ctx, suite.testLeaseID, receiptID, suite.TenantID,
	)
	require.NoError(suite.T(), err)
	require.Len(suite.T(), locs, 1, "exactly one application carries this receipt_id")
	assert.Equal(suite.T(), payment.ID, locs[0].RentPaymentID)
	assert.Equal(suite.T(), 1, locs[0].PeriodIndex)
	assert.Equal(suite.T(), int64(500000), locs[0].AppliedAmount.Amount)
	assert.Equal(suite.T(), "XOF", locs[0].AppliedAmount.Currency)
}

func (suite *ApplicationsIntegrationTestSuite) TestFindApplicationByReceiptID_SplitAcrossTwoPeriods_ReturnsTwoOrderedByPeriod() {
	// Apply-to-next split: one physical receipt of 700K covers the full
	// 500K April row + 200K of the May row. Both applications carry the
	// same receipt_id; the lateral query must return both, ordered by
	// period_index.
	receiptID := "22222222-2222-2222-2222-222222222222"
	receivedAt := time.Date(2026, 4, 5, 9, 0, 0, 0, time.UTC)

	// April row — period 4, fully paid.
	april, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	periodIdxApr := 4
	april.PeriodIndex = &periodIdxApr
	require.NoError(suite.T(), april.AppendApplication(rentalDomain.Application{
		ReceiptID:                  receiptID,
		ReceivedAt:                 receivedAt,
		Amount:                     domain.Money{Amount: 500000, Currency: "XOF"},
		Method:                     "bank_transfer",
		RecordedBy:                 suite.UserID,
		RecordedAt:                 receivedAt,
		AppliedPeriodIndexChosenBy: "operator",
	}))
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, april))

	// May row — period 5, partially paid by the overflow.
	may, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	periodIdxMay := 5
	may.PeriodIndex = &periodIdxMay
	require.NoError(suite.T(), may.AppendApplication(rentalDomain.Application{
		ReceiptID:                  receiptID,
		ReceivedAt:                 receivedAt,
		Amount:                     domain.Money{Amount: 200000, Currency: "XOF"},
		Method:                     "bank_transfer",
		RecordedBy:                 suite.UserID,
		RecordedAt:                 receivedAt,
		AppliedPeriodIndexChosenBy: "system",
	}))
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, may))

	locs, err := suite.repository.FindApplicationByReceiptID(
		suite.Ctx, suite.testLeaseID, receiptID, suite.TenantID,
	)
	require.NoError(suite.T(), err)
	require.Len(suite.T(), locs, 2, "split receipt landed on 2 periods")

	// ORDER BY period_index NULLS LAST: period 4 before period 5.
	assert.Equal(suite.T(), 4, locs[0].PeriodIndex, "earlier period first")
	assert.Equal(suite.T(), int64(500000), locs[0].AppliedAmount.Amount)
	assert.Equal(suite.T(), 5, locs[1].PeriodIndex, "later period second")
	assert.Equal(suite.T(), int64(200000), locs[1].AppliedAmount.Amount)

	totalApplied := locs[0].AppliedAmount.Amount + locs[1].AppliedAmount.Amount
	assert.Equal(suite.T(), int64(700000), totalApplied, "sum of the split equals the physical receipt")
}

func (suite *ApplicationsIntegrationTestSuite) TestFindApplicationByReceiptID_TenantIsolation_OnlyOwnTenantReturned() {
	// A row carrying the same receipt_id in another tenant must NOT leak.
	otherTenantID := domain.NewID()
	otherLease, err := suite.mkLease(domain.NewID(), domain.NewID(), otherTenantID, suite.UserID)
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), suite.leaseRepo.Create(suite.Ctx, otherLease))

	sharedReceiptID := "33333333-3333-3333-3333-333333333333"
	receivedAt := time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)
	otherPayment, err := CreateTestPayment(otherLease.ID, otherTenantID, suite.UserID)
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), otherPayment.AppendApplication(rentalDomain.Application{
		ReceiptID: sharedReceiptID, ReceivedAt: receivedAt,
		Amount: domain.Money{Amount: 100000, Currency: "XOF"},
		Method: "cash", RecordedBy: suite.UserID, RecordedAt: receivedAt,
	}))
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, otherPayment))

	// Now ask for the receipt under OUR tenant — must return nothing.
	locs, err := suite.repository.FindApplicationByReceiptID(
		suite.Ctx, suite.testLeaseID, sharedReceiptID, suite.TenantID,
	)
	require.NoError(suite.T(), err)
	assert.Empty(suite.T(), locs, "another tenant's application must not be returned")
}

// (paid_amount trigger tests removed — migration 20260606151009 dropped
// the trigger. The applications JSONB write path is still exercised via
// the FindApplicationByReceiptID tests above; amount_paid mutation is
// now the writer's responsibility, covered in the matcher hook unit tests
// at internal/modules/import/.../renter_payment_matcher_path_test.go.)

func TestApplicationsIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(ApplicationsIntegrationTestSuite))
}
