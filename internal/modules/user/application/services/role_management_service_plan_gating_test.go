package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// --- fakes for the S4.5 plan-gating ports ------------------------------------

type fakeQuota struct {
	ok  bool
	err error
}

func (f fakeQuota) WithinQuota(_ context.Context, _ domain.ID, _ string, _ int64) (bool, error) {
	return f.ok, f.err
}

type fakeCustomRoleCounter struct {
	n   int64
	err error
}

func (f fakeCustomRoleCounter) CountCustomRoles(_ context.Context, _ domain.ID) (int64, error) {
	return f.n, f.err
}

type fakeModules struct{ enabled map[string]bool }

func (f fakeModules) ModuleEnabled(_ context.Context, _ domain.ID, moduleCode string) (bool, error) {
	return f.enabled[moduleCode], nil
}

// newGatedService builds a RoleManagementService with the common mocks + a system-admin creator wired so
// validateRoleCreation passes and the slug is free.
func newGatedService(t *testing.T, tenantID, creatorID domain.ID) (*RoleManagementService, *MockRoleRepository) {
	t.Helper()
	roleRepo := &MockRoleRepository{}
	userRepo := &MockUserRepository{}
	permRepo := &MockPermissionRepository{}
	logger := &MockLogger{}
	setupLoggerMock(logger)

	userRepo.On("FindByID", mock.Anything, creatorID).Return(createSystemAdminUser(), nil).Maybe()
	roleRepo.On("FindBySlug", mock.Anything, tenantID, mock.Anything).
		Return(nil, domain.NewDomainError("not_found", "role not found")).Maybe()
	// permission lookups for the ceiling: vendors:read -> category "vendors"; renters:read -> "renters".
	permRepo.On("FindBySlugBypassRLS", mock.Anything, "vendors:read").
		Return(&userDomain.Permission{Slug: "vendors:read", Category: "vendors"}, nil).Maybe()
	permRepo.On("FindBySlugBypassRLS", mock.Anything, "renters:read").
		Return(&userDomain.Permission{Slug: "renters:read", Category: "renters"}, nil).Maybe()
	// assignPermissionsToRole (post-create) resolves via FindBySlug then roleRepo.AssignPermission.
	permRepo.On("FindBySlug", mock.Anything, mock.Anything).
		Return(&userDomain.Permission{Slug: "renters:read", Category: "renters"}, nil).Maybe()
	roleRepo.On("AssignPermission", mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()

	svc := NewRoleManagementService(roleRepo, userRepo, permRepo, &MockEventBus{}, logger)
	return svc, roleRepo
}

func baseReq(tenantID, creatorID domain.ID) CreateRoleRequest {
	return CreateRoleRequest{
		TenantID:          tenantID,
		Name:              "Regional Lead",
		Slug:              "regional_lead",
		Description:       "custom role",
		Category:          "agency",
		UIProfile:         "agency_dashboard",
		OrganizationLevel: 3,
		CreatedBy:         creatorID,
	}
}

func TestCreateRole_CustomRoleQuotaExceeded(t *testing.T) {
	tenantID, creatorID := domain.NewID(), domain.NewID()
	svc, roleRepo := newGatedService(t, tenantID, creatorID)
	svc.SetQuotaChecker(fakeQuota{ok: false})                     // over cap
	svc.SetCustomRoleCounter(fakeCustomRoleCounter{n: 0})         // starter cap = 0
	svc.SetModuleChecker(fakeModules{enabled: map[string]bool{}}) // unused

	role, err := svc.CreateRole(context.Background(), baseReq(tenantID, creatorID))

	assert.Nil(t, role)
	assert.ErrorIs(t, err, userDomain.ErrCustomRoleQuotaExceeded)
	roleRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestCreateRole_PermissionOutsidePlanModules(t *testing.T) {
	tenantID, creatorID := domain.NewID(), domain.NewID()
	svc, roleRepo := newGatedService(t, tenantID, creatorID)
	svc.SetQuotaChecker(fakeQuota{ok: true}) // quota passes; ceiling must still reject
	svc.SetCustomRoleCounter(fakeCustomRoleCounter{n: 0})
	svc.SetModuleChecker(fakeModules{enabled: map[string]bool{"renters": true, "vendors": false}})

	req := baseReq(tenantID, creatorID)
	req.PermissionSlugs = []string{"renters:read", "vendors:read"} // vendors module disabled

	role, err := svc.CreateRole(context.Background(), req)

	assert.Nil(t, role)
	assert.ErrorIs(t, err, userDomain.ErrPermissionOutsidePlanModules)
	roleRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestCreateRole_WithinQuotaAndModules_IsCustom(t *testing.T) {
	tenantID, creatorID := domain.NewID(), domain.NewID()
	svc, roleRepo := newGatedService(t, tenantID, creatorID)
	roleRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Role")).Return(nil).Once()
	svc.SetQuotaChecker(fakeQuota{ok: true})
	svc.SetCustomRoleCounter(fakeCustomRoleCounter{n: 1}) // under cap
	svc.SetModuleChecker(fakeModules{enabled: map[string]bool{"renters": true}})

	req := baseReq(tenantID, creatorID)
	req.PermissionSlugs = []string{"renters:read"} // allowed module

	role, err := svc.CreateRole(context.Background(), req)

	assert.NoError(t, err)
	if assert.NotNil(t, role) {
		assert.True(t, role.IsCustom, "API-created role must be marked custom")
	}
	roleRepo.AssertExpectations(t)
}

// Ensures the gate is skipped when the ports are unwired (nil-safe).
func TestCreateRole_NilGates_NoPlanEnforcement(t *testing.T) {
	tenantID, creatorID := domain.NewID(), domain.NewID()
	svc, roleRepo := newGatedService(t, tenantID, creatorID)
	roleRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Role")).Return(nil).Once()

	req := baseReq(tenantID, creatorID)
	req.PermissionSlugs = []string{"vendors:read"} // would be gated if a ModuleChecker were wired

	role, err := svc.CreateRole(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, role)
	// sanity: no stray error type
	assert.False(t, errors.Is(err, userDomain.ErrCustomRoleQuotaExceeded))
}
