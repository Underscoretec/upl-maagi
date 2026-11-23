package adapters

import (
	"context"
	"fmt"

	documentsServices "maagi/internal/modules/documents/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// StageDocumentGeneratorAdapter implements rental/application/interfaces.StageDocumentGenerator
// by calling WorkflowDocumentOutputService synchronously with a tenant-scoped context.
//
// This is used for critical workflow stages (approval, lease creation) where
// document generation must succeed for the transition to proceed.
type StageDocumentGeneratorAdapter struct {
	outputService *documentsServices.WorkflowDocumentOutputService
	logger        sharedDomain.Logger
}

// NewStageDocumentGeneratorAdapter creates a new adapter.
func NewStageDocumentGeneratorAdapter(
	outputService *documentsServices.WorkflowDocumentOutputService,
	logger sharedDomain.Logger,
) *StageDocumentGeneratorAdapter {
	return &StageDocumentGeneratorAdapter{
		outputService: outputService,
		logger:        logger,
	}
}

// GenerateStageDocuments generates all enabled document outputs for a workflow stage.
// Seeds the tenant into context so it works both from HTTP requests and background contexts;
// the downstream WorkflowDocumentOutputService / DocumentGenerationService each open their own
// tenant-scoped pgx tx on the RLS-fenced pilot pool.
func (a *StageDocumentGeneratorAdapter) GenerateStageDocuments(
	ctx context.Context,
	tenantID sharedDomain.ID,
	workflowType, stageID, entityRef string,
	generatedBy sharedDomain.ID,
) error {
	if database.TenantFromContext(ctx) == "" {
		ctx = database.ContextWithTenant(ctx, tenantID.String())
	}

	err := a.outputService.ProcessStageOutputs(ctx, tenantID, workflowType, stageID, entityRef, generatedBy)
	if err != nil {
		a.logger.Error("StageDocumentGeneratorAdapter: document generation failed",
			sharedDomain.Field{Key: "workflow_type", Value: workflowType},
			sharedDomain.Field{Key: "stage_id", Value: stageID},
			sharedDomain.Field{Key: "entity_ref", Value: entityRef},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("stage document generation failed: %w", err)
	}

	a.logger.Info("StageDocumentGeneratorAdapter: documents generated successfully",
		sharedDomain.Field{Key: "workflow_type", Value: workflowType},
		sharedDomain.Field{Key: "stage_id", Value: stageID},
		sharedDomain.Field{Key: "entity_ref", Value: entityRef})

	return nil
}
