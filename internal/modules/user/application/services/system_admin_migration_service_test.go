package services

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"

	tenantDomain "maagi/internal/modules/tenant/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// Mock repositories specific to this test file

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
	if tenant, ok := args.Get(0).(*tenantDomain.Tenant); ok {
		return tenant, args.Error(1)
	}
	// Handle TestTenant type
	if testTenant, ok := args.Get(0).(TestTenant); ok {
		return &tenantDomain.Tenant{
			AggregateRoot: domain.NewAggregateRoot(testTenant.ID, testTenant.ID, domain.NewID()),
			Name:          testTenant.Name,
		}, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockTenantRepository) FindByDomain(ctx context.Context, domainName string) (*tenantDomain.Tenant, error) {
	args := m.Called(ctx, domainName)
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

func (m *MockTenantRepository) ExistsByDomain(ctx context.Context, domainName string) (bool, error) {
	args := m.Called(ctx, domainName)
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
func (m *MockTenantRepository) GetOwnerStatementAttributionMode(ctx context.Context, tenantID domain.ID) (string, error) {
	return "clearance", nil
}

func (m *MockTenantRepository) UpdateOwnerStatementAttributionMode(ctx context.Context, tenantID domain.ID, mode string) error {
	return nil
}

func (m *MockTenantRepository) GetCountry(ctx context.Context, tenantID domain.ID) (string, error) {
	return "", nil
}

func (m *MockTenantRepository) GetPrimaryLanguage(ctx context.Context, tenantID domain.ID) (string, error) {
	return "", nil
}

func (m *MockTenantRepository) GetTenantCurrency(ctx context.Context, tenantID domain.ID) (string, error) {
	return "XOF", nil
}

func (m *MockTenantRepository) GetRegulatoryProfile(ctx context.Context, tenantID domain.ID) (string, error) {
	return "", nil
}

func (m *MockTenantRepository) GetRenterPaymentPolicy(ctx context.Context, tenantID domain.ID) (bool, bool, error) {
	return true, true, nil
}

func (m *MockTenantRepository) GetLeaseDefaults(ctx context.Context, tenantID domain.ID) (tenantDomain.LeaseDefaults, error) {
	return tenantDomain.LeaseDefaults{}, nil
}

func (m *MockTenantRepository) UpdateLeaseDefaults(ctx context.Context, tenantID domain.ID, defaults tenantDomain.LeaseDefaults) error {
	return nil
}

type MockCrossTenantAccessRepository struct {
	mock.Mock
}

func (m *MockCrossTenantAccessRepository) Create(ctx context.Context, access *userDomain.CrossTenantAccess) error {
	args := m.Called(ctx, access)
	return args.Error(0)
}

func (m *MockCrossTenantAccessRepository) Update(ctx context.Context, access *userDomain.CrossTenantAccess) error {
	args := m.Called(ctx, access)
	return args.Error(0)
}

func (m *MockCrossTenantAccessRepository) FindByID(ctx context.Context, id domain.ID) (*userDomain.CrossTenantAccess, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.CrossTenantAccess), args.Error(1)
}

func (m *MockCrossTenantAccessRepository) FindByUserAndTarget(ctx context.Context, userID domain.ID, targetTenantID domain.ID) (*userDomain.CrossTenantAccess, error) {
	args := m.Called(ctx, userID, targetTenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.CrossTenantAccess), args.Error(1)
}

func (m *MockCrossTenantAccessRepository) FindActiveByUser(ctx context.Context, userID domain.ID) ([]*userDomain.CrossTenantAccess, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]*userDomain.CrossTenantAccess), args.Error(1)
}

func (m *MockCrossTenantAccessRepository) FindByTargetTenant(ctx context.Context, targetTenantID domain.ID) ([]*userDomain.CrossTenantAccess, error) {
	args := m.Called(ctx, targetTenantID)
	return args.Get(0).([]*userDomain.CrossTenantAccess), args.Error(1)
}

func (m *MockCrossTenantAccessRepository) RevokeExpired(ctx context.Context) (int, error) {
	args := m.Called(ctx)
	return args.Int(0), args.Error(1)
}

func (m *MockCrossTenantAccessRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// Test tenant implementation
type TestTenant struct {
	ID     domain.ID
	Name   string
	Status string
}

func (t TestTenant) GetID() domain.ID        { return t.ID }
func (t TestTenant) GetName() string         { return t.Name }
func (t TestTenant) GetStatus() string       { return t.Status }
func (t TestTenant) GetCreatedAt() time.Time { return time.Now() }
func (t TestTenant) GetUpdatedAt() time.Time { return time.Now() }
