package http

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// updateStageOutputsResponse is the response DTO returned after a successful stage-outputs update.
type updateStageOutputsResponse struct {
	WorkflowType    string                        `json:"workflow_type"`
	StageID         string                        `json:"stage_id"`
	DocumentOutputs []sharedDomain.DocumentOutput `json:"document_outputs"`
}

// WorkflowOutputsConfigService defines the workflow config operations needed by
// WorkflowDocumentOutputsHandler. Using an interface here keeps the documents
// module free of a direct dependency on the shared services package.
type WorkflowOutputsConfigService interface {
	ResolveWorkflow(ctx context.Context, tenantID sharedDomain.ID, workflowType string) (*sharedDomain.EffectiveWorkflow, error)
	GetWorkflowDefinition(ctx context.Context, workflowType string) (*sharedDomain.WorkflowDefinition, error)
	SaveOverrides(ctx context.Context, tenantID sharedDomain.ID, workflowType string, overrides *sharedDomain.TenantWorkflowOverrides) error
}

// WorkflowDocumentOutputsHandler manages per-tenant document output configuration
// on workflow stages via the documents API surface.
type WorkflowDocumentOutputsHandler struct {
	workflowConfigService WorkflowOutputsConfigService
	logger                sharedDomain.Logger
}

// NewWorkflowDocumentOutputsHandler creates a new WorkflowDocumentOutputsHandler.
func NewWorkflowDocumentOutputsHandler(
	workflowConfigService WorkflowOutputsConfigService,
	logger sharedDomain.Logger,
) *WorkflowDocumentOutputsHandler {
	return &WorkflowDocumentOutputsHandler{
		workflowConfigService: workflowConfigService,
		logger:                logger,
	}
}

// stageOutputResponse is the response DTO for a single workflow stage with its
// effective document outputs for the current tenant.
type stageOutputResponse struct {
	StageID         string                      `json:"stage_id"`
	StageLabel      string                      `json:"stage_label"`
	Required        bool                        `json:"required"`
	DocumentOutputs []sharedDomain.DocumentOutput `json:"document_outputs"`
}

// GetWorkflowOutputs handles GET /api/v1/documents/workflow-outputs/:workflowType
//
// Returns all active stages for the workflow type together with their effective
// document outputs after applying tenant-level overrides.
func (h *WorkflowDocumentOutputsHandler) GetWorkflowOutputs(c *gin.Context) {
	workflowType := c.Param("workflowType")
	if workflowType == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Workflow type is required", nil)
		return
	}

	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	effective, err := h.workflowConfigService.ResolveWorkflow(c.Request.Context(), tenantID, workflowType)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound,
			fmt.Sprintf("Workflow not found for type %q", workflowType), err)
		return
	}

	stages := make([]stageOutputResponse, 0, len(effective.ActiveStages))
	for _, stage := range effective.ActiveStages {
		outputs := stage.DocumentOutputs
		if outputs == nil {
			outputs = []sharedDomain.DocumentOutput{}
		}
		stages = append(stages, stageOutputResponse{
			StageID:         stage.ID,
			StageLabel:      stage.Label,
			Required:        stage.Required,
			DocumentOutputs: outputs,
		})
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Workflow document outputs retrieved", stages)
}

// updateStageOutputsRequest is the request body for updating document outputs on a single stage.
type updateStageOutputsRequest struct {
	DocumentOutputs []sharedDomain.DocumentOutput `json:"document_outputs" binding:"required"`
}

// UpdateStageOutputs handles PUT /api/v1/documents/workflow-outputs/:workflowType/stages/:stageId
//
// Replaces the tenant's document output overrides for a single stage. The platform
// definition is consulted to validate that the workflowType and stageId are known.
// Existing enabled-stages overrides for the workflow are preserved.
func (h *WorkflowDocumentOutputsHandler) UpdateStageOutputs(c *gin.Context) {
	workflowType := c.Param("workflowType")
	stageID := c.Param("stageId")

	if workflowType == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Workflow type is required", nil)
		return
	}
	if stageID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Stage ID is required", nil)
		return
	}

	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	var req updateStageOutputsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Validate the workflow type and stage ID against the platform definition.
	def, err := h.workflowConfigService.GetWorkflowDefinition(c.Request.Context(), workflowType)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound,
			fmt.Sprintf("Workflow definition not found for type %q", workflowType), err)
		return
	}

	knownStage := false
	for _, s := range def.Stages {
		if s.ID == stageID {
			knownStage = true
			break
		}
	}
	if !knownStage {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			fmt.Sprintf("Unknown stage ID %q for workflow %q", stageID, workflowType), nil)
		return
	}

	// Load the current effective workflow to retrieve existing enabled-stages overrides.
	// We resolve against the tenant to get the merged picture, then rebuild the
	// TenantWorkflowOverrides to merge the new document output overrides in.
	effective, err := h.workflowConfigService.ResolveWorkflow(c.Request.Context(), tenantID, workflowType)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to resolve current workflow overrides", err)
		return
	}

	// Build an enabled-stages map from the resolved active stages so we preserve
	// the tenant's existing stage-toggle preferences.
	enabledStages := make(map[string]bool, len(effective.ActiveStages))
	for _, s := range effective.ActiveStages {
		enabledStages[s.ID] = true
	}

	// Merge the new document output override for the target stage with any
	// previously saved document output overrides. We do this by starting from
	// what is stored in the effective workflow stages and overlaying the update.
	documentOutputOverrides := make(map[string][]sharedDomain.DocumentOutput)
	for _, s := range effective.ActiveStages {
		// Only carry forward stages that already have non-default document outputs
		// (i.e. outputs that differ from the bare platform definition). Since the
		// effective workflow has already applied overrides, we store whatever is there.
		if len(s.DocumentOutputs) > 0 {
			documentOutputOverrides[s.ID] = s.DocumentOutputs
		}
	}

	// Apply (or replace) the target stage's document outputs.
	documentOutputOverrides[stageID] = req.DocumentOutputs

	overrides := &sharedDomain.TenantWorkflowOverrides{
		EnabledStages:           enabledStages,
		DocumentOutputOverrides: documentOutputOverrides,
	}

	if err := h.workflowConfigService.SaveOverrides(c.Request.Context(), tenantID, workflowType, overrides); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to save document output overrides", err)
		return
	}

	h.logger.Info("Workflow stage document outputs updated",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
		sharedDomain.Field{Key: "workflow_type", Value: workflowType},
		sharedDomain.Field{Key: "stage_id", Value: stageID},
		sharedDomain.Field{Key: "output_count", Value: len(req.DocumentOutputs)},
	)

	presentation.SendSuccessResponse(c, http.StatusOK, "Stage document outputs updated successfully", updateStageOutputsResponse{
		WorkflowType:    workflowType,
		StageID:         stageID,
		DocumentOutputs: req.DocumentOutputs,
	})
}
