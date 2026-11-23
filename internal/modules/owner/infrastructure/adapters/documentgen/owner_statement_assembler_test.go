package documentgen

import (
	"context"
	"testing"
	"time"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	ownerDomain "maagi/internal/modules/owner/domain"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Mock implementations for owner statement assembler tests

type mockOwnerStatementOwnerRepository struct {
	owners map[string]*ownerDomain.Owner
	err    error
}

func (m *mockOwnerStatementOwnerRepository) GetByID(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*ownerDomain.Owner, error) {
	if m.err != nil {
		return nil, m.err
	}
	if owner, ok := m.owners[ownerID.String()]; ok {
		return owner, nil
	}
	return nil, sharedDomain.ErrNotFound
}

// Unused methods - not implemented
func (m *mockOwnerStatementOwnerRepository) Create(ctx context.Context, owner *ownerDomain.Owner) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) LinkUserByEmail(ctx context.Context, tenantID, userID sharedDomain.ID, email string) (int, error) {
	return 0, nil
}
func (m *mockOwnerStatementOwnerRepository) GetByUserID(ctx context.Context, tenantID, userID sharedDomain.ID) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockOwnerStatementOwnerRepository) GetByEmail(ctx context.Context, tenantID sharedDomain.ID, email string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockOwnerStatementOwnerRepository) GetByPhone(ctx context.Context, tenantID sharedDomain.ID, phone string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockOwnerStatementOwnerRepository) GetByEmailOrOriginalEmail(ctx context.Context, tenantID sharedDomain.ID, email string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockOwnerStatementOwnerRepository) GetByOwnerCode(ctx context.Context, tenantID sharedDomain.ID, ownerCode string) (*ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockOwnerStatementOwnerRepository) OwnerCodeExists(ctx context.Context, tenantID sharedDomain.ID, ownerCode string) (bool, error) {
	return false, nil
}
func (m *mockOwnerStatementOwnerRepository) Update(ctx context.Context, owner *ownerDomain.Owner) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) Delete(ctx context.Context, tenantID, ownerID sharedDomain.ID) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) List(ctx context.Context, tenantID sharedDomain.ID, filters ownerDomain.OwnerFilters) (*ownerDomain.PaginatedOwners, error) {
	return nil, nil
}
func (m *mockOwnerStatementOwnerRepository) CreateBankAccount(ctx context.Context, bankAccount *ownerDomain.BankAccount) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) UpdateBankAccount(ctx context.Context, bankAccount *ownerDomain.BankAccount) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) DeleteBankAccount(ctx context.Context, tenantID, accountID sharedDomain.ID) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) GetBankAccounts(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]ownerDomain.BankAccount, error) {
	return nil, nil
}
func (m *mockOwnerStatementOwnerRepository) SetPrimaryBankAccount(ctx context.Context, tenantID, ownerID, accountID sharedDomain.ID) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) CreatePropertyOwnership(ctx context.Context, propertyOwner *ownerDomain.PropertyOwner) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) UpdatePropertyOwnership(ctx context.Context, propertyOwner *ownerDomain.PropertyOwner) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) DeletePropertyOwnership(ctx context.Context, tenantID, propertyOwnershipID sharedDomain.ID) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) GetPropertyOwnerships(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]ownerDomain.PropertyOwner, error) {
	return nil, nil
}
func (m *mockOwnerStatementOwnerRepository) GetOwnersByProperty(ctx context.Context, tenantID, propertyID sharedDomain.ID) ([]ownerDomain.Owner, error) {
	return nil, nil
}
func (m *mockOwnerStatementOwnerRepository) CreateInsurance(ctx context.Context, insurance *ownerDomain.Insurance) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) UpdateInsurance(ctx context.Context, insurance *ownerDomain.Insurance) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) DeleteInsurance(ctx context.Context, tenantID, insuranceID sharedDomain.ID) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) GetInsurances(ctx context.Context, tenantID, ownerID sharedDomain.ID) ([]ownerDomain.Insurance, error) {
	return nil, nil
}
func (m *mockOwnerStatementOwnerRepository) GetExpiringInsurances(ctx context.Context, tenantID sharedDomain.ID, days int) ([]ownerDomain.Insurance, error) {
	return nil, nil
}
func (m *mockOwnerStatementOwnerRepository) CreateDocument(ctx context.Context, document *ownerDomain.Document) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) UpdateDocument(ctx context.Context, document *ownerDomain.Document) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) DeleteDocument(ctx context.Context, tenantID, documentID sharedDomain.ID) error {
	return nil
}
func (m *mockOwnerStatementOwnerRepository) GetDocuments(ctx context.Context, tenantID, ownerID sharedDomain.ID, documentType string) ([]ownerDomain.Document, error) {
	return nil, nil
}
func (m *mockOwnerStatementOwnerRepository) GetExpiringDocuments(ctx context.Context, tenantID sharedDomain.ID, days int) ([]ownerDomain.Document, error) {
	return nil, nil
}

type mockOwnerStatementFinancialRepository struct {
	balances map[string]*ownerDomain.OwnerBalance
	expenses map[string][]ownerDomain.OwnerExpense
	err      error
}

func (m *mockOwnerStatementFinancialRepository) GetOwnerBalance(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*ownerDomain.OwnerBalance, error) {
	if m.err != nil {
		return nil, m.err
	}
	if balance, ok := m.balances[ownerID.String()]; ok {
		return balance, nil
	}
	return &ownerDomain.OwnerBalance{
		OwnerID:        ownerID,
		CurrentBalance: 0,
		Currency:       "XOF",
	}, nil
}

func (m *mockOwnerStatementFinancialRepository) GetExpensesByPeriod(ctx context.Context, tenantID, ownerID sharedDomain.ID, startDate, endDate time.Time) ([]ownerDomain.OwnerExpense, error) {
	if m.err != nil {
		return nil, m.err
	}
	if expenses, ok := m.expenses[ownerID.String()]; ok {
		return expenses, nil
	}
	return []ownerDomain.OwnerExpense{}, nil
}

// Unused methods - not implemented
func (m *mockOwnerStatementFinancialRepository) CreateStatement(ctx context.Context, statement *ownerDomain.OwnerStatement) error {
	return nil
}
func (m *mockOwnerStatementFinancialRepository) FindIssuedStatementForLeasePayment(ctx context.Context, tenantID, leaseID sharedDomain.ID, paidDate time.Time) (*sharedDomain.ID, error) {
	return nil, nil
}
func (m *mockOwnerStatementFinancialRepository) GetStatementByID(ctx context.Context, tenantID, statementID sharedDomain.ID) (*ownerDomain.OwnerStatement, error) {
	return nil, nil
}
func (m *mockOwnerStatementFinancialRepository) GetStatementsByOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID, filters ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
	return nil, nil
}
func (m *mockOwnerStatementFinancialRepository) GetStatementsByTenant(ctx context.Context, tenantID sharedDomain.ID, filters ownerDomain.StatementFilters) (*ownerDomain.PaginatedStatements, error) {
	return nil, nil
}
func (m *mockOwnerStatementFinancialRepository) UpdateStatement(ctx context.Context, statement *ownerDomain.OwnerStatement) error {
	return nil
}
func (m *mockOwnerStatementFinancialRepository) DeleteStatement(ctx context.Context, tenantID, ownerID, statementID sharedDomain.ID) error {
	return nil
}
func (m *mockOwnerStatementFinancialRepository) GetStatementsByPeriod(ctx context.Context, tenantID sharedDomain.ID, period ownerDomain.StatementPeriod) ([]ownerDomain.OwnerStatement, error) {
	return nil, nil
}
func (m *mockOwnerStatementFinancialRepository) CreateRentalIncome(ctx context.Context, income *ownerDomain.OwnerRentalIncome) error {
	return nil
}
func (m *mockOwnerStatementFinancialRepository) GetRentalIncomes(ctx context.Context, tenantID, statementID sharedDomain.ID) ([]ownerDomain.OwnerRentalIncome, error) {
	return nil, nil
}
func (m *mockOwnerStatementFinancialRepository) GetRentalIncomesByPeriod(ctx context.Context, tenantID, ownerID sharedDomain.ID, startDate, endDate time.Time) ([]ownerDomain.OwnerRentalIncome, error) {
	return nil, nil
}
func (m *mockOwnerStatementFinancialRepository) CreateExpense(ctx context.Context, expense *ownerDomain.OwnerExpense) error {
	return nil
}
func (m *mockOwnerStatementFinancialRepository) GetExpenses(ctx context.Context, tenantID, statementID sharedDomain.ID) ([]ownerDomain.OwnerExpense, error) {
	return nil, nil
}
func (m *mockOwnerStatementFinancialRepository) ApproveExpense(ctx context.Context, tenantID, expenseID, approvedBy sharedDomain.ID) error {
	return nil
}
func (m *mockOwnerStatementFinancialRepository) CreateAdjustment(ctx context.Context, adjustment *ownerDomain.OwnerAdjustment) error {
	return nil
}
func (m *mockOwnerStatementFinancialRepository) GetAdjustments(ctx context.Context, tenantID, statementID sharedDomain.ID) ([]ownerDomain.OwnerAdjustment, error) {
	return nil, nil
}
func (m *mockOwnerStatementFinancialRepository) GetAdjustmentsByPeriod(ctx context.Context, tenantID, ownerID sharedDomain.ID, startDate, endDate time.Time) ([]ownerDomain.OwnerAdjustment, error) {
	return nil, nil
}
func (m *mockOwnerStatementFinancialRepository) ApproveAdjustment(ctx context.Context, tenantID, adjustmentID, approvedBy sharedDomain.ID) error {
	return nil
}
func (m *mockOwnerStatementFinancialRepository) CreatePaymentSchedule(ctx context.Context, schedule *ownerDomain.PaymentSchedule) error {
	return nil
}
func (m *mockOwnerStatementFinancialRepository) GetPaymentSchedule(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*ownerDomain.PaymentSchedule, error) {
	return nil, nil
}
func (m *mockOwnerStatementFinancialRepository) UpdatePaymentSchedule(ctx context.Context, schedule *ownerDomain.PaymentSchedule) error {
	return nil
}
func (m *mockOwnerStatementFinancialRepository) GetSchedulesDueForExecution(ctx context.Context, tenantID sharedDomain.ID, executionDate time.Time) ([]ownerDomain.PaymentSchedule, error) {
	return nil, nil
}
func (m *mockOwnerStatementFinancialRepository) GetPendingStatements(ctx context.Context, tenantID sharedDomain.ID) ([]ownerDomain.OwnerStatement, error) {
	return nil, nil
}
func (m *mockOwnerStatementFinancialRepository) ProcessPaymentBatch(ctx context.Context, tenantID sharedDomain.ID, paymentBatch *ownerDomain.PaymentBatch) error {
	return nil
}
func (m *mockOwnerStatementFinancialRepository) UpdateStatementDocumentPath(ctx context.Context, statementID sharedDomain.ID, documentPath string) error {
	return nil
}

type mockOwnerStatementPropertyRepository struct {
	properties map[string][]*propertyDomain.Property
	err        error
}

func (m *mockOwnerStatementPropertyRepository) FindByOwner(ctx context.Context, ownerID sharedDomain.ID, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	if m.err != nil {
		return nil, 0, m.err
	}
	if properties, ok := m.properties[ownerID.String()]; ok {
		return properties, int64(len(properties)), nil
	}
	return []*propertyDomain.Property{}, 0, nil
}

// Unused methods - not implemented
func (m *mockOwnerStatementPropertyRepository) Save(ctx context.Context, property *propertyDomain.Property) error {
	return nil
}
func (m *mockOwnerStatementPropertyRepository) FindByID(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	return nil, nil
}
func (m *mockOwnerStatementPropertyRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return nil
}
func (m *mockOwnerStatementPropertyRepository) FindByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}
func (m *mockOwnerStatementPropertyRepository) FindByStatus(ctx context.Context, status propertyDomain.PropertyStatus, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}
func (m *mockOwnerStatementPropertyRepository) FindByType(ctx context.Context, propertyType propertyDomain.PropertyType, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}
func (m *mockOwnerStatementPropertyRepository) SearchProperties(ctx context.Context, criteria propertyDomain.PropertySearchCriteria) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}
func (m *mockOwnerStatementPropertyRepository) FindNearby(ctx context.Context, latitude, longitude float64, radiusKm int, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}
func (m *mockOwnerStatementPropertyRepository) FindByIDWithDetails(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	return nil, nil
}
func (m *mockOwnerStatementPropertyRepository) FindByIDWithImages(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	return nil, nil
}
func (m *mockOwnerStatementPropertyRepository) FindByIDWithDocuments(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error) {
	return nil, nil
}
func (m *mockOwnerStatementPropertyRepository) FindByPropertyCode(ctx context.Context, propertyCode string) (*propertyDomain.Property, error) {
	return nil, nil
}
func (m *mockOwnerStatementPropertyRepository) PropertyCodeExists(ctx context.Context, propertyCode string) (bool, error) {
	return false, nil
}
func (m *mockOwnerStatementPropertyRepository) FindByTenantPrefix(ctx context.Context, tenantPrefix string, tenantID sharedDomain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}
func (m *mockOwnerStatementPropertyRepository) GenerateUniquePropertyCode(ctx context.Context, tenantID, propertyID sharedDomain.ID) (string, error) {
	return "", nil
}
func (m *mockOwnerStatementPropertyRepository) ReservePropertyCode(ctx context.Context, propertyCode string, propertyID sharedDomain.ID) error {
	return nil
}
func (m *mockOwnerStatementPropertyRepository) CountByOwner(ctx context.Context, ownerID sharedDomain.ID, tenantID sharedDomain.ID) (int64, error) {
	return 0, nil
}
func (m *mockOwnerStatementPropertyRepository) CountByStatus(ctx context.Context, status propertyDomain.PropertyStatus, tenantID sharedDomain.ID) (int64, error) {
	return 0, nil
}
func (m *mockOwnerStatementPropertyRepository) GetPropertyValueStats(ctx context.Context, tenantID sharedDomain.ID) (propertyDomain.PropertyValueStats, error) {
	return propertyDomain.PropertyValueStats{}, nil
}
func (m *mockOwnerStatementPropertyRepository) GetPropertyCodeStats(ctx context.Context, tenantID sharedDomain.ID) (propertyDomain.PropertyCodeStats, error) {
	return propertyDomain.PropertyCodeStats{}, nil
}

type mockOwnerStatementLeaseRepository struct {
	leases map[string][]*rentalDomain.Lease
	err    error
}

func (m *mockOwnerStatementLeaseRepository) FindByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	if m.err != nil {
		return nil, m.err
	}
	if leases, ok := m.leases[propertyID.String()]; ok {
		return leases, nil
	}
	return []*rentalDomain.Lease{}, nil
}

// Unused methods - not implemented
func (m *mockOwnerStatementLeaseRepository) Create(ctx context.Context, lease *rentalDomain.Lease) error {
	return nil
}
func (m *mockOwnerStatementLeaseRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) Update(ctx context.Context, lease *rentalDomain.Lease) error {
	return nil
}
func (m *mockOwnerStatementLeaseRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return nil
}
func (m *mockOwnerStatementLeaseRepository) GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) FindByLeaseNumber(ctx context.Context, leaseNumber string, tenantID sharedDomain.ID) (*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) FindByUnit(ctx context.Context, unitID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) FindByTenant(ctx context.Context, tenantUserID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) FindByLandlord(ctx context.Context, landlordID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) FindByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) FindActiveLeases(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) FindExpiringLeases(ctx context.Context, withinDays int, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) FindRenewableLeases(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) FindByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) FindStartingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) FindEndingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) List(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) ListWithFilters(ctx context.Context, tenantID sharedDomain.ID, filters *rentalDomain.LeaseListFilters, offset, limit int) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) Count(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return 0, nil
}
func (m *mockOwnerStatementLeaseRepository) CountWithFilters(ctx context.Context, tenantID sharedDomain.ID, filters *rentalDomain.LeaseListFilters) (int64, error) {
	return 0, nil
}
func (m *mockOwnerStatementLeaseRepository) CountByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID sharedDomain.ID) (int64, error) {
	return 0, nil
}
func (m *mockOwnerStatementLeaseRepository) Search(ctx context.Context, criteria rentalDomain.LeaseSearchCriteria) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) UpdateLeaseParty(ctx context.Context, party *rentalDomain.LeaseParty) error {
	return nil
}
func (m *mockOwnerStatementLeaseRepository) FindActiveByRenterID(ctx context.Context, renterID, tenantID sharedDomain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockOwnerStatementLeaseRepository) GetLeaseStats(ctx context.Context, tenantID sharedDomain.ID) (*rentalDomain.LeaseStats, error) {
	return &rentalDomain.LeaseStats{}, nil
}

type mockOwnerStatementRenterProfileRepository struct {
	renters map[string]*rentalDomain.Renter
	err     error
}

func (m *mockOwnerStatementRenterProfileRepository) GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*rentalDomain.Renter, error) {
	if m.err != nil {
		return nil, m.err
	}
	if renter, ok := m.renters[id.String()]; ok {
		return renter, nil
	}
	return nil, sharedDomain.ErrNotFound
}

// Unused methods - not implemented
func (m *mockOwnerStatementRenterProfileRepository) Create(ctx context.Context, profile *rentalDomain.Renter) error {
	return nil
}
func (m *mockOwnerStatementRenterProfileRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockOwnerStatementRenterProfileRepository) Update(ctx context.Context, profile *rentalDomain.Renter) error {
	return nil
}
func (m *mockOwnerStatementRenterProfileRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return nil
}
func (m *mockOwnerStatementRenterProfileRepository) GetByUserID(ctx context.Context, userID, tenantID sharedDomain.ID) (*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockOwnerStatementRenterProfileRepository) GetByIDs(ctx context.Context, tenantID sharedDomain.ID, ids []sharedDomain.ID) (map[string]*rentalDomain.Renter, error) {
	if m.err != nil {
		return nil, m.err
	}
	out := make(map[string]*rentalDomain.Renter, len(ids))
	for _, id := range ids {
		if renter, ok := m.renters[id.String()]; ok {
			out[id.String()] = renter
		}
	}
	return out, nil
}
func (m *mockOwnerStatementRenterProfileRepository) FindByVerificationStatus(ctx context.Context, status rentalDomain.VerificationStatus, tenantID sharedDomain.ID) ([]*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockOwnerStatementRenterProfileRepository) FindPendingVerification(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockOwnerStatementRenterProfileRepository) FindVerified(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockOwnerStatementRenterProfileRepository) GetByRenterCode(ctx context.Context, renterCode string, tenantID sharedDomain.ID) (*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockOwnerStatementRenterProfileRepository) RenterCodeExists(ctx context.Context, tenantID sharedDomain.ID, renterCode string) (bool, error) {
	return false, nil
}
func (m *mockOwnerStatementRenterProfileRepository) GetByEmail(ctx context.Context, email string, tenantID sharedDomain.ID) (*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockOwnerStatementRenterProfileRepository) GetByPhone(ctx context.Context, phone string, tenantID sharedDomain.ID) (*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockOwnerStatementRenterProfileRepository) GetByInvitationToken(ctx context.Context, token string) (*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockOwnerStatementRenterProfileRepository) LookupInvitationTenant(ctx context.Context, token string) (sharedDomain.ID, sharedDomain.ID, error) {
	return sharedDomain.ID{}, sharedDomain.ID{}, nil
}
func (m *mockOwnerStatementRenterProfileRepository) FindByInvitationStatus(ctx context.Context, status string, tenantID sharedDomain.ID) ([]*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockOwnerStatementRenterProfileRepository) Search(ctx context.Context, criteria rentalDomain.RenterSearchCriteria) ([]*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockOwnerStatementRenterProfileRepository) List(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockOwnerStatementRenterProfileRepository) ListWithFilters(ctx context.Context, tenantID sharedDomain.ID, filters *rentalDomain.RenterListFilters, offset, limit int) ([]*rentalDomain.Renter, error) {
	return nil, nil
}
func (m *mockOwnerStatementRenterProfileRepository) Count(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return 0, nil
}
func (m *mockOwnerStatementRenterProfileRepository) CountWithFilters(ctx context.Context, tenantID sharedDomain.ID, filters *rentalDomain.RenterListFilters) (int64, error) {
	return 0, nil
}

type mockOwnerStatementRentPaymentRepository struct {
	payments map[string][]*rentalDomain.RentPayment
	err      error
}

func (m *mockOwnerStatementRentPaymentRepository) FindByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	if m.err != nil {
		return nil, m.err
	}
	if payments, ok := m.payments[leaseID.String()]; ok {
		return payments, nil
	}
	return []*rentalDomain.RentPayment{}, nil
}

// Unused methods - not implemented
func (m *mockOwnerStatementRentPaymentRepository) Create(ctx context.Context, payment *rentalDomain.RentPayment) error {
	return nil
}
func (m *mockOwnerStatementRentPaymentRepository) FindOldestUnpaidRecurring(ctx context.Context, leaseID sharedDomain.ID, currency string, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) FindRecurringByIndex(ctx context.Context, leaseID sharedDomain.ID, periodIndex int, currency string, statuses []rentalDomain.PaymentStatus, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) FindApplicationByReceiptID(ctx context.Context, leaseID sharedDomain.ID, receiptID string, tenantID sharedDomain.ID) ([]rentalDomain.ApplicationLocation, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) Update(ctx context.Context, payment *rentalDomain.RentPayment) error {
	return nil
}
func (m *mockOwnerStatementRentPaymentRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return nil
}
func (m *mockOwnerStatementRentPaymentRepository) GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) FindByLeaseAndStatus(ctx context.Context, leaseID sharedDomain.ID, status rentalDomain.PaymentStatus, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) FindOverduePayments(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) FindPendingPayments(ctx context.Context, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) FindPaymentsDueInRange(ctx context.Context, startDate, endDate time.Time, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) GetTotalCollected(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) (sharedDomain.Money, error) {
	return sharedDomain.Money{}, nil
}
func (m *mockOwnerStatementRentPaymentRepository) GetTotalOutstanding(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) (sharedDomain.Money, error) {
	return sharedDomain.Money{}, nil
}
func (m *mockOwnerStatementRentPaymentRepository) GetCollectionRate(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) (float64, error) {
	return 0, nil
}
func (m *mockOwnerStatementRentPaymentRepository) CreateMultiple(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	return nil
}
func (m *mockOwnerStatementRentPaymentRepository) UpdateMultiple(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	return nil
}
func (m *mockOwnerStatementRentPaymentRepository) List(ctx context.Context, tenantID sharedDomain.ID, offset, limit int) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) Count(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return 0, nil
}
func (m *mockOwnerStatementRentPaymentRepository) Search(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) SearchCount(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) (int64, error) {
	return 0, nil
}
func (m *mockOwnerStatementRentPaymentRepository) FindByLeaseAndDueDate(ctx context.Context, leaseID sharedDomain.ID, dueDate time.Time, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) FindOpeningBalanceByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockOwnerStatementRentPaymentRepository) FindFirstPaymentByLease(_ context.Context, _, _ sharedDomain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) UpdatePendingAmounts(ctx context.Context, leaseID, tenantID sharedDomain.ID, newAmount sharedDomain.Money) error {
	return nil
}
func (m *mockOwnerStatementRentPaymentRepository) GetLeasePaymentSummary(ctx context.Context, leaseID, tenantID sharedDomain.ID, from, to time.Time) (*rentalDomain.LeasePaymentSummary, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) FindByImportJobID(ctx context.Context, importJobID string, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockOwnerStatementRentPaymentRepository) FindByLedgerStatus(ctx context.Context, ledgerStatus string, tenantID sharedDomain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

type mockOwnerStatementLogger struct{}

func (m *mockOwnerStatementLogger) Info(msg string, fields ...sharedDomain.Field)         {}
func (m *mockOwnerStatementLogger) Warn(msg string, fields ...sharedDomain.Field)         {}
func (m *mockOwnerStatementLogger) Error(msg string, fields ...sharedDomain.Field)        {}
func (m *mockOwnerStatementLogger) Debug(msg string, fields ...sharedDomain.Field)        {}
func (m *mockOwnerStatementLogger) Fatal(msg string, fields ...sharedDomain.Field)        {}
func (m *mockOwnerStatementLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return m }

// Test cases

func TestOwnerStatementAssembler_SupportedEntityType(t *testing.T) {
	assembler := NewOwnerStatementAssembler(
		&mockOwnerStatementOwnerRepository{},
		&mockOwnerStatementFinancialRepository{},
		&mockOwnerStatementPropertyRepository{},
		&mockOwnerStatementLeaseRepository{},
		&mockOwnerStatementRenterProfileRepository{},
		&mockOwnerStatementRentPaymentRepository{},
		&mockOwnerStatementLogger{},
	)

	assert.Equal(t, "owner", assembler.SupportedEntityType())
}

func TestOwnerStatementAssembler_SupportedDocumentTypes(t *testing.T) {
	assembler := NewOwnerStatementAssembler(
		&mockOwnerStatementOwnerRepository{},
		&mockOwnerStatementFinancialRepository{},
		&mockOwnerStatementPropertyRepository{},
		&mockOwnerStatementLeaseRepository{},
		&mockOwnerStatementRenterProfileRepository{},
		&mockOwnerStatementRentPaymentRepository{},
		&mockOwnerStatementLogger{},
	)

	types := assembler.SupportedDocumentTypes()
	require.Len(t, types, 1)
	assert.Equal(t, domain.TypeStatement, types[0])
}

func TestOwnerStatementAssembler_AssembleData_HappyPath(t *testing.T) {
	// Setup test data
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()

	ownerCode := "PROP-0042"
	firstName := "Konan"
	lastName := "TCHIMOU"
	owner := &ownerDomain.Owner{
		ID:                     ownerID,
		TenantID:               tenantID,
		FirstName:              firstName,
		LastName:               lastName,
		Email:                  "tchimou@email.com",
		Phone:                  "07 88 55 12 34",
		OwnerCode:              &ownerCode,
		DefaultCommissionValue: 10.0,
	}

	property := &propertyDomain.Property{
		AggregateRoot:  sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:          "Villa Cocody",
		City:           "Abidjan",
		Neighborhood:   "Cocody",
		PropertyStatus: propertyDomain.PropertyStatusAvailable,
	}

	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID,
		RenterID:      &renterID,
		MonthlyRent:   sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		Status:        rentalDomain.LeaseStatusActive,
	}

	renterFirstName := "Fousseni"
	renterLastName := "DIABATE"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(renterID, tenantID, sharedDomain.NewID()),
		FirstName:     &renterFirstName,
		LastName:      &renterLastName,
	}

	// Payment within period
	dueDate := time.Date(2025, 10, 5, 0, 0, 0, 0, time.UTC)
	paidDate := time.Date(2025, 10, 6, 0, 0, 0, 0, time.UTC)
	payment := &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		DueDate:       dueDate,
		PaidDate:      &paidDate,
		Status:        rentalDomain.PaymentStatusPaid,
	}

	// Setup mocks
	ownerRepo := &mockOwnerStatementOwnerRepository{
		owners: map[string]*ownerDomain.Owner{
			ownerID.String(): owner,
		},
	}

	financialRepo := &mockOwnerStatementFinancialRepository{
		balances: map[string]*ownerDomain.OwnerBalance{
			ownerID.String(): {
				OwnerID:        ownerID,
				CurrentBalance: 0,
				Currency:       "XOF",
			},
		},
		expenses: map[string][]ownerDomain.OwnerExpense{},
	}

	propertyRepo := &mockOwnerStatementPropertyRepository{
		properties: map[string][]*propertyDomain.Property{
			ownerID.String(): {property},
		},
	}

	leaseRepo := &mockOwnerStatementLeaseRepository{
		leases: map[string][]*rentalDomain.Lease{
			propertyID.String(): {lease},
		},
	}

	renterRepo := &mockOwnerStatementRenterProfileRepository{
		renters: map[string]*rentalDomain.Renter{
			renterID.String(): renter,
		},
	}

	paymentRepo := &mockOwnerStatementRentPaymentRepository{
		payments: map[string][]*rentalDomain.RentPayment{
			leaseID.String(): {payment},
		},
	}

	assembler := NewOwnerStatementAssembler(
		ownerRepo,
		financialRepo,
		propertyRepo,
		leaseRepo,
		renterRepo,
		paymentRepo,
		&mockOwnerStatementLogger{},
	)

	// Execute
	ref := services.EntityRef{
		EntityType: "owner",
		EntityID:   ownerID,
	}
	options := map[string]interface{}{
		"period": "2025-10",
	}

	data, err := assembler.AssembleData(context.Background(), ref, tenantID, options)

	// Verify
	require.NoError(t, err)
	require.NotNil(t, data)

	// Check owner info
	ownerData := data["owner"].(map[string]interface{})
	assert.Equal(t, "Konan TCHIMOU", ownerData["name"])
	assert.Equal(t, "PROP-0042", ownerData["code"])
	assert.Equal(t, 1, ownerData["propertyCount"])

	// Check sites
	sites := data["sites"].([]map[string]interface{})
	assert.Len(t, sites, 1)
	assert.Equal(t, "Villa Cocody - Cocody", sites[0]["name"])

	// Check balance calculation
	assert.Equal(t, int64(150000), data["totalRentsCollected"])
	assert.Equal(t, int64(15000), data["totalCommission"]) // 10% of 150000
	assert.Equal(t, int64(135000), data["balanceToRemit"]) // 150000 - 15000
}

func TestOwnerStatementAssembler_AssembleData_MultiProperty(t *testing.T) {
	// Setup test data
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	property1ID := sharedDomain.NewID()
	property2ID := sharedDomain.NewID()

	ownerCode := "PROP-0042"
	firstName := "Konan"
	lastName := "TCHIMOU"
	owner := &ownerDomain.Owner{
		ID:                     ownerID,
		TenantID:               tenantID,
		FirstName:              firstName,
		LastName:               lastName,
		Email:                  "owner@test.com",
		Phone:                  "1234567890",
		OwnerCode:              &ownerCode,
		DefaultCommissionValue: 10.0,
	}

	property1 := &propertyDomain.Property{
		AggregateRoot:  sharedDomain.NewAggregateRoot(property1ID, tenantID, sharedDomain.NewID()),
		Title:          "Property 1",
		PropertyStatus: propertyDomain.PropertyStatusAvailable,
	}

	property2 := &propertyDomain.Property{
		AggregateRoot:  sharedDomain.NewAggregateRoot(property2ID, tenantID, sharedDomain.NewID()),
		Title:          "Property 2",
		PropertyStatus: propertyDomain.PropertyStatusAvailable,
	}

	// Each property needs at least one active lease. AssembleData applies the
	// "actively-managed" filter (P9 — see docs/proposals/agency/ledger/
	// three-account-tabs-navigation-proposal.md §4.9.1 and owner_statement_assembler.go's
	// skip-empty-tenants block) which drops any property with zero active/expired
	// leases from the statement, since a property with no rental engagement has
	// nothing to report on. Without these leases both properties would be
	// (correctly) excluded and this multi-property aggregation test would be
	// exercising nothing.
	lease1 := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID()),
		PropertyID:    property1ID,
		MonthlyRent:   sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		Status:        rentalDomain.LeaseStatusActive,
	}
	lease2 := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID()),
		PropertyID:    property2ID,
		MonthlyRent:   sharedDomain.Money{Amount: 120000, Currency: "XOF"},
		Status:        rentalDomain.LeaseStatusActive,
	}

	// Setup mocks
	ownerRepo := &mockOwnerStatementOwnerRepository{
		owners: map[string]*ownerDomain.Owner{
			ownerID.String(): owner,
		},
	}

	financialRepo := &mockOwnerStatementFinancialRepository{
		balances: map[string]*ownerDomain.OwnerBalance{
			ownerID.String(): {
				OwnerID:        ownerID,
				CurrentBalance: 0,
				Currency:       "XOF",
			},
		},
		expenses: map[string][]ownerDomain.OwnerExpense{},
	}

	propertyRepo := &mockOwnerStatementPropertyRepository{
		properties: map[string][]*propertyDomain.Property{
			ownerID.String(): {property1, property2},
		},
	}

	leaseRepo := &mockOwnerStatementLeaseRepository{
		leases: map[string][]*rentalDomain.Lease{
			property1ID.String(): {lease1},
			property2ID.String(): {lease2},
		},
	}

	renterRepo := &mockOwnerStatementRenterProfileRepository{
		renters: map[string]*rentalDomain.Renter{},
	}

	paymentRepo := &mockOwnerStatementRentPaymentRepository{
		payments: map[string][]*rentalDomain.RentPayment{},
	}

	assembler := NewOwnerStatementAssembler(
		ownerRepo,
		financialRepo,
		propertyRepo,
		leaseRepo,
		renterRepo,
		paymentRepo,
		&mockOwnerStatementLogger{},
	)

	// Execute
	ref := services.EntityRef{
		EntityType: "owner",
		EntityID:   ownerID,
	}
	options := map[string]interface{}{
		"period": "2025-10",
	}

	data, err := assembler.AssembleData(context.Background(), ref, tenantID, options)

	// Verify
	require.NoError(t, err)
	require.NotNil(t, data)

	// Check owner has 2 properties
	ownerData := data["owner"].(map[string]interface{})
	assert.Equal(t, 2, ownerData["propertyCount"])

	// Check 2 sites
	sites := data["sites"].([]map[string]interface{})
	assert.Len(t, sites, 2)
}

func TestOwnerStatementAssembler_AssembleData_WithExpenses(t *testing.T) {
	// Setup test data
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()

	ownerCode := "PROP-0042"
	firstName := "Konan"
	lastName := "TCHIMOU"
	owner := &ownerDomain.Owner{
		ID:                     ownerID,
		TenantID:               tenantID,
		FirstName:              firstName,
		LastName:               lastName,
		Email:                  "owner@test.com",
		Phone:                  "1234567890",
		OwnerCode:              &ownerCode,
		DefaultCommissionValue: 10.0,
	}

	expense := ownerDomain.OwnerExpense{
		Entity:      sharedDomain.Entity{CreatedAt: time.Date(2025, 10, 5, 0, 0, 0, 0, time.UTC)},
		Description: "Reparation plomberie",
		Amount:      sharedDomain.Money{Amount: 45000, Currency: "XOF"},
	}

	// Setup mocks
	ownerRepo := &mockOwnerStatementOwnerRepository{
		owners: map[string]*ownerDomain.Owner{
			ownerID.String(): owner,
		},
	}

	financialRepo := &mockOwnerStatementFinancialRepository{
		balances: map[string]*ownerDomain.OwnerBalance{
			ownerID.String(): {
				OwnerID:        ownerID,
				CurrentBalance: 0,
				Currency:       "XOF",
			},
		},
		expenses: map[string][]ownerDomain.OwnerExpense{
			ownerID.String(): {expense},
		},
	}

	propertyRepo := &mockOwnerStatementPropertyRepository{
		properties: map[string][]*propertyDomain.Property{},
	}

	leaseRepo := &mockOwnerStatementLeaseRepository{
		leases: map[string][]*rentalDomain.Lease{},
	}

	renterRepo := &mockOwnerStatementRenterProfileRepository{
		renters: map[string]*rentalDomain.Renter{},
	}

	paymentRepo := &mockOwnerStatementRentPaymentRepository{
		payments: map[string][]*rentalDomain.RentPayment{},
	}

	assembler := NewOwnerStatementAssembler(
		ownerRepo,
		financialRepo,
		propertyRepo,
		leaseRepo,
		renterRepo,
		paymentRepo,
		&mockOwnerStatementLogger{},
	)

	// Execute
	ref := services.EntityRef{
		EntityType: "owner",
		EntityID:   ownerID,
	}
	options := map[string]interface{}{
		"period": "2025-10",
	}

	data, err := assembler.AssembleData(context.Background(), ref, tenantID, options)

	// Verify
	require.NoError(t, err)
	require.NotNil(t, data)

	// Check expenses
	expenses := data["expenses"].([]map[string]interface{})
	assert.Len(t, expenses, 1)
	assert.Equal(t, "Reparation plomberie", expenses[0]["description"])
	assert.Equal(t, int64(45000), expenses[0]["amount"])
	assert.Equal(t, int64(45000), data["totalExpenses"])
}

func TestOwnerStatementAssembler_AssembleData_OwnerNotFound(t *testing.T) {
	// Setup mocks with empty data
	ownerRepo := &mockOwnerStatementOwnerRepository{
		owners: map[string]*ownerDomain.Owner{},
	}

	assembler := NewOwnerStatementAssembler(
		ownerRepo,
		&mockOwnerStatementFinancialRepository{},
		&mockOwnerStatementPropertyRepository{},
		&mockOwnerStatementLeaseRepository{},
		&mockOwnerStatementRenterProfileRepository{},
		&mockOwnerStatementRentPaymentRepository{},
		&mockOwnerStatementLogger{},
	)

	// Execute
	ref := services.EntityRef{
		EntityType: "owner",
		EntityID:   sharedDomain.NewID(),
	}
	options := map[string]interface{}{
		"period": "2025-10",
	}

	data, err := assembler.AssembleData(context.Background(), ref, sharedDomain.NewID(), options)

	// Verify
	require.Error(t, err)
	assert.Nil(t, data)
	assert.Contains(t, err.Error(), "failed to fetch owner")
}

func TestOwnerStatementAssembler_AssembleData_BalanceCalculation(t *testing.T) {
	// Setup test data
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()

	ownerCode := "PROP-0042"
	firstName := "Konan"
	lastName := "TCHIMOU"
	owner := &ownerDomain.Owner{
		ID:                     ownerID,
		TenantID:               tenantID,
		FirstName:              firstName,
		LastName:               lastName,
		Email:                  "owner@test.com",
		Phone:                  "1234567890",
		OwnerCode:              &ownerCode,
		DefaultCommissionValue: 10.0,
	}

	property := &propertyDomain.Property{
		AggregateRoot:  sharedDomain.NewAggregateRoot(propertyID, tenantID, sharedDomain.NewID()),
		Title:          "Test Property",
		PropertyStatus: propertyDomain.PropertyStatusAvailable,
	}

	lease := &rentalDomain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(leaseID, tenantID, sharedDomain.NewID()),
		PropertyID:    propertyID,
		RenterID:      &renterID,
		MonthlyRent:   sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		Status:        rentalDomain.LeaseStatusActive,
	}

	renterFirstName := "John"
	renterLastName := "Doe"
	renter := &rentalDomain.Renter{
		AggregateRoot: sharedDomain.NewAggregateRoot(renterID, tenantID, sharedDomain.NewID()),
		FirstName:     &renterFirstName,
		LastName:      &renterLastName,
	}

	dueDate := time.Date(2025, 10, 5, 0, 0, 0, 0, time.UTC)
	paidDate := time.Date(2025, 10, 6, 0, 0, 0, 0, time.UTC)
	payment := &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID()),
		LeaseID:       leaseID,
		AmountDue:     sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		AmountPaid:    sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		DueDate:       dueDate,
		PaidDate:      &paidDate,
		Status:        rentalDomain.PaymentStatusPaid,
	}

	expense := ownerDomain.OwnerExpense{
		Entity:      sharedDomain.Entity{CreatedAt: time.Date(2025, 10, 5, 0, 0, 0, 0, time.UTC)},
		Description: "Maintenance",
		Amount:      sharedDomain.Money{Amount: 100000, Currency: "XOF"},
	}

	// Setup mocks
	ownerRepo := &mockOwnerStatementOwnerRepository{
		owners: map[string]*ownerDomain.Owner{
			ownerID.String(): owner,
		},
	}

	financialRepo := &mockOwnerStatementFinancialRepository{
		balances: map[string]*ownerDomain.OwnerBalance{
			ownerID.String(): {
				OwnerID:        ownerID,
				CurrentBalance: 50000, // Previous balance
				Currency:       "XOF",
			},
		},
		expenses: map[string][]ownerDomain.OwnerExpense{
			ownerID.String(): {expense},
		},
	}

	propertyRepo := &mockOwnerStatementPropertyRepository{
		properties: map[string][]*propertyDomain.Property{
			ownerID.String(): {property},
		},
	}

	leaseRepo := &mockOwnerStatementLeaseRepository{
		leases: map[string][]*rentalDomain.Lease{
			propertyID.String(): {lease},
		},
	}

	renterRepo := &mockOwnerStatementRenterProfileRepository{
		renters: map[string]*rentalDomain.Renter{
			renterID.String(): renter,
		},
	}

	paymentRepo := &mockOwnerStatementRentPaymentRepository{
		payments: map[string][]*rentalDomain.RentPayment{
			leaseID.String(): {payment},
		},
	}

	assembler := NewOwnerStatementAssembler(
		ownerRepo,
		financialRepo,
		propertyRepo,
		leaseRepo,
		renterRepo,
		paymentRepo,
		&mockOwnerStatementLogger{},
	)

	// Execute
	ref := services.EntityRef{
		EntityType: "owner",
		EntityID:   ownerID,
	}
	options := map[string]interface{}{
		"period": "2025-10",
	}

	data, err := assembler.AssembleData(context.Background(), ref, tenantID, options)

	// Verify
	require.NoError(t, err)
	require.NotNil(t, data)

	// Verify balance calculation
	// Formula: previousBalance + totalRentsCollected + totalDeposits - totalExpenses - totalCommission
	// = 50000 + 500000 + 0 - 100000 - 50000 = 400000
	assert.Equal(t, int64(50000), data["previousBalance"])
	assert.Equal(t, int64(500000), data["totalRentsCollected"])
	assert.Equal(t, int64(0), data["totalDeposits"])
	assert.Equal(t, int64(100000), data["totalExpenses"])
	assert.Equal(t, int64(50000), data["totalCommission"]) // 10% of 500000
	assert.Equal(t, int64(400000), data["balanceToRemit"])
}
