package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// Render failure codes, translated by the frontend.
const (
	RenderErrorTimeout     = "render_timeout"
	RenderErrorFailed      = "render_failed"
	RenderErrorUnknownKind = "render_unknown_kind"
	// RenderErrorTemplate: the document can't be rendered as it stands (a
	// template fault, an engine not available); retrying won't help.
	RenderErrorTemplate = "render_template_error"
)

// RenderFailure is a document whose render job failed its last attempt. It
// stays until a later render of the same document succeeds.
type RenderFailure struct {
	ID        sharedDomain.ID
	TenantID  sharedDomain.ID
	Kind      string
	EntityID  sharedDomain.ID
	Variant   string
	Label     string
	ErrorCode string
	Attempts  int
	FailedAt  time.Time
	RetriedAt *time.Time
}

// RenderFailureRepository stores render failures, one per document.
type RenderFailureRepository interface {
	Record(ctx context.Context, f RenderFailure) error
	Clear(ctx context.Context, tenantID sharedDomain.ID, kind string, entityID sharedDomain.ID, variant string) error
	List(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]RenderFailure, error)
	Find(ctx context.Context, tenantID, id sharedDomain.ID) (*RenderFailure, error)
	MarkRetried(ctx context.Context, tenantID, id sharedDomain.ID) error
}
