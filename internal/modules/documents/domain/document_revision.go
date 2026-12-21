package domain

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// ErrRegenerateNeedsInput: the document has no recorded render input (it was
// issued before revisions existed), so it can't be rendered again from its
// own data; the process that issued it renders it again instead.
var ErrRegenerateNeedsInput = errors.New("document has no recorded render input")

// ErrRentNoticeUnnumbered: a rent notice is numbered only from the agency's
// scheme (its renter statement's number, or its invoice's). Without that number
// it is not generated rather than given a documents-module number.
var ErrRentNoticeUnnumbered = errors.New("rent notice has no official number")

// ErrRenderPermanent wraps a render error that rendering again won't fix: a
// template fault, an engine this build can't run, a revision without its
// input. A job doesn't retry it.
var ErrRenderPermanent = errors.New("document can't be rendered as it stands")

// ErrRenderFailed: the render a user waited for failed; its revision carries
// the failure code.
var ErrRenderFailed = errors.New("document render failed")

// RevisionStatus is where a revision's render stands.
type RevisionStatus string

const (
	RevisionRendering RevisionStatus = "rendering"
	RevisionReady     RevisionStatus = "ready"
	RevisionFailed    RevisionStatus = "failed"
)

// RevisionReason says why a revision exists.
type RevisionReason string

const (
	// RevisionFirstIssue is the document's first render.
	RevisionFirstIssue RevisionReason = "first_issue"
	// RevisionRegenerate is a render from current data and branding, asked
	// for by a user or a process; the earlier revisions stay.
	RevisionRegenerate RevisionReason = "regenerate"
	// RevisionExisting records the PDF of a document issued before revisions
	// existed, the first time that document is rendered again. Only its PDF
	// and template version are known.
	RevisionExisting RevisionReason = "existing"
)

// DocumentRevision is one render of a document. An issued revision is never
// changed: rendering again creates the next revision, and the document points
// to the one downloads serve (Document.CurrentRevision).
type DocumentRevision struct {
	ID         domain.ID
	TenantID   domain.ID
	DocumentID domain.ID
	Revision   int
	Status     RevisionStatus
	Reason     RevisionReason

	TemplateID        *domain.ID
	TemplateVersionID *domain.ID
	TemplateVersion   int
	Engine            TemplateEngine
	// Renderer names the engine build that produced the PDF (chromedp,
	// weasyprint…).
	Renderer string
	// BrandingHash identifies the branding (colours, logo, stamp, page
	// settings) the render used.
	BrandingHash string
	// RenderInput is what the template received: data, language, metadata,
	// the agency object and the branding settings.
	RenderInput json.RawMessage

	PDFPath   string
	PDFSHA256 string
	PDFSize   int64

	// FailureCode is a stable code the frontend translates, set when the
	// render failed.
	FailureCode string

	CreatedBy *domain.ID
	CreatedAt time.Time
	UpdatedAt time.Time
}

// DocumentRevisionRepository persists document revisions. Calls enlist in the
// caller's tenant transaction when ctx carries one.
type DocumentRevisionRepository interface {
	Create(ctx context.Context, revision *DocumentRevision) error
	// ListByDocument returns the document's revisions, newest first.
	ListByDocument(ctx context.Context, tenantID, documentID domain.ID) ([]*DocumentRevision, error)
	// Latest returns the newest revision, or nil when the document has none.
	Latest(ctx context.Context, tenantID, documentID domain.ID) (*DocumentRevision, error)
	// Get returns one revision, or nil when the tenant has no such revision.
	Get(ctx context.Context, tenantID, revisionID domain.ID) (*DocumentRevision, error)
	// Finish records how a rendering revision ended (status, renderer, PDF,
	// failure code). It reports false when the revision was no longer
	// rendering, in which case nothing changes.
	Finish(ctx context.Context, revision *DocumentRevision) (bool, error)
}
