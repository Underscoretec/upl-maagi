package eventhandlers

import (
	"context"
	"errors"
	"testing"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	"maagi/internal/shared/infrastructure/messaging/inbox/inboxtest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockRoleTemplateService is a mock implementation of RoleTemplateService
type MockRoleTemplateService struct {
	mock.Mock
}

func (m *MockRoleTemplateService) ProvisionRoles(ctx context.Context, tenantID domain.ID, templateType, planType string) error {
	args := m.Called(ctx, tenantID, templateType, planType)
	return args.Error(0)
}

func (m *MockRoleTemplateService) CountRolesForTenant(ctx context.Context, tenantID domain.ID) (int, error) {
	args := m.Called(ctx, tenantID)
	return args.Int(0), args.Error(1)
}

func (m *MockRoleTemplateService) LoadTemplate(templateType, planType string) (interface{}, error) {
	args := m.Called(templateType, planType)
	return args.Get(0), args.Error(1)
}

func (m *MockRoleTemplateService) GetTenantCreatorRole(templateType, planType string) (string, error) {
	args := m.Called(templateType, planType)
	return args.String(0), args.Error(1)
}

func TestNewRoleProvisioningHandler(t *testing.T) {
	mockService := new(MockRoleTemplateService)
	logger := logger.NewTestDomainLogger()

	handler := NewRoleProvisioningHandler(mockService, logger, (*inbox.InboxStore)(nil), nil)

	assert.NotNil(t, handler)
	assert.NotNil(t, handler.roleTemplateService)
	assert.NotNil(t, handler.logger)
}

func TestGetEventType(t *testing.T) {
	mockService := new(MockRoleTemplateService)
	logger := logger.NewTestDomainLogger()
	handler := NewRoleProvisioningHandler(mockService, logger, (*inbox.InboxStore)(nil), nil)

	assert.Equal(t, "tenant.created", handler.GetEventType())
}

func TestGetHandlerName(t *testing.T) {
	mockService := new(MockRoleTemplateService)
	logger := logger.NewTestDomainLogger()
	handler := NewRoleProvisioningHandler(mockService, logger, (*inbox.InboxStore)(nil), nil)

	assert.Equal(t, "RoleProvisioningHandler", handler.GetHandlerName())
}

func TestHandle_Success(t *testing.T) {
	// Setup mock dependencies
	mockService := new(MockRoleTemplateService)
	logger := logger.NewTestDomainLogger()

	// Create an in-memory test database for inbox store
	inboxStore := inboxtest.NewFake()

	handler := NewRoleProvisioningHandler(mockService, logger, inboxStore, nil)

	ctx := context.Background()
	tenantID := domain.NewID()

	event := tenantDomain.NewEnhancedTenantCreatedEvent(
		tenantID,
		"Test Tenant",
		"test-tenant",
		"admin@test.com",
		"Admin",
		"User",
		"starter",
		"real-estate",
		"system",
		"en",
	)

	// Mock successful provisioning - use mock.Anything for context due to context wrapping
	mockService.On("ProvisionRoles", mock.Anything, tenantID, "real-estate", "starter").Return(nil)
	mockService.On("CountRolesForTenant", mock.Anything, tenantID).Return(4, nil)

	err := handler.Handle(ctx, event)

	require.NoError(t, err)
	mockService.AssertExpectations(t)
}

func TestHandle_ProfessionalPlan(t *testing.T) {
	mockService := new(MockRoleTemplateService)
	logger := logger.NewTestDomainLogger()
	inboxStore := inboxtest.NewFake()
	handler := NewRoleProvisioningHandler(mockService, logger, inboxStore, nil)

	ctx := context.Background()
	tenantID := domain.NewID()

	event := tenantDomain.NewEnhancedTenantCreatedEvent(
		tenantID,
		"Pro Agency",
		"pro-agency",
		"admin@pro.com",
		"Pro",
		"Admin",
		"professional",
		"real-estate",
		"system",
		"en",
	)

	// Mock successful provisioning with professional plan
	mockService.On("ProvisionRoles", mock.Anything, tenantID, "real-estate", "professional").Return(nil)
	mockService.On("CountRolesForTenant", mock.Anything, tenantID).Return(7, nil)

	err := handler.Handle(ctx, event)

	require.NoError(t, err)
	mockService.AssertExpectations(t)
}

func TestHandle_EnterprisePlan(t *testing.T) {
	mockService := new(MockRoleTemplateService)
	logger := logger.NewTestDomainLogger()
	inboxStore := inboxtest.NewFake()
	handler := NewRoleProvisioningHandler(mockService, logger, inboxStore, nil)

	ctx := context.Background()
	tenantID := domain.NewID()

	event := tenantDomain.NewEnhancedTenantCreatedEvent(
		tenantID,
		"Enterprise Corp",
		"enterprise-corp",
		"admin@enterprise.com",
		"Enterprise",
		"Admin",
		"enterprise",
		"real-estate",
		"system",
		"en",
	)

	// Mock successful provisioning with enterprise plan
	mockService.On("ProvisionRoles", mock.Anything, tenantID, "real-estate", "enterprise").Return(nil)
	mockService.On("CountRolesForTenant", mock.Anything, tenantID).Return(12, nil)

	err := handler.Handle(ctx, event)

	require.NoError(t, err)
	mockService.AssertExpectations(t)
}

func TestHandle_DefaultsWhenMissing(t *testing.T) {
	mockService := new(MockRoleTemplateService)
	logger := logger.NewTestDomainLogger()
	inboxStore := inboxtest.NewFake()
	handler := NewRoleProvisioningHandler(mockService, logger, inboxStore, nil)

	ctx := context.Background()
	tenantID := domain.NewID()

	// Create event with empty plan and template
	event := tenantDomain.NewEnhancedTenantCreatedEvent(
		tenantID,
		"Default Tenant",
		"default-tenant",
		"admin@default.com",
		"Default",
		"Admin",
		"", // Empty plan type
		"", // Empty template
		"system",
		"en",
	)

	// Should default to starter plan and real-estate template
	mockService.On("ProvisionRoles", mock.Anything, tenantID, "real-estate", "starter").Return(nil)
	mockService.On("CountRolesForTenant", mock.Anything, tenantID).Return(4, nil)

	err := handler.Handle(ctx, event)

	require.NoError(t, err)
	mockService.AssertExpectations(t)
}

func TestHandle_ProvisioningFailure(t *testing.T) {
	mockService := new(MockRoleTemplateService)
	logger := logger.NewTestDomainLogger()
	inboxStore := inboxtest.NewFake()
	handler := NewRoleProvisioningHandler(mockService, logger, inboxStore, nil)

	ctx := context.Background()
	tenantID := domain.NewID()

	event := tenantDomain.NewEnhancedTenantCreatedEvent(
		tenantID,
		"Failing Tenant",
		"failing-tenant",
		"admin@fail.com",
		"Fail",
		"Admin",
		"starter",
		"real-estate",
		"system",
		"en",
	)

	// Mock provisioning failure
	provisioningError := errors.New("template not found")
	mockService.On("ProvisionRoles", mock.Anything, tenantID, "real-estate", "starter").Return(provisioningError)

	err := handler.Handle(ctx, event)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to provision roles")
	mockService.AssertExpectations(t)
}

func TestHandle_WrongEventType(t *testing.T) {
	mockService := new(MockRoleTemplateService)
	logger := logger.NewTestDomainLogger()
	inboxStore := inboxtest.NewFake()
	handler := NewRoleProvisioningHandler(mockService, logger, inboxStore, nil)

	ctx := context.Background()

	// Create a different event type with wrong payload structure
	// The handler will try to unmarshal to TenantCreatedEvent and get default values
	// This will cause provisioning to happen with default template/plan
	// So we need to expect that call
	wrongEvent := domain.NewBaseDomainEvent("wrong.event", domain.NewID(), "wrong", domain.ID{}, domain.NewID())

	// Since the payload is empty, it will use defaults (real-estate, starter)
	tenantID := wrongEvent.GetAggregateID()
	mockService.On("ProvisionRoles", mock.Anything, tenantID, "real-estate", "starter").Return(errors.New("provisioning failed"))

	err := handler.Handle(ctx, &wrongEvent)

	// Should get an error from provisioning
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to provision roles")
	mockService.AssertExpectations(t)
}

func TestNormalizePlanType(t *testing.T) {
	mockService := new(MockRoleTemplateService)
	logger := logger.NewTestDomainLogger()
	handler := NewRoleProvisioningHandler(mockService, logger, (*inbox.InboxStore)(nil), nil)

	tests := []struct {
		input    string
		expected string
	}{
		{"starter", "starter"},
		{"Starter", "starter"},
		{"basic", "starter"},
		{"Basic", "starter"},
		{"professional", "professional"},
		{"Professional", "professional"},
		{"pro", "professional"},
		{"Pro", "professional"},
		{"enterprise", "enterprise"},
		{"Enterprise", "enterprise"},
		{"premium", "enterprise"},
		{"Premium", "enterprise"},
		{"unknown", "starter"},
		{"invalid-plan", "starter"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := handler.normalizePlanType(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestHandle_CountRolesFailure(t *testing.T) {
	mockService := new(MockRoleTemplateService)
	logger := logger.NewTestDomainLogger()
	inboxStore := inboxtest.NewFake()
	handler := NewRoleProvisioningHandler(mockService, logger, inboxStore, nil)

	ctx := context.Background()
	tenantID := domain.NewID()

	event := tenantDomain.NewEnhancedTenantCreatedEvent(
		tenantID,
		"Test Tenant",
		"test-tenant",
		"admin@test.com",
		"Admin",
		"User",
		"starter",
		"real-estate",
		"system",
		"en",
	)

	// Mock successful provisioning but failed count
	mockService.On("ProvisionRoles", mock.Anything, tenantID, "real-estate", "starter").Return(nil)
	mockService.On("CountRolesForTenant", mock.Anything, tenantID).Return(0, errors.New("count failed"))

	// Should still succeed even if count fails (it's just logging)
	err := handler.Handle(ctx, event)

	require.NoError(t, err)
	mockService.AssertExpectations(t)
}
