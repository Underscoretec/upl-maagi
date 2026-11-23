package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func prospectRegistry() *AssemblerRegistry {
	r := NewAssemblerRegistry()
	r.Register(&mockAssembler{entityType: "prospect", documentTypes: []domain.DocumentType{domain.TypeProposalInvoice}})
	return r
}

func TestAssemblerRegistry_Supports(t *testing.T) {
	r := prospectRegistry()
	assert.True(t, r.Supports("prospect", domain.TypeProposalInvoice))
	assert.False(t, r.Supports("prospect", domain.TypeInvoice))
	assert.False(t, r.Supports("lease", domain.TypeInvoice), "unknown entity type")
}

func TestSupportsEntityDocument(t *testing.T) {
	gen := &DocumentGenerationService{}
	assert.True(t, gen.SupportsEntityDocument("prospect:x", domain.TypeInvoice), "no registry → let generation decide")

	gen.SetAssemblerRegistry(prospectRegistry())
	id := sharedDomain.NewID().String()
	assert.True(t, gen.SupportsEntityDocument("prospect:"+id, domain.TypeProposalInvoice))
	assert.False(t, gen.SupportsEntityDocument("prospect:"+id, domain.TypeInvoice), "retired prospect invoice")
	assert.True(t, gen.SupportsEntityDocument("lease:"+id, domain.TypeInvoice), "no assembler for the type → generation reports it")
	assert.True(t, gen.SupportsEntityDocument("garbage", domain.TypeInvoice), "unparsable ref → generation reports it")
}

// The REAL ProcessStageOutputs skips an enabled output the entity's assembler no longer produces, without
// calling GenerateDocument (which would fail: this service has no template/render dependencies) and
// without failing the stage.
func TestProcessStageOutputs_SkipsRetiredOutput(t *testing.T) {
	gen := &DocumentGenerationService{}
	gen.SetAssemblerRegistry(prospectRegistry())
	resolver := &fakeWorkflowResolver{effective: buildEffectiveWorkflow("lease_created", []sharedDomain.DocumentOutput{
		{DocumentType: "invoice", Enabled: true},
	})}
	svc := NewWorkflowDocumentOutputService(resolver, gen, nil)

	err := svc.ProcessStageOutputs(context.Background(), sharedDomain.NewID(), "prospect_to_renter", "lease_created",
		"prospect:"+sharedDomain.NewID().String(), sharedDomain.NewID())
	require.NoError(t, err, "a retired output must not block the stage")
}

// Entering the approved stage no longer generates the proforma PDF: it is produced when the proforma is
// agreed. (No GenerateDocument dependency is wired, so any generation attempt would fail the test.)
func TestProcessStageOutputs_ProformaNotGeneratedOnStageEntry(t *testing.T) {
	resolver := &fakeWorkflowResolver{effective: buildEffectiveWorkflow("approved", []sharedDomain.DocumentOutput{
		{DocumentType: "proposal_invoice", Enabled: true, TemplateID: sharedDomain.NewID().String()},
	})}
	svc := NewWorkflowDocumentOutputService(resolver, &DocumentGenerationService{}, nil)
	err := svc.ProcessStageOutputs(context.Background(), sharedDomain.NewID(), "prospect_to_renter", "approved",
		"prospect:"+sharedDomain.NewID().String(), sharedDomain.NewID())
	require.NoError(t, err)
}

func TestIsProformaLifecycleOutput(t *testing.T) {
	assert.True(t, isProformaLifecycleOutput("prospect_to_renter", "proposal_invoice"))
	assert.False(t, isProformaLifecycleOutput("prospect_to_renter", "lease_agreement"))
	assert.False(t, isProformaLifecycleOutput("lease_lifecycle", "proposal_invoice"))
}

// A tenant without an enabled proforma output gets no PDF on agreement (and no generation attempt).
func TestProcessProformaAgreed_DisabledOutput_NoGeneration(t *testing.T) {
	resolver := &fakeWorkflowResolver{effective: buildEffectiveWorkflow("approved", []sharedDomain.DocumentOutput{
		{DocumentType: "proposal_invoice", Enabled: false},
	})}
	svc := NewWorkflowDocumentOutputService(resolver, &DocumentGenerationService{}, nil)
	require.NoError(t, svc.ProcessProformaAgreed(context.Background(), sharedDomain.NewID(), "prospect:"+sharedDomain.NewID().String(), sharedDomain.NewID()))
}
