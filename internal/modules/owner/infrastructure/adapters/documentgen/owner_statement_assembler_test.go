package documentgen

import (
	"context"
	"fmt"
	"testing"
	"time"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	aggPkg "maagi/internal/modules/owner/application/services/aggregator"
	ownerDomain "maagi/internal/modules/owner/domain"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/i18n"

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
		&mockOwnerStatementLogger{},
	)

	types := assembler.SupportedDocumentTypes()
	require.Len(t, types, 1)
	assert.Equal(t, domain.TypeStatement, types[0])
}

// fakeStatementAggregator returns a fixed snapshot.
type fakeStatementAggregator struct {
	snap *aggPkg.OwnerStatementSnapshot
	err  error
}

func (f *fakeStatementAggregator) Aggregate(_ context.Context, _, _ sharedDomain.ID, _ aggPkg.Period, _ aggPkg.AggregateOptions) (*aggPkg.OwnerStatementSnapshot, error) {
	return f.snap, f.err
}

func newTestStatementAssembler() *OwnerStatementAssembler {
	return NewOwnerStatementAssembler(
		&mockOwnerStatementOwnerRepository{},
		&mockOwnerStatementFinancialRepository{},
		&mockOwnerStatementPropertyRepository{},
		&mockOwnerStatementLeaseRepository{},
		&mockOwnerStatementRenterProfileRepository{},
		&mockOwnerStatementLogger{},
	)
}

// The statement's sites and tenant rows are the aggregator's snapshot.
func TestOwnerStatementAssembler_AssembleData_ProjectsAggregatorSnapshot(t *testing.T) {
	a := newTestStatementAssembler()
	a.SetAggregator(&fakeStatementAggregator{snap: &aggPkg.OwnerStatementSnapshot{
		Currency: "XOF",
		Properties: []aggPkg.PropertySnapshot{{
			Name: "Villa Test - Cocody",
			Tenants: []aggPkg.TenantSnapshot{{
				Number: 1, Name: "Jane Tester", MonthlyRent: 400_000, RentDue: 400_000,
				AmountRecovered: 300_000, AgencyCommission: 30_000, UnpaidAmount: 100_000,
			}},
			TotalMonthlyRent: 400_000, TotalRentDue: 400_000, TotalRecovered: 300_000,
			TotalCommission: 30_000, TotalUnpaid: 100_000,
		}},
	}})

	data, err := a.AssembleData(context.Background(), services.EntityRef{EntityType: "owner", EntityID: sharedDomain.NewID()},
		sharedDomain.NewID(), map[string]interface{}{"period": "2026-04"})
	require.NoError(t, err)

	sites, ok := data["sites"].([]map[string]interface{})
	require.True(t, ok)
	require.Len(t, sites, 1)
	assert.Equal(t, "Villa Test - Cocody", sites[0]["name"])
	assert.Equal(t, int64(300_000), sites[0]["totalRecovered"])
	tenants := sites[0]["tenants"].([]map[string]interface{})
	require.Len(t, tenants, 1)
	assert.Equal(t, "Jane Tester", tenants[0]["name"])
	assert.Equal(t, int64(30_000), tenants[0]["agencyCommission"])
	// The period's bounds are handed over on their own, for templates that word the range in their language.
	assert.Equal(t, "01/04/2026", data["periodStart"])
	assert.Equal(t, "30/04/2026", data["periodEnd"])
	// No hard-coded city; the period range follows the document language (French by default).
	assert.NotContains(t, data, "city", "no agency details wired: no city, never a default one")
	assert.Equal(t, "01/04/2026 au 30/04/2026", data["period"])

	en, err := a.AssembleData(context.Background(), services.EntityRef{EntityType: "owner", EntityID: sharedDomain.NewID()},
		sharedDomain.NewID(), map[string]interface{}{"period": "2026-04", "language": "en"})
	require.NoError(t, err)
	assert.Equal(t, "01/04/2026 to 30/04/2026", en["period"])
}

// Owner-facing statements show the owner's contact details partially masked;
// the raw values never enter the assembled data.
func TestOwnerStatementAssembler_AssembleData_MasksOwnerContact(t *testing.T) {
	a := newTestStatementAssembler()
	a.SetAggregator(&fakeStatementAggregator{snap: &aggPkg.OwnerStatementSnapshot{
		Currency: "XOF",
		Owner: aggPkg.OwnerHeader{
			Name: "Owner", Code: "PROP-0007",
			Phone: "+225 07 08 62 66 31", Email: "christelle-flora.adjo@aglgroup.ci",
		},
	}})

	data, err := a.AssembleData(context.Background(), services.EntityRef{EntityType: "owner", EntityID: sharedDomain.NewID()},
		sharedDomain.NewID(), map[string]interface{}{"period": "2026-04"})
	require.NoError(t, err)

	owner := data["owner"].(map[string]interface{})
	assert.Equal(t, "+225 •• •• •• 66 31", owner["phone"])
	assert.Equal(t, "c•••@a•••.ci", owner["email"])
	assert.Equal(t, "PROP-0007", owner["code"])
	flat := fmt.Sprintf("%v", data)
	assert.NotContains(t, flat, "07 08 62")
	assert.NotContains(t, flat, "christelle")
	assert.NotContains(t, flat, "aglgroup")
}

// Without an aggregator the statement cannot be built.
func TestOwnerStatementAssembler_AssembleData_NoAggregator(t *testing.T) {
	_, err := newTestStatementAssembler().AssembleData(context.Background(),
		services.EntityRef{EntityType: "owner", EntityID: sharedDomain.NewID()},
		sharedDomain.NewID(), map[string]interface{}{"period": "2026-04"})
	require.Error(t, err)
}

// An aggregator error fails the statement.
func TestOwnerStatementAssembler_AssembleData_AggregatorError(t *testing.T) {
	a := newTestStatementAssembler()
	a.SetAggregator(&fakeStatementAggregator{err: assert.AnError})
	_, err := a.AssembleData(context.Background(), services.EntityRef{EntityType: "owner", EntityID: sharedDomain.NewID()},
		sharedDomain.NewID(), map[string]interface{}{"period": "2026-04"})
	require.ErrorIs(t, err, assert.AnError)
}

func TestLocalizeReserveLine_WordsTheLineInTheStatementLanguage(t *testing.T) {
	i18n.Init()
	set := aggPkg.ExpenseLine{Category: "tax_reserve", Purpose: "reserve_held", Amount: 50_000, Description: "Set aside for property tax (plan v3)"}
	item := map[string]interface{}{"description": set.Description}
	localizeReserveLine("fr", set, item)
	if item["description"] != "Mis de côté pour l'impôt foncier (plan v3)" {
		t.Fatalf("fr set-aside: %v", item["description"])
	}
	localizeReserveLine("en", set, item)
	if item["description"] != "Set aside for property tax (plan v3)" {
		t.Fatalf("en set-aside: %v", item["description"])
	}

	released := aggPkg.ExpenseLine{Category: "tax_reserve", Purpose: "reserve_held", Amount: -20_000, Description: "Tax reserve released (plan v3)"}
	item = map[string]interface{}{"description": released.Description}
	localizeReserveLine("fr", released, item)
	if item["description"] != "Réserve d'impôt libérée (plan v3)" {
		t.Fatalf("fr release: %v", item["description"])
	}

	other := aggPkg.ExpenseLine{Category: "repairs", Purpose: "owner_cost", Description: "Plumber (plan v3)"}
	item = map[string]interface{}{"description": other.Description}
	localizeReserveLine("fr", other, item)
	if item["description"] != "Plumber (plan v3)" {
		t.Fatalf("other lines are left alone: %v", item["description"])
	}
}

type fakeAgencyDetails struct{ city string }

func (f fakeAgencyDetails) AgencyDocumentDetails(context.Context, sharedDomain.ID, string) (*services.AgencyDocumentDetails, error) {
	return &services.AgencyDocumentDetails{City: f.city}, nil
}

// The statement carries the agency's city when it is known, and none otherwise.
func TestOwnerStatementAssembler_AssembleData_AgencyCity(t *testing.T) {
	for city, want := range map[string]bool{"Bouaké": true, "": false} {
		a := newTestStatementAssembler()
		a.SetAggregator(&fakeStatementAggregator{snap: &aggPkg.OwnerStatementSnapshot{Currency: "XOF"}})
		a.SetAgencyDetails(fakeAgencyDetails{city: city})
		data, err := a.AssembleData(context.Background(), services.EntityRef{EntityType: "owner", EntityID: sharedDomain.NewID()},
			sharedDomain.NewID(), map[string]interface{}{"period": "2026-04"})
		require.NoError(t, err)
		if want {
			assert.Equal(t, city, data["city"])
		} else {
			assert.NotContains(t, data, "city")
		}
	}
}
