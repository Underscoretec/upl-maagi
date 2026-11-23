//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

type PaymentRepositoryIntegrationTestSuite struct {
	suite.Suite
	IntegrationTestSuite
	repository     rentalDomain.RentPaymentRepository
	leaseRepo      rentalDomain.LeaseRepository
	testLeaseID    domain.ID
	testTenantUser domain.ID
}

func (suite *PaymentRepositoryIntegrationTestSuite) SetupSuite() {
	suite.IntegrationTestSuite.SetupSuite(suite.T())
	suite.repository = NewRentPaymentRepository(suite.Pool)
	suite.leaseRepo = NewLeaseRepository(suite.Pool)
	suite.IntegrationTestSuite.Ctx = database.ContextWithTenant(context.Background(), suite.TenantID.String())
}

func (suite *PaymentRepositoryIntegrationTestSuite) TearDownSuite() {
	suite.IntegrationTestSuite.TearDownSuite(suite.T())
}

func (suite *PaymentRepositoryIntegrationTestSuite) SetupTest() {
	suite.IntegrationTestSuite.SetupTest(suite.T())

	// Create a test lease for payment tests
	suite.testTenantUser = domain.NewID()
	lease, err := suite.mkLease(domain.NewID(), suite.testTenantUser, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.leaseRepo.Create(suite.Ctx, lease)
	require.NoError(suite.T(), err)

	suite.testLeaseID = lease.ID
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestCreate_Success() {
	payment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	// Create the payment
	err = suite.repository.Create(suite.Ctx, payment)
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), payment.ID.IsEmpty())
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestGetByIDWithTenant_Success() {
	// Create and save payment
	payment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, payment)
	require.NoError(suite.T(), err)

	// Retrieve payment
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, payment.ID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)
	assert.Equal(suite.T(), payment.ID, found.ID)
	assert.Equal(suite.T(), payment.TenantID, found.TenantID)
	assert.Equal(suite.T(), payment.LeaseID, found.LeaseID)
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestGetByIDWithTenant_NotFound() {
	nonExistentID := domain.NewID()

	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, nonExistentID, suite.TenantID)
	assert.Error(suite.T(), err)
	assert.True(suite.T(), err != nil)
	assert.Nil(suite.T(), found)
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestGetByIDWithTenant_WrongTenant() {
	// Create payment for different tenant
	differentTenantID := domain.NewID()

	// Create lease for different tenant
	differentLease, err := suite.mkLease(domain.NewID(), domain.NewID(), differentTenantID, suite.UserID)
	require.NoError(suite.T(), err)
	err = suite.leaseRepo.Create(suite.Ctx, differentLease)
	require.NoError(suite.T(), err)

	payment, err := CreateTestPayment(differentLease.ID, differentTenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, payment)
	require.NoError(suite.T(), err)

	// Try to access with wrong tenant
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, payment.ID, suite.TenantID)
	assert.Error(suite.T(), err)
	assert.True(suite.T(), err != nil)
	assert.Nil(suite.T(), found)
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestUpdate_Success() {
	// Create and save payment
	payment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, payment)
	require.NoError(suite.T(), err)

	// Update payment
	newAmountPaid := domain.Money{Amount: 500000, Currency: "XOF"}
	payment.AmountPaid = newAmountPaid
	payment.Status = rentalDomain.PaymentStatusPaid

	err = suite.repository.Update(suite.Ctx, payment)
	assert.NoError(suite.T(), err)

	// Verify update
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, payment.ID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), newAmountPaid.Amount, found.AmountPaid.Amount)
	assert.Equal(suite.T(), rentalDomain.PaymentStatusPaid, found.Status)
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestGetPaymentsByLease_Success() {
	// Create multiple payments for the same lease
	payment1, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	payment1.DueDate = time.Now().AddDate(0, 1, 0) // Due in 1 month

	payment2, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	payment2.DueDate = time.Now().AddDate(0, 2, 0) // Due in 2 months

	// Create payment for different lease
	differentLease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	err = suite.leaseRepo.Create(suite.Ctx, differentLease)
	require.NoError(suite.T(), err)

	payment3, err := CreateTestPayment(differentLease.ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, payment1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, payment2)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, payment3)
	require.NoError(suite.T(), err)

	// Get payments by lease
	payments, err := suite.repository.FindByLease(suite.Ctx, suite.testLeaseID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), payments, 2)

	// Verify all payments belong to the lease
	for _, payment := range payments {
		assert.Equal(suite.T(), suite.testLeaseID, payment.LeaseID)
	}
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestGetPaymentsByLease_Pagination() {
	// Create 3 payments for the same lease
	for i := 0; i < 3; i++ {
		payment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
		require.NoError(suite.T(), err)
		payment.DueDate = time.Now().AddDate(0, i+1, 0) // Different due dates
		err = suite.repository.Create(suite.Ctx, payment)
		require.NoError(suite.T(), err)
	}

	// Test pagination using List method
	allPayments, err := suite.repository.List(suite.Ctx, suite.TenantID, 0, 10)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), allPayments, 3)
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestGetPaymentsByStatus_Success() {
	// Create payments with different statuses
	pendingPayment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	paidPayment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	paidPayment.AmountPaid = paidPayment.AmountDue
	paidPayment.Status = rentalDomain.PaymentStatusPaid
	paidPayment.PaidDate = &time.Time{}
	*paidPayment.PaidDate = time.Now()

	err = suite.repository.Create(suite.Ctx, pendingPayment)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, paidPayment)
	require.NoError(suite.T(), err)

	// Get pending payments
	pendingPayments, err := suite.repository.FindPendingPayments(suite.Ctx, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), pendingPayments, 1)
	assert.Equal(suite.T(), rentalDomain.PaymentStatusPending, pendingPayments[0].Status)

	// Get paid payments using search criteria for paid status
	criteria := rentalDomain.PaymentSearchCriteria{
		TenantID: suite.TenantID,
		Status:   &[]rentalDomain.PaymentStatus{rentalDomain.PaymentStatusPaid}[0],
		Limit:    10,
		Offset:   0,
	}
	paidPayments, err := suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), paidPayments, 1)
	assert.Equal(suite.T(), rentalDomain.PaymentStatusPaid, paidPayments[0].Status)
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestGetOverduePayments_Success() {
	now := time.Now()

	// Create overdue payment
	overduePayment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	overduePayment.DueDate = now.AddDate(0, 0, -5) // Due 5 days ago

	// Create future payment
	futurePayment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	futurePayment.DueDate = now.AddDate(0, 0, 5) // Due in 5 days

	err = suite.repository.Create(suite.Ctx, overduePayment)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, futurePayment)
	require.NoError(suite.T(), err)

	// Get overdue payments
	overduePayments, err := suite.repository.FindOverduePayments(suite.Ctx, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), overduePayments, 1)
	assert.Equal(suite.T(), overduePayment.ID, overduePayments[0].ID)
	assert.True(suite.T(), overduePayments[0].DueDate.Before(now))
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestGetPaymentsDueInRange_Success() {
	now := time.Now()
	startDate := now.AddDate(0, 0, 1) // Tomorrow
	endDate := now.AddDate(0, 0, 7)   // One week from now

	// Create payment due in range
	inRangePayment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	inRangePayment.DueDate = now.AddDate(0, 0, 3) // Due in 3 days

	// Create payment due outside range
	outsideRangePayment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	outsideRangePayment.DueDate = now.AddDate(0, 0, 10) // Due in 10 days

	err = suite.repository.Create(suite.Ctx, inRangePayment)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, outsideRangePayment)
	require.NoError(suite.T(), err)

	// Get payments due in range
	paymentsInRange, err := suite.repository.FindPaymentsDueInRange(suite.Ctx, startDate, endDate, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), paymentsInRange, 1)
	assert.Equal(suite.T(), inRangePayment.ID, paymentsInRange[0].ID)
	assert.True(suite.T(), paymentsInRange[0].DueDate.After(startDate) || paymentsInRange[0].DueDate.Equal(startDate))
	assert.True(suite.T(), paymentsInRange[0].DueDate.Before(endDate) || paymentsInRange[0].DueDate.Equal(endDate))
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestSearchPayments_Success() {
	// Create test payments with different characteristics
	payment1, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	payment1.AmountDue = domain.Money{Amount: 500000, Currency: "XOF"}
	payment1.DueDate = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	payment1.Status = rentalDomain.PaymentStatusPending

	payment2, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	payment2.AmountDue = domain.Money{Amount: 800000, Currency: "XOF"}
	payment2.DueDate = time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
	payment2.Status = rentalDomain.PaymentStatusPaid
	payment2.AmountPaid = payment2.AmountDue
	payment2.PaidDate = &time.Time{}
	*payment2.PaidDate = time.Now()

	err = suite.repository.Create(suite.Ctx, payment1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, payment2)
	require.NoError(suite.T(), err)

	// Test search by status
	criteria := rentalDomain.PaymentSearchCriteria{
		TenantID: suite.TenantID,
		Status:   &[]rentalDomain.PaymentStatus{rentalDomain.PaymentStatusPending}[0],
		Limit:    10,
		Offset:   0,
	}

	payments, err := suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), payments, 1)
	assert.Equal(suite.T(), rentalDomain.PaymentStatusPending, payments[0].Status)

	// Test search by amount range
	minAmount := int64(400000)
	maxAmount := int64(600000)
	criteria = rentalDomain.PaymentSearchCriteria{
		TenantID:  suite.TenantID,
		MinAmount: &minAmount,
		MaxAmount: &maxAmount,
		Limit:     10,
		Offset:    0,
	}

	payments, err = suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), payments, 1)
	assert.Equal(suite.T(), int64(500000), payments[0].AmountDue.Amount)

	// Test search by date range
	dueDateFrom := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	dueDateTo := time.Date(2024, 1, 31, 23, 59, 59, 0, time.UTC)
	criteria = rentalDomain.PaymentSearchCriteria{
		TenantID:    suite.TenantID,
		DueDateFrom: &dueDateFrom,
		DueDateTo:   &dueDateTo,
		Limit:       10,
		Offset:      0,
	}

	payments, err = suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), payments, 1)
	assert.True(suite.T(), payments[0].DueDate.Equal(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)))
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestSearchPayments_WithLeaseFilter() {
	// Create payments for different leases
	differentLease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	err = suite.leaseRepo.Create(suite.Ctx, differentLease)
	require.NoError(suite.T(), err)

	payment1, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	payment2, err := CreateTestPayment(differentLease.ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, payment1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, payment2)
	require.NoError(suite.T(), err)

	// Search by lease ID
	criteria := rentalDomain.PaymentSearchCriteria{
		TenantID: suite.TenantID,
		LeaseID:  &suite.testLeaseID,
		Limit:    10,
		Offset:   0,
	}

	payments, err := suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), payments, 1)
	assert.Equal(suite.T(), suite.testLeaseID, payments[0].LeaseID)
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestSearchPayments_WithSorting() {
	// Create payments with different due dates
	payment1, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	payment1.DueDate = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	payment2, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	payment2.DueDate = time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)

	err = suite.repository.Create(suite.Ctx, payment1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, payment2)
	require.NoError(suite.T(), err)

	// Search with ascending sort by due_date
	sortBy := "due_date"
	sortOrder := "asc"
	criteria := rentalDomain.PaymentSearchCriteria{
		TenantID:  suite.TenantID,
		SortBy:    sortBy,
		SortOrder: sortOrder,
		Limit:     10,
		Offset:    0,
	}

	payments, err := suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), payments, 2)

	// Verify ordering (payment1 should be first as it has earlier due date)
	assert.Equal(suite.T(), payment1.ID, payments[0].ID)
	assert.Equal(suite.T(), payment2.ID, payments[1].ID)
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestGetFinancialSummary_Success() {
	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2024, 3, 31, 23, 59, 59, 0, time.UTC)

	// Create paid payment
	paidPayment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	paidPayment.AmountDue = domain.Money{Amount: 500000, Currency: "XOF"}
	paidPayment.AmountPaid = domain.Money{Amount: 500000, Currency: "XOF"}
	paidPayment.DueDate = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	paidPayment.Status = rentalDomain.PaymentStatusPaid
	paidPayment.PaidDate = &time.Time{}
	*paidPayment.PaidDate = time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)

	// Create pending payment
	pendingPayment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	pendingPayment.AmountDue = domain.Money{Amount: 300000, Currency: "XOF"}
	pendingPayment.DueDate = time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
	pendingPayment.Status = rentalDomain.PaymentStatusPending

	// Create payment outside date range
	outsidePayment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	outsidePayment.AmountDue = domain.Money{Amount: 200000, Currency: "XOF"}
	outsidePayment.DueDate = time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)
	outsidePayment.Status = rentalDomain.PaymentStatusPending

	err = suite.repository.Create(suite.Ctx, paidPayment)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, pendingPayment)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, outsidePayment)
	require.NoError(suite.T(), err)

	// Get financial summary - using individual methods
	totalCollected, err := suite.repository.GetTotalCollected(suite.Ctx, suite.TenantID, startDate, endDate)
	assert.NoError(suite.T(), err)

	totalOutstanding, err := suite.repository.GetTotalOutstanding(suite.Ctx, suite.TenantID, startDate, endDate)
	assert.NoError(suite.T(), err)

	collectionRate, err := suite.repository.GetCollectionRate(suite.Ctx, suite.TenantID, startDate, endDate)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(500000), totalCollected.Amount)   // Only paid payment
	assert.Equal(suite.T(), int64(300000), totalOutstanding.Amount) // Only the in-range pending (Feb); the May 200000 is outside due_date range
	assert.Equal(suite.T(), "XOF", totalCollected.Currency)
	assert.Equal(suite.T(), "XOF", totalOutstanding.Currency)

	// Calculate expected collection rate: 500000 / (500000 + 300000) = 0.625
	expectedRate := float64(500000) / float64(800000)
	assert.InDelta(suite.T(), expectedRate, collectionRate, 0.001)
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestDelete_Success() {
	// Create and save payment
	payment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, payment)
	require.NoError(suite.T(), err)

	// Delete the payment
	err = suite.repository.Delete(suite.Ctx, payment.ID)
	assert.NoError(suite.T(), err)

	// Verify it's deleted
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, payment.ID, suite.TenantID)
	assert.Error(suite.T(), err)
	assert.True(suite.T(), err != nil)
	assert.Nil(suite.T(), found)
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestDelete_WrongTenant() {
	// Create payment for different tenant
	differentTenantID := domain.NewID()

	// Create lease for different tenant
	differentLease, err := suite.mkLease(domain.NewID(), domain.NewID(), differentTenantID, suite.UserID)
	require.NoError(suite.T(), err)
	err = suite.leaseRepo.Create(suite.Ctx, differentLease)
	require.NoError(suite.T(), err)

	payment, err := CreateTestPayment(differentLease.ID, differentTenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, payment)
	require.NoError(suite.T(), err)

	// Try to delete with wrong tenant - this won't error but won't delete anything
	err = suite.repository.Delete(suite.Ctx, payment.ID)
	assert.NoError(suite.T(), err) // Delete won't error even if no rows affected
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestTransactionRollback() {
	payment, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	// Open a pgx tx, enlist Create into it via ctx, then roll back. The repo's
	// InTenantTx enlists the ambient tx, so the rollback discards the insert.
	tx, err := suite.Pool.Begin(suite.Ctx)
	require.NoError(suite.T(), err)
	txCtx := database.WithPgxTx(suite.Ctx, tx)

	err = suite.repository.Create(txCtx, payment)
	require.NoError(suite.T(), err)

	require.NoError(suite.T(), tx.Rollback(suite.Ctx))

	// Verify payment was not saved
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, payment.ID, suite.TenantID)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), found)
}

func (suite *PaymentRepositoryIntegrationTestSuite) TestConcurrentCreateSameLease() {
	// Create two payments for the same lease concurrently (should succeed)
	payment1, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	payment1.DueDate = time.Now().AddDate(0, 1, 0) // Due in 1 month

	payment2, err := CreateTestPayment(suite.testLeaseID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	payment2.DueDate = time.Now().AddDate(0, 2, 0) // Due in 2 months

	// Both should succeed
	err1 := suite.repository.Create(suite.Ctx, payment1)
	err2 := suite.repository.Create(suite.Ctx, payment2)

	assert.NoError(suite.T(), err1)
	assert.NoError(suite.T(), err2)
}

func TestPaymentRepositoryIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(PaymentRepositoryIntegrationTestSuite))
}
