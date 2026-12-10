package services_test

// Tests for the idempotency guard added in DocumentGenerationService.GenerateDocument
// to fix the duplicate-proforma bug.
//
// Background: ApproveProspect fires both the synchronous StageDocumentGenerator AND
// the async ProspectApprovedHandler (via NATS) for the same business event. Without
// a guard, each path generates a fresh document with a new sequence number, leaving
// two `documents` rows per approval (see
// docs/implementation/agency/prospects/prospect-approval-document-flow.md §7).
//
// The guard sits at the top of GenerateDocument: when RelatedEntity is set, look up
// the most-recent non-voided document of the same type for that entity. If one exists,
// return it instead of producing a new row.

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	docServices "maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// stubDocumentRepoForDedup is a minimal DocumentRepository implementation that
// records calls to FindLatestByRelatedEntity and lets the test control the result.
// All other methods return safe defaults; the guard short-circuits before the
// service touches them in the duplicate case.
type stubDocumentRepoForDedup struct {
	existing             *domain.Document
	lookupErr            error
	lookupCalls          int
	lastLookupEntity     string
	lastLookupDocType    domain.DocumentType
	createCalled         bool
	getNextSequenceCalls int
}

func (r *stubDocumentRepoForDedup) Create(ctx context.Context, doc *domain.Document) error {
	r.createCalled = true
	return nil
}
func (r *stubDocumentRepoForDedup) Update(ctx context.Context, doc *domain.Document) error {
	return nil
}
func (r *stubDocumentRepoForDedup) FindByID(ctx context.Context, id sharedDomain.ID, tenantID sharedDomain.ID) (*domain.Document, error) {
	return nil, errors.New("not used")
}
func (r *stubDocumentRepoForDedup) FindByNumber(ctx context.Context, number string, tenantID sharedDomain.ID) (*domain.Document, error) {
	return nil, errors.New("not used")
}
func (r *stubDocumentRepoForDedup) FindLatestByRelatedEntity(
	ctx context.Context,
	tenantID sharedDomain.ID,
	relatedEntity string,
	documentType domain.DocumentType,
) (*domain.Document, error) {
	r.lookupCalls++
	r.lastLookupEntity = relatedEntity
	r.lastLookupDocType = documentType
	return r.existing, r.lookupErr
}
func (r *stubDocumentRepoForDedup) List(ctx context.Context, filter domain.DocumentFilter) ([]*domain.Document, int64, error) {
	return nil, 0, nil
}
func (r *stubDocumentRepoForDedup) Delete(ctx context.Context, id sharedDomain.ID, tenantID sharedDomain.ID) error {
	return nil
}
func (r *stubDocumentRepoForDedup) GetNextSequence(ctx context.Context, tenantID sharedDomain.ID, documentType domain.DocumentType, year int, entityCode string, period string) (int, error) {
	r.getNextSequenceCalls++
	return 1, nil
}

type noopLoggerForDedup struct{}

func (noopLoggerForDedup) Debug(string, ...sharedDomain.Field) {}
func (noopLoggerForDedup) Info(string, ...sharedDomain.Field)  {}
func (noopLoggerForDedup) Warn(string, ...sharedDomain.Field)  {}
func (noopLoggerForDedup) Error(string, ...sharedDomain.Field) {}
func (noopLoggerForDedup) Fatal(string, ...sharedDomain.Field) {}
func (noopLoggerForDedup) With(...sharedDomain.Field) sharedDomain.Logger {
	return noopLoggerForDedup{}
}

// makeExistingDoc builds the kind of Document the repo would return on a duplicate
// lookup (already persisted, with content set).
func makeExistingDoc(t *testing.T, tenantID, userID sharedDomain.ID, relatedEntity string) *domain.Document {
	t.Helper()
	doc, err := domain.NewDocument(
		tenantID, domain.TypeProposalInvoice,
		sharedDomain.NewID(), 1, "Existing proforma", "fr",
		relatedEntity, userID,
	)
	require.NoError(t, err)
	doc.DocumentNumber = "PF-2026-EXISTING"
	require.NoError(t, doc.SetContent("<html>existing</html>", "s3://bucket/existing.pdf", 100))
	return doc
}

// ---------------------------------------------------------------------------
// Guard fires: duplicate generation request returns the existing doc
// ---------------------------------------------------------------------------

func TestGenerateDocument_DuplicateRequest_ReturnsExistingWithoutAllocatingNewSequence(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	relatedEntity := "prospect:" + sharedDomain.NewID().String()

	existing := makeExistingDoc(t, tenantID, userID, relatedEntity)
	repo := &stubDocumentRepoForDedup{existing: existing}

	svc := docServices.NewDocumentGenerationService(repo, nil, nil, nil, nil, nil, "", noopLoggerForDedup{})

	resp, err := svc.GenerateDocument(context.Background(), docServices.GenerateDocumentRequest{
		TenantID:      tenantID,
		DocumentType:  domain.TypeProposalInvoice,
		Title:         "Proforma — duplicate request",
		Language:      "fr",
		RelatedEntity: relatedEntity,
		GeneratedBy:   userID,
		Data:          map[string]interface{}{"k": "v"},
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, existing.ID, resp.Document.ID,
		"guard must return the existing document, not a fresh one")
	assert.Equal(t, "PF-2026-EXISTING", resp.Document.DocumentNumber,
		"existing document number must be returned verbatim")

	// Verify the guard short-circuited before any sequence allocation or row creation
	assert.Equal(t, 1, repo.lookupCalls, "guard must have looked up exactly once")
	assert.Equal(t, relatedEntity, repo.lastLookupEntity)
	assert.Equal(t, domain.TypeProposalInvoice, repo.lastLookupDocType)
	assert.Equal(t, 0, repo.getNextSequenceCalls,
		"guard must short-circuit BEFORE GetNextSequence — that's the bug we're fixing")
	assert.False(t, repo.createCalled,
		"guard must short-circuit BEFORE documentRepo.Create — no duplicate row")
}

// ---------------------------------------------------------------------------
// Short-circuits: guard MUST NOT fire when there is no RelatedEntity
// ---------------------------------------------------------------------------

// callIgnoringPostGuardPanic invokes GenerateDocument and silently absorbs any
// post-guard panic (e.g. nil templateRepo). We only care here about whether the
// guard was consulted; the downstream pipeline isn't wired up in these tests.
func callIgnoringPostGuardPanic(svc *docServices.DocumentGenerationService, req docServices.GenerateDocumentRequest) {
	defer func() { _ = recover() }()
	_, _ = svc.GenerateDocument(context.Background(), req)
}

func TestGenerateDocument_NoRelatedEntity_GuardSkippedEntirely(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	// Even if the repo would return a match, the guard MUST NOT consult it when
	// RelatedEntity is empty.
	wrongMatch := makeExistingDoc(t, tenantID, userID, "")
	repo := &stubDocumentRepoForDedup{existing: wrongMatch}

	svc := docServices.NewDocumentGenerationService(repo, nil, nil, nil, nil, nil, "", noopLoggerForDedup{})

	callIgnoringPostGuardPanic(svc, docServices.GenerateDocumentRequest{
		TenantID:     tenantID,
		DocumentType: domain.TypeProposalInvoice,
		Title:        "One-off",
		Language:     "fr",
		GeneratedBy:  userID,
		Data:         map[string]interface{}{"k": "v"},
		// RelatedEntity intentionally omitted
	})

	assert.Equal(t, 0, repo.lookupCalls,
		"guard must skip the lookup entirely when RelatedEntity is empty: "+
			"one-off manual generation is the caller's responsibility")
}

// ---------------------------------------------------------------------------
// Resilience: a lookup error must not block generation
// ---------------------------------------------------------------------------

func TestGenerateDocument_LookupError_LogsAndContinuesToGeneration(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	relatedEntity := "prospect:" + sharedDomain.NewID().String()

	repo := &stubDocumentRepoForDedup{lookupErr: errors.New("transient DB error")}
	svc := docServices.NewDocumentGenerationService(repo, nil, nil, nil, nil, nil, "", noopLoggerForDedup{})

	callIgnoringPostGuardPanic(svc, docServices.GenerateDocumentRequest{
		TenantID:      tenantID,
		DocumentType:  domain.TypeProposalInvoice,
		Title:         "Proforma",
		Language:      "fr",
		RelatedEntity: relatedEntity,
		GeneratedBy:   userID,
		Data:          map[string]interface{}{"k": "v"},
	})

	assert.Equal(t, 1, repo.lookupCalls,
		"guard must have attempted the lookup even though it returned an error")
}

// An agreed proforma version is a NEW document even though the prospect already has a proforma: the
// caller sets NewVersion, so the guard does not collapse it onto the previous version's document.
func TestGenerateDocument_NewVersion_SkipsDedup(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	relatedEntity := "prospect:" + sharedDomain.NewID().String()
	repo := &stubDocumentRepoForDedup{existing: makeExistingDoc(t, tenantID, userID, relatedEntity)}
	svc := docServices.NewDocumentGenerationService(repo, nil, nil, nil, nil, nil, "", noopLoggerForDedup{})

	callIgnoringPostGuardPanic(svc, docServices.GenerateDocumentRequest{
		TenantID:      tenantID,
		DocumentType:  domain.TypeProposalInvoice,
		Title:         "Proforma v3",
		Language:      "fr",
		RelatedEntity: relatedEntity,
		GeneratedBy:   userID,
		Data:          map[string]interface{}{"k": "v"},
		NewVersion:    true,
	})

	assert.Equal(t, 0, repo.lookupCalls, "a new version must not be collapsed onto the existing document")
}

// A rent notice rendered again (ReplaceExisting) goes past the guard to render the existing document
// in place, instead of handing back the stored one unchanged.
func TestGenerateDocument_ReplaceExisting_RendersAgain(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	relatedEntity := "invoice:" + sharedDomain.NewID().String()
	existing := makeExistingDoc(t, tenantID, userID, relatedEntity)
	repo := &stubDocumentRepoForDedup{existing: existing}
	svc := docServices.NewDocumentGenerationService(repo, nil, nil, nil, nil, nil, "", noopLoggerForDedup{})

	var resp *docServices.GenerateDocumentResponse
	func() {
		defer func() { _ = recover() }() // no template repo past the guard
		resp, _ = svc.GenerateDocument(context.Background(), docServices.GenerateDocumentRequest{
			TenantID:        tenantID,
			DocumentType:    domain.TypeRentNotice,
			Title:           "Avis",
			Language:        "fr",
			RelatedEntity:   relatedEntity,
			GeneratedBy:     userID,
			Data:            map[string]interface{}{"k": "v"},
			ReplaceExisting: true,
		})
	}()

	assert.Equal(t, 1, repo.lookupCalls, "the existing document is looked up")
	assert.Nil(t, resp, "the stored document is not handed back as is")
	assert.False(t, repo.createCalled, "no second document")
	assert.Equal(t, 0, repo.getNextSequenceCalls, "no new number is drawn")
}
