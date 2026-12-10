package services

import (
	"context"
	"fmt"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// WorkflowConfigResolver is the interface needed from the workflow config service.
// Defined here to avoid importing the shared application services package directly.
type WorkflowConfigResolver interface {
	ResolveWorkflow(ctx context.Context, tenantID sharedDomain.ID, workflowType string) (*sharedDomain.EffectiveWorkflow, error)
}

// WorkflowDocumentOutputService processes document outputs configured on workflow stages.
// When an entity transitions to a stage that has DocumentOutputs configured, this service
// generates the corresponding documents.
type WorkflowDocumentOutputService struct {
	workflowResolver WorkflowConfigResolver
	genService       *DocumentGenerationService
	logger           sharedDomain.Logger
}

// NewWorkflowDocumentOutputService creates a new WorkflowDocumentOutputService.
func NewWorkflowDocumentOutputService(
	resolver WorkflowConfigResolver,
	genService *DocumentGenerationService,
	logger sharedDomain.Logger,
) *WorkflowDocumentOutputService {
	return &WorkflowDocumentOutputService{
		workflowResolver: resolver,
		genService:       genService,
		logger:           logger,
	}
}

// ProcessStageOutputs generates all enabled document outputs for a given workflow stage.
// It resolves the effective workflow for the tenant, finds the stage, and iterates
// through its DocumentOutputs, generating each enabled document.
//
// Errors from individual document generation are logged but do not stop processing
// of remaining outputs. The last generation error is returned so callers can decide
// whether to treat it as fatal.
func (s *WorkflowDocumentOutputService) ProcessStageOutputs(
	ctx context.Context,
	tenantID sharedDomain.ID,
	workflowType string,
	stageID string,
	entityRef string,
	generatedBy sharedDomain.ID,
) error {
	// 1. Resolve effective workflow for tenant (applies regulatory + tenant overrides).
	effective, err := s.workflowResolver.ResolveWorkflow(ctx, tenantID, workflowType)
	if err != nil {
		return fmt.Errorf("failed to resolve workflow %s: %w", workflowType, err)
	}

	// 2. Find the stage in active stages and collect its document outputs.
	var outputs []sharedDomain.DocumentOutput
	for _, stage := range effective.ActiveStages {
		if stage.ID == stageID {
			outputs = stage.DocumentOutputs
			break
		}
	}

	if len(outputs) == 0 {
		if s.logger != nil {
			s.logger.Debug("No document outputs configured for stage",
				sharedDomain.Field{Key: "workflow_type", Value: workflowType},
				sharedDomain.Field{Key: "stage_id", Value: stageID},
			)
		}
		return nil
	}

	// 3. Generate each enabled output. Stop on first failure — if a document
	//    generation fails, the stage transition should not proceed.
	for _, output := range outputs {
		if !output.Enabled {
			continue
		}
		// The proforma is a negotiation document: entering a stage only opens its draft (live preview). Its
		// PDF is produced when the proforma is agreed (ProcessProformaAgreed), not on stage entry.
		if isProformaLifecycleOutput(workflowType, output.DocumentType) {
			continue
		}
		// An output the entity's assembler no longer produces (e.g. the retired prospect-scoped
		// "invoice": the first invoice is a lease document) is skipped, not fatal — a tenant that had it
		// enabled must not have the stage transition blocked by it.
		if s.genService != nil && !s.genService.SupportsEntityDocument(entityRef, domain.DocumentType(output.DocumentType)) {
			if s.logger != nil {
				s.logger.Warn("Skipping stage document output not supported for this entity",
					sharedDomain.Field{Key: "document_type", Value: output.DocumentType},
					sharedDomain.Field{Key: "stage_id", Value: stageID},
					sharedDomain.Field{Key: "entity_ref", Value: entityRef},
				)
			}
			continue
		}

		ref := entityRef
		req := GenerateDocumentRequest{
			// Nobody waits: the PDF renders as a background job.
			RenderInBackground: true,
			TenantID:           tenantID,
			DocumentType:       domain.DocumentType(output.DocumentType),
			EntityRef:          &ref,
			RelatedEntity:      entityRef,
			Language:           "fr", // Default language; can be made configurable later.
			GeneratedBy:        generatedBy,
		}

		// If a specific template is pinned on the output, honour it.
		if output.TemplateID != "" {
			id, parseErr := sharedDomain.ParseID(output.TemplateID)
			if parseErr == nil {
				req.TemplateID = &id
			}
		}

		_, genErr := s.genService.GenerateDocument(ctx, req)
		if genErr != nil {
			if s.logger != nil {
				s.logger.Error("Failed to generate document output — aborting stage outputs",
					sharedDomain.Field{Key: "document_type", Value: output.DocumentType},
					sharedDomain.Field{Key: "stage_id", Value: stageID},
					sharedDomain.Field{Key: "entity_ref", Value: entityRef},
					sharedDomain.Field{Key: "error", Value: genErr.Error()},
				)
			}
			return fmt.Errorf("document generation failed for %s: %w", output.DocumentType, genErr)
		}

		if s.logger != nil {
			s.logger.Info("Document output generated successfully",
				sharedDomain.Field{Key: "document_type", Value: output.DocumentType},
				sharedDomain.Field{Key: "stage_id", Value: stageID},
				sharedDomain.Field{Key: "entity_ref", Value: entityRef},
			)
		}
	}

	return nil
}

// proformaWorkflowType is the workflow whose proforma output follows the proforma lifecycle.
const proformaWorkflowType = "prospect_to_renter"

// isProformaLifecycleOutput reports whether a stage output is triggered by the proforma lifecycle (the
// proforma becoming agreed) rather than by entering the stage.
func isProformaLifecycleOutput(workflowType, documentType string) bool {
	return workflowType == proformaWorkflowType && documentType == string(domain.TypeProposalInvoice)
}

// ProcessProformaAgreed generates the proforma PDF when a prospect's proforma is agreed (accepted by the
// prospect, and approved by the agency owner when the agency policy required it). It honours the tenant's
// configured proposal_invoice stage output — enabled flag and pinned template — from the effective
// prospect_to_renter workflow; a tenant with no enabled proposal_invoice output gets no PDF.
func (s *WorkflowDocumentOutputService) ProcessProformaAgreed(
	ctx context.Context,
	tenantID sharedDomain.ID,
	entityRef string,
	generatedBy sharedDomain.ID,
) error {
	effective, err := s.workflowResolver.ResolveWorkflow(ctx, tenantID, proformaWorkflowType)
	if err != nil {
		return fmt.Errorf("failed to resolve workflow %s: %w", proformaWorkflowType, err)
	}
	for _, stage := range effective.ActiveStages {
		for _, output := range stage.DocumentOutputs {
			if !output.Enabled || !isProformaLifecycleOutput(proformaWorkflowType, output.DocumentType) {
				continue
			}
			ref := entityRef
			req := GenerateDocumentRequest{
				// Nobody waits: the PDF renders as a background job.
				RenderInBackground: true,
				TenantID:           tenantID,
				DocumentType:       domain.TypeProposalInvoice,
				EntityRef:          &ref,
				RelatedEntity:      entityRef,
				Language:           "fr",
				GeneratedBy:        generatedBy,
				// Each agreed version is its own document (a rejected/revised negotiation agrees again).
				NewVersion: true,
			}
			if output.TemplateID != "" {
				if id, parseErr := sharedDomain.ParseID(output.TemplateID); parseErr == nil {
					req.TemplateID = &id
				}
			}
			if _, genErr := s.genService.GenerateDocument(ctx, req); genErr != nil {
				return fmt.Errorf("proforma generation failed: %w", genErr)
			}
			return nil // one proforma per agreement
		}
	}
	return nil
}
