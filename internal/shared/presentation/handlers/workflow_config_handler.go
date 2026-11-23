package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// WorkflowConfigHandler handles HTTP requests for workflow configuration.
// Tenants use these endpoints to view platform workflow definitions and
// save per-tenant stage overrides.
type WorkflowConfigHandler struct {
	workflowRepo          domain.WorkflowDefinitionRepository
	workflowConfigService *services.WorkflowConfigService
}

// NewWorkflowConfigHandler creates a new WorkflowConfigHandler.
func NewWorkflowConfigHandler(
	workflowRepo domain.WorkflowDefinitionRepository,
	workflowConfigService *services.WorkflowConfigService,
) *WorkflowConfigHandler {
	return &WorkflowConfigHandler{
		workflowRepo:          workflowRepo,
		workflowConfigService: workflowConfigService,
	}
}

// workflowDefinitionSummary is the response DTO for listing workflow definitions.
type workflowDefinitionSummary struct {
	WorkflowType string               `json:"workflow_type"`
	Name         string               `json:"name"`
	Module       string               `json:"module"`
	Version      int                  `json:"version"`
	Stages       []domain.StageConfig `json:"stages"`
	IsActive     bool                 `json:"is_active"`
}

// effectiveWorkflowResponse is the response DTO for the resolved effective workflow.
type effectiveWorkflowResponse struct {
	WorkflowType         string               `json:"workflow_type"`
	Name                 string               `json:"name"`
	Module               string               `json:"module"`
	AllStages            []domain.StageConfig `json:"all_stages"`
	ActiveStages         []domain.StageConfig `json:"active_stages"`
	UniversalTransitions []string             `json:"universal_transitions"`
	TerminalStates       []string             `json:"terminal_states"`
	ReopenableStates     []string             `json:"reopenable_states,omitempty"`
	SuspendableStates    []string             `json:"suspendable_states,omitempty"`
}

// saveOverridesRequest is the request body for saving tenant stage overrides.
type saveOverridesRequest struct {
	EnabledStages           map[string]bool                    `json:"enabled_stages" binding:"required"`
	DocumentOutputOverrides map[string][]domain.DocumentOutput `json:"document_output_overrides,omitempty"`
}

// ListWorkflows handles GET /api/v1/workflows.
// Returns all active platform-level workflow definitions.
func (h *WorkflowConfigHandler) ListWorkflows(c *gin.Context) {
	defs, err := h.workflowRepo.List(c.Request.Context())
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list workflow definitions", err)
		return
	}

	summaries := make([]workflowDefinitionSummary, 0, len(defs))
	for _, d := range defs {
		summaries = append(summaries, workflowDefinitionSummary{
			WorkflowType: d.WorkflowType,
			Name:         d.Name,
			Module:       d.Module,
			Version:      d.Version,
			Stages:       d.Stages,
			IsActive:     d.IsActive,
		})
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Workflow definitions retrieved successfully", summaries)
}

// GetEffectiveWorkflow handles GET /api/v1/workflows/:workflowType/effective.
// Returns the resolved effective workflow for the current tenant, including both
// all_stages (platform definition) and active_stages (after overrides).
func (h *WorkflowConfigHandler) GetEffectiveWorkflow(c *gin.Context) {
	workflowType := c.Param("workflowType")
	if workflowType == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Workflow type is required", nil)
		return
	}

	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", err)
		return
	}

	// Get the platform definition for all_stages.
	def, err := h.workflowConfigService.GetWorkflowDefinition(c.Request.Context(), workflowType)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, fmt.Sprintf("Workflow definition not found for type %q", workflowType), err)
		return
	}

	// Resolve the effective workflow for the tenant.
	effective, err := h.workflowConfigService.ResolveWorkflow(c.Request.Context(), tenantID, workflowType)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resolve effective workflow", err)
		return
	}

	resp := effectiveWorkflowResponse{
		WorkflowType:         def.WorkflowType,
		Name:                 def.Name,
		Module:               def.Module,
		AllStages:            def.Stages,
		ActiveStages:         effective.ActiveStages,
		UniversalTransitions: effective.UniversalTransitions,
		TerminalStates:       effective.TerminalStates,
		ReopenableStates:     effective.ReopenableStates,
		SuspendableStates:    effective.SuspendableStates,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Effective workflow retrieved successfully", resp)
}

// SaveOverrides handles PUT /api/v1/workflows/:workflowType/overrides.
// Saves per-tenant stage overrides. Validates that stage IDs exist in the
// platform definition and that required stages cannot be disabled.
func (h *WorkflowConfigHandler) SaveOverrides(c *gin.Context) {
	workflowType := c.Param("workflowType")
	if workflowType == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Workflow type is required", nil)
		return
	}

	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", err)
		return
	}

	var req saveOverridesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Fetch the platform definition to validate stage IDs and required flags.
	def, err := h.workflowConfigService.GetWorkflowDefinition(c.Request.Context(), workflowType)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, fmt.Sprintf("Workflow definition not found for type %q", workflowType), err)
		return
	}

	// Build lookup maps from the definition.
	knownStages := make(map[string]bool, len(def.Stages))
	requiredStages := make(map[string]bool)
	for _, s := range def.Stages {
		knownStages[s.ID] = true
		if s.Required {
			requiredStages[s.ID] = true
		}
	}

	// Validate the incoming overrides.
	for stageID, enabled := range req.EnabledStages {
		if !knownStages[stageID] {
			presentation.SendErrorResponse(c, http.StatusBadRequest,
				fmt.Sprintf("Unknown stage ID %q for workflow %q", stageID, workflowType), nil)
			return
		}
		if requiredStages[stageID] && !enabled {
			presentation.SendErrorResponse(c, http.StatusBadRequest,
				fmt.Sprintf("Stage %q is required and cannot be disabled", stageID), nil)
			return
		}
	}

	// Preserve the tenant's per-stage document outputs when this request doesn't
	// carry them. The Workflows panel only edits stage toggles, but SaveOverrides
	// replaces the whole overrides blob — so without this, saving a toggle would
	// blindly wipe document-output config owned by the documents editor (e.g.
	// "generate a proforma on approved"). Mirrors the read-merge the documents
	// handler already does. An explicit (non-nil, possibly empty) map still wins.
	docOutputOverrides := req.DocumentOutputOverrides
	if docOutputOverrides == nil {
		if effective, rerr := h.workflowConfigService.ResolveWorkflow(c.Request.Context(), tenantID, workflowType); rerr == nil && effective != nil {
			docOutputOverrides = make(map[string][]domain.DocumentOutput)
			for _, s := range effective.ActiveStages {
				if len(s.DocumentOutputs) > 0 {
					docOutputOverrides[s.ID] = s.DocumentOutputs
				}
			}
		}
	}

	overrides := &domain.TenantWorkflowOverrides{
		EnabledStages:           req.EnabledStages,
		DocumentOutputOverrides: docOutputOverrides,
	}

	if err := h.workflowConfigService.SaveOverrides(c.Request.Context(), tenantID, workflowType, overrides); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to save workflow overrides", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Workflow overrides saved successfully", overrides)
}

// extractTenantID extracts and validates the tenant ID from the Gin context.
func extractTenantID(c *gin.Context) (domain.ID, error) {
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		return domain.ID{}, fmt.Errorf("tenant_id not found in context")
	}

	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		return domain.ID{}, fmt.Errorf("invalid tenant_id type in context")
	}

	return tenantID, nil
}
