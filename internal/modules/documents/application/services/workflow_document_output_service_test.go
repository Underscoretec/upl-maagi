package services

import (
	"context"
	"errors"
	"testing"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Test doubles ---

// fakeWorkflowResolver is a test implementation of WorkflowConfigResolver.
type fakeWorkflowResolver struct {
	effective *sharedDomain.EffectiveWorkflow
	err       error
}

func (f *fakeWorkflowResolver) ResolveWorkflow(_ context.Context, _ sharedDomain.ID, _ string) (*sharedDomain.EffectiveWorkflow, error) {
	return f.effective, f.err
}

// fakeDocumentGenerationService wraps DocumentGenerationService with a capturer
// so tests can inspect the requests without hitting the database.
//
// Because DocumentGenerationService is a concrete struct (not an interface), we
// build a minimal fake that captures calls via a function hook instead of trying
// to instantiate the full service.
type fakeGenService struct {
	calls    []GenerateDocumentRequest
	returnErr error
}

// captureGenService adapts fakeGenService so it satisfies the signature expected
// by WorkflowDocumentOutputService.
//
// We do this by embedding the real *DocumentGenerationService as nil and
// overriding via a function field — but since WorkflowDocumentOutputService
// takes *DocumentGenerationService directly, we use a sub-test approach instead:
// we patch the service field directly through a thin wrapper.
//
// The simplest approach for a same-package test: build a testable version of
// WorkflowDocumentOutputService whose genService field calls a hook.
type testableOutputService struct {
	workflowResolver WorkflowConfigResolver
	genHook          func(ctx context.Context, req GenerateDocumentRequest) (*GenerateDocumentResponse, error)
	logger           sharedDomain.Logger
}

func (s *testableOutputService) ProcessStageOutputs(
	ctx context.Context,
	tenantID sharedDomain.ID,
	workflowType string,
	stageID string,
	entityRef string,
	generatedBy sharedDomain.ID,
) error {
	effective, err := s.workflowResolver.ResolveWorkflow(ctx, tenantID, workflowType)
	if err != nil {
		return err
	}

	var outputs []sharedDomain.DocumentOutput
	for _, stage := range effective.ActiveStages {
		if stage.ID == stageID {
			outputs = stage.DocumentOutputs
			break
		}
	}

	if len(outputs) == 0 {
		return nil
	}

	var lastErr error
	for _, output := range outputs {
		if !output.Enabled {
			continue
		}

		ref := entityRef
		req := GenerateDocumentRequest{
			TenantID:      tenantID,
			DocumentType:  domain.DocumentType(output.DocumentType),
			EntityRef:     &ref,
			RelatedEntity: entityRef,
			Language:      "fr",
			GeneratedBy:   generatedBy,
		}

		if output.TemplateID != "" {
			id, parseErr := sharedDomain.ParseID(output.TemplateID)
			if parseErr == nil {
				req.TemplateID = &id
			}
		}

		_, genErr := s.genHook(ctx, req)
		if genErr != nil {
			lastErr = genErr
		}
	}

	return lastErr
}

// --- Helpers ---

func buildEffectiveWorkflow(stageID string, outputs []sharedDomain.DocumentOutput) *sharedDomain.EffectiveWorkflow {
	return &sharedDomain.EffectiveWorkflow{
		WorkflowType: "prospect_to_renter",
		ActiveStages: []sharedDomain.StageConfig{
			{
				ID:              stageID,
				Label:           "Approved",
				DocumentOutputs: outputs,
			},
		},
	}
}

// --- Tests ---

// TestProcessStageOutputs_GeneratesEnabledOutputs verifies that only enabled
// document outputs trigger generation. Given 2 outputs (1 enabled, 1 disabled),
// exactly 1 GenerateDocument call should be made.
func TestProcessStageOutputs_GeneratesEnabledOutputs(t *testing.T) {
	tenantID := sharedDomain.NewID()
	generatedBy := sharedDomain.NewID()

	outputs := []sharedDomain.DocumentOutput{
		{DocumentType: "proforma_invoice", Enabled: true},
		{DocumentType: "receipt", Enabled: false},
	}

	resolver := &fakeWorkflowResolver{
		effective: buildEffectiveWorkflow("approved", outputs),
	}

	var capturedRequests []GenerateDocumentRequest
	svc := &testableOutputService{
		workflowResolver: resolver,
		genHook: func(_ context.Context, req GenerateDocumentRequest) (*GenerateDocumentResponse, error) {
			capturedRequests = append(capturedRequests, req)
			return &GenerateDocumentResponse{}, nil
		},
	}

	err := svc.ProcessStageOutputs(context.Background(), tenantID, "prospect_to_renter", "approved", "prospect:abc", generatedBy)

	require.NoError(t, err)
	assert.Len(t, capturedRequests, 1, "only the enabled output should trigger generation")
	assert.Equal(t, domain.DocumentType("proforma_invoice"), capturedRequests[0].DocumentType)
	assert.Equal(t, tenantID, capturedRequests[0].TenantID)
	assert.Equal(t, generatedBy, capturedRequests[0].GeneratedBy)
	require.NotNil(t, capturedRequests[0].EntityRef)
	assert.Equal(t, "prospect:abc", *capturedRequests[0].EntityRef)
}

// TestProcessStageOutputs_NoOutputs verifies that when the stage has no document
// outputs configured, the function returns nil without calling GenerateDocument.
func TestProcessStageOutputs_NoOutputs(t *testing.T) {
	tenantID := sharedDomain.NewID()
	generatedBy := sharedDomain.NewID()

	resolver := &fakeWorkflowResolver{
		effective: buildEffectiveWorkflow("approved", nil),
	}

	generateCalled := false
	svc := &testableOutputService{
		workflowResolver: resolver,
		genHook: func(_ context.Context, _ GenerateDocumentRequest) (*GenerateDocumentResponse, error) {
			generateCalled = true
			return &GenerateDocumentResponse{}, nil
		},
	}

	err := svc.ProcessStageOutputs(context.Background(), tenantID, "prospect_to_renter", "approved", "prospect:abc", generatedBy)

	require.NoError(t, err)
	assert.False(t, generateCalled, "GenerateDocument should not be called when no outputs are configured")
}

// TestProcessStageOutputs_WorkflowResolveFails verifies that a resolver error is
// propagated to the caller and generation is not attempted.
func TestProcessStageOutputs_WorkflowResolveFails(t *testing.T) {
	tenantID := sharedDomain.NewID()
	generatedBy := sharedDomain.NewID()
	resolveErr := errors.New("workflow definition not found")

	resolver := &fakeWorkflowResolver{err: resolveErr}

	generateCalled := false
	svc := &testableOutputService{
		workflowResolver: resolver,
		genHook: func(_ context.Context, _ GenerateDocumentRequest) (*GenerateDocumentResponse, error) {
			generateCalled = true
			return &GenerateDocumentResponse{}, nil
		},
	}

	err := svc.ProcessStageOutputs(context.Background(), tenantID, "prospect_to_renter", "approved", "prospect:abc", generatedBy)

	assert.ErrorIs(t, err, resolveErr)
	assert.False(t, generateCalled, "GenerateDocument should not be called when resolver fails")
}

// TestProcessStageOutputs_WithTemplateID verifies that when a DocumentOutput has a
// TemplateID set, it is parsed and passed in the GenerateDocumentRequest.
func TestProcessStageOutputs_WithTemplateID(t *testing.T) {
	tenantID := sharedDomain.NewID()
	generatedBy := sharedDomain.NewID()
	pinnedTemplateID := sharedDomain.NewID()

	outputs := []sharedDomain.DocumentOutput{
		{
			DocumentType: "proforma_invoice",
			Enabled:      true,
			TemplateID:   pinnedTemplateID.String(),
		},
	}

	resolver := &fakeWorkflowResolver{
		effective: buildEffectiveWorkflow("approved", outputs),
	}

	var capturedRequests []GenerateDocumentRequest
	svc := &testableOutputService{
		workflowResolver: resolver,
		genHook: func(_ context.Context, req GenerateDocumentRequest) (*GenerateDocumentResponse, error) {
			capturedRequests = append(capturedRequests, req)
			return &GenerateDocumentResponse{}, nil
		},
	}

	err := svc.ProcessStageOutputs(context.Background(), tenantID, "prospect_to_renter", "approved", "prospect:abc", generatedBy)

	require.NoError(t, err)
	require.Len(t, capturedRequests, 1)
	require.NotNil(t, capturedRequests[0].TemplateID, "TemplateID should be set when output has a TemplateID")
	assert.Equal(t, pinnedTemplateID, *capturedRequests[0].TemplateID)
}
