package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	tenantDomain "maagi/internal/modules/tenant/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

// buildDiscoveryService constructs a DiscoveryService wired to the supplied
// mocks. passkeyRepo may be nil when the test does not exercise passkey paths.
func buildDiscoveryService(
	userRepo *MockUserRepository,
	tenantRepo *MockTenantRepository,
) *DiscoveryService {
	return NewDiscoveryService(
		userRepo,
		nil, // passkey credential repo — not exercised in multi-tenant discovery tests
		WithDiscoveryTenantRepo(tenantRepo),
	)
}

// buildUser returns an active user assigned to the given tenant.
func buildUser(t *testing.T, email string, tenantID domain.ID) *userDomain.User {
	t.Helper()
	e, err := domain.NewEmail(email)
	if err != nil {
		t.Fatalf("buildUser: invalid email %q: %v", email, err)
	}
	u, err := userDomain.NewUser(e, "password123", "First", "Last", tenantID)
	if err != nil {
		t.Fatalf("buildUser: %v", err)
	}
	return u
}

// buildTenant returns a minimal tenant with the given name.
func buildTenant(tenantID domain.ID, name string) *tenantDomain.Tenant {
	t := &tenantDomain.Tenant{
		Name:       name,
		AgencyType: tenantDomain.AgencyTypeIndependent,
		Status:     tenantDomain.TenantStatusActive,
	}
	t.AggregateRoot = domain.NewAggregateRoot(tenantID, tenantID, domain.NewID())
	return t
}

// ---------------------------------------------------------------------------
// Test Suite
// ---------------------------------------------------------------------------

type DiscoveryServiceTestSuite struct {
	suite.Suite
	ctx            context.Context
	mockUserRepo   *MockUserRepository
	mockTenantRepo *MockTenantRepository
	service        *DiscoveryService
}

func (suite *DiscoveryServiceTestSuite) SetupTest() {
	suite.ctx = context.Background()
	suite.mockUserRepo = new(MockUserRepository)
	suite.mockTenantRepo = new(MockTenantRepository)
	suite.service = buildDiscoveryService(suite.mockUserRepo, suite.mockTenantRepo)
}

func (suite *DiscoveryServiceTestSuite) TearDownTest() {
	suite.mockUserRepo.AssertExpectations(suite.T())
	suite.mockTenantRepo.AssertExpectations(suite.T())
}

// ---------------------------------------------------------------------------
// DiscoverMethods — multi-tenant path
// ---------------------------------------------------------------------------

// TestDiscoverMethods_MultiTenantUser verifies that when the same email exists
// in two tenants the response contains both tenant options so the frontend can
// present a selection screen before the user enters their password.
func (suite *DiscoveryServiceTestSuite) TestDiscoverMethods_MultiTenantUser() {
	tenantID1 := domain.NewID()
	tenantID2 := domain.NewID()

	userInTenant1 := buildUser(suite.T(), "shared@example.com", tenantID1)
	userInTenant2 := buildUser(suite.T(), "shared@example.com", tenantID2)

	tenant1 := buildTenant(tenantID1, "First Agency")
	tenant2 := buildTenant(tenantID2, "Second Agency")

	email, err := domain.NewEmail("shared@example.com")
	assert.NoError(suite.T(), err)

	suite.mockUserRepo.On("FindAllByEmail", suite.ctx, email).
		Return([]*userDomain.User{userInTenant1, userInTenant2}, nil)
	suite.mockTenantRepo.On("FindByID", suite.ctx, tenantID1).Return(tenant1, nil)
	suite.mockTenantRepo.On("FindByID", suite.ctx, tenantID2).Return(tenant2, nil)

	resp, err := suite.service.DiscoverMethods(suite.ctx, "shared@example.com")

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), resp)
	assert.Equal(suite.T(), "email", resp.IdentifierType)
	assert.Equal(suite.T(), "Welcome back", resp.UserHint)
	assert.Len(suite.T(), resp.Tenants, 2)

	// Verify both tenants are represented
	tenantNames := make([]string, 0, len(resp.Tenants))
	for _, to := range resp.Tenants {
		tenantNames = append(tenantNames, to.TenantName)
	}
	assert.Contains(suite.T(), tenantNames, "First Agency")
	assert.Contains(suite.T(), tenantNames, "Second Agency")

	// Tenant IDs must be valid UUID strings
	for _, to := range resp.Tenants {
		assert.NotEmpty(suite.T(), to.TenantID)
	}
}

// TestDiscoverMethods_SingleTenantUser verifies that when the email is
// registered in only one tenant the Tenants slice in the response is empty
// (no disambiguation needed — the frontend proceeds directly to password entry).
func (suite *DiscoveryServiceTestSuite) TestDiscoverMethods_SingleTenantUser() {
	tenantID1 := domain.NewID()
	singleUser := buildUser(suite.T(), "single@example.com", tenantID1)

	email, err := domain.NewEmail("single@example.com")
	assert.NoError(suite.T(), err)

	suite.mockUserRepo.On("FindAllByEmail", suite.ctx, email).
		Return([]*userDomain.User{singleUser}, nil)
	// Tenant repo is NOT called when len(users) == 1

	resp, err := suite.service.DiscoverMethods(suite.ctx, "single@example.com")

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), resp)
	assert.Equal(suite.T(), "email", resp.IdentifierType)
	assert.Equal(suite.T(), "Welcome back", resp.UserHint)
	// Single-tenant users get no tenant selection list
	assert.Empty(suite.T(), resp.Tenants)
}

// ---------------------------------------------------------------------------
// DiscoverMethods — unknown user (security: response must still be valid)
// ---------------------------------------------------------------------------

// TestDiscoverMethods_UnknownEmail verifies that an unrecognised email still
// receives a well-formed discovery response.  The service must not reveal
// whether the account exists.
func (suite *DiscoveryServiceTestSuite) TestDiscoverMethods_UnknownEmail() {
	email, err := domain.NewEmail("ghost@example.com")
	assert.NoError(suite.T(), err)

	suite.mockUserRepo.On("FindAllByEmail", suite.ctx, email).
		Return(nil, domain.NewDomainError("not_found", "no users found"))

	resp, err := suite.service.DiscoverMethods(suite.ctx, "ghost@example.com")

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), resp)
	assert.Equal(suite.T(), "email", resp.IdentifierType)
	// No user hint for unknown accounts
	assert.Empty(suite.T(), resp.UserHint)
	// Tenants must be empty — no disclosure of account existence
	assert.Empty(suite.T(), resp.Tenants)
	// Base methods must still be present
	assert.NotEmpty(suite.T(), resp.AvailableMethods)
}

// ---------------------------------------------------------------------------
// DiscoverMethods — identifier type detection
// ---------------------------------------------------------------------------

// TestDiscoverMethods_EmailIdentifier verifies that an email address is
// classified as type "email" and the email-specific methods are included.
func (suite *DiscoveryServiceTestSuite) TestDiscoverMethods_EmailIdentifier() {
	email, err := domain.NewEmail("typecheck@example.com")
	assert.NoError(suite.T(), err)

	suite.mockUserRepo.On("FindAllByEmail", suite.ctx, email).
		Return(nil, domain.NewDomainError("not_found", "no users found"))

	resp, err := suite.service.DiscoverMethods(suite.ctx, "typecheck@example.com")

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "email", resp.IdentifierType)

	methodNames := make([]string, 0, len(resp.AvailableMethods))
	for _, m := range resp.AvailableMethods {
		methodNames = append(methodNames, m.Method)
	}
	assert.Contains(suite.T(), methodNames, "password")
	assert.Contains(suite.T(), methodNames, "passkey")
	assert.Contains(suite.T(), methodNames, "magic_link")
}

// ---------------------------------------------------------------------------
// ValidateIdentifier
// ---------------------------------------------------------------------------

// TestValidateIdentifier_Valid verifies that a well-formed email passes validation.
func (suite *DiscoveryServiceTestSuite) TestValidateIdentifier_ValidEmail() {
	err := suite.service.ValidateIdentifier("user@example.com")
	assert.NoError(suite.T(), err)
}

// TestValidateIdentifier_Empty verifies that an empty identifier is rejected.
func (suite *DiscoveryServiceTestSuite) TestValidateIdentifier_Empty() {
	err := suite.service.ValidateIdentifier("")
	assert.Error(suite.T(), err)
}

// TestValidateIdentifier_InvalidFormat verifies that a string without "@" that
// also cannot be parsed as a phone number is rejected.
func (suite *DiscoveryServiceTestSuite) TestValidateIdentifier_InvalidFormat() {
	err := suite.service.ValidateIdentifier("not-an-email-or-phone")
	assert.Error(suite.T(), err)
}

func TestDiscoveryServiceTestSuite(t *testing.T) {
	suite.Run(t, new(DiscoveryServiceTestSuite))
}
