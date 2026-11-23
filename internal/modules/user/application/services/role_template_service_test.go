package services

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	userdomain "maagi/internal/modules/user/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Test fixtures
func createTestTemplate(t *testing.T, filename, content string) string {
	tmpDir := t.TempDir()
	filepath := filepath.Join(tmpDir, filename)
	err := os.WriteFile(filepath, []byte(content), 0644)
	require.NoError(t, err)
	return tmpDir
}

func TestNewRoleTemplateService(t *testing.T) {
	mockRoleRepo := new(MockRoleRepository)
	mockPermRepo := new(MockPermissionRepository)
	logger := logger.NewTestDomainLogger()

	service := NewRoleTemplateService(mockRoleRepo, mockPermRepo, logger)

	assert.NotNil(t, service)
	assert.Equal(t, "configs/roles", service.templateBaseDir)
	assert.NotNil(t, service.roleRepo)
	assert.NotNil(t, service.permissionRepo)
	assert.NotNil(t, service.logger)
}

func TestLoadTemplate_Success(t *testing.T) {
	templateYAML := `
template:
  name: "Test Template"
  plan_type: "starter"
  template_type: "real-estate"
  description: "Test template"
  version: "1.0"

roles:
  - name: "Test Role"
    slug: "test_role"
    description: "A test role"
    is_system_role: false
    category: "agency"
    ui_profile: "agency_dashboard"
    organization_level: 2
    department: "Test Department"
    permissions:
      - "users:read"
      - "users:write"
    metadata:
      features:
        - "test_feature"

default_assignments:
  tenant_creator_role: "test_role"
  default_internal_role: "test_role"
`

	tmpDir := createTestTemplate(t, "real-estate-starter.yaml", templateYAML)

	mockRoleRepo := new(MockRoleRepository)
	mockPermRepo := new(MockPermissionRepository)
	logger := logger.NewTestDomainLogger()

	service := NewRoleTemplateService(mockRoleRepo, mockPermRepo, logger)
	service.templateBaseDir = tmpDir

	template, err := service.LoadTemplate("real-estate", "starter")

	require.NoError(t, err)
	assert.Equal(t, "Test Template", template.Template.Name)
	assert.Equal(t, "starter", template.Template.PlanType)
	assert.Equal(t, "real-estate", template.Template.TemplateType)
	assert.Len(t, template.Roles, 1)
	assert.Equal(t, "Test Role", template.Roles[0].Name)
	assert.Equal(t, "test_role", template.Roles[0].Slug)
	assert.Len(t, template.Roles[0].Permissions, 2)
}

func TestLoadTemplate_FileNotFound(t *testing.T) {
	mockRoleRepo := new(MockRoleRepository)
	mockPermRepo := new(MockPermissionRepository)
	logger := logger.NewTestDomainLogger()

	service := NewRoleTemplateService(mockRoleRepo, mockPermRepo, logger)
	service.templateBaseDir = "/nonexistent/path"

	_, err := service.LoadTemplate("real-estate", "starter")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read template file")
}

func TestLoadTemplate_InvalidYAML(t *testing.T) {
	invalidYAML := `
template:
  name: "Test Template"
  - invalid yaml structure
`

	tmpDir := createTestTemplate(t, "real-estate-starter.yaml", invalidYAML)

	mockRoleRepo := new(MockRoleRepository)
	mockPermRepo := new(MockPermissionRepository)
	logger := logger.NewTestDomainLogger()

	service := NewRoleTemplateService(mockRoleRepo, mockPermRepo, logger)
	service.templateBaseDir = tmpDir

	_, err := service.LoadTemplate("real-estate", "starter")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse template YAML")
}

func TestValidateTemplate_MissingName(t *testing.T) {
	mockRoleRepo := new(MockRoleRepository)
	mockPermRepo := new(MockPermissionRepository)
	logger := logger.NewTestDomainLogger()

	service := NewRoleTemplateService(mockRoleRepo, mockPermRepo, logger)

	template := &RoleTemplate{}
	template.Template.PlanType = "starter"
	template.Template.TemplateType = "real-estate"
	template.Roles = []RoleDefinition{{Name: "Test", Slug: "test", Category: "agency", UIProfile: "dashboard"}}

	err := service.validateTemplate(template)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "template name is required")
}

func TestValidateTemplate_MissingRoles(t *testing.T) {
	mockRoleRepo := new(MockRoleRepository)
	mockPermRepo := new(MockPermissionRepository)
	logger := logger.NewTestDomainLogger()

	service := NewRoleTemplateService(mockRoleRepo, mockPermRepo, logger)

	template := &RoleTemplate{}
	template.Template.Name = "Test"
	template.Template.PlanType = "starter"
	template.Template.TemplateType = "real-estate"

	err := service.validateTemplate(template)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "must define at least one role")
}

func TestValidateTemplate_InvalidRole(t *testing.T) {
	mockRoleRepo := new(MockRoleRepository)
	mockPermRepo := new(MockPermissionRepository)
	logger := logger.NewTestDomainLogger()

	service := NewRoleTemplateService(mockRoleRepo, mockPermRepo, logger)

	template := &RoleTemplate{}
	template.Template.Name = "Test"
	template.Template.PlanType = "starter"
	template.Template.TemplateType = "real-estate"
	template.Roles = []RoleDefinition{{Name: "Test"}} // Missing required fields

	err := service.validateTemplate(template)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "slug is required")
}

func TestCategorizePermission(t *testing.T) {
	mockRoleRepo := new(MockRoleRepository)
	mockPermRepo := new(MockPermissionRepository)
	logger := logger.NewTestDomainLogger()

	service := NewRoleTemplateService(mockRoleRepo, mockPermRepo, logger)

	tests := []struct {
		resource string
		expected string
	}{
		{"users", "user_management"},
		{"roles", "user_management"},
		{"properties", "property_management"},
		{"listings", "property_management"},
		{"financial", "financial_management"},
		{"invoices", "financial_management"},
		{"maintenance", "maintenance"},
		{"reports", "reporting"},
		{"analytics", "reporting"},
		{"settings", "system_admin"},
		{"unknown_resource", "general"},
	}

	for _, tt := range tests {
		t.Run(tt.resource, func(t *testing.T) {
			category := service.categorizePermission(tt.resource)
			assert.Equal(t, tt.expected, category)
		})
	}
}

// Bug #461 forward fix: createPermissionFromSlug + getOrCreatePermission
// were removed. Catalog entries must be pre-seeded via migration; the
// provisioning path now looks them up via FindBySlugBypassRLS and skips
// (with an Error log) any slug not in the global catalog. The corresponding
// unit tests (TestCreatePermissionFromSlug_ValidFormat /
// TestCreatePermissionFromSlug_InvalidFormat) were removed alongside the
// helper functions they exercised.

func TestGetTenantCreatorRole(t *testing.T) {
	templateYAML := `
template:
  name: "Test Template"
  plan_type: "starter"
  template_type: "real-estate"
  description: "Test"
  version: "1.0"

roles:
  - name: "Admin"
    slug: "admin"
    description: "Admin role"
    is_system_role: false
    category: "agency"
    ui_profile: "admin_dashboard"
    organization_level: 1
    department: "Management"
    permissions: []

default_assignments:
  tenant_creator_role: "admin"
`

	tmpDir := createTestTemplate(t, "real-estate-starter.yaml", templateYAML)

	mockRoleRepo := new(MockRoleRepository)
	mockPermRepo := new(MockPermissionRepository)
	logger := logger.NewTestDomainLogger()

	service := NewRoleTemplateService(mockRoleRepo, mockPermRepo, logger)
	service.templateBaseDir = tmpDir

	roleSlug, err := service.GetTenantCreatorRole("real-estate", "starter")

	require.NoError(t, err)
	assert.Equal(t, "admin", roleSlug)
}

func TestCountRolesForTenant(t *testing.T) {
	mockRoleRepo := new(MockRoleRepository)
	mockPermRepo := new(MockPermissionRepository)
	logger := logger.NewTestDomainLogger()

	service := NewRoleTemplateService(mockRoleRepo, mockPermRepo, logger)

	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	mockRoles := []*userdomain.Role{
		{AggregateRoot: sharedDomain.AggregateRoot{Entity: sharedDomain.Entity{ID: sharedDomain.NewID()}}},
		{AggregateRoot: sharedDomain.AggregateRoot{Entity: sharedDomain.Entity{ID: sharedDomain.NewID()}}},
		{AggregateRoot: sharedDomain.AggregateRoot{Entity: sharedDomain.Entity{ID: sharedDomain.NewID()}}},
	}

	mockRoleRepo.On("FindByTenantID", mock.Anything, tenantID).Return(mockRoles, nil)

	count, err := service.CountRolesForTenant(ctx, tenantID)

	require.NoError(t, err)
	assert.Equal(t, 3, count)
	mockRoleRepo.AssertExpectations(t)
}

func TestProvisionRoles_Integration(t *testing.T) {
	// This test verifies the complete flow works but doesn't actually save to DB
	templateYAML := `
template:
  name: "Integration Test Template"
  plan_type: "starter"
  template_type: "real-estate"
  description: "Template for integration testing"
  version: "1.0"

roles:
  - name: "Agency Administrator"
    slug: "agency_administrator"
    description: "Agency admin role"
    is_system_role: false
    category: "agency"
    ui_profile: "agency_dashboard"
    organization_level: 2
    department: "Management"
    permissions:
      - "users:read"
      - "users:write"
      - "properties:read"
    metadata:
      features:
        - "user_management"
        - "property_management"

  - name: "Property Agent"
    slug: "property_agent"
    description: "Agent role"
    is_system_role: false
    category: "agency"
    ui_profile: "property_dashboard"
    organization_level: 4
    department: "Leasing"
    permissions:
      - "properties:read"
      - "properties:write"
    metadata:
      features:
        - "property_listing"

default_assignments:
  tenant_creator_role: "agency_administrator"
  default_internal_role: "property_agent"
`

	tmpDir := createTestTemplate(t, "real-estate-starter.yaml", templateYAML)

	mockRoleRepo := new(MockRoleRepository)
	mockPermRepo := new(MockPermissionRepository)
	logger := logger.NewTestDomainLogger()

	service := NewRoleTemplateService(mockRoleRepo, mockPermRepo, logger)
	service.templateBaseDir = tmpDir

	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	// Permissions are looked up from the global catalog (pre-seeded via migration).
	// Bug #461 forward fix: provisioning no longer creates permissions on the fly;
	// missing slugs are logged and skipped.
	mockPermRepo.On("FindBySlugBypassRLS", mock.Anything, mock.Anything).Return(nil, sharedDomain.ErrNotFound)

	// Mock role lookups to return not found (so they get created)
	mockRoleRepo.On("FindBySlug", mock.Anything, tenantID, mock.Anything).Return(nil, sharedDomain.NewDomainError("not_found", "role not found"))

	// Mock role creation
	mockRoleRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Role")).Return(nil)

	// Mock permission attachment diff (no existing permissions; all lookups miss above)
	mockRoleRepo.On("ListAttachedPermissionIDs", mock.Anything, mock.AnythingOfType("domain.ID")).Return([]sharedDomain.ID{}, nil)

	err := service.ProvisionRoles(ctx, tenantID, "real-estate", "starter")

	require.NoError(t, err)

	// Verify Create was called for roles (should be 2 roles)
	mockRoleRepo.AssertNumberOfCalls(t, "Create", 2)
}