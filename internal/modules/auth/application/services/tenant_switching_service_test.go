package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	authInterfaces "maagi/internal/modules/auth/application/interfaces"
	tenantDomain "maagi/internal/modules/tenant/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Mock: userDomain.UserRepository (full interface)
// ---------------------------------------------------------------------------

type MockUserDomainRepository struct {
	mock.Mock
}

func (m *MockUserDomainRepository) FindByID(ctx context.Context, id domain.ID) (*userDomain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

func (m *MockUserDomainRepository) FindByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error) {
	args := m.Called(ctx, email, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

func (m *MockUserDomainRepository) FindByEmailGlobal(ctx context.Context, email domain.Email) (*userDomain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userDomain.User), args.Error(1)
}

func (m *MockUserDomainRepository) FindAllByEmail(ctx context.Context, email domain.Email) ([]*userDomain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserDomainRepository) FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.User, error) {
	args := m.Called(ctx, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserDomainRepository) Create(ctx context.Context, user *userDomain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserDomainRepository) Update(ctx context.Context, user *userDomain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserDomainRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserDomainRepository) List(ctx context.Context, limit, offset int) ([]*userDomain.User, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserDomainRepository) Count(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUserDomainRepository) CountAgencyStaff(ctx context.Context, tenantID domain.ID) (int64, error) {
	return 0, nil
}

func (m *MockUserDomainRepository) FindActiveUsersByRole(ctx context.Context, roleSlug string) ([]*userDomain.User, error) {
	args := m.Called(ctx, roleSlug)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserDomainRepository) FindByIDs(ctx context.Context, ids []domain.ID) ([]*userDomain.User, error) {
	args := m.Called(ctx, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.User), args.Error(1)
}

func (m *MockUserDomainRepository) UpdateLastLoginAt(ctx context.Context, userID domain.ID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

// ---------------------------------------------------------------------------
// Mock: tenantDomain.TenantRepository (full interface)
// ---------------------------------------------------------------------------

type MockFullTenantRepository struct {
	mock.Mock
}

func (m *MockFullTenantRepository) FindByID(ctx context.Context, id domain.ID) (*tenantDomain.Tenant, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*tenantDomain.Tenant), args.Error(1)
}

func (m *MockFullTenantRepository) Create(ctx context.Context, tenant *tenantDomain.Tenant) error {
	args := m.Called(ctx, tenant)
	return args.Error(0)
}

func (m *MockFullTenantRepository) Update(ctx context.Context, tenant *tenantDomain.Tenant) error {
	args := m.Called(ctx, tenant)
	return args.Error(0)
}

func (m *MockFullTenantRepository) FindByDomain(ctx context.Context, d string) (*tenantDomain.Tenant, error) {
	args := m.Called(ctx, d)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*tenantDomain.Tenant), args.Error(1)
}

func (m *MockFullTenantRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockFullTenantRepository) FindAll(ctx context.Context, limit, offset int) ([]*tenantDomain.Tenant, int64, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*tenantDomain.Tenant), args.Get(1).(int64), args.Error(2)
}

func (m *MockFullTenantRepository) FindByStatus(ctx context.Context, status tenantDomain.TenantStatus, limit, offset int) ([]*tenantDomain.Tenant, int64, error) {
	args := m.Called(ctx, status, limit, offset)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*tenantDomain.Tenant), args.Get(1).(int64), args.Error(2)
}

func (m *MockFullTenantRepository) FindActive(ctx context.Context) ([]*tenantDomain.Tenant, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*tenantDomain.Tenant), args.Error(1)
}

func (m *MockFullTenantRepository) FindByOnboardingStage(ctx context.Context, stage tenantDomain.OnboardingStage) ([]*tenantDomain.Tenant, error) {
	args := m.Called(ctx, stage)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*tenantDomain.Tenant), args.Error(1)
}

func (m *MockFullTenantRepository) SearchTenants(ctx context.Context, query string, limit, offset int) ([]*tenantDomain.Tenant, int64, error) {
	args := m.Called(ctx, query, limit, offset)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*tenantDomain.Tenant), args.Get(1).(int64), args.Error(2)
}

func (m *MockFullTenantRepository) ExistsByDomain(ctx context.Context, d string) (bool, error) {
	args := m.Called(ctx, d)
	return args.Bool(0), args.Error(1)
}

func (m *MockFullTenantRepository) ExistsByDomainExcludingID(ctx context.Context, domainName string, excludeID domain.ID) (bool, error) {
	args := m.Called(ctx, domainName, excludeID)
	return args.Bool(0), args.Error(1)
}

func (m *MockFullTenantRepository) CountByStatus(ctx context.Context, status tenantDomain.TenantStatus) (int64, error) {
	args := m.Called(ctx, status)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockFullTenantRepository) CountTotal(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}
func (m *MockFullTenantRepository) GetOwnerStatementAttributionMode(ctx context.Context, tenantID domain.ID) (string, error) {
	return "clearance", nil
}

func (m *MockFullTenantRepository) UpdateOwnerStatementAttributionMode(ctx context.Context, tenantID domain.ID, mode string) error {
	return nil
}

func (m *MockFullTenantRepository) GetCountry(ctx context.Context, tenantID domain.ID) (string, error) {
	return "", nil
}

func (m *MockFullTenantRepository) GetPrimaryLanguage(ctx context.Context, tenantID domain.ID) (string, error) {
	return "", nil
}

func (m *MockFullTenantRepository) GetTenantCurrency(ctx context.Context, tenantID domain.ID) (string, error) {
	return "XOF", nil
}

func (m *MockFullTenantRepository) GetRegulatoryProfile(ctx context.Context, tenantID domain.ID) (string, error) {
	return "", nil
}

func (m *MockFullTenantRepository) GetRenterPaymentPolicy(ctx context.Context, tenantID domain.ID) (bool, bool, error) {
	return true, true, nil
}

func (m *MockFullTenantRepository) GetLeaseDefaults(ctx context.Context, tenantID domain.ID) (tenantDomain.LeaseDefaults, error) {
	return tenantDomain.LeaseDefaults{}, nil
}

func (m *MockFullTenantRepository) UpdateLeaseDefaults(ctx context.Context, tenantID domain.ID, defaults tenantDomain.LeaseDefaults) error {
	return nil
}

// ---------------------------------------------------------------------------
// Mock: userDomain.CrossTenantAccessRepository
// ---------------------------------------------------------------------------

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
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*userDomain.CrossTenantAccess), args.Error(1)
}

func (m *MockCrossTenantAccessRepository) FindByTargetTenant(ctx context.Context, targetTenantID domain.ID) ([]*userDomain.CrossTenantAccess, error) {
	args := m.Called(ctx, targetTenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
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

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// newTestTenant builds a minimal Tenant suitable for use in unit tests.
func newTestTenant(id domain.ID, name string) *tenantDomain.Tenant {
	t := &tenantDomain.Tenant{
		Name:       name,
		AgencyType: tenantDomain.AgencyTypeIndependent,
		Status:     tenantDomain.TenantStatusActive,
	}
	t.AggregateRoot = domain.NewAggregateRoot(id, id, domain.NewID())
	return t
}

// newTestUserInTenant creates a basic active user belonging to the given tenant.
func newTestUserInTenant(t *testing.T, email, firstName, lastName string, tenantID domain.ID) *userDomain.User {
	t.Helper()
	e, err := domain.NewEmail(email)
	if err != nil {
		t.Fatalf("failed to create email: %v", err)
	}
	u, err := userDomain.NewUser(e, "password123", firstName, lastName, tenantID)
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	return u
}

// ---------------------------------------------------------------------------
// Test Suite
// ---------------------------------------------------------------------------

type TenantSwitchingServiceTestSuite struct {
	suite.Suite
	ctx                   context.Context
	service               *TenantSwitchingService
	mockUserDomainRepo    *MockUserDomainRepository
	mockFullTenantRepo    *MockFullTenantRepository
	mockCrossTenantRepo   *MockCrossTenantAccessRepository
	mockAuthUserRepo      *MockUserRepository // implements interfaces.AuthUserRepository
	mockLogger            *MockLogger

	// Common IDs used across tests
	agencyTenantID1 domain.ID
	agencyTenantID2 domain.ID
}

func (suite *TenantSwitchingServiceTestSuite) SetupTest() {
	suite.ctx = context.Background()
	suite.mockUserDomainRepo = new(MockUserDomainRepository)
	suite.mockFullTenantRepo = new(MockFullTenantRepository)
	suite.mockCrossTenantRepo = new(MockCrossTenantAccessRepository)
	suite.mockAuthUserRepo = new(MockUserRepository)
	suite.mockLogger = new(MockLogger)

	suite.agencyTenantID1 = domain.NewID()
	suite.agencyTenantID2 = domain.NewID()

	suite.service = NewTenantSwitchingService(
		suite.mockUserDomainRepo,
		suite.mockFullTenantRepo,
		suite.mockCrossTenantRepo,
		"test-jwt-secret",
		15*time.Minute,
		suite.mockLogger,
		WithAuthUserRepo(suite.mockAuthUserRepo),
	)
}

func (suite *TenantSwitchingServiceTestSuite) TearDownTest() {
	suite.mockUserDomainRepo.AssertExpectations(suite.T())
	suite.mockFullTenantRepo.AssertExpectations(suite.T())
	suite.mockCrossTenantRepo.AssertExpectations(suite.T())
	suite.mockAuthUserRepo.AssertExpectations(suite.T())
	// Logger calls are optional and not asserted
}

// ---------------------------------------------------------------------------
// SwitchTenant — multi-tenant user
// ---------------------------------------------------------------------------

// TestSwitchTenant_MultiTenantUser_Success verifies that a regular user whose
// email is registered in two tenants can switch to the second tenant.
func (suite *TenantSwitchingServiceTestSuite) TestSwitchTenant_MultiTenantUser_Success() {
	tenantID1 := suite.agencyTenantID1
	tenantID2 := suite.agencyTenantID2

	// User record as it exists in tenant 1 (their primary tenant)
	userInTenant1 := newTestUserInTenant(suite.T(), "shared@example.com", "Shared", "User", tenantID1)
	// Matching user record that lives in tenant 2
	userInTenant2 := newTestUserInTenant(suite.T(), "shared@example.com", "Shared", "User", tenantID2)

	tenant2 := newTestTenant(tenantID2, "Second Agency")

	req := SwitchTenantRequest{TargetTenantID: tenantID2.String()}

	// The service first loads the requesting user from the domain repo
	suite.mockUserDomainRepo.On("FindByID", suite.ctx, userInTenant1.GetID()).Return(userInTenant1, nil)
	// Then looks up all accounts sharing the email via the auth user repo
	suite.mockAuthUserRepo.On("FindAllByEmail", suite.ctx, userInTenant1.Email).
		Return([]*userDomain.User{userInTenant1, userInTenant2}, nil)
	// Fetches the target tenant for the JWT payload
	suite.mockFullTenantRepo.On("FindByID", suite.ctx, tenantID2).Return(tenant2, nil)
	// Fetches cross-tenant access grants for the enhanced JWT (returns empty for a non-system user)
	suite.mockCrossTenantRepo.On("FindActiveByUser", suite.ctx, userInTenant2.GetID()).
		Return([]*userDomain.CrossTenantAccess{}, nil)

	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

	resp, err := suite.service.SwitchTenant(suite.ctx, userInTenant1.GetID(), req)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), resp)
	assert.Equal(suite.T(), tenantID2.String(), resp.CurrentTenantID)
	assert.Equal(suite.T(), "Second Agency", resp.TenantName)
	assert.NotEmpty(suite.T(), resp.AccessToken)
}

// TestSwitchTenant_MultiTenantUser_UnauthorizedTenant verifies that a regular
// user cannot switch to a tenant where they have no registered account.
func (suite *TenantSwitchingServiceTestSuite) TestSwitchTenant_MultiTenantUser_UnauthorizedTenant() {
	tenantID1 := suite.agencyTenantID1
	unrelatedTenantID := domain.NewID()

	userInTenant1 := newTestUserInTenant(suite.T(), "shared@example.com", "Shared", "User", tenantID1)
	// Only one account exists for this email — no record in unrelatedTenantID
	otherUser := newTestUserInTenant(suite.T(), "shared@example.com", "Shared", "User", suite.agencyTenantID2)

	req := SwitchTenantRequest{TargetTenantID: unrelatedTenantID.String()}

	suite.mockUserDomainRepo.On("FindByID", suite.ctx, userInTenant1.GetID()).Return(userInTenant1, nil)
	// Returns two accounts, but neither belongs to unrelatedTenantID
	suite.mockAuthUserRepo.On("FindAllByEmail", suite.ctx, userInTenant1.Email).
		Return([]*userDomain.User{userInTenant1, otherUser}, nil)

	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

	resp, err := suite.service.SwitchTenant(suite.ctx, userInTenant1.GetID(), req)

	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), resp)
	assert.Contains(suite.T(), err.Error(), "do not have an account")
}

// ---------------------------------------------------------------------------
// GetAvailableTenants
// ---------------------------------------------------------------------------

// TestGetAvailableTenants_MultiTenantUser verifies that a user registered in
// two tenants sees both in the available tenants list.
func (suite *TenantSwitchingServiceTestSuite) TestGetAvailableTenants_MultiTenantUser() {
	tenantID1 := suite.agencyTenantID1
	tenantID2 := suite.agencyTenantID2

	userInTenant1 := newTestUserInTenant(suite.T(), "multi@example.com", "Multi", "User", tenantID1)
	userInTenant2 := newTestUserInTenant(suite.T(), "multi@example.com", "Multi", "User", tenantID2)

	tenant1 := newTestTenant(tenantID1, "First Agency")
	tenant2 := newTestTenant(tenantID2, "Second Agency")

	// Load the requesting user
	suite.mockUserDomainRepo.On("FindByID", suite.ctx, userInTenant1.GetID()).Return(userInTenant1, nil)
	// Primary tenant lookup
	suite.mockFullTenantRepo.On("FindByID", suite.ctx, tenantID1).Return(tenant1, nil)
	// All accounts for the email
	suite.mockAuthUserRepo.On("FindAllByEmail", suite.ctx, userInTenant1.Email).
		Return([]*userDomain.User{userInTenant1, userInTenant2}, nil)
	// Tenant lookup for the second account
	suite.mockFullTenantRepo.On("FindByID", suite.ctx, tenantID2).Return(tenant2, nil)

	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

	result, err := suite.service.GetAvailableTenants(suite.ctx, userInTenant1.GetID())

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.Tenants, 2)
	assert.Equal(suite.T(), tenantID1.String(), result.PrimaryTenantID)
	assert.False(suite.T(), result.IsSystemUser)

	// Verify both tenants are present in the response
	tenantIDs := make([]string, 0, len(result.Tenants))
	for _, ts := range result.Tenants {
		tenantIDs = append(tenantIDs, ts.TenantID)
	}
	assert.Contains(suite.T(), tenantIDs, tenantID1.String())
	assert.Contains(suite.T(), tenantIDs, tenantID2.String())

	// Primary tenant should be flagged accordingly
	for _, ts := range result.Tenants {
		if ts.TenantID == tenantID1.String() {
			assert.True(suite.T(), ts.IsPrimary)
		} else {
			assert.False(suite.T(), ts.IsPrimary)
		}
	}
}

// TestGetAvailableTenants_SingleTenantUser verifies that a user registered in
// only one tenant sees only that tenant in the available tenants list.
func (suite *TenantSwitchingServiceTestSuite) TestGetAvailableTenants_SingleTenantUser() {
	tenantID1 := suite.agencyTenantID1

	singleUser := newTestUserInTenant(suite.T(), "single@example.com", "Single", "User", tenantID1)
	tenant1 := newTestTenant(tenantID1, "Only Agency")

	suite.mockUserDomainRepo.On("FindByID", suite.ctx, singleUser.GetID()).Return(singleUser, nil)
	suite.mockFullTenantRepo.On("FindByID", suite.ctx, tenantID1).Return(tenant1, nil)
	// FindAllByEmail returns only one account — no second tenant available
	suite.mockAuthUserRepo.On("FindAllByEmail", suite.ctx, singleUser.Email).
		Return([]*userDomain.User{singleUser}, nil)

	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

	result, err := suite.service.GetAvailableTenants(suite.ctx, singleUser.GetID())

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.Tenants, 1)
	assert.Equal(suite.T(), tenantID1.String(), result.PrimaryTenantID)
	assert.False(suite.T(), result.IsSystemUser)
	assert.Equal(suite.T(), tenantID1.String(), result.Tenants[0].TenantID)
	assert.True(suite.T(), result.Tenants[0].IsPrimary)
}

// TestSwitchTenant_SwitchToPrimaryTenant verifies that a user can always
// switch back to their primary (home) tenant.
func (suite *TenantSwitchingServiceTestSuite) TestSwitchTenant_SwitchToPrimaryTenant() {
	tenantID1 := suite.agencyTenantID1

	user := newTestUserInTenant(suite.T(), "user@example.com", "Some", "User", tenantID1)
	tenant1 := newTestTenant(tenantID1, "Home Agency")

	req := SwitchTenantRequest{TargetTenantID: tenantID1.String()}

	suite.mockUserDomainRepo.On("FindByID", suite.ctx, user.GetID()).Return(user, nil)
	suite.mockFullTenantRepo.On("FindByID", suite.ctx, tenantID1).Return(tenant1, nil)
	// Cross-tenant access grants for JWT generation
	suite.mockCrossTenantRepo.On("FindActiveByUser", suite.ctx, user.GetID()).
		Return([]*userDomain.CrossTenantAccess{}, nil)

	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

	resp, err := suite.service.SwitchTenant(suite.ctx, user.GetID(), req)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), resp)
	assert.Equal(suite.T(), tenantID1.String(), resp.CurrentTenantID)
	assert.Equal(suite.T(), "Home Agency", resp.TenantName)
	assert.NotEmpty(suite.T(), resp.AccessToken)
}

// TestSwitchTenant_InvalidTargetTenantID verifies that a malformed tenant ID
// in the request is rejected immediately with a parse error.
func (suite *TenantSwitchingServiceTestSuite) TestSwitchTenant_InvalidTargetTenantID() {
	userID := domain.NewID()

	req := SwitchTenantRequest{TargetTenantID: "not-a-valid-uuid"}

	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()

	resp, err := suite.service.SwitchTenant(suite.ctx, userID, req)

	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), resp)
	assert.Contains(suite.T(), err.Error(), "invalid target tenant ID")
}

// TestSwitchTenant_UserNotFound verifies that an error is returned when the
// requesting user cannot be found in the repository.
func (suite *TenantSwitchingServiceTestSuite) TestSwitchTenant_UserNotFound() {
	userID := domain.NewID()
	targetTenantID := domain.NewID()

	req := SwitchTenantRequest{TargetTenantID: targetTenantID.String()}

	suite.mockUserDomainRepo.On("FindByID", suite.ctx, userID).
		Return(nil, domain.NewDomainError("not_found", "user not found"))

	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()

	resp, err := suite.service.SwitchTenant(suite.ctx, userID, req)

	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), resp)
	assert.Contains(suite.T(), err.Error(), "failed to find user")
}

func TestTenantSwitchingServiceTestSuite(t *testing.T) {
	suite.Run(t, new(TenantSwitchingServiceTestSuite))
}

// ---------------------------------------------------------------------------
// Fake: interfaces.TenantSwitchReader (in-package stub)
// ---------------------------------------------------------------------------

// fakeTenantSwitchReader stubs the RLS-bypassing SECURITY DEFINER lookups so the
// service logic can be driven without a DB. The reader's SQL is covered by the
// sqlmock-backed test in the infrastructure/repositories package. (The service
// package can't import repositories — that package imports the service package,
// so an in-package test importing it would create a cycle.)
type fakeTenantSwitchReader struct {
	tenants     map[string]*authInterfaces.TenantSwitchTenantInfo         // tenantID -> info
	userTenants map[string][]authInterfaces.TenantSwitchUserTenant        // email -> rows
	memberships map[string][]authInterfaces.TenantSwitchMembership        // email -> rows
	authContext map[string][]authInterfaces.TenantSwitchAuthContextRow    // userID -> rows
	rolePerms   map[string][]authInterfaces.TenantSwitchRolePermissionRow // roleID -> rows
}

func (f *fakeTenantSwitchReader) LookupTenantByID(_ context.Context, id domain.ID) (*authInterfaces.TenantSwitchTenantInfo, error) {
	return f.tenants[id.String()], nil
}

func (f *fakeTenantSwitchReader) FindUserTenantIDsByEmail(_ context.Context, email string) ([]authInterfaces.TenantSwitchUserTenant, error) {
	return f.userTenants[email], nil
}

func (f *fakeTenantSwitchReader) FindUserMembershipsByEmail(_ context.Context, email string) ([]authInterfaces.TenantSwitchMembership, error) {
	return f.memberships[email], nil
}

func (f *fakeTenantSwitchReader) FindUserAuthContext(_ context.Context, userID domain.ID) ([]authInterfaces.TenantSwitchAuthContextRow, error) {
	return f.authContext[userID.String()], nil
}

func (f *fakeTenantSwitchReader) LookupRoleWithPermissions(_ context.Context, roleID domain.ID) ([]authInterfaces.TenantSwitchRolePermissionRow, error) {
	return f.rolePerms[roleID.String()], nil
}

// ---------------------------------------------------------------------------
// 3d.1 — GetAvailableTenants: membership discovery
// ---------------------------------------------------------------------------

// TestGetAvailableTenants_IncludesMembershipTenants verifies that a user who has
// one user record (tenantA) and one active membership in tenantB (no duplicate
// user record) sees both tenants in the switcher.
func TestGetAvailableTenants_IncludesMembershipTenants(t *testing.T) {
	ctx := context.Background()

	tenantAID := domain.NewID()
	tenantBID := domain.NewID()
	userA := newTestUserInTenantPlain("member@example.com", "Mem", "Ber", tenantAID)
	tenantA := newTestTenant(tenantAID, "Agency A")
	tenantB := newTestTenant(tenantBID, "Agency B")

	// Reader: one user record (tenantA), one membership (tenantB), both active.
	reader := &fakeTenantSwitchReader{
		userTenants: map[string][]authInterfaces.TenantSwitchUserTenant{
			"member@example.com": {{UserID: userA.GetID(), TenantID: tenantAID, Status: "active"}},
		},
		memberships: map[string][]authInterfaces.TenantSwitchMembership{
			"member@example.com": {{UserID: userA.GetID(), TenantID: tenantBID, Status: "active"}},
		},
		tenants: map[string]*authInterfaces.TenantSwitchTenantInfo{
			tenantAID.String(): {ID: tenantAID, Name: "Agency A", AgencyType: "independent", Status: "active"},
			tenantBID.String(): {ID: tenantBID, Name: "Agency B", AgencyType: "independent", Status: "active"},
		},
	}

	// Mocks
	mockUserDomainRepo := new(MockUserDomainRepository)
	mockTenantRepo := new(MockFullTenantRepository)
	mockCTARepo := new(MockCrossTenantAccessRepository)
	mockLogger := new(MockLogger)

	mockUserDomainRepo.On("FindByID", ctx, userA.GetID()).Return(userA, nil)
	// lookupTenantByID falls through to tenantRepo when db returns empty name; here
	// the mock will never be called because sqlmock provides the rows.
	_ = tenantA
	_ = tenantB

	mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

	svc := NewTenantSwitchingService(
		mockUserDomainRepo,
		mockTenantRepo,
		mockCTARepo,
		"test-secret",
		15*time.Minute,
		mockLogger,
		WithTenantSwitchReader(reader),
	)

	result, err := svc.GetAvailableTenants(ctx, userA.GetID())

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, tenantAID.String(), result.PrimaryTenantID)
	assert.False(t, result.IsSystemUser)
	assert.Len(t, result.Tenants, 2, "both primary and membership tenant should appear")

	tenantIDs := make([]string, 0, 2)
	for _, ts := range result.Tenants {
		tenantIDs = append(tenantIDs, ts.TenantID)
	}
	assert.Contains(t, tenantIDs, tenantAID.String())
	assert.Contains(t, tenantIDs, tenantBID.String())

	mockUserDomainRepo.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// 3d.2 — SwitchTenant: membership-based path
// ---------------------------------------------------------------------------

// TestSwitchTenant_MembershipBasedSwitch verifies that a user can switch to a
// tenant where they have an active membership but no duplicate user record.
// The service must use the primary user and set CurrentTenantID to the target.
func TestSwitchTenant_MembershipBasedSwitch(t *testing.T) {
	ctx := context.Background()

	tenantAID := domain.NewID()
	tenantBID := domain.NewID()
	userA := newTestUserInTenantPlain("member@example.com", "Mem", "Ber", tenantAID)

	// Reader: membership in tenantB, no duplicate user record there, tenantB active.
	reader := &fakeTenantSwitchReader{
		memberships: map[string][]authInterfaces.TenantSwitchMembership{
			"member@example.com": {{UserID: userA.GetID(), TenantID: tenantBID, Status: "active"}},
		},
		tenants: map[string]*authInterfaces.TenantSwitchTenantInfo{
			tenantBID.String(): {ID: tenantBID, Name: "Agency B", AgencyType: "independent", Status: "active"},
		},
		// userTenants intentionally empty: loadTargetTenantUser finds no record in tenantB.
	}

	mockUserDomainRepo := new(MockUserDomainRepository)
	mockTenantRepo := new(MockFullTenantRepository)
	mockCTARepo := new(MockCrossTenantAccessRepository)
	mockLogger := new(MockLogger)

	mockUserDomainRepo.On("FindByID", ctx, userA.GetID()).Return(userA, nil)
	mockCTARepo.On("FindActiveByUser", ctx, userA.GetID()).Return([]*userDomain.CrossTenantAccess{}, nil)
	mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

	svc := NewTenantSwitchingService(
		mockUserDomainRepo,
		mockTenantRepo,
		mockCTARepo,
		"test-secret",
		15*time.Minute,
		mockLogger,
		WithTenantSwitchReader(reader),
	)

	req := SwitchTenantRequest{TargetTenantID: tenantBID.String()}
	resp, err := svc.SwitchTenant(ctx, userA.GetID(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, tenantBID.String(), resp.CurrentTenantID)
	assert.Equal(t, "Agency B", resp.TenantName)
	assert.NotEmpty(t, resp.AccessToken)

	mockUserDomainRepo.AssertExpectations(t)
	mockCTARepo.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// 3d.2 — SwitchTenant: system admin path is UNCHANGED
// ---------------------------------------------------------------------------

// TestSwitchTenant_SystemAdmin_Unchanged verifies that the system admin
// cross-tenant switching path still uses the CrossTenantAccessRepository and
// is not affected by the membership changes.
func TestSwitchTenant_SystemAdmin_Unchanged(t *testing.T) {
	ctx := context.Background()

	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
	targetTenantID := domain.NewID()

	sysAdmin := newTestUserInTenantPlain("sysadmin@maagi.com", "Sys", "Admin", systemTenantID)

	mockUserDomainRepo := new(MockUserDomainRepository)
	mockTenantRepo := new(MockFullTenantRepository)
	mockCTARepo := new(MockCrossTenantAccessRepository)
	mockLogger := new(MockLogger)

	targetTenant := newTestTenant(targetTenantID, "Customer Agency")

	access := &userDomain.CrossTenantAccess{
		BaseEntity:     domain.NewBaseEntity(domain.NewID(), systemTenantID, domain.NewID()),
		UserID:         sysAdmin.GetID(),
		TargetTenantID: targetTenantID,
		AccessType:     userDomain.CrossTenantAccessFullAdmin,
		IsActive:       true,
		ExpiresAt:      nil,
		GrantedBy:      sysAdmin.GetID(),
	}

	mockUserDomainRepo.On("FindByID", ctx, sysAdmin.GetID()).Return(sysAdmin, nil)
	mockCTARepo.On("FindByUserAndTarget", ctx, sysAdmin.GetID(), targetTenantID).Return(access, nil)
	mockCTARepo.On("FindActiveByUser", ctx, sysAdmin.GetID()).Return([]*userDomain.CrossTenantAccess{access}, nil)
	mockTenantRepo.On("FindByID", ctx, targetTenantID).Return(targetTenant, nil)
	mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// No gormDB injected — system admin path must not depend on it
	svc := NewTenantSwitchingService(
		mockUserDomainRepo,
		mockTenantRepo,
		mockCTARepo,
		"test-secret",
		15*time.Minute,
		mockLogger,
		// No WithDB — system admin path uses crossTenantAccessRepo only
	)

	req := SwitchTenantRequest{TargetTenantID: targetTenantID.String()}
	resp, err := svc.SwitchTenant(ctx, sysAdmin.GetID(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotEmpty(t, resp.AccessToken)
	assert.Equal(t, targetTenantID.String(), resp.CurrentTenantID)
	assert.Equal(t, "Customer Agency", resp.TenantName)

	mockUserDomainRepo.AssertExpectations(t)
	mockCTARepo.AssertExpectations(t)
}

// TestSwitchTenant_RefusesSuspendedOrInactiveTarget: a member cannot switch into an
// organization that is suspended or deactivated; a platform admin still can.
func TestSwitchTenant_RefusesSuspendedOrInactiveTarget(t *testing.T) {
	cases := []struct {
		status string
		want   error
	}{
		{"suspended", ErrTenantSuspended},
		{"inactive", ErrTenantInactive},
	}
	for _, tc := range cases {
		t.Run(tc.status, func(t *testing.T) {
			ctx := context.Background()
			tenantAID := domain.NewID()
			tenantBID := domain.NewID()
			userA := newTestUserInTenantPlain("member@example.com", "Mem", "Ber", tenantAID)

			reader := &fakeTenantSwitchReader{
				memberships: map[string][]authInterfaces.TenantSwitchMembership{
					"member@example.com": {{UserID: userA.GetID(), TenantID: tenantBID, Status: "active"}},
				},
				tenants: map[string]*authInterfaces.TenantSwitchTenantInfo{
					tenantBID.String(): {ID: tenantBID, Name: "Agency B", AgencyType: "independent", Status: tc.status},
				},
			}
			mockUserDomainRepo := new(MockUserDomainRepository)
			mockLogger := new(MockLogger)
			mockUserDomainRepo.On("FindByID", ctx, userA.GetID()).Return(userA, nil)
			mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
			mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

			svc := NewTenantSwitchingService(mockUserDomainRepo, new(MockFullTenantRepository),
				new(MockCrossTenantAccessRepository), "test-secret", 15*time.Minute, mockLogger,
				WithTenantSwitchReader(reader))

			resp, err := svc.SwitchTenant(ctx, userA.GetID(), SwitchTenantRequest{TargetTenantID: tenantBID.String()})

			assert.ErrorIs(t, err, tc.want)
			assert.Nil(t, resp)
		})
	}
}

func TestSwitchTenant_SystemAdminMayEnterSuspendedTenant(t *testing.T) {
	ctx := context.Background()
	systemTenantID := domain.MustParseID(SystemTenantID)
	targetTenantID := domain.NewID()
	sysAdmin := newTestUserInTenantPlain("sysadmin@maagi.com", "Sys", "Admin", systemTenantID)

	targetTenant := newTestTenant(targetTenantID, "Customer Agency")
	targetTenant.Status = tenantDomain.TenantStatusSuspended
	access := &userDomain.CrossTenantAccess{
		BaseEntity:     domain.NewBaseEntity(domain.NewID(), systemTenantID, domain.NewID()),
		UserID:         sysAdmin.GetID(),
		TargetTenantID: targetTenantID,
		AccessType:     userDomain.CrossTenantAccessFullAdmin,
		IsActive:       true,
		GrantedBy:      sysAdmin.GetID(),
	}
	mockUserDomainRepo := new(MockUserDomainRepository)
	mockTenantRepo := new(MockFullTenantRepository)
	mockCTARepo := new(MockCrossTenantAccessRepository)
	mockLogger := new(MockLogger)
	mockUserDomainRepo.On("FindByID", ctx, sysAdmin.GetID()).Return(sysAdmin, nil)
	mockCTARepo.On("FindByUserAndTarget", ctx, sysAdmin.GetID(), targetTenantID).Return(access, nil)
	mockCTARepo.On("FindActiveByUser", ctx, sysAdmin.GetID()).Return([]*userDomain.CrossTenantAccess{access}, nil)
	mockTenantRepo.On("FindByID", ctx, targetTenantID).Return(targetTenant, nil)
	mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

	svc := NewTenantSwitchingService(mockUserDomainRepo, mockTenantRepo, mockCTARepo,
		"test-secret", 15*time.Minute, mockLogger)

	resp, err := svc.SwitchTenant(ctx, sysAdmin.GetID(), SwitchTenantRequest{TargetTenantID: targetTenantID.String()})

	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

// newTestUserInTenantPlain creates a basic active user for use in standalone
// (non-suite) tests.
func newTestUserInTenantPlain(email, first, last string, tenantID domain.ID) *userDomain.User {
	e, _ := domain.NewEmail(email)
	u, _ := userDomain.NewUser(e, "password123", first, last, tenantID)
	return u
}
