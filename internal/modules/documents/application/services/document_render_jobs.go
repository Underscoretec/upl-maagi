package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"maagi/internal/modules/documents/domain"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// A render a user waits for runs as a job. The request records the revision
// (status rendering, with its render input) and the job in one transaction,
// then waits up to the interactive wait. The job renders the revision from its
// recorded input, so a retry renders exactly what the first attempt would
// have; when it finishes the revision becomes ready (or failed) and the
// document points to it.

// DefaultInteractiveWait is how long a user's request waits for its render job
// before answering that the PDF is still being prepared (PDF_INTERACTIVE_WAIT).
const DefaultInteractiveWait = 3 * time.Second

// revisionPollInterval: how often a waiting request reads its revision, for a
// job that runs in another process (the in-process signal covers the rest).
const revisionPollInterval = 250 * time.Millisecond

// RevisionRenderQueue records the job that renders a revision. It joins the
// caller's transaction when ctx carries one, so the job exists only if the
// revision does.
type RevisionRenderQueue interface {
	EnqueueRevision(ctx context.Context, job RevisionJob) error
}

// RevisionJob identifies the revision a job renders. Label names the document
// to the agency if the render fails.
type RevisionJob struct {
	TenantID   sharedDomain.ID
	DocumentID sharedDomain.ID
	RevisionID sharedDomain.ID
	Label      string
	// Background: nobody waits; the job runs with the bulk renders.
	Background bool
}

// RenderNotice tells the user who asked for a render how it ended.
type RenderNotice struct {
	TenantID       sharedDomain.ID
	UserID         sharedDomain.ID
	DocumentID     sharedDomain.ID
	DocumentNumber string
	DocumentType   domain.DocumentType
	Revision       int
	// Ready: the PDF is there; otherwise the render failed with FailureCode.
	Ready       bool
	FailureCode string
}

// RenderNotifier delivers render notices to the user's notifications stream.
// Best effort: a lost notice leaves the document as it is, and the screen
// catches up on its next read.
type RenderNotifier interface {
	NotifyRender(ctx context.Context, notice RenderNotice)
}

// SetRenderNotifier wires the notices sent when a revision's job ends.
func (s *DocumentGenerationService) SetRenderNotifier(n RenderNotifier) {
	s.renderNotifier = n
}

// notifyRender tells the revision's requester how its render ended.
func (s *DocumentGenerationService) notifyRender(ctx context.Context, doc *domain.Document, rev *domain.DocumentRevision) {
	if s.renderNotifier == nil || rev.CreatedBy == nil || doc == nil {
		return
	}
	s.renderNotifier.NotifyRender(ctx, RenderNotice{
		TenantID: doc.TenantID, UserID: *rev.CreatedBy, DocumentID: doc.ID,
		DocumentNumber: doc.DocumentNumber, DocumentType: doc.DocumentType, Revision: rev.Revision,
		Ready: rev.Status == domain.RevisionReady, FailureCode: rev.FailureCode,
	})
}

// SetRevisionRenderQueue wires the job queue. Requests marked RenderInJob then
// record their render as a job and wait up to interactiveWait for it (the
// default when zero or less).
func (s *DocumentGenerationService) SetRevisionRenderQueue(queue RevisionRenderQueue, interactiveWait time.Duration) {
	if interactiveWait <= 0 {
		interactiveWait = DefaultInteractiveWait
	}
	s.renderQueue = queue
	s.interactiveWait = interactiveWait
	if s.waiters == nil {
		s.waiters = newRevisionWaiters()
	}
}

// rendersInJob reports whether this request's render runs as a job. A render
// asked for from inside a render job runs there and then.
func (s *DocumentGenerationService) rendersInJob(ctx context.Context, req GenerateDocumentRequest) bool {
	if documentrender.InRenderJob(ctx) || documentrender.IsBulkRender(ctx) {
		return false
	}
	return (req.RenderInJob || req.RenderInBackground) && s.renderQueue != nil && s.revisionRepo != nil
}

// missingPDF explains why a document has no PDF to serve: still being
// prepared (documentrender.ErrRenderPending) or never produced.
func (s *DocumentGenerationService) missingPDF(ctx context.Context, doc *domain.Document) error {
	if s.revisionRepo != nil {
		if latest, err := s.revisionRepo.Latest(ctx, doc.TenantID, doc.ID); err == nil && latest != nil && latest.Status == domain.RevisionRendering {
			return fmt.Errorf("document %s: %w", doc.DocumentNumber, documentrender.ErrRenderPending)
		}
	}
	return fmt.Errorf("document PDF not generated")
}

// waitFor is how long the call waits for its job: none in the background.
func (s *DocumentGenerationService) waitFor(req GenerateDocumentRequest) time.Duration {
	if req.RenderInBackground && !req.RenderInJob {
		return 0
	}
	return s.interactiveWait
}

// pendingRevision builds a revision waiting for its job.
func pendingRevision(
	doc *domain.Document,
	number int,
	reason domain.RevisionReason,
	templateID, versionID sharedDomain.ID,
	version *domain.TemplateVersion,
	input json.RawMessage,
	createdBy sharedDomain.ID,
) *domain.DocumentRevision {
	now := time.Now().UTC()
	rev := &domain.DocumentRevision{
		ID:                sharedDomain.NewID(),
		TenantID:          doc.TenantID,
		DocumentID:        doc.ID,
		Revision:          number,
		Status:            domain.RevisionRendering,
		Reason:            reason,
		TemplateID:        &templateID,
		TemplateVersionID: &versionID,
		TemplateVersion:   version.VersionNumber,
		Engine:            version.EngineOrDefault(),
		RenderInput:       input,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if !createdBy.IsEmpty() {
		rev.CreatedBy = &createdBy
	}
	return rev
}

func revisionJob(doc *domain.Document, rev *domain.DocumentRevision, background bool) RevisionJob {
	label := doc.DocumentNumber
	if doc.Title != "" {
		label = doc.Title + " " + doc.DocumentNumber
	}
	return RevisionJob{TenantID: doc.TenantID, DocumentID: doc.ID, RevisionID: rev.ID, Label: label, Background: background}
}

// queueFirstIssue saves a new document (a draft until its PDF exists), its
// first revision and the job, then waits for the render.
func (s *DocumentGenerationService) queueFirstIssue(
	ctx context.Context,
	doc *domain.Document,
	template *domain.Template,
	version *domain.TemplateVersion,
	branding *domain.BrandSettings,
	req GenerateDocumentRequest,
) (*GenerateDocumentResponse, error) {
	if err := checkEngine(version); err != nil {
		return nil, err
	}
	input, err := json.Marshal(s.buildRenderInput(ctx, branding, req, doc.DocumentNumber))
	if err != nil {
		return nil, fmt.Errorf("failed to record the render input: %w", err)
	}
	rev := pendingRevision(doc, 1, domain.RevisionFirstIssue, template.ID, version.ID, version, input, req.GeneratedBy)
	if err := s.withinTenantTx(ctx, doc.TenantID, func(txCtx context.Context) error {
		if err := s.documentRepo.Create(txCtx, doc); err != nil {
			return fmt.Errorf("failed to save document: %w", err)
		}
		if err := s.revisionRepo.Create(txCtx, rev); err != nil {
			return fmt.Errorf("failed to save document revision: %w", err)
		}
		if err := s.renderQueue.EnqueueRevision(txCtx, revisionJob(doc, rev, s.waitFor(req) == 0)); err != nil {
			return fmt.Errorf("failed to queue the render: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	s.logger.Info("Document render queued",
		sharedDomain.Field{Key: "document_id", Value: doc.ID.String()},
		sharedDomain.Field{Key: "document_number", Value: doc.DocumentNumber},
		sharedDomain.Field{Key: "revision", Value: rev.Revision})
	return s.awaitRevision(ctx, doc.TenantID, doc.ID, rev, s.waitFor(req))
}

// queueRerender records a new revision of an existing document and its job,
// then waits for the render. A render of the document already under way is
// joined instead of starting another.
func (s *DocumentGenerationService) queueRerender(
	ctx context.Context,
	doc *domain.Document,
	template *domain.Template,
	version *domain.TemplateVersion,
	branding *domain.BrandSettings,
	req GenerateDocumentRequest,
) (*GenerateDocumentResponse, error) {
	if err := checkEngine(version); err != nil {
		return nil, err
	}
	latest, err := s.revisionRepo.Latest(ctx, doc.TenantID, doc.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to read document revisions: %w", err)
	}
	if latest != nil && latest.Status == domain.RevisionRendering {
		return s.awaitRevision(ctx, doc.TenantID, doc.ID, latest, s.waitFor(req))
	}
	earlier, number, err := s.revisionsForRerender(ctx, doc)
	if err != nil {
		return nil, fmt.Errorf("failed to read document revisions: %w", err)
	}
	reason := domain.RevisionRegenerate
	if doc.PDFPath == "" {
		// The document never got its PDF (its first render failed).
		reason = domain.RevisionFirstIssue
	}
	input, err := json.Marshal(s.buildRenderInput(ctx, branding, req, doc.DocumentNumber))
	if err != nil {
		return nil, fmt.Errorf("failed to record the render input: %w", err)
	}
	rev := pendingRevision(doc, number, reason, template.ID, version.ID, version, input, req.GeneratedBy)
	if err := s.withinTenantTx(ctx, doc.TenantID, func(txCtx context.Context) error {
		if err := s.saveRevisions(txCtx, append(earlier, rev)...); err != nil {
			return fmt.Errorf("failed to save document revision: %w", err)
		}
		if err := s.renderQueue.EnqueueRevision(txCtx, revisionJob(doc, rev, s.waitFor(req) == 0)); err != nil {
			return fmt.Errorf("failed to queue the render: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	s.logger.Info("Document render queued",
		sharedDomain.Field{Key: "document_id", Value: doc.ID.String()},
		sharedDomain.Field{Key: "document_number", Value: doc.DocumentNumber},
		sharedDomain.Field{Key: "revision", Value: rev.Revision})
	return s.awaitRevision(ctx, doc.TenantID, doc.ID, rev, s.waitFor(req))
}

// awaitRevision waits up to wait for the revision's job, then returns the
// document as it stands. A render that failed in that time
// returns domain.ErrRenderFailed.
func (s *DocumentGenerationService) awaitRevision(
	ctx context.Context,
	tenantID, documentID sharedDomain.ID,
	rev *domain.DocumentRevision,
	wait time.Duration,
) (*GenerateDocumentResponse, error) {
	current := rev
	if wait > 0 {
		current = s.waitForRevision(ctx, tenantID, rev, wait)
	}
	if current.Status == domain.RevisionFailed {
		return nil, fmt.Errorf("%w: %s", domain.ErrRenderFailed, current.FailureCode)
	}
	doc, err := s.documentRepo.FindByID(ctx, documentID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}
	return &GenerateDocumentResponse{
		Document:    doc,
		PDFPath:     doc.PDFPath,
		HTMLPreview: doc.HTMLContent,
		Revision:    current,
		Rendering:   current.Status == domain.RevisionRendering,
	}, nil
}

// waitForRevision returns the revision once it leaves rendering, or as it
// stands when wait or ctx ends first.
func (s *DocumentGenerationService) waitForRevision(ctx context.Context, tenantID sharedDomain.ID, rev *domain.DocumentRevision, wait time.Duration) *domain.DocumentRevision {
	if rev.Status != domain.RevisionRendering {
		return rev
	}
	done, cancel := s.waiters.subscribe(rev.ID)
	defer cancel()
	deadline := time.NewTimer(wait)
	defer deadline.Stop()
	poll := time.NewTicker(revisionPollInterval)
	defer poll.Stop()

	current := rev
	read := func() bool {
		got, err := s.revisionRepo.Get(ctx, tenantID, rev.ID)
		if err != nil || got == nil {
			return false
		}
		current = got
		return got.Status != domain.RevisionRendering
	}
	for {
		select {
		case <-done:
			read()
			return current
		case <-poll.C:
			if read() {
				return current
			}
		case <-deadline.C:
			read()
			return current
		case <-ctx.Done():
			return current
		}
	}
}

// RenderRevision renders a revision recorded with status rendering, from its
// recorded input and template version, then marks it ready and points the
// document to it. Called by the revision's job; a revision already finished is
// left as it is. Errors wrapping domain.ErrRenderPermanent won't succeed on a
// retry.
func (s *DocumentGenerationService) RenderRevision(ctx context.Context, tenantID, documentID, revisionID sharedDomain.ID) error {
	if s.revisionRepo == nil {
		return fmt.Errorf("%w: document revisions are not recorded", domain.ErrRenderPermanent)
	}
	ctx = database.ContextWithTenant(ctx, tenantID.String())
	rev, err := s.revisionRepo.Get(ctx, tenantID, revisionID)
	if err != nil {
		return fmt.Errorf("failed to read the revision: %w", err)
	}
	if rev == nil || rev.DocumentID != documentID {
		return fmt.Errorf("%w: revision %s not found", domain.ErrRenderPermanent, revisionID)
	}
	if rev.Status != domain.RevisionRendering {
		return nil
	}
	if rev.TemplateVersionID == nil || len(rev.RenderInput) == 0 {
		return fmt.Errorf("%w: revision %s has no template version or input", domain.ErrRenderPermanent, revisionID)
	}
	var input renderInput
	if err := json.Unmarshal(rev.RenderInput, &input); err != nil {
		return fmt.Errorf("%w: the recorded render input can't be read: %v", domain.ErrRenderPermanent, err)
	}
	version, err := s.versionRepo.FindByID(ctx, *rev.TemplateVersionID)
	if err != nil {
		return fmt.Errorf("failed to read the template version: %w", err)
	}
	doc, err := s.documentRepo.FindByID(ctx, documentID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to read the document: %w", err)
	}

	rendered, err := s.renderFromInput(ctx, version, &input, tenantID, doc.DocumentNumber)
	if err != nil {
		if errors.Is(err, errTemplateRender) || errors.Is(err, ErrTemplateEngineUnsupported) {
			return fmt.Errorf("%w: %v", domain.ErrRenderPermanent, err)
		}
		return err
	}

	// Read the document again: it may have been sent or archived while the
	// PDF rendered.
	if doc, err = s.documentRepo.FindByID(ctx, documentID, tenantID); err != nil {
		return fmt.Errorf("failed to read the document: %w", err)
	}
	firstIssue := doc.PDFPath == ""
	rev.Status = domain.RevisionReady
	rev.Renderer = s.rendererName()
	rev.BrandingHash = rendered.brandingHash
	rev.PDFPath = rendered.pdfPath
	rev.PDFSHA256 = pdfSHA256(rendered.pdf)
	rev.PDFSize = int64(len(rendered.pdf))
	rev.UpdatedAt = time.Now().UTC()

	if err := doc.SetContent(rendered.html, rendered.pdfPath, int64(len(rendered.pdf))); err != nil {
		return fmt.Errorf("%w: %v", domain.ErrRenderPermanent, err)
	}
	if rev.TemplateID != nil {
		doc.TemplateID = *rev.TemplateID
	}
	doc.TemplateVersion = rev.TemplateVersion
	doc.CurrentRevision = rev.Revision

	finished := false
	if err := s.withinTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		changed, err := s.revisionRepo.Finish(txCtx, rev)
		if err != nil || !changed {
			return err
		}
		finished = true
		if err := s.documentRepo.Update(txCtx, doc); err != nil {
			return fmt.Errorf("failed to save document: %w", err)
		}
		if firstIssue && s.outboxStore != nil {
			event := domain.NewDocumentGeneratedEventFromParams(
				doc.ID, tenantID, doc.GeneratedBy, doc.DocumentNumber, doc.DocumentType, rendered.pdfPath)
			event.Payload["related_entity"] = doc.RelatedEntity
			event.Payload["download_url"] = fmt.Sprintf("/api/v1/documents/%s/download", doc.ID.String())
			if err := s.outboxStore.SaveEventCtx(txCtx, &event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}
		return nil
	}); err != nil {
		return err
	}
	if !finished {
		return nil
	}
	s.waiters.notify(rev.ID)
	s.notifyRender(ctx, doc, rev)

	s.registerPDFFile(ctx, doc, fileRefOf(doc), doc.GeneratedBy, rendered.pdf, !firstIssue)
	s.logger.Info("Document rendered",
		sharedDomain.Field{Key: "document_id", Value: doc.ID.String()},
		sharedDomain.Field{Key: "document_number", Value: doc.DocumentNumber},
		sharedDomain.Field{Key: "revision", Value: rev.Revision},
		sharedDomain.Field{Key: "template_version", Value: rev.TemplateVersion})
	return nil
}

// FailRevision marks a rendering revision failed with a code the frontend
// translates. The document keeps its current revision (none for a document
// whose first render failed).
func (s *DocumentGenerationService) FailRevision(ctx context.Context, tenantID, revisionID sharedDomain.ID, code string) error {
	if s.revisionRepo == nil {
		return nil
	}
	rev, err := s.revisionRepo.Get(ctx, tenantID, revisionID)
	if err != nil || rev == nil {
		return err
	}
	rev.Status = domain.RevisionFailed
	rev.FailureCode = code
	rev.UpdatedAt = time.Now().UTC()
	changed, err := s.revisionRepo.Finish(ctx, rev)
	if err != nil || !changed {
		return err
	}
	s.waiters.notify(rev.ID)
	if doc, err := s.documentRepo.FindByID(ctx, rev.DocumentID, tenantID); err == nil {
		s.notifyRender(ctx, doc, rev)
	}
	return nil
}

// RetryDocumentRender renders a document again from its last failed revision:
// the retry the agency asks for from the list of failed renders. It records
// the next revision with the same input and reason and queues its job. A
// document whose latest revision isn't failed needs no retry.
func (s *DocumentGenerationService) RetryDocumentRender(ctx context.Context, tenantID, documentID sharedDomain.ID) error {
	if s.revisionRepo == nil || s.renderQueue == nil {
		return fmt.Errorf("%w: document render jobs are not available", domain.ErrRenderPermanent)
	}
	ctx = database.ContextWithTenant(ctx, tenantID.String())
	latest, err := s.revisionRepo.Latest(ctx, tenantID, documentID)
	if err != nil {
		return fmt.Errorf("failed to read document revisions: %w", err)
	}
	if latest == nil || latest.Status != domain.RevisionFailed {
		return nil
	}
	doc, err := s.documentRepo.FindByID(ctx, documentID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to read the document: %w", err)
	}
	now := time.Now().UTC()
	next := *latest
	next.ID = sharedDomain.NewID()
	next.Revision = latest.Revision + 1
	next.Status = domain.RevisionRendering
	next.Renderer, next.BrandingHash, next.PDFPath, next.PDFSHA256, next.PDFSize, next.FailureCode = "", "", "", "", 0, ""
	next.CreatedAt, next.UpdatedAt = now, now
	return s.withinTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		if err := s.revisionRepo.Create(txCtx, &next); err != nil {
			return fmt.Errorf("failed to save document revision: %w", err)
		}
		return s.renderQueue.EnqueueRevision(txCtx, revisionJob(doc, &next, true))
	})
}

// revisionWaiters lets a request waiting for a revision hear at once when a
// job in this process finishes it.
type revisionWaiters struct {
	mu   sync.Mutex
	subs map[sharedDomain.ID][]chan struct{}
}

func newRevisionWaiters() *revisionWaiters {
	return &revisionWaiters{subs: map[sharedDomain.ID][]chan struct{}{}}
}

// subscribe returns a channel closed when the revision finishes, and the
// function that stops listening.
func (w *revisionWaiters) subscribe(id sharedDomain.ID) (<-chan struct{}, func()) {
	ch := make(chan struct{})
	if w == nil {
		return ch, func() {}
	}
	w.mu.Lock()
	w.subs[id] = append(w.subs[id], ch)
	w.mu.Unlock()
	return ch, func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		subs := w.subs[id]
		for i, c := range subs {
			if c == ch {
				w.subs[id] = append(subs[:i], subs[i+1:]...)
				break
			}
		}
		if len(w.subs[id]) == 0 {
			delete(w.subs, id)
		}
	}
}

// notify wakes the requests waiting for the revision.
func (w *revisionWaiters) notify(id sharedDomain.ID) {
	if w == nil {
		return
	}
	w.mu.Lock()
	subs := w.subs[id]
	delete(w.subs, id)
	w.mu.Unlock()
	for _, ch := range subs {
		close(ch)
	}
}
