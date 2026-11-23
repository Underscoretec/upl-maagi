package services

import (
	"context"
	"errors"
	"testing"

	"maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// Mocks
// ============================================================================

// mockWorkflowDefinitionRepo implements domain.WorkflowDefinitionRepository.
type mockWorkflowDefinitionRepo struct {
	mock.Mock
}

func (m *mockWorkflowDefinitionRepo) GetByWorkflowType(ctx context.Context, workflowType string) (*domain.WorkflowDefinition, error) {
	args := m.Called(ctx, workflowType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.WorkflowDefinition), args.Error(1)
}

func (m *mockWorkflowDefinitionRepo) List(ctx context.Context) ([]domain.WorkflowDefinition, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.WorkflowDefinition), args.Error(1)
}

func (m *mockWorkflowDefinitionRepo) Create(ctx context.Context, def *domain.WorkflowDefinition) error {
	args := m.Called(ctx, def)
	return args.Error(0)
}

func (m *mockWorkflowDefinitionRepo) Update(ctx context.Context, def *domain.WorkflowDefinition) error {
	args := m.Called(ctx, def)
	return args.Error(0)
}

func (m *mockWorkflowDefinitionRepo) GetByID(ctx context.Context, id domain.ID) (*domain.WorkflowDefinition, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.WorkflowDefinition), args.Error(1)
}

func (m *mockWorkflowDefinitionRepo) ListAll(ctx context.Context) ([]domain.WorkflowDefinition, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.WorkflowDefinition), args.Error(1)
}

// mockRegulatoryProfileRepo implements domain.RegulatoryProfileRepository.
type mockRegulatoryProfileRepo struct {
	mock.Mock
}

func (m *mockRegulatoryProfileRepo) GetByID(ctx context.Context, id string) (*domain.RegulatoryProfile, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.RegulatoryProfile), args.Error(1)
}

func (m *mockRegulatoryProfileRepo) GetByCountry(ctx context.Context, country string) (*domain.RegulatoryProfile, error) {
	args := m.Called(ctx, country)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.RegulatoryProfile), args.Error(1)
}

func (m *mockRegulatoryProfileRepo) GetMostSpecificByCountry(ctx context.Context, country string) (*domain.RegulatoryProfile, error) {
	args := m.Called(ctx, country)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.RegulatoryProfile), args.Error(1)
}

func (m *mockRegulatoryProfileRepo) List(ctx context.Context) ([]domain.RegulatoryProfile, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.RegulatoryProfile), args.Error(1)
}

func (m *mockRegulatoryProfileRepo) Create(ctx context.Context, profile *domain.RegulatoryProfile) error {
	args := m.Called(ctx, profile)
	return args.Error(0)
}

func (m *mockRegulatoryProfileRepo) Update(ctx context.Context, profile *domain.RegulatoryProfile) error {
	args := m.Called(ctx, profile)
	return args.Error(0)
}

// mockTenantWorkflowSettingsProvider implements TenantWorkflowSettingsProvider.
type mockTenantWorkflowSettingsProvider struct {
	mock.Mock
}

func (m *mockTenantWorkflowSettingsProvider) GetCountry(ctx context.Context, tenantID domain.ID) (string, error) {
	args := m.Called(ctx, tenantID)
	return args.String(0), args.Error(1)
}

func (m *mockTenantWorkflowSettingsProvider) GetWorkflowOverrides(ctx context.Context, tenantID domain.ID, workflowType string) (*domain.TenantWorkflowOverrides, error) {
	args := m.Called(ctx, tenantID, workflowType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.TenantWorkflowOverrides), args.Error(1)
}

func (m *mockTenantWorkflowSettingsProvider) SaveWorkflowOverrides(ctx context.Context, tenantID domain.ID, workflowType string, overrides *domain.TenantWorkflowOverrides) error {
	args := m.Called(ctx, tenantID, workflowType, overrides)
	return args.Error(0)
}

// ============================================================================
// Test helpers
// ============================================================================

// testLeaseDefinition returns a representative WorkflowDefinition for a lease
// workflow. "draft" and "active" are required; the other three are optional.
func testLeaseDefinition() *domain.WorkflowDefinition {
	return &domain.WorkflowDefinition{
		ID:           domain.NewID(),
		WorkflowType: "lease",
		Name:         "Lease Workflow",
		Module:       "rental",
		Version:      1,
		Stages: []domain.StageConfig{
			{ID: "draft", Required: true, Label: "Draft"},
			{ID: "pending_review", Required: false, Label: "Pending Review"},
			{ID: "approved", Required: false, Label: "Approved"},
			{ID: "active", Required: true, Label: "Active"},
			{ID: "completed", Required: false, Label: "Completed"},
		},
		UniversalTransitions: []string{"rejected", "cancelled"},
		TerminalStates:       []string{"completed", "rejected", "cancelled"},
		ReopenableStates:     []string{"rejected"},
		SuspendableStates:    []string{"active"},
		IsActive:             true,
	}
}

// ============================================================================
// WorkflowConfigService.ResolveWorkflow tests
// ============================================================================

func TestResolveWorkflow_NoOverrides(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	def := testLeaseDefinition()

	workflowRepo := new(mockWorkflowDefinitionRepo)
	regulatoryRepo := new(mockRegulatoryProfileRepo)
	tenantProvider := new(mockTenantWorkflowSettingsProvider)

	workflowRepo.On("GetByWorkflowType", ctx, "lease").Return(def, nil)
	tenantProvider.On("GetCountry", ctx, tenantID).Return("FR", nil)
	regulatoryRepo.On("GetByCountry", ctx, "FR").Return((*domain.RegulatoryProfile)(nil), domain.ErrNotFound)
	tenantProvider.On("GetWorkflowOverrides", ctx, tenantID, "lease").Return((*domain.TenantWorkflowOverrides)(nil), nil)

	svc := NewWorkflowConfigService(workflowRepo, regulatoryRepo, tenantProvider)
	eff, err := svc.ResolveWorkflow(ctx, tenantID, "lease")

	require.NoError(t, err)
	require.NotNil(t, eff)
	assert.Equal(t, "lease", eff.WorkflowType)
	// All five stages must be present when there are no overrides.
	assert.Len(t, eff.ActiveStages, 5)

	workflowRepo.AssertExpectations(t)
	regulatoryRepo.AssertExpectations(t)
	tenantProvider.AssertExpectations(t)
}

func TestResolveWorkflow_RegulatoryProfileApplied(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	def := testLeaseDefinition()

	// Regulatory profile for country "FR" disables the optional pending_review stage.
	regulatoryProfile := &domain.RegulatoryProfile{
		ID:        "eu-france",
		Name:      "France",
		Region:    "Europe",
		Countries: []string{"FR"},
		Config: domain.RegulatoryProfileConfig{
			Workflows: map[string]domain.TenantWorkflowOverrides{
				"lease": {
					EnabledStages: map[string]bool{
						"pending_review": false,
					},
				},
			},
		},
		IsActive: true,
	}

	workflowRepo := new(mockWorkflowDefinitionRepo)
	regulatoryRepo := new(mockRegulatoryProfileRepo)
	tenantProvider := new(mockTenantWorkflowSettingsProvider)

	workflowRepo.On("GetByWorkflowType", ctx, "lease").Return(def, nil)
	tenantProvider.On("GetCountry", ctx, tenantID).Return("FR", nil)
	regulatoryRepo.On("GetByCountry", ctx, "FR").Return(regulatoryProfile, nil)
	tenantProvider.On("GetWorkflowOverrides", ctx, tenantID, "lease").Return((*domain.TenantWorkflowOverrides)(nil), nil)

	svc := NewWorkflowConfigService(workflowRepo, regulatoryRepo, tenantProvider)
	eff, err := svc.ResolveWorkflow(ctx, tenantID, "lease")

	require.NoError(t, err)
	require.NotNil(t, eff)

	// pending_review must be absent; the other four stages remain.
	activeIDs := stageIDs(eff.ActiveStages)
	assert.Len(t, eff.ActiveStages, 4)
	assert.NotContains(t, activeIDs, "pending_review")
	assert.Contains(t, activeIDs, "draft")
	assert.Contains(t, activeIDs, "approved")
	assert.Contains(t, activeIDs, "active")
	assert.Contains(t, activeIDs, "completed")

	workflowRepo.AssertExpectations(t)
	regulatoryRepo.AssertExpectations(t)
	tenantProvider.AssertExpectations(t)
}

func TestResolveWorkflow_TenantOverridesApplied(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	def := testLeaseDefinition()

	// No regulatory profile for this country.
	workflowRepo := new(mockWorkflowDefinitionRepo)
	regulatoryRepo := new(mockRegulatoryProfileRepo)
	tenantProvider := new(mockTenantWorkflowSettingsProvider)

	// Tenant disables both approved and completed.
	tenantOvr := &domain.TenantWorkflowOverrides{
		EnabledStages: map[string]bool{
			"approved":  false,
			"completed": false,
		},
	}

	workflowRepo.On("GetByWorkflowType", ctx, "lease").Return(def, nil)
	tenantProvider.On("GetCountry", ctx, tenantID).Return("SN", nil)
	regulatoryRepo.On("GetByCountry", ctx, "SN").Return((*domain.RegulatoryProfile)(nil), domain.ErrNotFound)
	tenantProvider.On("GetWorkflowOverrides", ctx, tenantID, "lease").Return(tenantOvr, nil)

	svc := NewWorkflowConfigService(workflowRepo, regulatoryRepo, tenantProvider)
	eff, err := svc.ResolveWorkflow(ctx, tenantID, "lease")

	require.NoError(t, err)
	require.NotNil(t, eff)

	activeIDs := stageIDs(eff.ActiveStages)
	// approved and completed must be disabled; required stages and pending_review remain.
	assert.Len(t, eff.ActiveStages, 3)
	assert.Contains(t, activeIDs, "draft")
	assert.Contains(t, activeIDs, "pending_review")
	assert.Contains(t, activeIDs, "active")
	assert.NotContains(t, activeIDs, "approved")
	assert.NotContains(t, activeIDs, "completed")

	workflowRepo.AssertExpectations(t)
	regulatoryRepo.AssertExpectations(t)
	tenantProvider.AssertExpectations(t)
}

func TestResolveWorkflow_TenantOverridesTakePrecedence(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	def := testLeaseDefinition()

	// Regulatory profile disables pending_review AND approved.
	regulatoryProfile := &domain.RegulatoryProfile{
		ID:        "eu-france",
		Name:      "France",
		Region:    "Europe",
		Countries: []string{"FR"},
		Config: domain.RegulatoryProfileConfig{
			Workflows: map[string]domain.TenantWorkflowOverrides{
				"lease": {
					EnabledStages: map[string]bool{
						"pending_review": false,
						"approved":       false,
					},
				},
			},
		},
		IsActive: true,
	}

	// Tenant re-enables approved (overriding the regulatory profile).
	tenantOvr := &domain.TenantWorkflowOverrides{
		EnabledStages: map[string]bool{
			"approved": true,
		},
	}

	workflowRepo := new(mockWorkflowDefinitionRepo)
	regulatoryRepo := new(mockRegulatoryProfileRepo)
	tenantProvider := new(mockTenantWorkflowSettingsProvider)

	workflowRepo.On("GetByWorkflowType", ctx, "lease").Return(def, nil)
	tenantProvider.On("GetCountry", ctx, tenantID).Return("FR", nil)
	regulatoryRepo.On("GetByCountry", ctx, "FR").Return(regulatoryProfile, nil)
	tenantProvider.On("GetWorkflowOverrides", ctx, tenantID, "lease").Return(tenantOvr, nil)

	svc := NewWorkflowConfigService(workflowRepo, regulatoryRepo, tenantProvider)
	eff, err := svc.ResolveWorkflow(ctx, tenantID, "lease")

	require.NoError(t, err)
	require.NotNil(t, eff)

	activeIDs := stageIDs(eff.ActiveStages)
	// pending_review is still off (regulatory, not overridden by tenant).
	// approved is back on (tenant overrides the regulatory profile).
	assert.NotContains(t, activeIDs, "pending_review")
	assert.Contains(t, activeIDs, "approved")
	assert.Len(t, eff.ActiveStages, 4)

	workflowRepo.AssertExpectations(t)
	regulatoryRepo.AssertExpectations(t)
	tenantProvider.AssertExpectations(t)
}

func TestResolveWorkflow_UnknownWorkflowType(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()

	workflowRepo := new(mockWorkflowDefinitionRepo)
	regulatoryRepo := new(mockRegulatoryProfileRepo)
	tenantProvider := new(mockTenantWorkflowSettingsProvider)

	workflowRepo.On("GetByWorkflowType", ctx, "unknown_type").Return((*domain.WorkflowDefinition)(nil), domain.ErrNotFound)

	svc := NewWorkflowConfigService(workflowRepo, regulatoryRepo, tenantProvider)
	eff, err := svc.ResolveWorkflow(ctx, tenantID, "unknown_type")

	assert.Error(t, err)
	assert.Nil(t, eff)
	assert.True(t, errors.Is(err, domain.ErrNotFound))

	workflowRepo.AssertExpectations(t)
	// regulatory and tenant provider must not be called when definition lookup fails.
	regulatoryRepo.AssertNotCalled(t, "GetByCountry", mock.Anything, mock.Anything)
	tenantProvider.AssertNotCalled(t, "GetCountry", mock.Anything, mock.Anything)
}

func TestResolveWorkflow_GracefulDegradation(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.NewID()
	def := testLeaseDefinition()

	// GetCountry returns an error (e.g. tenant not found).
	workflowRepo := new(mockWorkflowDefinitionRepo)
	regulatoryRepo := new(mockRegulatoryProfileRepo)
	tenantProvider := new(mockTenantWorkflowSettingsProvider)

	workflowRepo.On("GetByWorkflowType", ctx, "lease").Return(def, nil)
	tenantProvider.On("GetCountry", ctx, tenantID).Return("", errors.New("tenant not found"))
	// When GetCountry fails, GetWorkflowOverrides is still attempted.
	tenantProvider.On("GetWorkflowOverrides", ctx, tenantID, "lease").Return((*domain.TenantWorkflowOverrides)(nil), nil)

	svc := NewWorkflowConfigService(workflowRepo, regulatoryRepo, tenantProvider)
	eff, err := svc.ResolveWorkflow(ctx, tenantID, "lease")

	// Must succeed and return the platform defaults (all stages active).
	require.NoError(t, err)
	require.NotNil(t, eff)
	assert.Len(t, eff.ActiveStages, 5, "platform defaults should be returned when country lookup fails")

	workflowRepo.AssertExpectations(t)
	regulatoryRepo.AssertNotCalled(t, "GetByCountry", mock.Anything, mock.Anything)
	tenantProvider.AssertExpectations(t)
}

// ============================================================================
// WorkflowConfigService.GetWorkflowDefinition tests
// ============================================================================

func TestGetWorkflowDefinition(t *testing.T) {
	ctx := context.Background()
	def := testLeaseDefinition()

	workflowRepo := new(mockWorkflowDefinitionRepo)
	regulatoryRepo := new(mockRegulatoryProfileRepo)

	workflowRepo.On("GetByWorkflowType", ctx, "lease").Return(def, nil)

	svc := NewWorkflowConfigService(workflowRepo, regulatoryRepo, nil)
	result, err := svc.GetWorkflowDefinition(ctx, "lease")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, def.WorkflowType, result.WorkflowType)
	assert.Equal(t, def.ID, result.ID)
	assert.Len(t, result.Stages, 5)

	workflowRepo.AssertExpectations(t)
}

func TestGetWorkflowDefinition_NotFound(t *testing.T) {
	ctx := context.Background()

	workflowRepo := new(mockWorkflowDefinitionRepo)
	regulatoryRepo := new(mockRegulatoryProfileRepo)

	workflowRepo.On("GetByWorkflowType", ctx, "nonexistent").Return((*domain.WorkflowDefinition)(nil), domain.ErrNotFound)

	svc := NewWorkflowConfigService(workflowRepo, regulatoryRepo, nil)
	result, err := svc.GetWorkflowDefinition(ctx, "nonexistent")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, errors.Is(err, domain.ErrNotFound))

	workflowRepo.AssertExpectations(t)
}

// ============================================================================
// Internal helpers
// ============================================================================

// stageIDs extracts a slice of stage ID strings from a slice of StageConfig.
// Used to write cleaner assertions that are not sensitive to stage ordering.
func stageIDs(stages []domain.StageConfig) []string {
	ids := make([]string, 0, len(stages))
	for _, s := range stages {
		ids = append(ids, s.ID)
	}
	return ids
}

// Config schema & versioning Phase 2 — interface stubs (unused by this test).
func (*mockRegulatoryProfileRepo) ListVersions(_ context.Context, _ string) ([]domain.RegulatoryProfileVersion, error) {
	return nil, nil
}
func (*mockRegulatoryProfileRepo) Rollback(_ context.Context, _ string, _ int, _ *domain.ID, _ string) (*domain.RegulatoryProfile, error) {
	return nil, nil
}
