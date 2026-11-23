package events

import (
	"context"
	"encoding/json"
	"fmt"

	"maagi/internal/shared/domain"
)

// FirstInvoiceActivationService is the application orchestration the handler
// delegates to (satisfied by *financialServices.FirstInvoiceOnActivation).
type FirstInvoiceActivationService interface {
	OnLeaseActivated(ctx context.Context, leaseID, tenantID, activatedBy domain.ID) error
}

// leaseActivatedPayload is the subset of rental.lease.activated the handler
// needs. Declared locally (not imported from rental) so the financial module
// stays a compile-time leaf.
type leaseActivatedPayload struct {
	LeaseID     domain.ID `json:"lease_id"`
	TenantID    domain.ID `json:"tenant_id"`
	ActivatedBy domain.ID `json:"activated_by"`
}

// FirstInvoiceOnLeaseActivatedHandler subscribes to rental.lease.activated and
// triggers go-forward First Invoice generation. Thin: it extracts the payload
// and delegates to the flag-gated, RLS-scoped orchestration service.
type FirstInvoiceOnLeaseActivatedHandler struct {
	svc    FirstInvoiceActivationService
	logger domain.Logger
}

// NewFirstInvoiceOnLeaseActivatedHandler constructs the handler. logger may be nil.
func NewFirstInvoiceOnLeaseActivatedHandler(svc FirstInvoiceActivationService, logger domain.Logger) *FirstInvoiceOnLeaseActivatedHandler {
	return &FirstInvoiceOnLeaseActivatedHandler{svc: svc, logger: logger}
}

// GetEventType satisfies domain.EventHandler.
func (h *FirstInvoiceOnLeaseActivatedHandler) GetEventType() string { return "rental.lease.activated" }

// GetHandlerName is used in registration logs.
func (h *FirstInvoiceOnLeaseActivatedHandler) GetHandlerName() string {
	return "financial.FirstInvoiceOnLeaseActivatedHandler"
}

// Handle extracts the lease-activated payload and delegates to the orchestration.
func (h *FirstInvoiceOnLeaseActivatedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	p, err := extractLeaseActivated(event)
	if err != nil {
		return fmt.Errorf("failed to extract rental.lease.activated payload: %w", err)
	}
	if p.LeaseID.IsEmpty() || p.TenantID.IsEmpty() {
		return nil // not a usable lease-activated event
	}
	return h.svc.OnLeaseActivated(ctx, p.LeaseID, p.TenantID, p.ActivatedBy)
}

func extractLeaseActivated(event domain.DomainEvent) (*leaseActivatedPayload, error) {
	payloadBytes, err := json.Marshal(event.GetPayload())
	if err != nil {
		return nil, err
	}
	var p leaseActivatedPayload
	if err := json.Unmarshal(payloadBytes, &p); err != nil {
		return nil, err
	}
	return &p, nil
}
