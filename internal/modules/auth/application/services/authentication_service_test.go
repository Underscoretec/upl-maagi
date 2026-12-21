package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	authDomain "maagi/internal/modules/auth/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// Mocks are defined in mocks_test.go

// Test Suite
type AuthenticationServiceTestSuite struct {
	suite.Suite
	service           *AuthenticationService
	mockUserRepo      *MockUserRepository
	mockSessionRepo   *MockSessionRepository
	mockTenantRepo    *MockTenantRepository
	mockEventBus      *MockEventBus
	mockLogger        *MockLogger
	jwtSecret         string
	jwtExpiry         time.Duration
	testUser          *userDomain.User
	testEmail         domain.Email
	testPassword      string
	ctx               context.Context
}

func (suite *AuthenticationServiceTestSuite) SetupTest() {
	suite.mockUserRepo = new(MockUserRepository)
	suite.mockSessionRepo = new(MockSessionRepository)
	suite.mockTenantRepo = new(MockTenantRepository)
	suite.mockEventBus = new(MockEventBus)
	suite.mockLogger = new(MockLogger)
	suite.jwtSecret = "test-secret"
	suite.jwtExpiry = 15 * time.Minute
	suite.ctx = context.Background()

	suite.service = NewAuthenticationService(
		suite.mockUserRepo,
		suite.mockSessionRepo,
		suite.mockTenantRepo,
		suite.jwtSecret,
		suite.jwtExpiry,
		suite.mockEventBus,
		suite.mockLogger,
	)

	// Setup test user
	var err error
	suite.testEmail, err = domain.NewEmail("test@example.com")
	assert.NoError(suite.T(), err)
	suite.testPassword = "password123"
	
	suite.testUser, err = userDomain.NewUser(
		suite.testEmail,
		suite.testPassword,
		"Test",
		"User",
		domain.NewID(),
	)
	assert.NoError(suite.T(), err)
}

func (suite *AuthenticationServiceTestSuite) TearDownTest() {
	suite.mockUserRepo.AssertExpectations(suite.T())
	suite.mockSessionRepo.AssertExpectations(suite.T())
	suite.mockTenantRepo.AssertExpectations(suite.T())
	suite.mockEventBus.AssertExpectations(suite.T())
	// Note: Logger calls are optional, so we don't assert expectations
}

func (suite *AuthenticationServiceTestSuite) TestLogin_Success() {
	req := LoginRequest{
		Email:    suite.testEmail.String(),
		Password: suite.testPassword,
	}

	// Mock expectations — Login now uses FindAllByEmail (returns slice)
	suite.mockUserRepo.On("FindAllByEmail", suite.ctx, suite.testEmail).Return([]*userDomain.User{suite.testUser}, nil)
	suite.mockTenantRepo.On("FindByID", suite.ctx, suite.testUser.GetTenantID()).Return(&tenantDomain.Tenant{Name: "Test Org", Status: tenantDomain.TenantStatusActive}, nil).Maybe()
	suite.mockSessionRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Session")).Return(nil)
	suite.mockUserRepo.On("UpdateLastLoginAt", suite.ctx, suite.testUser.GetID()).Return(nil)
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	result, err := suite.service.Login(suite.ctx, req)

	// Verify
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), suite.testUser, result.User)
	assert.NotEmpty(suite.T(), result.AccessToken)
	assert.NotEmpty(suite.T(), result.RefreshToken)
	assert.Equal(suite.T(), int64(suite.jwtExpiry.Seconds()), result.ExpiresIn)
}

func (suite *AuthenticationServiceTestSuite) TestLogin_InvalidEmail() {
	req := LoginRequest{
		Email:    "invalid-email",
		Password: suite.testPassword,
	}

	// Mock logger calls
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	result, err := suite.service.Login(suite.ctx, req)

	// Verify
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Contains(suite.T(), err.Error(), "invalid email")
}

func (suite *AuthenticationServiceTestSuite) TestLogin_UserNotFound() {
	req := LoginRequest{
		Email:    suite.testEmail.String(),
		Password: suite.testPassword,
	}

	// Mock expectations
	suite.mockUserRepo.On("FindAllByEmail", suite.ctx, suite.testEmail).Return([]*userDomain.User{}, nil)
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	result, err := suite.service.Login(suite.ctx, req)

	// Verify
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), ErrInvalidCredentials, err)
}

func (suite *AuthenticationServiceTestSuite) TestLogin_InvalidPassword() {
	req := LoginRequest{
		Email:    suite.testEmail.String(),
		Password: "wrong-password",
	}

	// Mock expectations
	suite.mockUserRepo.On("FindAllByEmail", suite.ctx, suite.testEmail).Return([]*userDomain.User{suite.testUser}, nil)
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	result, err := suite.service.Login(suite.ctx, req)

	// Verify
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), ErrInvalidCredentials, err)
}

func (suite *AuthenticationServiceTestSuite) TestLogin_InactiveUser() {
	// Deactivate the user
	err := suite.testUser.Deactivate()
	assert.NoError(suite.T(), err)

	req := LoginRequest{
		Email:    suite.testEmail.String(),
		Password: suite.testPassword,
	}

	// Mock expectations
	suite.mockUserRepo.On("FindAllByEmail", suite.ctx, suite.testEmail).Return([]*userDomain.User{suite.testUser}, nil)
	suite.mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	suite.mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

	// Execute
	result, err := suite.service.Login(suite.ctx, req)

	// Verify
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Contains(suite.T(), err.Error(), "user account is not active")
}

func (suite *AuthenticationServiceTestSuite) TestRefreshToken_Success() {
	refreshToken := "valid-refresh-token"
	
	// Create a valid session
	session, err := authDomain.NewSession(
		suite.testUser.GetID(),
		domain.NewID().String(),
		refreshToken,
		time.Now().UTC().Add(24*time.Hour),
	)
	assert.NoError(suite.T(), err)

	// Mock expectations
	suite.mockSessionRepo.On("FindByToken", suite.ctx, refreshToken).Return(session, nil)
	suite.mockUserRepo.On("FindByID", suite.ctx, suite.testUser.GetID()).Return(suite.testUser, nil)
	suite.mockTenantRepo.On("FindByID", suite.ctx, suite.testUser.GetTenantID()).Return(&tenantDomain.Tenant{Name: "Test Org", Status: tenantDomain.TenantStatusActive}, nil).Maybe()
	suite.mockSessionRepo.On("Update", suite.ctx, session).Return(nil)

	// Execute
	result, err := suite.service.RefreshToken(suite.ctx, refreshToken)

	// Verify
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), suite.testUser, result.User)
	assert.NotEmpty(suite.T(), result.AccessToken)
	assert.NotEmpty(suite.T(), result.RefreshToken)
}

func (suite *AuthenticationServiceTestSuite) TestRefreshToken_InvalidToken() {
	refreshToken := "invalid-token"

	// Mock expectations
	suite.mockSessionRepo.On("FindByToken", suite.ctx, refreshToken).Return(nil, domain.NewDomainError("not_found", "session not found"))

	// Execute
	result, err := suite.service.RefreshToken(suite.ctx, refreshToken)

	// Verify
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), ErrInvalidToken, err)
}

func (suite *AuthenticationServiceTestSuite) TestRefreshToken_ExpiredSession() {
	refreshToken := "expired-refresh-token"
	
	// Create a valid session first, then make it expired
	session, err := authDomain.NewSession(
		suite.testUser.GetID(),
		domain.NewID().String(),
		refreshToken,
		time.Now().UTC().Add(24*time.Hour),
	)
	assert.NoError(suite.T(), err)
	
	// Now make it expired
	session.ExpiresAt = time.Now().UTC().Add(-1*time.Hour)

	// Mock expectations
	suite.mockSessionRepo.On("FindByToken", suite.ctx, refreshToken).Return(session, nil)

	// Execute
	result, err := suite.service.RefreshToken(suite.ctx, refreshToken)

	// Verify
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), ErrTokenExpired, err)
}

func (suite *AuthenticationServiceTestSuite) TestLogout_Success() {
	refreshToken := "valid-refresh-token"
	
	// Create a valid session
	session, err := authDomain.NewSession(
		suite.testUser.GetID(),
		domain.NewID().String(),
		refreshToken,
		time.Now().UTC().Add(24*time.Hour),
	)
	assert.NoError(suite.T(), err)

	// Mock expectations
	suite.mockSessionRepo.On("FindByToken", suite.ctx, refreshToken).Return(session, nil)
	suite.mockSessionRepo.On("Delete", suite.ctx, session.ID).Return(nil)

	// Execute
	err = suite.service.Logout(suite.ctx, refreshToken)

	// Verify
	assert.NoError(suite.T(), err)
}

func (suite *AuthenticationServiceTestSuite) TestLogout_InvalidToken() {
	refreshToken := "invalid-token"

	// Mock expectations
	suite.mockSessionRepo.On("FindByToken", suite.ctx, refreshToken).Return(nil, domain.NewDomainError("not_found", "session not found"))

	// Execute
	err := suite.service.Logout(suite.ctx, refreshToken)

	// Verify - should not error for invalid tokens (already logged out)
	assert.NoError(suite.T(), err)
}

func (suite *AuthenticationServiceTestSuite) TestValidateToken_ValidToken() {
	// First, generate a token using the service's internal method
	accessToken, _, err := suite.service.generateTokens(suite.testUser)
	assert.NoError(suite.T(), err)

	// Execute
	claims, err := suite.service.ValidateToken(accessToken)

	// Verify
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), claims)
	assert.Equal(suite.T(), suite.testUser.GetID().String(), claims.UserID)
	assert.Equal(suite.T(), suite.testUser.GetTenantID().String(), claims.TenantID)
	assert.Equal(suite.T(), suite.testUser.GetEmail().String(), claims.Email)
}

func (suite *AuthenticationServiceTestSuite) TestValidateToken_InvalidToken() {
	invalidToken := "invalid.jwt.token"

	// Execute
	claims, err := suite.service.ValidateToken(invalidToken)

	// Verify
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), claims)
	assert.Equal(suite.T(), ErrInvalidToken, err)
}

func TestAuthenticationServiceTestSuite(t *testing.T) {
	suite.Run(t, new(AuthenticationServiceTestSuite))
}

// ---------------------------------------------------------------------------
// 3d.3 — Login: membership-based multi-tenant discovery
// ---------------------------------------------------------------------------

// fakeTenantLoginReader is an in-package stub for the RLS-bypassing lookups the
// login flow performs. The reader's SQL is covered by the sqlmock-backed test in
// the infrastructure/repositories package; here we drive the service logic.
type fakeTenantLoginReader struct {
	memberships map[string][]domain.ID // email -> membership tenant IDs
	names       map[string]string      // tenantID.String() -> active tenant name
}

func (f *fakeTenantLoginReader) MembershipTenantIDs(_ context.Context, email string) ([]domain.ID, error) {
	return f.memberships[email], nil
}

func (f *fakeTenantLoginReader) LookupActiveTenantName(_ context.Context, tenantID domain.ID) (string, bool) {
	name, ok := f.names[tenantID.String()]
	if !ok {
		return "", false
	}
	return name, true
}

// TestLogin_SingleUserWithMemberships_ShowsTenantSelector verifies that when a
// user has exactly one user record but has an active membership in an additional
// tenant, the login flow returns a MultiTenantError so the frontend can show the
// tenant selector.
func TestLogin_SingleUserWithMemberships_ShowsTenantSelector(t *testing.T) {
	ctx := context.Background()

	tenantAID := domain.NewID()
	tenantBID := domain.NewID()

	testEmail, _ := domain.NewEmail("member@example.com")
	testUser, _ := userDomain.NewUser(testEmail, "password123", "Mem", "Ber", tenantAID)

	mockUserRepo := new(MockUserRepository)
	mockSessionRepo := new(MockSessionRepository)
	mockTenantRepo := new(MockTenantRepository)
	mockEventBus := new(MockEventBus)
	mockLogger := new(MockLogger)

	// FindAllByEmail returns exactly one user record (only tenantA)
	mockUserRepo.On("FindAllByEmail", ctx, testEmail).Return([]*userDomain.User{testUser}, nil)

	// RLS-bypassing lookups: membership in tenantB, and active names for both.
	tenantReader := &fakeTenantLoginReader{
		memberships: map[string][]domain.ID{"member@example.com": {tenantBID}},
		names: map[string]string{
			tenantAID.String(): "Agency A",
			tenantBID.String(): "Agency B",
		},
	}

	mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	mockLogger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()
	mockLogger.On("Debug", mock.AnythingOfType("string"), mock.Anything).Maybe()

	svc := NewAuthenticationService(
		mockUserRepo,
		mockSessionRepo,
		mockTenantRepo,
		"test-secret",
		15*time.Minute,
		mockEventBus,
		mockLogger,
	)
	svc.SetTenantReader(tenantReader)

	req := LoginRequest{Email: "member@example.com", Password: "password123"}
	result, err := svc.Login(ctx, req)

	assert.Nil(t, result, "should not return an auth response")
	assert.Error(t, err)

	var mte *MultiTenantError
	assert.True(t, errors.As(err, &mte), "error should be a MultiTenantError, got: %v", err)
	if mte != nil {
		assert.Len(t, mte.Tenants, 2, "both the user-record tenant and membership tenant should be listed")
		tenantIDs := make([]string, 0, 2)
		for _, opt := range mte.Tenants {
			tenantIDs = append(tenantIDs, opt.TenantID)
		}
		assert.Contains(t, tenantIDs, tenantAID.String())
		assert.Contains(t, tenantIDs, tenantBID.String())
	}

	mockUserRepo.AssertExpectations(t)
}
// ---------------------------------------------------------------------------
// Tenant status gate on sign-in (fail closed)
// ---------------------------------------------------------------------------

type tenantGateFixture struct {
	svc      *AuthenticationService
	tenantID domain.ID
	repo     *MockTenantRepository
	sessions *MockSessionRepository
	req      LoginRequest
	ctx      context.Context
}

func newTenantGateFixture(t *testing.T) *tenantGateFixture {
	t.Helper()
	ctx := context.Background()
	tenantID := domain.NewID()
	email, _ := domain.NewEmail("gate@example.com")
	user, err := userDomain.NewUser(email, "password123", "Gate", "User", tenantID)
	assert.NoError(t, err)

	users := new(MockUserRepository)
	users.On("FindAllByEmail", ctx, email).Return([]*userDomain.User{user}, nil)
	users.On("UpdateLastLoginAt", mock.Anything, mock.Anything).Return(nil).Maybe()
	sessions := new(MockSessionRepository)
	sessions.On("Create", mock.Anything, mock.Anything).Return(nil).Maybe()
	repo := new(MockTenantRepository)
	logger := new(MockLogger)
	logger.On("Info", mock.AnythingOfType("string"), mock.Anything).Maybe()
	logger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()
	logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()
	logger.On("Debug", mock.AnythingOfType("string"), mock.Anything).Maybe()

	svc := NewAuthenticationService(users, sessions, repo, "test-secret", 15*time.Minute, new(MockEventBus), logger)
	return &tenantGateFixture{
		svc: svc, tenantID: tenantID, repo: repo, sessions: sessions, ctx: ctx,
		req: LoginRequest{Email: "gate@example.com", Password: "password123"},
	}
}

func TestLogin_TenantGate_ReaderReportsInactive_Refused(t *testing.T) {
	f := newTenantGateFixture(t)
	f.svc.SetTenantReader(&fakeTenantLoginReader{names: map[string]string{f.tenantID.String(): ""}})

	res, err := f.svc.Login(f.ctx, f.req)

	assert.Nil(t, res)
	assert.ErrorIs(t, err, ErrTenantInactive)
	f.sessions.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

// statusTenantLoginReader also reads a tenant's status (tenantStatusLookup).
type statusTenantLoginReader struct {
	fakeTenantLoginReader
	statuses map[string]string
}

func (f *statusTenantLoginReader) TenantStatus(_ context.Context, tenantID domain.ID) (string, error) {
	return f.statuses[tenantID.String()], nil
}

func TestLogin_TenantGate_ReaderTellsSuspendedFromInactive(t *testing.T) {
	for status, want := range map[string]error{"suspended": ErrTenantSuspended, "inactive": ErrTenantInactive} {
		f := newTenantGateFixture(t)
		f.svc.SetTenantReader(&statusTenantLoginReader{
			fakeTenantLoginReader: fakeTenantLoginReader{names: map[string]string{f.tenantID.String(): ""}},
			statuses:              map[string]string{f.tenantID.String(): status},
		})

		res, err := f.svc.Login(f.ctx, f.req)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, want, status)
		f.sessions.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	}
}

func TestLogin_TenantGate_ReaderUnavailable_RepoSuspended_Refused(t *testing.T) {
	f := newTenantGateFixture(t)
	f.svc.SetTenantReader(&fakeTenantLoginReader{})
	f.repo.On("FindByID", mock.Anything, f.tenantID).Return(&tenantDomain.Tenant{Name: "Acme", Status: tenantDomain.TenantStatusSuspended}, nil)

	res, err := f.svc.Login(f.ctx, f.req)

	assert.Nil(t, res)
	assert.ErrorIs(t, err, ErrTenantSuspended)
}

func TestLogin_TenantGate_NoReader_RepoReturnsNil_FailsClosed(t *testing.T) {
	f := newTenantGateFixture(t)
	f.repo.On("FindByID", mock.Anything, f.tenantID).Return(nil, nil)

	res, err := f.svc.Login(f.ctx, f.req)

	assert.Nil(t, res)
	assert.ErrorIs(t, err, ErrTenantInactive)
	f.sessions.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestLogin_TenantGate_NoReader_RepoError_FailsClosed(t *testing.T) {
	f := newTenantGateFixture(t)
	f.repo.On("FindByID", mock.Anything, f.tenantID).Return(nil, errors.New("rls: no rows"))

	res, err := f.svc.Login(f.ctx, f.req)

	assert.Nil(t, res)
	assert.ErrorIs(t, err, ErrTenantInactive)
}

func TestLogin_TenantGate_ActiveTenant_ViaReader_Succeeds(t *testing.T) {
	f := newTenantGateFixture(t)
	f.svc.SetTenantReader(&fakeTenantLoginReader{names: map[string]string{f.tenantID.String(): "Acme"}})

	res, err := f.svc.Login(f.ctx, f.req)

	assert.NoError(t, err)
	if assert.NotNil(t, res) {
		assert.NotEmpty(t, res.AccessToken)
	}
}

func TestLogin_TenantGate_ActiveTenant_ViaRepo_Succeeds(t *testing.T) {
	f := newTenantGateFixture(t)
	f.repo.On("FindByID", mock.Anything, f.tenantID).Return(&tenantDomain.Tenant{Name: "Acme", Status: tenantDomain.TenantStatusActive}, nil)

	res, err := f.svc.Login(f.ctx, f.req)

	assert.NoError(t, err)
	assert.NotNil(t, res)
}

func TestRefreshToken_TenantGate_FailsClosed(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	email, _ := domain.NewEmail("gate@example.com")
	user, _ := userDomain.NewUser(email, "password123", "Gate", "User", tenantID)
	session, err := authDomain.NewSession(user.GetID(), domain.NewID().String(), "rt", time.Now().Add(time.Hour))
	assert.NoError(t, err)

	users := new(MockUserRepository)
	users.On("FindByID", mock.Anything, user.GetID()).Return(user, nil)
	sessions := new(MockSessionRepository)
	sessions.On("FindByToken", mock.Anything, "rt").Return(session, nil)
	repo := new(MockTenantRepository)
	repo.On("FindByID", mock.Anything, tenantID).Return(nil, nil)
	logger := new(MockLogger)
	logger.On("Warn", mock.AnythingOfType("string"), mock.Anything).Maybe()

	svc := NewAuthenticationService(users, sessions, repo, "test-secret", 15*time.Minute, new(MockEventBus), logger)

	res, err := svc.RefreshToken(ctx, "rt")
	assert.Nil(t, res)
	assert.ErrorIs(t, err, ErrTenantInactive)

	// Reader reporting inactive is refused too, without touching the repo.
	svc.SetTenantReader(&fakeTenantLoginReader{names: map[string]string{tenantID.String(): ""}})
	res, err = svc.RefreshToken(ctx, "rt")
	assert.Nil(t, res)
	assert.ErrorIs(t, err, ErrTenantInactive)
}

// The HTTP login path uses AuthService's inner AuthenticationService; it must
// receive the reader via AuthService.SetTenantReader.
func TestAuthService_SetTenantReader_WiresInnerAuthenticationService(t *testing.T) {
	svc := NewAuthService(new(MockUserRepository), nil, new(MockSessionRepository), new(MockTenantRepository),
		"test-secret", 15*time.Minute, new(MockEventBus), new(MockLogger), nil)
	assert.Nil(t, svc.authenticationSvc.tenantReader)

	reader := &fakeTenantLoginReader{}
	svc.SetTenantReader(reader)

	assert.Same(t, reader, svc.authenticationSvc.tenantReader)
}
