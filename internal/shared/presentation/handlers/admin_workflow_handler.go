package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// AdminWorkflowHandler handles HTTP requests for platform-level workflow definition
// management. These endpoints are restricted to system administrators and allow
// full CRUD operations on workflow definitions.
type AdminWorkflowHandler struct {
	workflowRepo domain.WorkflowDefinitionRepository
}

// NewAdminWorkflowHandler creates a new AdminWorkflowHandler.
func NewAdminWorkflowHandler(workflowRepo domain.WorkflowDefinitionRepository) *AdminWorkflowHandler {
	return &AdminWorkflowHandler{workflowRepo: workflowRepo}
}

// workflowDefinitionRequest is the request DTO for create and update operations.
type workflowDefinitionRequest struct {
	WorkflowType         string               `json:"workflow_type" binding:"required"`
	Name                 string               `json:"name" binding:"required"`
	Module               string               `json:"module" binding:"required"`
	Stages               []domain.StageConfig `json:"stages" binding:"required"`
	UniversalTransitions []string             `json:"universal_transitions"`
	TerminalStates       []string             `json:"terminal_states"`
	ReopenableStates     []string             `json:"reopenable_states"`
	SuspendableStates    []string             `json:"suspendable_states"`
	IsActive             bool                 `json:"is_active"`
}

// adminWorkflowDefinitionResponse is the full response DTO for admin endpoints,
// including the definition ID so callers can reference it in subsequent requests.
type adminWorkflowDefinitionResponse struct {
	ID                   string               `json:"id"`
	WorkflowType         string               `json:"workflow_type"`
	Name                 string               `json:"name"`
	Module               string               `json:"module"`
	Version              int                  `json:"version"`
	Stages               []domain.StageConfig `json:"stages"`
	UniversalTransitions []string             `json:"universal_transitions"`
	TerminalStates       []string             `json:"terminal_states"`
	ReopenableStates     []string             `json:"reopenable_states,omitempty"`
	SuspendableStates    []string             `json:"suspendable_states,omitempty"`
	IsActive             bool                 `json:"is_active"`
}

// toAdminWorkflowResponse converts a domain WorkflowDefinition to the admin response DTO.
func toAdminWorkflowResponse(def *domain.WorkflowDefinition) adminWorkflowDefinitionResponse {
	return adminWorkflowDefinitionResponse{
		ID:                   def.ID.String(),
		WorkflowType:         def.WorkflowType,
		Name:                 def.Name,
		Module:               def.Module,
		Version:              def.Version,
		Stages:               def.Stages,
		UniversalTransitions: def.UniversalTransitions,
		TerminalStates:       def.TerminalStates,
		ReopenableStates:     def.ReopenableStates,
		SuspendableStates:    def.SuspendableStates,
		IsActive:             def.IsActive,
	}
}

// ListAll handles GET /api/v1/admin/workflow-definitions.
// Returns all workflow definitions including inactive ones.
func (h *AdminWorkflowHandler) ListAll(c *gin.Context) {
	defs, err := h.workflowRepo.ListAll(c.Request.Context())
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list workflow definitions", err)
		return
	}

	responses := make([]adminWorkflowDefinitionResponse, 0, len(defs))
	for i := range defs {
		responses = append(responses, toAdminWorkflowResponse(&defs[i]))
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Workflow definitions retrieved successfully", responses)
}

// GetByID handles GET /api/v1/admin/workflow-definitions/:id.
// Returns a single workflow definition by its UUID.
func (h *AdminWorkflowHandler) GetByID(c *gin.Context) {
	id, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid workflow definition ID", err)
		return
	}

	def, err := h.workflowRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, fmt.Sprintf("Workflow definition not found: %s", id), err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get workflow definition", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Workflow definition retrieved successfully", toAdminWorkflowResponse(def))
}

// Create handles POST /api/v1/admin/workflow-definitions.
// Creates a new platform-level workflow definition. Validates that the workflow_type
// is unique, that at least one stage is provided, and that stage IDs are unique.
func (h *AdminWorkflowHandler) Create(c *gin.Context) {
	var req workflowDefinitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate that workflow_type is unique by checking whether one already exists.
	existing, err := h.workflowRepo.GetByWorkflowType(c.Request.Context(), req.WorkflowType)
	if err == nil && existing != nil {
		presentation.SendErrorResponse(c, http.StatusConflict,
			fmt.Sprintf("Workflow definition with type %q already exists", req.WorkflowType), nil)
		return
	}
	// Any error other than not_found is unexpected.
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); !ok || domainErr.Type != "not_found" {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to check workflow type uniqueness", err)
			return
		}
	}

	// Require at least one stage.
	if len(req.Stages) == 0 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "At least one stage is required", nil)
		return
	}

	// Validate stage ID uniqueness.
	stageIDs := make(map[string]struct{}, len(req.Stages))
	for _, s := range req.Stages {
		if _, seen := stageIDs[s.ID]; seen {
			presentation.SendErrorResponse(c, http.StatusBadRequest,
				fmt.Sprintf("Duplicate stage ID %q", s.ID), nil)
			return
		}
		stageIDs[s.ID] = struct{}{}
	}

	def := &domain.WorkflowDefinition{
		ID:                   domain.NewID(),
		WorkflowType:         req.WorkflowType,
		Name:                 req.Name,
		Module:               req.Module,
		Version:              1,
		Stages:               req.Stages,
		UniversalTransitions: req.UniversalTransitions,
		TerminalStates:       req.TerminalStates,
		ReopenableStates:     req.ReopenableStates,
		SuspendableStates:    req.SuspendableStates,
		IsActive:             req.IsActive,
	}

	if err := h.workflowRepo.Create(c.Request.Context(), def); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create workflow definition", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Workflow definition created successfully", toAdminWorkflowResponse(def))
}

// Update handles PUT /api/v1/admin/workflow-definitions/:id.
// Updates an existing workflow definition and bumps its version number.
func (h *AdminWorkflowHandler) Update(c *gin.Context) {
	id, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid workflow definition ID", err)
		return
	}

	existing, err := h.workflowRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, fmt.Sprintf("Workflow definition not found: %s", id), err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to fetch workflow definition", err)
		return
	}

	var req workflowDefinitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate stage ID uniqueness when stages are provided.
	if len(req.Stages) > 0 {
		stageIDs := make(map[string]struct{}, len(req.Stages))
		for _, s := range req.Stages {
			if _, seen := stageIDs[s.ID]; seen {
				presentation.SendErrorResponse(c, http.StatusBadRequest,
					fmt.Sprintf("Duplicate stage ID %q", s.ID), nil)
				return
			}
			stageIDs[s.ID] = struct{}{}
		}
	}

	existing.Name = req.Name
	existing.Module = req.Module
	existing.Stages = req.Stages
	existing.UniversalTransitions = req.UniversalTransitions
	existing.TerminalStates = req.TerminalStates
	existing.ReopenableStates = req.ReopenableStates
	existing.SuspendableStates = req.SuspendableStates
	existing.IsActive = req.IsActive
	existing.Version++

	if err := h.workflowRepo.Update(c.Request.Context(), existing); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update workflow definition", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Workflow definition updated successfully", toAdminWorkflowResponse(existing))
}

// Delete handles DELETE /api/v1/admin/workflow-definitions/:id.
// Soft-deletes a workflow definition by setting is_active to false.
func (h *AdminWorkflowHandler) Delete(c *gin.Context) {
	id, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid workflow definition ID", err)
		return
	}

	existing, err := h.workflowRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, fmt.Sprintf("Workflow definition not found: %s", id), err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to fetch workflow definition", err)
		return
	}

	existing.IsActive = false

	if err := h.workflowRepo.Update(c.Request.Context(), existing); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to deactivate workflow definition", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Workflow definition deactivated successfully", toAdminWorkflowResponse(existing))
}
