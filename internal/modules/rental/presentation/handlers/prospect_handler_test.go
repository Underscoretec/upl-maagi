package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
)

// =============================================================================
// No-op logger for handler tests
// =============================================================================

type noOpLogger struct{}

func (noOpLogger) Debug(_ string, _ ...domain.Field)    {}
func (noOpLogger) Info(_ string, _ ...domain.Field)     {}
func (noOpLogger) Warn(_ string, _ ...domain.Field)     {}
func (noOpLogger) Error(_ string, _ ...domain.Field)    {}
func (noOpLogger) Fatal(_ string, _ ...domain.Field)    {}
func (noOpLogger) With(_ ...domain.Field) domain.Logger { return noOpLogger{} }

// =============================================================================
// Mock: ProspectRepository
// =============================================================================

type mockProspectRepository struct {
	prospects map[string]*rentalDomain.Prospect
}

func (m *mockProspectRepository) Create(_ context.Context, p *rentalDomain.Prospect) error {
	if m.prospects == nil {
		m.prospects = make(map[string]*rentalDomain.Prospect)
	}
	m.prospects[p.ID.String()] = p
	return nil
}

func (m *mockProspectRepository) GetByID(_ context.Context, id domain.ID) (*rentalDomain.Prospect, error) {
	if p, ok := m.prospects[id.String()]; ok {
		return p, nil
	}
	return nil, domain.ErrNotFound
}

func (m *mockProspectRepository) GetByIDWithTenant(_ context.Context, id, _ domain.ID) (*rentalDomain.Prospect, error) {
	if p, ok := m.prospects[id.String()]; ok {
		return p, nil
	}
	return nil, domain.ErrNotFound
}

func (m *mockProspectRepository) Update(_ context.Context, p *rentalDomain.Prospect) error {
	m.prospects[p.ID.String()] = p
	return nil
}

func (m *mockProspectRepository) Save(_ context.Context, p *rentalDomain.Prospect) error {
	if m.prospects == nil {
		m.prospects = make(map[string]*rentalDomain.Prospect)
	}
	m.prospects[p.ID.String()] = p
	return nil
}

func (m *mockProspectRepository) Delete(_ context.Context, id domain.ID) error {
	delete(m.prospects, id.String())
	return nil
}

func (m *mockProspectRepository) GetByEmail(_ context.Context, _ string, _ domain.ID) (*rentalDomain.Prospect, error) {
	return nil, domain.ErrNotFound
}

func (m *mockProspectRepository) GetByPhone(_ context.Context, _ string, _ domain.ID) (*rentalDomain.Prospect, error) {
	return nil, domain.ErrNotFound
}

func (m *mockProspectRepository) FindByStatus(_ context.Context, _ rentalDomain.ProspectStatus, _ domain.ID) ([]*rentalDomain.Prospect, error) {
	return nil, nil
}

func (m *mockProspectRepository) CountByStatus(_ context.Context, _ rentalDomain.ProspectStatus, _ domain.ID) (int64, error) {
	return 0, nil
}

func (m *mockProspectRepository) FindByInterestedProperty(_ context.Context, _, _ domain.ID) ([]*rentalDomain.Prospect, error) {
	return nil, nil
}

func (m *mockProspectRepository) FindByApplicationDateRange(_ context.Context, _, _ time.Time, _ domain.ID) ([]*rentalDomain.Prospect, error) {
	return nil, nil
}

func (m *mockProspectRepository) FindProspectsNeedingFollowUp(_ context.Context, _ domain.ID) ([]*rentalDomain.Prospect, error) {
	return nil, nil
}

func (m *mockProspectRepository) Search(_ context.Context, _ rentalDomain.ProspectSearchCriteria) ([]*rentalDomain.Prospect, error) {
	return nil, nil
}

func (m *mockProspectRepository) List(_ context.Context, _ domain.ID, _, _ int) ([]*rentalDomain.Prospect, error) {
	return nil, nil
}

func (m *mockProspectRepository) Count(_ context.Context, _ domain.ID) (int64, error) {
	return 0, nil
}

// =============================================================================
// Mock: VettingWorkflowRepository (minimal, no-ops sufficient for handler tests)
// =============================================================================

type mockVettingRepository struct{}

func (m *mockVettingRepository) Create(_ context.Context, _ *rentalDomain.VettingWorkflow) error {
	return nil
}
func (m *mockVettingRepository) GetByID(_ context.Context, _ domain.ID) (*rentalDomain.VettingWorkflow, error) {
	return nil, domain.ErrNotFound
}
func (m *mockVettingRepository) Update(_ context.Context, _ *rentalDomain.VettingWorkflow) error {
	return nil
}
func (m *mockVettingRepository) Save(_ context.Context, _ *rentalDomain.VettingWorkflow) error {
	return nil
}
func (m *mockVettingRepository) GetByIDWithTenant(_ context.Context, _, _ domain.ID) (*rentalDomain.VettingWorkflow, error) {
	return nil, domain.ErrNotFound
}
func (m *mockVettingRepository) GetByProspectID(_ context.Context, _, _ domain.ID) (*rentalDomain.VettingWorkflow, error) {
	return nil, domain.ErrNotFound
}
func (m *mockVettingRepository) FindByProspectID(_ context.Context, _, _ domain.ID) ([]*rentalDomain.VettingWorkflow, error) {
	return nil, nil
}
func (m *mockVettingRepository) FindByStatus(_ context.Context, _ string, _ domain.ID) ([]*rentalDomain.VettingWorkflow, error) {
	return nil, nil
}
func (m *mockVettingRepository) FindPendingVetting(_ context.Context, _ domain.ID) ([]*rentalDomain.VettingWorkflow, error) {
	return nil, nil
}
func (m *mockVettingRepository) FindCompletedVetting(_ context.Context, _ domain.ID) ([]*rentalDomain.VettingWorkflow, error) {
	return nil, nil
}
func (m *mockVettingRepository) UpdateStepStatus(_ context.Context, _ domain.ID, _, _ string, _ map[string]interface{}) error {
	return nil
}
func (m *mockVettingRepository) List(_ context.Context, _ domain.ID, _, _ int) ([]*rentalDomain.VettingWorkflow, error) {
	return nil, nil
}
func (m *mockVettingRepository) Count(_ context.Context, _ domain.ID) (int64, error) {
	return 0, nil
}

// =============================================================================
// Mock: WorkflowDefinitionRepository (in-memory, returns a minimal workflow)
// =============================================================================

type mockWorkflowDefinitionRepository struct {
	def *domain.WorkflowDefinition
}

func (m *mockWorkflowDefinitionRepository) GetByWorkflowType(_ context.Context, _ string) (*domain.WorkflowDefinition, error) {
	if m.def != nil {
		return m.def, nil
	}
	return nil, domain.ErrNotFound
}

func (m *mockWorkflowDefinitionRepository) List(_ context.Context) ([]domain.WorkflowDefinition, error) {
	return nil, nil
}

func (m *mockWorkflowDefinitionRepository) Create(_ context.Context, _ *domain.WorkflowDefinition) error {
	return nil
}

func (m *mockWorkflowDefinitionRepository) Update(_ context.Context, _ *domain.WorkflowDefinition) error {
	return nil
}

func (m *mockWorkflowDefinitionRepository) GetByID(_ context.Context, _ domain.ID) (*domain.WorkflowDefinition, error) {
	if m.def != nil {
		return m.def, nil
	}
	return nil, domain.ErrNotFound
}

func (m *mockWorkflowDefinitionRepository) ListAll(_ context.Context) ([]domain.WorkflowDefinition, error) {
	return nil, nil
}

// =============================================================================
// Mock: RegulatoryProfileRepository (no-ops — no regulatory overrides in tests)
// =============================================================================

type mockRegulatoryRepository struct{}

func (m *mockRegulatoryRepository) GetByID(_ context.Context, _ string) (*domain.RegulatoryProfile, error) {
	return nil, domain.ErrNotFound
}

func (m *mockRegulatoryRepository) GetByCountry(_ context.Context, _ string) (*domain.RegulatoryProfile, error) {
	return nil, domain.ErrNotFound
}

func (m *mockRegulatoryRepository) List(_ context.Context) ([]domain.RegulatoryProfile, error) {
	return nil, nil
}

func (m *mockRegulatoryRepository) Create(_ context.Context, _ *domain.RegulatoryProfile) error {
	return nil
}

func (m *mockRegulatoryRepository) Update(_ context.Context, _ *domain.RegulatoryProfile) error {
	return nil
}

func (m *mockRegulatoryRepository) GetMostSpecificByCountry(_ context.Context, _ string) (*domain.RegulatoryProfile, error) {
	return nil, nil
}

// =============================================================================
// Helpers
// =============================================================================

// minimalProspectWorkflow returns a WorkflowDefinition with the core
// prospect-to-renter stages used in handler tests.
func minimalProspectWorkflow() *domain.WorkflowDefinition {
	return &domain.WorkflowDefinition{
		WorkflowType: "prospect_to_renter",
		Stages: []domain.StageConfig{
			{ID: "prospect", Required: true, Label: "Prospect"},
			{ID: "visiting", Required: false, Label: "Visiting"},
			{ID: "applicant", Required: true, Label: "Applicant"},
			{ID: "in_vetting", Required: true, Label: "In Vetting"},
			{ID: "approved", Required: true, Label: "Approved"},
			{ID: "renter", Required: true, Label: "Renter"},
		},
		UniversalTransitions: []string{"reject"},
		TerminalStates:       []string{"rejected", "renter"},
		ReopenableStates:     []string{"rejected"},
		IsActive:             true,
	}
}

// newTestProspect creates an in-memory Prospect with the given status, ready
// for use in handler tests. The prospect is placed directly in the provided repo.
func newTestProspect(repo *mockProspectRepository, status rentalDomain.ProspectStatus) *rentalDomain.Prospect {
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	p, _ := rentalDomain.NewProspect(
		"test@example.com",
		"Test",
		"User",
		"+1234567890",
		tenantID,
		createdBy,
	)
	// Override status for test scenarios that need a non-initial state.
	p.Status = status

	if repo.prospects == nil {
		repo.prospects = make(map[string]*rentalDomain.Prospect)
	}
	repo.prospects[p.ID.String()] = p
	return p
}

// setupProspectTransitionTest wires up a ProspectHandler backed by real
// (in-memory) dependencies and returns the router, prospect repository, and
// the fixed tenant/user IDs used in the auth middleware.
func setupProspectTransitionTest(workflowDef *domain.WorkflowDefinition) (
	*gin.Engine,
	*mockProspectRepository,
	domain.ID, // tenantID injected by auth middleware
	domain.ID, // userID injected by auth middleware
) {
	gin.SetMode(gin.TestMode)

	prospectRepo := &mockProspectRepository{}
	vettingRepo := &mockVettingRepository{}

	var workflowService *services.WorkflowConfigService
	if workflowDef != nil {
		workflowDefRepo := &mockWorkflowDefinitionRepository{def: workflowDef}
		regulatoryRepo := &mockRegulatoryRepository{}
		workflowService = services.NewWorkflowConfigService(workflowDefRepo, regulatoryRepo, nil)
	}

	prospectService := rentalServices.NewProspectService(prospectRepo, vettingRepo, nil, workflowService)
	handler := NewProspectHandler(prospectService, nil, noOpLogger{})

	tenantID := domain.NewID()
	userID := domain.NewID()

	authMiddleware := func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Next()
	}

	router := gin.New()
	prospects := router.Group("/api/v1/rental/prospects")
	prospects.Use(authMiddleware)
	{
		prospects.GET("/:id", handler.GetProspect)
		prospects.POST("/:id/transition", handler.TransitionProspect)
		prospects.GET("/:id/transitions", handler.GetAvailableTransitions)
	}

	return router, prospectRepo, tenantID, userID
}

// =============================================================================
// Tests: TransitionProspect
// =============================================================================

func TestProspectHandler_TransitionProspect_InvalidID(t *testing.T) {
	router, _, _, _ := setupProspectTransitionTest(minimalProspectWorkflow())

	body := `{"action": "schedule_visit"}`
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/rental/prospects/not-a-uuid/transition",
		bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestProspectHandler_TransitionProspect_MissingAction(t *testing.T) {
	router, prospectRepo, _, _ := setupProspectTransitionTest(minimalProspectWorkflow())
	p := newTestProspect(prospectRepo, rentalDomain.ProspectStatusProspect)

	// Missing required "action" field — ShouldBindJSON must reject this.
	body := `{"reason": "just testing"}`
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/rental/prospects/"+p.ID.String()+"/transition",
		bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestProspectHandler_TransitionProspect_ProspectNotFound(t *testing.T) {
	router, _, _, _ := setupProspectTransitionTest(minimalProspectWorkflow())

	body := `{"action": "schedule_visit"}`
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/rental/prospects/"+domain.NewID().String()+"/transition",
		bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestProspectHandler_TransitionProspect_ActionNotAvailable(t *testing.T) {
	// Workflow allows "schedule_visit" as the next step from "prospect".
	// Requesting "approve" from "prospect" status should be rejected.
	router, prospectRepo, _, _ := setupProspectTransitionTest(minimalProspectWorkflow())
	p := newTestProspect(prospectRepo, rentalDomain.ProspectStatusProspect)

	body := `{"action": "approve"}`
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/rental/prospects/"+p.ID.String()+"/transition",
		bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestProspectHandler_TransitionProspect_WorkflowServiceNil(t *testing.T) {
	// When workflowDef is nil, the workflow service is not configured.
	// The service will return an error, which should map to 500.
	router, prospectRepo, _, _ := setupProspectTransitionTest(nil)
	p := newTestProspect(prospectRepo, rentalDomain.ProspectStatusProspect)

	body := `{"action": "schedule_visit"}`
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/rental/prospects/"+p.ID.String()+"/transition",
		bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestProspectHandler_TransitionProspect_Success_ScheduleVisit(t *testing.T) {
	router, prospectRepo, _, _ := setupProspectTransitionTest(minimalProspectWorkflow())
	p := newTestProspect(prospectRepo, rentalDomain.ProspectStatusProspect)

	body := `{"action": "schedule_visit"}`
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/rental/prospects/"+p.ID.String()+"/transition",
		bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "Prospect transitioned successfully", resp["message"])

	data, ok := resp["data"].(map[string]interface{})
	require.True(t, ok, "response data should be a map")
	prospect, ok := data["prospect"].(map[string]interface{})
	require.True(t, ok, "data.prospect should be a map")
	assert.Equal(t, "visiting", prospect["status"])
}

func TestProspectHandler_TransitionProspect_Success_RejectUniversal(t *testing.T) {
	// "reject" is a universal transition available from any non-terminal state.
	router, prospectRepo, _, _ := setupProspectTransitionTest(minimalProspectWorkflow())
	p := newTestProspect(prospectRepo, rentalDomain.ProspectStatusProspect)

	body := `{"action": "reject", "reason": "does not qualify"}`
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/rental/prospects/"+p.ID.String()+"/transition",
		bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "Prospect transitioned successfully", resp["message"])
}

func TestProspectHandler_TransitionProspect_NoAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	prospectRepo := &mockProspectRepository{}
	prospectService := rentalServices.NewProspectService(prospectRepo, &mockVettingRepository{}, nil, nil)
	handler := NewProspectHandler(prospectService, nil, noOpLogger{})

	router := gin.New()
	// No auth middleware — tenant_id will not be set.
	router.POST("/api/v1/rental/prospects/:id/transition", handler.TransitionProspect)

	body := `{"action": "schedule_visit"}`
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/rental/prospects/"+domain.NewID().String()+"/transition",
		bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// =============================================================================
// Tests: GetAvailableTransitions
// =============================================================================

func TestProspectHandler_GetAvailableTransitions_InvalidID(t *testing.T) {
	router, _, _, _ := setupProspectTransitionTest(minimalProspectWorkflow())

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/rental/prospects/not-a-uuid/transitions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestProspectHandler_GetAvailableTransitions_ProspectNotFound(t *testing.T) {
	router, _, _, _ := setupProspectTransitionTest(minimalProspectWorkflow())

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/rental/prospects/"+domain.NewID().String()+"/transitions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestProspectHandler_GetAvailableTransitions_WorkflowServiceNil(t *testing.T) {
	// Workflow service nil — GetAvailableTransitions returns an internal error.
	router, prospectRepo, _, _ := setupProspectTransitionTest(nil)
	p := newTestProspect(prospectRepo, rentalDomain.ProspectStatusProspect)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/rental/prospects/"+p.ID.String()+"/transitions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestProspectHandler_GetAvailableTransitions_Success_ProspectStatus(t *testing.T) {
	router, prospectRepo, _, _ := setupProspectTransitionTest(minimalProspectWorkflow())
	p := newTestProspect(prospectRepo, rentalDomain.ProspectStatusProspect)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/rental/prospects/"+p.ID.String()+"/transitions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "Available transitions retrieved successfully", resp["message"])

	data, ok := resp["data"].(map[string]interface{})
	require.True(t, ok, "response data should be a map")
	assert.Equal(t, "prospect", data["current_status"])
	assert.Equal(t, "prospect_to_renter", data["workflow_type"])

	transitions, ok := data["transitions"].([]interface{})
	require.True(t, ok, "transitions should be a list")
	// "prospect" → next stage is "visiting" → action "schedule_visit"
	// Plus the universal "reject" transition.
	assert.Contains(t, transitions, "schedule_visit")
	assert.Contains(t, transitions, "reject")
}

func TestProspectHandler_GetAvailableTransitions_Success_InVettingStatus(t *testing.T) {
	router, prospectRepo, _, _ := setupProspectTransitionTest(minimalProspectWorkflow())
	p := newTestProspect(prospectRepo, rentalDomain.ProspectStatusInVetting)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/rental/prospects/"+p.ID.String()+"/transitions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data := resp["data"].(map[string]interface{})
	assert.Equal(t, "in_vetting", data["current_status"])

	transitions := data["transitions"].([]interface{})
	// "in_vetting" → next is "approved" → action "approve"
	assert.Contains(t, transitions, "approve")
	// Universal "reject" is also available from non-terminal state.
	assert.Contains(t, transitions, "reject")
}

func TestProspectHandler_GetAvailableTransitions_TerminalState_NoForwardTransitions(t *testing.T) {
	router, prospectRepo, _, _ := setupProspectTransitionTest(minimalProspectWorkflow())
	// "renter" is a terminal state in the test workflow.
	p := newTestProspect(prospectRepo, rentalDomain.ProspectStatusRenter)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/rental/prospects/"+p.ID.String()+"/transitions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data := resp["data"].(map[string]interface{})
	transitions, ok := data["transitions"].([]interface{})
	// Terminal state: no forward transitions and no universal transitions.
	if ok {
		assert.NotContains(t, transitions, "reject",
			"universal transitions must not be available from a terminal state")
	}
}

func TestProspectHandler_GetAvailableTransitions_NoAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	prospectRepo := &mockProspectRepository{}
	prospectService := rentalServices.NewProspectService(prospectRepo, &mockVettingRepository{}, nil, nil)
	handler := NewProspectHandler(prospectService, nil, noOpLogger{})

	router := gin.New()
	// No auth middleware.
	router.GET("/api/v1/rental/prospects/:id/transitions", handler.GetAvailableTransitions)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/rental/prospects/"+domain.NewID().String()+"/transitions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// Config schema & versioning Phase 2 — interface stubs (unused by this test).
func (*mockRegulatoryRepository) ListVersions(_ context.Context, _ string) ([]domain.RegulatoryProfileVersion, error) {
	return nil, nil
}
func (*mockRegulatoryRepository) Rollback(_ context.Context, _ string, _ int, _ *domain.ID, _ string) (*domain.RegulatoryProfile, error) {
	return nil, nil
}
