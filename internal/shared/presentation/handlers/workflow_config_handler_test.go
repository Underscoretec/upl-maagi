package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
)

// --- Mock implementations ---

type mockWorkflowDefinitionRepo struct {
	definitions []domain.WorkflowDefinition
	byType      map[string]*domain.WorkflowDefinition
	listErr     error
	getErr      error
}

func (m *mockWorkflowDefinitionRepo) GetByWorkflowType(_ context.Context, wfType string) (*domain.WorkflowDefinition, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	if def, ok := m.byType[wfType]; ok {
		return def, nil
	}
	return nil, domain.ErrNotFound
}

func (m *mockWorkflowDefinitionRepo) List(_ context.Context) ([]domain.WorkflowDefinition, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	return m.definitions, nil
}

func (m *mockWorkflowDefinitionRepo) GetByID(_ context.Context, id domain.ID) (*domain.WorkflowDefinition, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	for i := range m.definitions {
		if m.definitions[i].ID == id {
			return &m.definitions[i], nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockWorkflowDefinitionRepo) ListAll(_ context.Context) ([]domain.WorkflowDefinition, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	return m.definitions, nil
}

func (m *mockWorkflowDefinitionRepo) Create(_ context.Context, _ *domain.WorkflowDefinition) error {
	return nil
}

func (m *mockWorkflowDefinitionRepo) Update(_ context.Context, _ *domain.WorkflowDefinition) error {
	return nil
}

type mockTenantWorkflowProvider struct {
	country   string
	overrides map[string]*domain.TenantWorkflowOverrides
	saved     map[string]*domain.TenantWorkflowOverrides
	saveErr   error
}

func (m *mockTenantWorkflowProvider) GetCountry(_ context.Context, _ domain.ID) (string, error) {
	return m.country, nil
}

func (m *mockTenantWorkflowProvider) GetWorkflowOverrides(_ context.Context, _ domain.ID, wfType string) (*domain.TenantWorkflowOverrides, error) {
	if m.overrides == nil {
		return nil, nil
	}
	return m.overrides[wfType], nil
}

func (m *mockTenantWorkflowProvider) SaveWorkflowOverrides(_ context.Context, _ domain.ID, wfType string, overrides *domain.TenantWorkflowOverrides) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	if m.saved == nil {
		m.saved = make(map[string]*domain.TenantWorkflowOverrides)
	}
	m.saved[wfType] = overrides
	return nil
}

// --- Test helpers ---

func setupTestRouter(handler *WorkflowConfigHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api/v1/workflows")
	// Inject a fake tenant ID for testing
	api.Use(func(c *gin.Context) {
		c.Set("tenant_id", domain.NewID())
		c.Next()
	})
	api.GET("", handler.ListWorkflows)
	api.GET("/:workflowType/effective", handler.GetEffectiveWorkflow)
	api.PUT("/:workflowType/overrides", handler.SaveOverrides)
	return r
}

func newTestDefinitions() ([]domain.WorkflowDefinition, map[string]*domain.WorkflowDefinition) {
	lease := domain.WorkflowDefinition{
		WorkflowType:         "lease",
		Name:                 "Lease Lifecycle",
		Module:               "rental",
		Version:              1,
		IsActive:             true,
		UniversalTransitions: []string{"cancelled"},
		TerminalStates:       []string{"terminated", "cancelled"},
		Stages: []domain.StageConfig{
			{ID: "draft", Required: true, Label: "Draft"},
			{ID: "pending_approval", Required: true, Label: "Pending Approval"},
			{ID: "approved", Required: false, Label: "Approved"},
			{ID: "active", Required: true, Label: "Active"},
			{ID: "terminated", Required: true, Label: "Terminated"},
		},
	}

	prospect := domain.WorkflowDefinition{
		WorkflowType:         "prospect",
		Name:                 "Prospect Pipeline",
		Module:               "rental",
		Version:              1,
		IsActive:             true,
		UniversalTransitions: []string{"rejected"},
		TerminalStates:       []string{"converted", "rejected"},
		Stages: []domain.StageConfig{
			{ID: "inquiry", Required: true, Label: "Inquiry"},
			{ID: "viewing", Required: false, Label: "Viewing"},
			{ID: "application", Required: true, Label: "Application"},
			{ID: "converted", Required: true, Label: "Converted"},
		},
	}

	defs := []domain.WorkflowDefinition{lease, prospect}
	byType := map[string]*domain.WorkflowDefinition{
		"lease":    &defs[0],
		"prospect": &defs[1],
	}
	return defs, byType
}

// --- Tests ---

func TestListWorkflows_Success(t *testing.T) {
	defs, byType := newTestDefinitions()
	repo := &mockWorkflowDefinitionRepo{definitions: defs, byType: byType}
	provider := &mockTenantWorkflowProvider{}
	svc := newWorkflowConfigServiceForTest(repo, provider)
	handler := NewWorkflowConfigHandler(repo, svc)
	router := setupTestRouter(handler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/workflows", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	data, ok := resp["data"].([]interface{})
	if !ok {
		t.Fatal("expected data to be an array")
	}
	if len(data) != 2 {
		t.Fatalf("expected 2 workflows, got %d", len(data))
	}
}

func TestListWorkflows_Empty(t *testing.T) {
	repo := &mockWorkflowDefinitionRepo{definitions: []domain.WorkflowDefinition{}}
	provider := &mockTenantWorkflowProvider{}
	svc := newWorkflowConfigServiceForTest(repo, provider)
	handler := NewWorkflowConfigHandler(repo, svc)
	router := setupTestRouter(handler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/workflows", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestGetEffectiveWorkflow_Success(t *testing.T) {
	defs, byType := newTestDefinitions()
	repo := &mockWorkflowDefinitionRepo{definitions: defs, byType: byType}
	provider := &mockTenantWorkflowProvider{}
	svc := newWorkflowConfigServiceForTest(repo, provider)
	handler := NewWorkflowConfigHandler(repo, svc)
	router := setupTestRouter(handler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/workflows/lease/effective", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	if data["workflow_type"] != "lease" {
		t.Fatalf("expected workflow_type 'lease', got %v", data["workflow_type"])
	}
	allStages := data["all_stages"].([]interface{})
	activeStages := data["active_stages"].([]interface{})
	if len(allStages) != 5 {
		t.Fatalf("expected 5 all_stages, got %d", len(allStages))
	}
	if len(activeStages) != 5 {
		t.Fatalf("expected 5 active_stages (no overrides), got %d", len(activeStages))
	}
}

func TestGetEffectiveWorkflow_NotFound(t *testing.T) {
	repo := &mockWorkflowDefinitionRepo{definitions: nil, byType: map[string]*domain.WorkflowDefinition{}}
	provider := &mockTenantWorkflowProvider{}
	svc := newWorkflowConfigServiceForTest(repo, provider)
	handler := NewWorkflowConfigHandler(repo, svc)
	router := setupTestRouter(handler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/workflows/nonexistent/effective", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestSaveOverrides_Success(t *testing.T) {
	defs, byType := newTestDefinitions()
	repo := &mockWorkflowDefinitionRepo{definitions: defs, byType: byType}
	provider := &mockTenantWorkflowProvider{}
	svc := newWorkflowConfigServiceForTest(repo, provider)
	handler := NewWorkflowConfigHandler(repo, svc)
	router := setupTestRouter(handler)

	body := map[string]interface{}{
		"enabled_stages": map[string]bool{
			"approved": false,
		},
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/api/v1/workflows/lease/overrides", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	saved := provider.saved["lease"]
	if saved == nil {
		t.Fatal("expected overrides to be saved")
	}
	if saved.EnabledStages["approved"] != false {
		t.Fatal("expected approved stage to be disabled")
	}
}

func TestSaveOverrides_InvalidStage(t *testing.T) {
	defs, byType := newTestDefinitions()
	repo := &mockWorkflowDefinitionRepo{definitions: defs, byType: byType}
	provider := &mockTenantWorkflowProvider{}
	svc := newWorkflowConfigServiceForTest(repo, provider)
	handler := NewWorkflowConfigHandler(repo, svc)
	router := setupTestRouter(handler)

	body := map[string]interface{}{
		"enabled_stages": map[string]bool{
			"nonexistent_stage": false,
		},
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/api/v1/workflows/lease/overrides", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSaveOverrides_RequiredStageRejected(t *testing.T) {
	defs, byType := newTestDefinitions()
	repo := &mockWorkflowDefinitionRepo{definitions: defs, byType: byType}
	provider := &mockTenantWorkflowProvider{}
	svc := newWorkflowConfigServiceForTest(repo, provider)
	handler := NewWorkflowConfigHandler(repo, svc)
	router := setupTestRouter(handler)

	body := map[string]interface{}{
		"enabled_stages": map[string]bool{
			"draft": false, // draft is required
		},
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/api/v1/workflows/lease/overrides", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSaveOverrides_WorkflowNotFound(t *testing.T) {
	repo := &mockWorkflowDefinitionRepo{definitions: nil, byType: map[string]*domain.WorkflowDefinition{}}
	provider := &mockTenantWorkflowProvider{}
	svc := newWorkflowConfigServiceForTest(repo, provider)
	handler := NewWorkflowConfigHandler(repo, svc)
	router := setupTestRouter(handler)

	body := map[string]interface{}{
		"enabled_stages": map[string]bool{"stage1": true},
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/api/v1/workflows/nonexistent/overrides", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestSaveOverrides_InvalidPayload(t *testing.T) {
	defs, byType := newTestDefinitions()
	repo := &mockWorkflowDefinitionRepo{definitions: defs, byType: byType}
	provider := &mockTenantWorkflowProvider{}
	svc := newWorkflowConfigServiceForTest(repo, provider)
	handler := NewWorkflowConfigHandler(repo, svc)
	router := setupTestRouter(handler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/api/v1/workflows/lease/overrides", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestListWorkflows_RepoError(t *testing.T) {
	repo := &mockWorkflowDefinitionRepo{listErr: domain.ErrNotFound}
	provider := &mockTenantWorkflowProvider{}
	svc := newWorkflowConfigServiceForTest(repo, provider)
	handler := NewWorkflowConfigHandler(repo, svc)
	router := setupTestRouter(handler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/workflows", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestGetEffectiveWorkflow_WithOverrides(t *testing.T) {
	defs, byType := newTestDefinitions()
	repo := &mockWorkflowDefinitionRepo{definitions: defs, byType: byType}
	provider := &mockTenantWorkflowProvider{
		overrides: map[string]*domain.TenantWorkflowOverrides{
			"lease": {EnabledStages: map[string]bool{"approved": false}},
		},
	}
	svc := newWorkflowConfigServiceForTest(repo, provider)
	handler := NewWorkflowConfigHandler(repo, svc)
	router := setupTestRouter(handler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/workflows/lease/effective", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	activeStages := data["active_stages"].([]interface{})
	// "approved" was optional and disabled, so active should be 4
	if len(activeStages) != 4 {
		t.Fatalf("expected 4 active_stages (approved disabled), got %d", len(activeStages))
	}
}

// newWorkflowConfigServiceForTest creates a WorkflowConfigService with mocks.
func newWorkflowConfigServiceForTest(repo domain.WorkflowDefinitionRepository, provider *mockTenantWorkflowProvider) *services.WorkflowConfigService {
	// Use a nil regulatory repo since we're not testing regulatory overrides here.
	return services.NewWorkflowConfigService(repo, &mockRegulatoryProfileRepo{}, provider)
}

type mockRegulatoryProfileRepo struct{}

func (m *mockRegulatoryProfileRepo) GetByID(_ context.Context, _ string) (*domain.RegulatoryProfile, error) {
	return nil, domain.ErrNotFound
}
func (m *mockRegulatoryProfileRepo) GetByCountry(_ context.Context, _ string) (*domain.RegulatoryProfile, error) {
	return nil, domain.ErrNotFound
}
func (m *mockRegulatoryProfileRepo) GetMostSpecificByCountry(_ context.Context, _ string) (*domain.RegulatoryProfile, error) {
	return nil, domain.ErrNotFound
}
func (m *mockRegulatoryProfileRepo) List(_ context.Context) ([]domain.RegulatoryProfile, error) {
	return nil, nil
}
func (m *mockRegulatoryProfileRepo) Create(_ context.Context, _ *domain.RegulatoryProfile) error {
	return nil
}
func (m *mockRegulatoryProfileRepo) Update(_ context.Context, _ *domain.RegulatoryProfile) error {
	return nil
}

// Config schema & versioning Phase 2 — interface stubs (unused by this test).
func (*mockRegulatoryProfileRepo) ListVersions(_ context.Context, _ string) ([]domain.RegulatoryProfileVersion, error) {
	return nil, nil
}
func (*mockRegulatoryProfileRepo) Rollback(_ context.Context, _ string, _ int, _ *domain.ID, _ string) (*domain.RegulatoryProfile, error) {
	return nil, nil
}
