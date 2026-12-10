package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	sharedDomain "maagi/internal/shared/domain"
)

// SetRevisionRepository wires the document revision store. Every render then
// records a revision (what produced the PDF) with the document.
func (s *DocumentGenerationService) SetRevisionRepository(repo domain.DocumentRevisionRepository) {
	s.revisionRepo = repo
}

// renderedDocument is one render of a document and what produced it.
type renderedDocument struct {
	html         string
	pdf          []byte
	pdfPath      string
	input        json.RawMessage
	brandingHash string
}

// renderInput is what a render's template received, stored on the revision.
type renderInput struct {
	Data     map[string]interface{} `json:"data"`
	Language string                 `json:"language"`
	Metadata map[string]interface{} `json:"metadata"`
	Agency   map[string]interface{} `json:"agency,omitempty"`
	Branding json.RawMessage        `json:"branding,omitempty"`
}

// renderDocument renders the template version once (HTML, then that same HTML
// to PDF) and stores the PDF under a new key. The HTML kept on the document is
// the one the PDF was made from.
func (s *DocumentGenerationService) renderDocument(
	ctx context.Context,
	version *domain.TemplateVersion,
	branding *domain.BrandSettings,
	req GenerateDocumentRequest,
	documentNumber string,
) (*renderedDocument, error) {
	if err := checkEngine(version); err != nil {
		return nil, err
	}
	input := s.buildRenderInput(ctx, branding, req, documentNumber)
	return s.renderFromInput(ctx, version, input, req.TenantID, documentNumber)
}

// checkEngine refuses a template version whose engine this service can't
// render yet.
func checkEngine(version *domain.TemplateVersion) error {
	if version.EngineOrDefault() != domain.TemplateEngineHTML {
		return fmt.Errorf("%w: template version %d uses the %s engine", ErrTemplateEngineUnsupported, version.VersionNumber, version.EngineOrDefault())
	}
	return nil
}

// buildRenderInput gathers what the template receives: the request's data, the
// metadata, the agency object and the branding as configured (storage paths,
// not embedded images).
func (s *DocumentGenerationService) buildRenderInput(
	ctx context.Context,
	branding *domain.BrandSettings,
	req GenerateDocumentRequest,
	documentNumber string,
) *renderInput {
	in := &renderInput{
		Data:     req.Data,
		Language: req.Language,
		Metadata: map[string]interface{}{
			"generated_at":    time.Now().Format(time.RFC3339),
			"document_type":   req.DocumentType,
			"related_entity":  req.RelatedEntity,
			"document_number": documentNumber,
		},
		Agency: s.agencyTemplateData(ctx, req.TenantID, req.Language),
	}
	if branding != nil {
		if b, err := json.Marshal(branding); err == nil {
			in.Branding = b
		}
	}
	return in
}

// renderFromInput renders a template version from a render input and stores
// the PDF. A job renders a revision from the input recorded with it, so a
// retry renders exactly what the first attempt would have.
func (s *DocumentGenerationService) renderFromInput(
	ctx context.Context,
	version *domain.TemplateVersion,
	input *renderInput,
	tenantID sharedDomain.ID,
	documentNumber string,
) (*renderedDocument, error) {
	if err := checkEngine(version); err != nil {
		return nil, err
	}

	// The branding is rebuilt from its recorded form, and its logo and stamp
	// embedded so the PDF engine needs no access to storage.
	var branding *domain.BrandSettings
	if len(input.Branding) > 0 {
		branding = &domain.BrandSettings{}
		if err := json.Unmarshal(input.Branding, branding); err != nil {
			return nil, fmt.Errorf("failed to read the recorded branding: %w", err)
		}
		s.resolveLogoDataURI(ctx, branding)
	}

	renderCtx := rendering.RenderContext{
		Data:     input.Data,
		Branding: branding,
		Language: input.Language,
		Metadata: input.Metadata,
		Agency:   input.Agency,
	}
	html, err := s.renderingService.RenderTemplateToHTML(ctx, version.RenderableHTML(), renderCtx)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errTemplateRender, err)
	}

	pdfOptions := rendering.DefaultPDFOptions()
	if branding != nil {
		if branding.PageSize != "" {
			pdfOptions.PageSize = branding.PageSize
		}
		if branding.PageOrientation != "" {
			pdfOptions.Orientation = branding.PageOrientation
		}
	}
	pdf, err := s.renderingService.RenderHTMLToPDF(ctx, html, pdfOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PDF: %w", err)
	}

	pdfPath, err := s.savePDF(ctx, pdf, s.buildPDFPath(documentNumber, tenantID), tenantID)
	if err != nil {
		return nil, err
	}

	out := &renderedDocument{html: html, pdf: pdf, pdfPath: pdfPath}
	if len(input.Branding) > 0 {
		sum := sha256.Sum256(input.Branding)
		out.brandingHash = hex.EncodeToString(sum[:])
	}
	if raw, err := json.Marshal(input); err != nil {
		// The PDF is issued either way; only re-rendering this revision's
		// exact input becomes impossible.
		s.logger.Warn("Render input could not be recorded",
			sharedDomain.Field{Key: "document_number", Value: documentNumber},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	} else {
		out.input = raw
	}
	return out, nil
}

// errTemplateRender: the template itself failed (a syntax or helper error).
// Rendering again gives the same result, so a job doesn't retry it.
var errTemplateRender = errors.New("failed to render HTML")

// newRevision builds the revision for a render of doc.
func newRevision(
	doc *domain.Document,
	number int,
	reason domain.RevisionReason,
	template *domain.Template,
	version *domain.TemplateVersion,
	r *renderedDocument,
	renderer string,
	createdBy sharedDomain.ID,
) *domain.DocumentRevision {
	now := time.Now().UTC()
	templateID, versionID := template.ID, version.ID
	rev := &domain.DocumentRevision{
		ID:                sharedDomain.NewID(),
		TenantID:          doc.TenantID,
		DocumentID:        doc.ID,
		Revision:          number,
		Status:            domain.RevisionReady,
		Reason:            reason,
		TemplateID:        &templateID,
		TemplateVersionID: &versionID,
		TemplateVersion:   version.VersionNumber,
		Engine:            version.EngineOrDefault(),
		Renderer:          renderer,
		BrandingHash:      r.brandingHash,
		RenderInput:       r.input,
		PDFPath:           r.pdfPath,
		PDFSHA256:         pdfSHA256(r.pdf),
		PDFSize:           int64(len(r.pdf)),
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if !createdBy.IsEmpty() {
		rev.CreatedBy = &createdBy
	}
	return rev
}

// existingRevision records the PDF of a document issued before revisions
// existed, as revision 1, before it is rendered again.
func existingRevision(doc *domain.Document) *domain.DocumentRevision {
	templateID := doc.TemplateID
	rev := &domain.DocumentRevision{
		ID:              sharedDomain.NewID(),
		TenantID:        doc.TenantID,
		DocumentID:      doc.ID,
		Revision:        1,
		Status:          domain.RevisionReady,
		Reason:          domain.RevisionExisting,
		TemplateVersion: doc.TemplateVersion,
		Engine:          domain.TemplateEngineHTML,
		PDFPath:         doc.PDFPath,
		PDFSize:         doc.FileSize,
		CreatedAt:       doc.GeneratedAt,
		UpdatedAt:       time.Now().UTC(),
	}
	if !templateID.IsEmpty() {
		rev.TemplateID = &templateID
	}
	if !doc.GeneratedBy.IsEmpty() {
		by := doc.GeneratedBy
		rev.CreatedBy = &by
	}
	return rev
}

// revisionsForRerender returns the revisions to record before a new render of
// doc (its existing PDF as revision 1 when it has no revision yet) and the
// number the new render takes.
func (s *DocumentGenerationService) revisionsForRerender(ctx context.Context, doc *domain.Document) ([]*domain.DocumentRevision, int, error) {
	if s.revisionRepo == nil {
		return nil, 0, nil
	}
	latest, err := s.revisionRepo.Latest(ctx, doc.TenantID, doc.ID)
	if err != nil {
		return nil, 0, err
	}
	if latest != nil {
		return nil, latest.Revision + 1, nil
	}
	if doc.PDFPath == "" {
		return nil, 1, nil
	}
	return []*domain.DocumentRevision{existingRevision(doc)}, 2, nil
}

// saveRevisions records revisions; a no-op when the store isn't wired.
func (s *DocumentGenerationService) saveRevisions(ctx context.Context, revs ...*domain.DocumentRevision) error {
	if s.revisionRepo == nil {
		return nil
	}
	for _, rev := range revs {
		if err := s.revisionRepo.Create(ctx, rev); err != nil {
			return err
		}
	}
	return nil
}

// withinTenantTx runs fn in one tenant transaction when a TxManager is wired;
// otherwise directly.
func (s *DocumentGenerationService) withinTenantTx(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context) error) error {
	if s.tx == nil {
		return fn(ctx)
	}
	return s.tx.WithinTenantTx(ctx, tenantID.String(), fn)
}

// DocumentRevisions lists a document's revisions, newest first.
func (s *DocumentGenerationService) DocumentRevisions(ctx context.Context, tenantID, documentID sharedDomain.ID) ([]*domain.DocumentRevision, error) {
	if s.revisionRepo == nil {
		return nil, nil
	}
	return s.revisionRepo.ListByDocument(ctx, tenantID, documentID)
}

// rendererName names the PDF engine in use, recorded on each revision.
func (s *DocumentGenerationService) rendererName() string {
	if s.renderingService == nil {
		return ""
	}
	return s.renderingService.RendererName()
}
