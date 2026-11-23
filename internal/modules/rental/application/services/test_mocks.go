package services

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
)

// Mock repositories
type MockLeaseRepository struct {
	mock.Mock
}

type MockMaintenanceRequestRepository struct {
	mock.Mock
}

func (m *MockMaintenanceRequestRepository) FindCompletedInRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*maintenanceDomain.MaintenanceRequest, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*maintenanceDomain.MaintenanceRequest), args.Error(1)
}

func (m *MockLeaseRepository) Create(ctx context.Context, lease *rentalDomain.Lease) error {
	args := m.Called(ctx, lease)
	return args.Error(0)
}

func (m *MockLeaseRepository) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.Lease, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) Update(ctx context.Context, lease *rentalDomain.Lease) error {
	args := m.Called(ctx, lease)
	return args.Error(0)
}

func (m *MockLeaseRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockLeaseRepository) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.Lease, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) FindByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, propertyID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) FindByUnit(ctx context.Context, unitID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, unitID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) FindByTenant(ctx context.Context, tenantUserID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, tenantUserID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) FindByLandlord(ctx context.Context, landlordID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, landlordID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) FindByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, status, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) FindActiveLeases(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) FindExpiringLeases(ctx context.Context, withinDays int, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, withinDays, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) FindRenewableLeases(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) FindByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) FindStartingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) FindEndingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, tenantID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockLeaseRepository) CountByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, status, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockLeaseRepository) UpdateLeaseParty(ctx context.Context, party *rentalDomain.LeaseParty) error {
	args := m.Called(ctx, party)
	return args.Error(0)
}

func (m *MockLeaseRepository) Search(ctx context.Context, criteria rentalDomain.LeaseSearchCriteria) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, criteria)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) FindByLeaseNumber(ctx context.Context, leaseNumber string, tenantID domain.ID) (*rentalDomain.Lease, error) {
	args := m.Called(ctx, leaseNumber, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) ListWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters, offset, limit int) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, tenantID, filters, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) CountWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters) (int64, error) {
	args := m.Called(ctx, tenantID, filters)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockLeaseRepository) FindActiveByRenterID(ctx context.Context, renterID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, renterID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}

func (m *MockLeaseRepository) GetLeaseStats(ctx context.Context, tenantID domain.ID) (*rentalDomain.LeaseStats, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.LeaseStats), args.Error(1)
}

// Mock payment repository
type MockRentPaymentRepository struct {
	mock.Mock
}

func (m *MockRentPaymentRepository) Create(ctx context.Context, payment *rentalDomain.RentPayment) error {
	args := m.Called(ctx, payment)
	return args.Error(0)
}

func (m *MockRentPaymentRepository) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.RentPayment, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RentPayment), args.Error(1)
}

func (m *MockRentPaymentRepository) Update(ctx context.Context, payment *rentalDomain.RentPayment) error {
	args := m.Called(ctx, payment)
	return args.Error(0)
}

func (m *MockRentPaymentRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRentPaymentRepository) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RentPayment), args.Error(1)
}

func (m *MockRentPaymentRepository) FindByLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	args := m.Called(ctx, leaseID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.RentPayment), args.Error(1)
}

func (m *MockRentPaymentRepository) FindByLeaseAndStatus(ctx context.Context, leaseID domain.ID, status rentalDomain.PaymentStatus, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	args := m.Called(ctx, leaseID, status, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.RentPayment), args.Error(1)
}

func (m *MockRentPaymentRepository) FindOverduePayments(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.RentPayment), args.Error(1)
}

func (m *MockRentPaymentRepository) FindPendingPayments(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.RentPayment), args.Error(1)
}

func (m *MockRentPaymentRepository) FindPaymentsDueInRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.RentPayment), args.Error(1)
}

func (m *MockRentPaymentRepository) GetTotalCollected(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (domain.Money, error) {
	args := m.Called(ctx, tenantID, startDate, endDate)
	return args.Get(0).(domain.Money), args.Error(1)
}

func (m *MockRentPaymentRepository) GetTotalOutstanding(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (domain.Money, error) {
	args := m.Called(ctx, tenantID, startDate, endDate)
	return args.Get(0).(domain.Money), args.Error(1)
}

func (m *MockRentPaymentRepository) GetCollectionRate(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (float64, error) {
	args := m.Called(ctx, tenantID, startDate, endDate)
	return args.Get(0).(float64), args.Error(1)
}

func (m *MockRentPaymentRepository) CreateMultiple(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	args := m.Called(ctx, payments)
	return args.Error(0)
}

func (m *MockRentPaymentRepository) UpdateMultiple(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	args := m.Called(ctx, payments)
	return args.Error(0)
}

func (m *MockRentPaymentRepository) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.RentPayment, error) {
	args := m.Called(ctx, tenantID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.RentPayment), args.Error(1)
}

func (m *MockRentPaymentRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockRentPaymentRepository) Search(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) ([]*rentalDomain.RentPayment, error) {
	args := m.Called(ctx, criteria)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.RentPayment), args.Error(1)
}

func (m *MockRentPaymentRepository) SearchCount(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) (int64, error) {
	args := m.Called(ctx, criteria)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockRentPaymentRepository) FindByLeaseAndDueDate(ctx context.Context, leaseID domain.ID, dueDate time.Time, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	args := m.Called(ctx, leaseID, dueDate, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RentPayment), args.Error(1)
}

func (m *MockRentPaymentRepository) FindOpeningBalanceByLease(ctx context.Context, leaseID domain.ID, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	args := m.Called(ctx, leaseID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RentPayment), args.Error(1)
}

// FindFirstPaymentByLease — Design A activation gate. Default mock setup
// returns (nil, nil) so the gate is treated as open in tests that haven't
// explicitly set up an expectation. Use m.On("FindFirstPaymentByLease", ...)
// to override.
func (m *MockRentPaymentRepository) FindFirstPaymentByLease(ctx context.Context, leaseID, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	if len(m.ExpectedCalls) == 0 {
		return nil, nil
	}
	for _, call := range m.ExpectedCalls {
		if call.Method == "FindFirstPaymentByLease" {
			args := m.Called(ctx, leaseID, tenantID)
			if args.Get(0) == nil {
				return nil, args.Error(1)
			}
			return args.Get(0).(*rentalDomain.RentPayment), args.Error(1)
		}
	}
	return nil, nil
}

func (m *MockRentPaymentRepository) GetLeasePaymentSummary(ctx context.Context, leaseID, tenantID domain.ID, from, to time.Time) (*rentalDomain.LeasePaymentSummary, error) {
	args := m.Called(ctx, leaseID, tenantID, from, to)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.LeasePaymentSummary), args.Error(1)
}

// FindRecurringByIndex / FindOldestUnpaidRecurring / FindApplicationByReceiptID
// follow the same opt-in expectation pattern as FindFirstPaymentByLease: when
// the test hasn't set up an explicit On(...) expectation, the method returns
// zero values (nil for finds, empty slice for the receipt-id lookup). This
// keeps every existing test green without needing to declare expectations for
// methods they don't exercise. Phase 2 added per the period-matcher proposal.

func (m *MockRentPaymentRepository) FindRecurringByIndex(
	ctx context.Context, leaseID domain.ID, periodIndex int, currency string,
	statuses []rentalDomain.PaymentStatus, tenantID domain.ID,
) (*rentalDomain.RentPayment, error) {
	if len(m.ExpectedCalls) == 0 {
		return nil, nil
	}
	for _, call := range m.ExpectedCalls {
		if call.Method == "FindRecurringByIndex" {
			args := m.Called(ctx, leaseID, periodIndex, currency, statuses, tenantID)
			if args.Get(0) == nil {
				return nil, args.Error(1)
			}
			return args.Get(0).(*rentalDomain.RentPayment), args.Error(1)
		}
	}
	return nil, nil
}

func (m *MockRentPaymentRepository) FindOldestUnpaidRecurring(
	ctx context.Context, leaseID domain.ID, currency string, tenantID domain.ID,
) (*rentalDomain.RentPayment, error) {
	if len(m.ExpectedCalls) == 0 {
		return nil, nil
	}
	for _, call := range m.ExpectedCalls {
		if call.Method == "FindOldestUnpaidRecurring" {
			args := m.Called(ctx, leaseID, currency, tenantID)
			if args.Get(0) == nil {
				return nil, args.Error(1)
			}
			return args.Get(0).(*rentalDomain.RentPayment), args.Error(1)
		}
	}
	return nil, nil
}

func (m *MockRentPaymentRepository) FindApplicationByReceiptID(
	ctx context.Context, leaseID domain.ID, receiptID string, tenantID domain.ID,
) ([]rentalDomain.ApplicationLocation, error) {
	if len(m.ExpectedCalls) == 0 {
		return nil, nil
	}
	for _, call := range m.ExpectedCalls {
		if call.Method == "FindApplicationByReceiptID" {
			args := m.Called(ctx, leaseID, receiptID, tenantID)
			if args.Get(0) == nil {
				return nil, args.Error(1)
			}
			return args.Get(0).([]rentalDomain.ApplicationLocation), args.Error(1)
		}
	}
	return nil, nil
}

func (m *MockRentPaymentRepository) UpdatePendingAmounts(ctx context.Context, leaseID, tenantID domain.ID, newAmount domain.Money) error {
	args := m.Called(ctx, leaseID, tenantID, newAmount)
	return args.Error(0)
}

func (m *MockRentPaymentRepository) FindByImportJobID(ctx context.Context, importJobID string, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	args := m.Called(ctx, importJobID, tenantID)
	if v := args.Get(0); v != nil {
		return v.([]*rentalDomain.RentPayment), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRentPaymentRepository) FindByLedgerStatus(ctx context.Context, ledgerStatus string, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	args := m.Called(ctx, ledgerStatus, tenantID)
	if v := args.Get(0); v != nil {
		return v.([]*rentalDomain.RentPayment), args.Error(1)
	}
	return nil, args.Error(1)
}

// Mock renter profile repository
type MockRenterProfileRepository struct {
	mock.Mock
}

func (m *MockRenterProfileRepository) Create(ctx context.Context, profile *rentalDomain.RenterProfile) error {
	args := m.Called(ctx, profile)
	return args.Error(0)
}

func (m *MockRenterProfileRepository) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) Update(ctx context.Context, profile *rentalDomain.RenterProfile) error {
	args := m.Called(ctx, profile)
	return args.Error(0)
}

func (m *MockRenterProfileRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRenterProfileRepository) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) GetByIDs(ctx context.Context, tenantID domain.ID, ids []domain.ID) (map[string]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, tenantID, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) GetByUserID(ctx context.Context, userID, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, userID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) FindByVerificationStatus(ctx context.Context, status rentalDomain.VerificationStatus, tenantID domain.ID) ([]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, status, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) FindPendingVerification(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) FindVerified(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) GetByRenterCode(ctx context.Context, renterCode string, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, renterCode, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) RenterCodeExists(ctx context.Context, tenantID domain.ID, renterCode string) (bool, error) {
	args := m.Called(ctx, tenantID, renterCode)
	return args.Bool(0), args.Error(1)
}

func (m *MockRenterProfileRepository) GetByEmail(ctx context.Context, email string, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, email, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) GetByPhone(ctx context.Context, phone string, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, phone, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) Search(ctx context.Context, criteria rentalDomain.RenterSearchCriteria) ([]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, criteria)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, tenantID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) ListWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.RenterListFilters, offset, limit int) ([]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, tenantID, filters, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockRenterProfileRepository) CountWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.RenterListFilters) (int64, error) {
	args := m.Called(ctx, tenantID, filters)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockRenterProfileRepository) FindByInvitationStatus(ctx context.Context, status string, tenantID domain.ID) ([]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, status, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) GetByInvitationToken(ctx context.Context, token string) (*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RenterProfile), args.Error(1)
}

func (m *MockRenterProfileRepository) LookupInvitationTenant(ctx context.Context, token string) (domain.ID, domain.ID, error) {
	args := m.Called(ctx, token)
	return args.Get(0).(domain.ID), args.Get(1).(domain.ID), args.Error(2)
}

// MockTenantRepository is a mock implementation of TenantRepository
type MockTenantRepository struct {
	mock.Mock
}

func (m *MockTenantRepository) Create(ctx context.Context, tenant *tenantDomain.Tenant) error {
	args := m.Called(ctx, tenant)
	return args.Error(0)
}

func (m *MockTenantRepository) Update(ctx context.Context, tenant *tenantDomain.Tenant) error {
	args := m.Called(ctx, tenant)
	return args.Error(0)
}

func (m *MockTenantRepository) FindByID(ctx context.Context, id domain.ID) (*tenantDomain.Tenant, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*tenantDomain.Tenant), args.Error(1)
}

func (m *MockTenantRepository) FindByDomain(ctx context.Context, domain string) (*tenantDomain.Tenant, error) {
	args := m.Called(ctx, domain)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*tenantDomain.Tenant), args.Error(1)
}

func (m *MockTenantRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTenantRepository) FindAll(ctx context.Context, limit, offset int) ([]*tenantDomain.Tenant, int64, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*tenantDomain.Tenant), args.Get(1).(int64), args.Error(2)
}

func (m *MockTenantRepository) FindByStatus(ctx context.Context, status tenantDomain.TenantStatus, limit, offset int) ([]*tenantDomain.Tenant, int64, error) {
	args := m.Called(ctx, status, limit, offset)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*tenantDomain.Tenant), args.Get(1).(int64), args.Error(2)
}

func (m *MockTenantRepository) FindActive(ctx context.Context) ([]*tenantDomain.Tenant, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*tenantDomain.Tenant), args.Error(1)
}

func (m *MockTenantRepository) FindByOnboardingStage(ctx context.Context, stage tenantDomain.OnboardingStage) ([]*tenantDomain.Tenant, error) {
	args := m.Called(ctx, stage)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*tenantDomain.Tenant), args.Error(1)
}

func (m *MockTenantRepository) SearchTenants(ctx context.Context, query string, limit, offset int) ([]*tenantDomain.Tenant, int64, error) {
	args := m.Called(ctx, query, limit, offset)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*tenantDomain.Tenant), args.Get(1).(int64), args.Error(2)
}

func (m *MockTenantRepository) ExistsByDomain(ctx context.Context, domain string) (bool, error) {
	args := m.Called(ctx, domain)
	return args.Bool(0), args.Error(1)
}

func (m *MockTenantRepository) ExistsByDomainExcludingID(ctx context.Context, domainName string, excludeID domain.ID) (bool, error) {
	args := m.Called(ctx, domainName, excludeID)
	return args.Bool(0), args.Error(1)
}

func (m *MockTenantRepository) CountByStatus(ctx context.Context, status tenantDomain.TenantStatus) (int64, error) {
	args := m.Called(ctx, status)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTenantRepository) CountTotal(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}
func (m *MockTenantRepository) GetOwnerStatementAttributionMode(_ context.Context, _ domain.ID) (string, error) {
	return "clearance", nil
}

func (m *MockTenantRepository) UpdateOwnerStatementAttributionMode(_ context.Context, _ domain.ID, _ string) error {
	return nil
}

func (m *MockTenantRepository) GetCountry(_ context.Context, _ domain.ID) (string, error) {
	return "", nil
}

func (m *MockTenantRepository) GetPrimaryLanguage(_ context.Context, _ domain.ID) (string, error) {
	return "", nil
}

func (m *MockTenantRepository) GetTenantCurrency(_ context.Context, _ domain.ID) (string, error) {
	return "XOF", nil
}

func (m *MockTenantRepository) GetRegulatoryProfile(_ context.Context, _ domain.ID) (string, error) {
	return "", nil
}

func (m *MockTenantRepository) GetRenterPaymentPolicy(_ context.Context, _ domain.ID) (bool, bool, error) {
	return true, true, nil
}

func (m *MockTenantRepository) GetLeaseDefaults(_ context.Context, _ domain.ID) (tenantDomain.LeaseDefaults, error) {
	return tenantDomain.LeaseDefaults{}, nil
}

func (m *MockTenantRepository) UpdateLeaseDefaults(_ context.Context, _ domain.ID, _ tenantDomain.LeaseDefaults) error {
	return nil
}

func (m *MockTenantRepository) UpdateTemporalEnabled(_ context.Context, _ domain.ID, _ bool) error {
	return nil
}

// MockFileStorageService is a mock implementation of FileStorageService
type MockFileStorageService struct {
	mock.Mock
}

func (m *MockFileStorageService) Upload(ctx context.Context, filename string, content []byte) (string, error) {
	args := m.Called(ctx, filename, content)
	return args.String(0), args.Error(1)
}

func (m *MockFileStorageService) Download(ctx context.Context, filename string) ([]byte, error) {
	args := m.Called(ctx, filename)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockFileStorageService) Delete(ctx context.Context, filename string) error {
	args := m.Called(ctx, filename)
	return args.Error(0)
}

func (m *MockFileStorageService) GeneratePresignedURL(ctx context.Context, filename string, expiration int) (string, error) {
	args := m.Called(ctx, filename, expiration)
	return args.String(0), args.Error(1)
}

// MockLogger is a mock implementation of Logger
type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) Info(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Error(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Debug(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Warn(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Fatal(msg string, fields ...domain.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) With(fields ...domain.Field) domain.Logger {
	args := m.Called(fields)
	return args.Get(0).(domain.Logger)
}

// MockNotificationService is a mock implementation of NotificationService
type MockNotificationService struct {
	mock.Mock
}

func (m *MockNotificationService) SendNotification(ctx context.Context, notification domain.Notification) error {
	args := m.Called(ctx, notification)
	return args.Error(0)
}

func (m *MockNotificationService) SendBulkNotifications(ctx context.Context, notifications []domain.Notification) error {
	args := m.Called(ctx, notifications)
	return args.Error(0)
}

// MockEmailService is a mock implementation of EmailService
type MockEmailService struct {
	mock.Mock
}

func (m *MockEmailService) SendEmail(ctx context.Context, to []string, subject, body string) error {
	args := m.Called(ctx, to, subject, body)
	return args.Error(0)
}

func (m *MockEmailService) SendTemplateEmail(ctx context.Context, to []string, template string, data interface{}) error {
	args := m.Called(ctx, to, template, data)
	return args.Error(0)
}

// MockEventBus is a mock implementation of EventBus
type MockEventBus struct {
	mock.Mock
}

func (m *MockEventBus) Publish(ctx context.Context, event domain.DomainEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockEventBus) Subscribe(eventType string, handler domain.EventHandler) error {
	args := m.Called(eventType, handler)
	return args.Error(0)
}

func (m *MockEventBus) Close() error {
	args := m.Called()
	return args.Error(0)
}

// MockReceiptGenerator mocks the ReceiptGenerator interface for testing
type MockReceiptGenerator struct {
	mock.Mock
}

func (m *MockReceiptGenerator) GenerateReceipt(ctx context.Context, tenantID, leaseID, paymentID domain.ID) error {
	args := m.Called(ctx, tenantID, leaseID, paymentID)
	return args.Error(0)
}
