package services

import (
	"context"
	"fmt"

	"maagi/internal/modules/documents/domain"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
)

// renderFailureListLimit caps the list; failures clear themselves once the
// document renders, so a long list means something is broken for everyone.
const renderFailureListLimit = 200

// RenderFailureService lists the documents whose render failed and queues
// their retry.
type RenderFailureService struct {
	failures domain.RenderFailureRepository
	queue    documentrender.Queue
}

// NewRenderFailureService creates the service.
func NewRenderFailureService(failures domain.RenderFailureRepository, queue documentrender.Queue) *RenderFailureService {
	return &RenderFailureService{failures: failures, queue: queue}
}

// List returns the agency's documents that could not be rendered, most recent first.
func (s *RenderFailureService) List(ctx context.Context, tenantID sharedDomain.ID) ([]domain.RenderFailure, error) {
	return s.failures.List(ctx, tenantID, renderFailureListLimit)
}

// Retry queues the document's render again. The failure stays until the render
// succeeds (then the job clears it) or fails again (then it is refreshed).
func (s *RenderFailureService) Retry(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.RenderFailure, error) {
	f, err := s.failures.Find(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	// Mark and read back before queueing: the worker may pick the job up at
	// once and, if it fails again, record the failure afresh (retried_at
	// cleared). Reading after the enqueue would race that.
	if err := s.failures.MarkRetried(ctx, tenantID, id); err != nil {
		return nil, err
	}
	retried, err := s.failures.Find(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	err = s.queue.Enqueue(ctx, documentrender.Request{
		Kind: documentrender.Kind(f.Kind), TenantID: f.TenantID, EntityID: f.EntityID,
		Variant: f.Variant, Label: f.Label,
	})
	if err != nil {
		return nil, fmt.Errorf("retry render: %w", err)
	}
	return retried, nil
}
