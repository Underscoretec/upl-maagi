package services

import (
	"context"
	"fmt"

	sharedDomain "maagi/internal/shared/domain"
)

// LatestInvoiceRef pairs a lease with the id of its single most recent
// billing_role=recurring invoice — the "current period" avis candidate the
// eager avis-generation batch renders a PDF for. One row per lease.
type LatestInvoiceRef struct {
	LeaseID   sharedDomain.ID
	InvoiceID sharedDomain.ID
}

// LatestAvisInvoicesReader is the narrow read port the eager avis-generation
// batch needs: one (lease, latest recurring invoice) pair per invoice-mode
// lease in the tenant. Implemented by an adapter over
// InvoiceRepository.LatestRecurringInvoicesForTenant so this service depends
// on the application-layer port, not the infrastructure package.
type LatestAvisInvoicesReader interface {
	LatestRecurringInvoicesForTenant(ctx context.Context, tenantID sharedDomain.ID) ([]LatestInvoiceRef, error)
}

// AvisPDFEnsurer is the narrow render port the batch needs — satisfied by
// *InvoiceService.EnsureInvoicePDF (idempotent: skips when a document already
// exists).
type AvisPDFEnsurer interface {
	EnsureInvoicePDF(ctx context.Context, invoiceID, tenantID sharedDomain.ID) error
}

// AvisEagerGenerationService renders the persisted avis d'échéance PDF for the
// LATEST period invoice of every invoice-mode lease in a tenant. It closes the
// Documents Hub gap left by a legacy import: statements/invoices are created
// for every invoice-mode lease, but their PDFs are otherwise only rendered
// lazily (via PATCH /invoices/:id action=generate) or eagerly for go-forward
// (sweeper) invoices. Because each avis is cumulative — it carries prior
// arrears — only the current/latest period per lease needs a persisted PDF;
// earlier periods stay lazily rendered on demand.
//
// Flag-gated: EnsureLatestAvisForTenant is a no-op when `enabled()` returns
// false (wired to IsInvoiceGenerationEnabled, default OFF everywhere today).
// Best-effort per lease: a render failure for one lease is logged and does not
// abort the batch — callers (an import-completion handler, an admin endpoint)
// must never have avis generation fail or block them.
type AvisEagerGenerationService struct {
	reader   LatestAvisInvoicesReader
	renderer AvisPDFEnsurer
	enabled  func() bool
	logger   sharedDomain.Logger
}

// NewAvisEagerGenerationService constructs the batch service. reader/renderer/
// logger may be nil, in which case EnsureLatestAvisForTenant is a no-op.
//
// Phase B, Bundle 4 cleanup: this used to also take a *gorm.DB to open a
// tenant-scoped GORM RLS context before calling reader.LatestRecurringInvoicesForTenant
// (the batch runs from a background event handler outside HTTP middleware,
// where app.current_tenant() would otherwise be unset for a GORM connection).
// Now that InvoiceRepository.LatestRecurringInvoicesForTenant is fully pgx —
// it opens its own database.RunInTenantTx with the tenantID passed as an
// explicit parameter (Phase B, Bundle 4) — that GORM wrapper had become a
// pointless straddle: it set RLS on a GORM connection the pgx read never
// touches. Removed; the reader is called directly against the caller's ctx.
func NewAvisEagerGenerationService(
	reader LatestAvisInvoicesReader,
	renderer AvisPDFEnsurer,
	enabled func() bool,
	logger sharedDomain.Logger,
) *AvisEagerGenerationService {
	return &AvisEagerGenerationService{
		reader:   reader,
		renderer: renderer,
		enabled:  enabled,
		logger:   logger,
	}
}

// EnsureLatestAvisForTenant renders (idempotently, best-effort) the avis PDF
// for the latest recurring invoice of every invoice-mode lease in tenantID.
// Returns the number of leases for which EnsureInvoicePDF completed without
// error — this counts both newly-rendered PDFs and leases that already had one
// (EnsureInvoicePDF's own idempotency guard does not distinguish the two), so
// "generated" is really "processed successfully". Never returns an error for
// a per-lease render failure; only a failure to even list the candidate
// invoices is surfaced.
func (s *AvisEagerGenerationService) EnsureLatestAvisForTenant(ctx context.Context, tenantID sharedDomain.ID) (int, error) {
	if s.enabled == nil || !s.enabled() {
		return 0, nil
	}
	if s.reader == nil || s.renderer == nil {
		return 0, nil
	}

	refs, err := s.listLatestInvoices(ctx, tenantID)
	if err != nil {
		return 0, fmt.Errorf("ensure latest avis for tenant %s: list latest recurring invoices: %w", tenantID, err)
	}

	generated := 0
	for _, ref := range refs {
		if err := s.renderer.EnsureInvoicePDF(ctx, ref.InvoiceID, tenantID); err != nil {
			if s.logger != nil {
				s.logger.Warn("Failed to ensure latest avis PDF for lease; continuing with remaining leases",
					sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
					sharedDomain.Field{Key: "lease_id", Value: ref.LeaseID.String()},
					sharedDomain.Field{Key: "invoice_id", Value: ref.InvoiceID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
			}
			continue
		}
		generated++
	}
	return generated, nil
}

// listLatestInvoices reads the (lease, latest invoice) pairs. See the
// constructor's doc comment for why this no longer needs a GORM RLS wrapper.
func (s *AvisEagerGenerationService) listLatestInvoices(ctx context.Context, tenantID sharedDomain.ID) ([]LatestInvoiceRef, error) {
	return s.reader.LatestRecurringInvoicesForTenant(ctx, tenantID)
}
