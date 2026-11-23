package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

func TestTenantContextService_SwitchTenant_Success(t *testing.T) {
	ctx := context.Background()
	mockLogger := new(MockLogger)
	setupLoggerMock(mockLogger)

	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
	agencyTenantID := domain.NewID()
	userID := domain.NewID()

	// Mock user repository
	mockUserRepo := new(MockUserRepository)
	email, _ := domain.NewEmail("admin@system.com")
	mockUser := &userDomain.User{
		AggregateRoot: domain.NewAggregateRoot(userID, systemTenantID, domain.NewID()),
		Email:         email,
		FirstName:     "System",
		LastName:      "Admin",
		Roles:         []userDomain.Role{},
	}
	mockUserRepo.On("FindByID", ctx, userID).Return(mockUser, nil)

	// Mock tenant repository
	mockTenantRepo := new(MockTenantRepository)
	mockTenant := TestTenant{
		ID:     agencyTenantID,
		Name:   "Test Agency",
		Status: "active",
	}
	mockTenantRepo.On("FindByID", ctx, agencyTenantID).Return(mockTenant, nil)

	// Mock role repository
	mockRoleRepo := new(MockRoleRepository)

	// Mock access repository
	mockAccessRepo := new(MockCrossTenantAccessRepository)
	mockAccess := userDomain.NewCrossTenantAccess(
		userID,
		agencyTenantID,
		userDomain.CrossTenantAccessFullAdmin,
		userID,
		nil,
	)
	mockAccessRepo.On("FindByUserAndTarget", ctx, userID, agencyTenantID).Return(mockAccess, nil)
	mockAccessRepo.On("FindActiveByUser", ctx, userID).Return([]*userDomain.CrossTenantAccess{mockAccess}, nil)

	// Create service
	service := NewTenantContextService(
		mockUserRepo,
		mockTenantRepo,
		mockRoleRepo,
		mockAccessRepo,
		"test-secret",
		24*time.Hour,
		mockLogger,
	)

	// Test
	resp, err := service.SwitchTenant(ctx, SwitchTenantRequest{
		UserID:         userID,
		TargetTenantID: agencyTenantID,
	})

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotEmpty(t, resp.AccessToken)
	assert.Equal(t, systemTenantID.String(), resp.PrimaryTenantID)
	assert.Equal(t, agencyTenantID.String(), resp.CurrentTenantID)
	assert.Equal(t, "Test Agency", resp.TenantName)
	assert.Equal(t, "full_admin", resp.AccessType)
	assert.NotEmpty(t, resp.AvailableTenants)

	mockUserRepo.AssertExpectations(t)
	mockTenantRepo.AssertExpectations(t)
	mockAccessRepo.AssertExpectations(t)
}

func TestTenantContextService_SwitchTenant_NonSystemUser(t *testing.T) {
	ctx := context.Background()
	mockLogger := new(MockLogger)
	setupLoggerMock(mockLogger)

	agencyTenantID := domain.NewID()
	userID := domain.NewID()

	// Mock user repository - user belongs to agency tenant
	mockUserRepo := new(MockUserRepository)
	mockUser := &userDomain.User{
		AggregateRoot: domain.NewAggregateRoot(userID, agencyTenantID, domain.NewID()),
		Email:         mustParseEmail("user@agency.com"),
		FirstName:     "Agency",
		LastName:      "User",
	}
	mockUserRepo.On("FindByID", ctx, userID).Return(mockUser, nil)

	// Create service
	service := NewTenantContextService(
		mockUserRepo,
		nil,
		nil,
		nil,
		"test-secret",
		24*time.Hour,
		mockLogger,
	)

	// Test
	resp, err := service.SwitchTenant(ctx, SwitchTenantRequest{
		UserID:         userID,
		TargetTenantID: domain.NewID(),
	})

	// Assert
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "only system administrators can switch tenants")

	mockUserRepo.AssertExpectations(t)
}

func TestTenantContextService_SwitchTenant_NoAccess(t *testing.T) {
	ctx := context.Background()
	mockLogger := new(MockLogger)
	setupLoggerMock(mockLogger)

	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
	agencyTenantID := domain.NewID()
	userID := domain.NewID()

	// Mock user repository
	mockUserRepo := new(MockUserRepository)
	mockUser := &userDomain.User{
		AggregateRoot: domain.NewAggregateRoot(userID, systemTenantID, domain.NewID()),
		Email:         mustParseEmail("admin@system.com"),
		FirstName:     "System",
		LastName:      "Admin",
	}
	mockUserRepo.On("FindByID", ctx, userID).Return(mockUser, nil)

	// Mock tenant repository
	mockTenantRepo := new(MockTenantRepository)
	mockTenant := TestTenant{
		ID:     agencyTenantID,
		Name:   "Test Agency",
		Status: "active",
	}
	mockTenantRepo.On("FindByID", ctx, agencyTenantID).Return(mockTenant, nil)

	// Mock access repository - no access found
	mockAccessRepo := new(MockCrossTenantAccessRepository)
	mockAccessRepo.On("FindByUserAndTarget", ctx, userID, agencyTenantID).Return(nil, domain.ErrNotFound)

	// Create service
	service := NewTenantContextService(
		mockUserRepo,
		mockTenantRepo,
		nil,
		mockAccessRepo,
		"test-secret",
		24*time.Hour,
		mockLogger,
	)

	// Test
	resp, err := service.SwitchTenant(ctx, SwitchTenantRequest{
		UserID:         userID,
		TargetTenantID: agencyTenantID,
	})

	// Assert
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "no valid access grant")

	mockUserRepo.AssertExpectations(t)
	mockTenantRepo.AssertExpectations(t)
	mockAccessRepo.AssertExpectations(t)
}

func TestTenantContextService_ListAccessibleTenants_SystemUser(t *testing.T) {
	ctx := context.Background()
	mockLogger := new(MockLogger)
	setupLoggerMock(mockLogger)

	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := domain.NewID()
	tenant1ID := domain.NewID()
	tenant2ID := domain.NewID()

	// Mock user repository
	mockUserRepo := new(MockUserRepository)
	mockUser := &userDomain.User{
		AggregateRoot: domain.NewAggregateRoot(userID, systemTenantID, domain.NewID()),
		Email:         mustParseEmail("admin@system.com"),
		FirstName:     "System",
		LastName:      "Admin",
	}
	mockUserRepo.On("FindByID", ctx, userID).Return(mockUser, nil)

	// Mock tenant repository
	mockTenantRepo := new(MockTenantRepository)
	systemTenant := TestTenant{
		ID:     systemTenantID,
		Name:   "System Tenant",
		Status: "active",
	}
	mockTenantRepo.On("FindByID", ctx, systemTenantID).Return(systemTenant, nil)

	tenant1 := TestTenant{
		ID:     tenant1ID,
		Name:   "Agency 1",
		Status: "active",
	}
	mockTenantRepo.On("FindByID", ctx, tenant1ID).Return(tenant1, nil)

	tenant2 := TestTenant{
		ID:     tenant2ID,
		Name:   "Agency 2",
		Status: "active",
	}
	mockTenantRepo.On("FindByID", ctx, tenant2ID).Return(tenant2, nil)

	// Mock access repository
	mockAccessRepo := new(MockCrossTenantAccessRepository)
	access1 := userDomain.NewCrossTenantAccess(userID, tenant1ID, userDomain.CrossTenantAccessFullAdmin, userID, nil)
	access2 := userDomain.NewCrossTenantAccess(userID, tenant2ID, userDomain.CrossTenantAccessReadOnly, userID, nil)
	mockAccessRepo.On("FindActiveByUser", ctx, userID).Return([]*userDomain.CrossTenantAccess{access1, access2}, nil)

	// Create service
	service := NewTenantContextService(
		mockUserRepo,
		mockTenantRepo,
		nil,
		mockAccessRepo,
		"test-secret",
		24*time.Hour,
		mockLogger,
	)

	// Test
	resp, err := service.ListAccessibleTenants(ctx, userID)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotNil(t, resp.PrimaryTenant)
	assert.Equal(t, systemTenantID.String(), resp.PrimaryTenant.TenantID)
	assert.Len(t, resp.AccessibleTenants, 2)
	assert.Equal(t, "Agency 1", resp.AccessibleTenants[0].Name)
	assert.Equal(t, "full_admin", resp.AccessibleTenants[0].AccessType)
	assert.Equal(t, "Agency 2", resp.AccessibleTenants[1].Name)
	assert.Equal(t, "read_only", resp.AccessibleTenants[1].AccessType)

	mockUserRepo.AssertExpectations(t)
	mockTenantRepo.AssertExpectations(t)
	mockAccessRepo.AssertExpectations(t)
}

func TestTenantContextService_ListAccessibleTenants_AgencyUser(t *testing.T) {
	ctx := context.Background()
	mockLogger := new(MockLogger)

	agencyTenantID := domain.NewID()
	userID := domain.NewID()

	// Mock user repository - agency user
	mockUserRepo := new(MockUserRepository)
	mockUser := &userDomain.User{
		AggregateRoot: domain.NewAggregateRoot(userID, agencyTenantID, domain.NewID()),
		Email:         mustParseEmail("user@agency.com"),
		FirstName:     "Agency",
		LastName:      "User",
	}
	mockUserRepo.On("FindByID", ctx, userID).Return(mockUser, nil)

	// Mock tenant repository
	mockTenantRepo := new(MockTenantRepository)
	agencyTenant := TestTenant{
		ID:     agencyTenantID,
		Name:   "My Agency",
		Status: "active",
	}
	mockTenantRepo.On("FindByID", ctx, agencyTenantID).Return(agencyTenant, nil)

	// Create service
	service := NewTenantContextService(
		mockUserRepo,
		mockTenantRepo,
		nil,
		nil,
		"test-secret",
		24*time.Hour,
		mockLogger,
	)

	// Test
	resp, err := service.ListAccessibleTenants(ctx, userID)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotNil(t, resp.PrimaryTenant)
	assert.Equal(t, agencyTenantID.String(), resp.PrimaryTenant.TenantID)
	assert.Equal(t, "My Agency", resp.PrimaryTenant.Name)
	assert.Empty(t, resp.AccessibleTenants) // Agency users can't switch tenants

	mockUserRepo.AssertExpectations(t)
	mockTenantRepo.AssertExpectations(t)
}

func TestTenantContextService_ReturnToHomeTenant(t *testing.T) {
	ctx := context.Background()
	mockLogger := new(MockLogger)
	setupLoggerMock(mockLogger)

	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := domain.NewID()

	// Mock user repository
	mockUserRepo := new(MockUserRepository)
	mockUser := &userDomain.User{
		AggregateRoot: domain.NewAggregateRoot(userID, systemTenantID, domain.NewID()),
		Email:         mustParseEmail("admin@system.com"),
		FirstName:     "System",
		LastName:      "Admin",
	}
	mockUserRepo.On("FindByID", ctx, userID).Return(mockUser, nil)

	// Mock tenant repository
	mockTenantRepo := new(MockTenantRepository)
	systemTenant := TestTenant{
		ID:     systemTenantID,
		Name:   "System Tenant",
		Status: "active",
	}
	mockTenantRepo.On("FindByID", ctx, systemTenantID).Return(systemTenant, nil)

	// Mock access repository
	mockAccessRepo := new(MockCrossTenantAccessRepository)
	mockAccessRepo.On("FindActiveByUser", ctx, userID).Return([]*userDomain.CrossTenantAccess{}, nil)

	// Create service
	service := NewTenantContextService(
		mockUserRepo,
		mockTenantRepo,
		nil,
		mockAccessRepo,
		"test-secret",
		24*time.Hour,
		mockLogger,
	)

	// Test
	resp, err := service.ReturnToHomeTenant(ctx, userID)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, systemTenantID.String(), resp.CurrentTenantID)
	assert.Equal(t, "home", resp.AccessType)

	mockUserRepo.AssertExpectations(t)
	mockTenantRepo.AssertExpectations(t)
}

// Helper function to replace missing domain.MustParseEmail
func mustParseEmail(email string) domain.Email {
	e, err := domain.NewEmail(email)
	if err != nil {
		panic(err)
	}
	return e
}